package blockchain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Mock struct {
	pool *pgxpool.Pool
	opts MockOptions
}

func NewMock(pool *pgxpool.Pool, opts MockOptions) *Mock {
	return &Mock{pool: pool, opts: opts}
}

func (m *Mock) ActivatePartner(ctx context.Context, id uuid.UUID) error {
	_, err := m.pool.Exec(ctx, `
		INSERT INTO mock_partners (partner_id, active) VALUES ($1, true)
		ON CONFLICT (partner_id) DO UPDATE SET active = true, updated_at = now()`, id)
	return err
}

func (m *Mock) DeactivatePartner(ctx context.Context, id uuid.UUID) error {
	_, err := m.pool.Exec(ctx, `UPDATE mock_partners SET active = false, updated_at = now() WHERE partner_id = $1`, id)
	return err
}

func (m *Mock) Submit(ctx context.Context, op Operation) (Transaction, error) {
	var active bool
	err := m.pool.QueryRow(ctx, `SELECT active FROM mock_partners WHERE partner_id = $1`, op.PartnerID).Scan(&active)
	if err != nil || !active {
		return Transaction{}, errors.New("partner is not active in mock blockchain")
	}
	hashBytes := sha256.Sum256([]byte(op.ID.String()))
	hash := "0x" + hex.EncodeToString(hashBytes[:])
	status := "pending"
	errorText := ""
	if m.opts.FailAll {
		status = "failed"
		errorText = "failure injected by MOCK_FAIL_ALL"
	}
	_, err = m.pool.Exec(ctx, `
		INSERT INTO mock_transactions
			(operation_id, tx_hash, kind, user_id, partner_id, amount_lt, status, confirm_at, error)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (operation_id) DO UPDATE SET
			status=EXCLUDED.status, confirm_at=EXCLUDED.confirm_at, error=EXCLUDED.error, confirmed_at=NULL
		WHERE mock_transactions.status='failed'`,
		op.ID, hash, op.Kind, op.UserID, op.PartnerID, op.AmountLT, status, time.Now().Add(m.opts.ConfirmDelay), nullable(errorText))
	if err != nil {
		return Transaction{}, err
	}
	return m.transactionByOperation(ctx, op.ID)
}

func (m *Mock) Status(ctx context.Context, hash string) (Transaction, error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, err
	}
	defer tx.Rollback(ctx)

	var op Operation
	var result Transaction
	var confirmAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT operation_id, kind, user_id, partner_id, amount_lt, tx_hash, status, COALESCE(error,''), confirm_at
		FROM mock_transactions WHERE tx_hash = $1 FOR UPDATE`, hash).
		Scan(&op.ID, &op.Kind, &op.UserID, &op.PartnerID, &op.AmountLT, &result.Hash, &result.Status, &result.Error, &confirmAt)
	if err != nil {
		return Transaction{}, err
	}
	if result.Status != "pending" || time.Now().Before(confirmAt) {
		return result, tx.Commit(ctx)
	}

	if err := m.confirm(ctx, tx, op); err != nil {
		result.Status = "failed"
		result.Error = err.Error()
		_, updateErr := tx.Exec(ctx, `UPDATE mock_transactions SET status='failed', error=$2, confirmed_at=now() WHERE operation_id=$1`, op.ID, result.Error)
		if updateErr != nil {
			return Transaction{}, updateErr
		}
	} else {
		result.Status = "confirmed"
		_, err = tx.Exec(ctx, `UPDATE mock_transactions SET status='confirmed', confirmed_at=now() WHERE operation_id=$1`, op.ID)
		if err != nil {
			return Transaction{}, err
		}
	}
	return result, tx.Commit(ctx)
}

func (m *Mock) confirm(ctx context.Context, tx pgx.Tx, op Operation) error {
	if op.Kind == "mint" {
		_, err := tx.Exec(ctx, `
			INSERT INTO mock_wallets (user_id, balance) VALUES ($1,$2)
			ON CONFLICT (user_id) DO UPDATE SET balance=mock_wallets.balance + EXCLUDED.balance, updated_at=now()`, op.UserID, op.AmountLT)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE mock_supply SET total_supply=total_supply+$1 WHERE singleton`, op.AmountLT); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO platform_obligations (partner_id, payable_to_platform) VALUES ($1,$2)
			ON CONFLICT (partner_id) DO UPDATE SET payable_to_platform=platform_obligations.payable_to_platform + EXCLUDED.payable_to_platform, updated_at=now()`, op.PartnerID, op.AmountLT)
		return err
	}
	if op.Kind != "burn" {
		return fmt.Errorf("unknown operation kind %q", op.Kind)
	}
	command, err := tx.Exec(ctx, `UPDATE mock_wallets SET balance=balance-$2, updated_at=now() WHERE user_id=$1 AND balance >= $2`, op.UserID, op.AmountLT)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrInsufficientBalance
	}
	if _, err = tx.Exec(ctx, `UPDATE mock_supply SET total_supply=total_supply-$1 WHERE singleton`, op.AmountLT); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO platform_obligations (partner_id, receivable_from_platform) VALUES ($1,$2)
		ON CONFLICT (partner_id) DO UPDATE SET receivable_from_platform=platform_obligations.receivable_from_platform + EXCLUDED.receivable_from_platform, updated_at=now()`, op.PartnerID, op.AmountLT)
	return err
}

func (m *Mock) transactionByOperation(ctx context.Context, id uuid.UUID) (Transaction, error) {
	var tx Transaction
	err := m.pool.QueryRow(ctx, `SELECT tx_hash,status,COALESCE(error,'') FROM mock_transactions WHERE operation_id=$1`, id).Scan(&tx.Hash, &tx.Status, &tx.Error)
	return tx, err
}

func (m *Mock) BalanceOf(ctx context.Context, userID uuid.UUID) (int64, error) {
	var balance int64
	err := m.pool.QueryRow(ctx, `SELECT COALESCE((SELECT balance FROM mock_wallets WHERE user_id=$1),0)`, userID).Scan(&balance)
	return balance, err
}

func (m *Mock) TotalSupply(ctx context.Context) (int64, error) {
	var supply int64
	err := m.pool.QueryRow(ctx, `SELECT total_supply FROM mock_supply WHERE singleton`).Scan(&supply)
	return supply, err
}

func (m *Mock) Obligations(ctx context.Context, partnerID uuid.UUID) (Obligation, error) {
	var value Obligation
	err := m.pool.QueryRow(ctx, `
		SELECT COALESCE(payable_to_platform,0), COALESCE(receivable_from_platform,0)
		FROM platform_obligations WHERE partner_id=$1`, partnerID).
		Scan(&value.PayableToPlatform, &value.ReceivableFromPlatform)
	if errors.Is(err, pgx.ErrNoRows) {
		return value, nil
	}
	value.Net = value.ReceivableFromPlatform - value.PayableToPlatform
	return value, err
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}
