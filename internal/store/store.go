package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"loyaltyhub/internal/keyvault"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrForbidden           = errors.New("forbidden")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidState        = errors.New("invalid state")
)

type Store struct {
	Pool  *pgxpool.Pool
	vault *keyvault.Vault
}

type Option func(*Store)

func WithKeyVault(vault *keyvault.Vault) Option {
	return func(store *Store) { store.vault = vault }
}

type User struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	Name            string     `json:"name"`
	Role            string     `json:"role"`
	EthereumAddress string     `json:"ethereum_address,omitempty"`
	PartnerID       *uuid.UUID `json:"partner_id,omitempty"`
	PasswordHash    string     `json:"-"`
}

type Partner struct {
	ID           uuid.UUID `json:"id"`
	CompanyName  string    `json:"company_name"`
	Status       string    `json:"status"`
	BonusPercent *int      `json:"bonus_percent,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Purchase struct {
	ID          uuid.UUID `json:"id"`
	ExternalID  string    `json:"external_id"`
	ClientID    uuid.UUID `json:"client_id"`
	ClientEmail string    `json:"client_email,omitempty"`
	PartnerID   uuid.UUID `json:"partner_id"`
	AmountRUB   int64     `json:"amount_rub"`
	BonusLT     int64     `json:"bonus_lt"`
	Status      string    `json:"status"`
	TxHash      string    `json:"tx_hash,omitempty"`
	Error       string    `json:"error,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Redemption struct {
	ID          uuid.UUID `json:"id"`
	ClientID    uuid.UUID `json:"client_id"`
	ClientEmail string    `json:"client_email,omitempty"`
	PartnerID   uuid.UUID `json:"partner_id"`
	PartnerName string    `json:"partner_name,omitempty"`
	AmountLT    int64     `json:"amount_lt"`
	Status      string    `json:"status"`
	TxHash      string    `json:"tx_hash,omitempty"`
	Error       string    `json:"error,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Operation struct {
	ID        uuid.UUID
	Kind      string
	EntityID  uuid.UUID
	UserID    uuid.UUID
	PartnerID uuid.UUID
	AmountLT  int64
	AmountRUB int64
	Status    string
	TxHash    string
	Attempts  int
}

func New(ctx context.Context, databaseURL string, options ...Option) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	store := &Store{Pool: pool}
	for _, option := range options {
		option(store)
	}
	return store, nil
}

func (s *Store) Close() { s.Pool.Close() }

func (s *Store) Migrate(ctx context.Context, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	if _, err = s.Pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version bigint PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		var version int64
		if _, err := fmt.Sscanf(entry.Name(), "%d_", &version); err != nil {
			return fmt.Errorf("invalid migration filename %s", entry.Name())
		}
		var applied bool
		if err := s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return err
		}
		tx, err := s.Pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, string(body)); err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, version)
		}
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s: %w", entry.Name(), err)
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) BootstrapAdmin(ctx context.Context, email, password, name string) error {
	email = normalizeEmail(email)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `
		INSERT INTO users(id,email,password_hash,name,role) VALUES($1,$2,$3,$4,'admin')
		ON CONFLICT(email) DO UPDATE SET password_hash=EXCLUDED.password_hash,name=EXCLUDED.name
		WHERE users.role='admin'`, uuid.New(), email, string(hash), name)
	return err
}

func (s *Store) RegisterClient(ctx context.Context, name, email, password string) (User, error) {
	address, encryptedKey, err := s.newEthereumIdentity()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	user := User{ID: uuid.New(), Email: normalizeEmail(email), Name: strings.TrimSpace(name), Role: "client", EthereumAddress: address}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO users(id,email,password_hash,name,role,ethereum_address,ethereum_key_ciphertext) VALUES($1,$2,$3,$4,'client',$5,$6)`, user.ID, user.Email, string(hash), user.Name, address, encryptedKey)
	if isUnique(err) {
		return User{}, ErrConflict
	}
	if err != nil {
		return User{}, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO wallets(user_id) VALUES($1)`, user.ID); err != nil {
		return User{}, err
	}
	return user, tx.Commit(ctx)
}

func (s *Store) RegisterPartner(ctx context.Context, representative, company, email, password string) (User, Partner, error) {
	signerAddress, encryptedKey, err := s.newEthereumIdentity()
	if err != nil {
		return User{}, Partner{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, Partner{}, err
	}
	user := User{ID: uuid.New(), Email: normalizeEmail(email), Name: strings.TrimSpace(representative), Role: "partner"}
	partner := Partner{ID: uuid.New(), CompanyName: strings.TrimSpace(company), Status: "pending", CreatedAt: time.Now()}
	user.PartnerID = &partner.ID
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return User{}, Partner{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO users(id,email,password_hash,name,role) VALUES($1,$2,$3,$4,'partner')`, user.ID, user.Email, string(hash), user.Name)
	if isUnique(err) {
		return User{}, Partner{}, ErrConflict
	}
	if err != nil {
		return User{}, Partner{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO partners(id,user_id,company_name,ethereum_signer_address,ethereum_key_ciphertext) VALUES($1,$2,$3,$4,$5)`, partner.ID, user.ID, partner.CompanyName, signerAddress, encryptedKey)
	if err != nil {
		return User{}, Partner{}, err
	}
	return user, partner, tx.Commit(ctx)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	var address *string
	err := s.Pool.QueryRow(ctx, `
		SELECT u.id,u.email,u.password_hash,u.name,u.role,u.ethereum_address,p.id
		FROM users u LEFT JOIN partners p ON p.user_id=u.id WHERE u.email=$1`, normalizeEmail(email)).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &address, &user.PartnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if address != nil {
		user.EthereumAddress = *address
	}
	return user, err
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (User, error) {
	var user User
	var address *string
	err := s.Pool.QueryRow(ctx, `
		SELECT u.id,u.email,u.password_hash,u.name,u.role,u.ethereum_address,p.id
		FROM users u LEFT JOIN partners p ON p.user_id=u.id WHERE u.id=$1`, id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &address, &user.PartnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if address != nil {
		user.EthereumAddress = *address
	}
	return user, err
}

func (s *Store) ListPartners(ctx context.Context, status string, limit, offset int) ([]Partner, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id,company_name,status,bonus_percent,created_at FROM partners
		WHERE ($1='' OR status=$1) ORDER BY created_at DESC LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Partner, 0)
	for rows.Next() {
		var p Partner
		if err := rows.Scan(&p.ID, &p.CompanyName, &p.Status, &p.BonusPercent, &p.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *Store) PartnerByID(ctx context.Context, id uuid.UUID) (Partner, error) {
	var p Partner
	err := s.Pool.QueryRow(ctx, `SELECT id,company_name,status,bonus_percent,created_at FROM partners WHERE id=$1`, id).Scan(&p.ID, &p.CompanyName, &p.Status, &p.BonusPercent, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Partner{}, ErrNotFound
	}
	return p, err
}

func (s *Store) ActivePartnerIDs(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id FROM partners WHERE status='active' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}

func (s *Store) SetPartner(ctx context.Context, id uuid.UUID, status string, bonus int) error {
	command, err := s.Pool.Exec(ctx, `UPDATE partners SET status=$2,bonus_percent=CASE WHEN $2='active' THEN $3 ELSE bonus_percent END,updated_at=now() WHERE id=$1`, id, status, bonus)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrNotFound
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO platform_obligations(partner_id) VALUES($1) ON CONFLICT DO NOTHING`, id)
	return err
}

func (s *Store) Wallet(ctx context.Context, userID uuid.UUID) (balance, reserved int64, err error) {
	err = s.Pool.QueryRow(ctx, `SELECT balance,reserved FROM wallets WHERE user_id=$1`, userID).Scan(&balance, &reserved)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

func (s *Store) SyncWalletBalance(ctx context.Context, userID uuid.UUID, balance int64) error {
	if balance < 0 {
		return ErrInvalidState
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var currentBalance int64
	if err = tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id=$1 FOR UPDATE`, userID).Scan(&currentBalance); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	var pending bool
	if err = tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM operations
			WHERE user_id=$1 AND status IN ('queued','submitted')
		)`, userID).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return tx.Commit(ctx)
	}
	command, err := tx.Exec(ctx, `
		UPDATE wallets SET balance=$2,reserved=LEAST(reserved,$2),updated_at=now()
		WHERE user_id=$1`, userID, balance)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *Store) ClientHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]map[string]any, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT kind, id, partner_id, partner_name, amount_lt, status, tx_hash, error, created_at
		FROM (
			SELECT 'accrual'::text AS kind, pu.id, pu.partner_id, p.company_name AS partner_name,
				pu.bonus_lt AS amount_lt, pu.status, COALESCE(pu.tx_hash,'') AS tx_hash,
				COALESCE(pu.error,'') AS error, pu.created_at
			FROM purchases pu JOIN partners p ON p.id=pu.partner_id WHERE pu.client_id=$1
			UNION ALL
			SELECT 'redemption'::text, r.id, r.partner_id, p.company_name, -r.amount_lt,
				r.status, COALESCE(r.tx_hash,''), COALESCE(r.error,''), r.created_at
			FROM redemptions r JOIN partners p ON p.id=r.partner_id WHERE r.client_id=$1
		) history ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]map[string]any, 0)
	for rows.Next() {
		var kind, partnerName, status, txHash, errorText string
		var id, partnerID uuid.UUID
		var amount int64
		var createdAt time.Time
		if err := rows.Scan(&kind, &id, &partnerID, &partnerName, &amount, &status, &txHash, &errorText, &createdAt); err != nil {
			return nil, err
		}
		result = append(result, map[string]any{"kind": kind, "id": id, "partner_id": partnerID, "partner_name": partnerName, "amount_lt": amount, "status": status, "tx_hash": txHash, "error": errorText, "created_at": createdAt})
	}
	return result, rows.Err()
}

func (s *Store) CreatePurchase(ctx context.Context, partnerID uuid.UUID, externalID, clientEmail string, amount int64) (Purchase, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Purchase{}, err
	}
	defer tx.Rollback(ctx)
	var percent int
	if err = tx.QueryRow(ctx, `SELECT bonus_percent FROM partners WHERE id=$1 AND status='active' FOR SHARE`, partnerID).Scan(&percent); errors.Is(err, pgx.ErrNoRows) {
		return Purchase{}, ErrForbidden
	} else if err != nil {
		return Purchase{}, err
	}
	var clientID uuid.UUID
	if err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email=$1 AND role='client'`, normalizeEmail(clientEmail)).Scan(&clientID); errors.Is(err, pgx.ErrNoRows) {
		return Purchase{}, ErrNotFound
	} else if err != nil {
		return Purchase{}, err
	}
	bonus, err := CalculateBonus(amount, percent)
	if err != nil {
		return Purchase{}, err
	}
	p := Purchase{ID: uuid.New(), ExternalID: strings.TrimSpace(externalID), ClientID: clientID, ClientEmail: normalizeEmail(clientEmail), PartnerID: partnerID, AmountRUB: amount, BonusLT: bonus, Status: "pending", CreatedAt: time.Now()}
	_, err = tx.Exec(ctx, `INSERT INTO purchases(id,partner_id,client_id,external_id,amount_rub,bonus_lt) VALUES($1,$2,$3,$4,$5,$6)`, p.ID, p.PartnerID, p.ClientID, p.ExternalID, p.AmountRUB, p.BonusLT)
	if isUnique(err) {
		return Purchase{}, ErrConflict
	}
	if err != nil {
		return Purchase{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO operations(id,kind,entity_id,user_id,partner_id,amount_lt) VALUES($1,'mint',$2,$3,$4,$5)`, uuid.New(), p.ID, p.ClientID, p.PartnerID, p.BonusLT)
	if err != nil {
		return Purchase{}, err
	}
	return p, tx.Commit(ctx)
}

func (s *Store) ListPurchases(ctx context.Context, partnerID uuid.UUID, limit, offset int) ([]Purchase, error) {
	rows, err := s.Pool.Query(ctx, `SELECT p.id,p.external_id,p.client_id,u.email,p.partner_id,p.amount_rub,p.bonus_lt,p.status,COALESCE(p.tx_hash,''),COALESCE(p.error,''),p.created_at FROM purchases p JOIN users u ON u.id=p.client_id WHERE p.partner_id=$1 ORDER BY p.created_at DESC LIMIT $2 OFFSET $3`, partnerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Purchase, 0)
	for rows.Next() {
		var p Purchase
		if err := rows.Scan(&p.ID, &p.ExternalID, &p.ClientID, &p.ClientEmail, &p.PartnerID, &p.AmountRUB, &p.BonusLT, &p.Status, &p.TxHash, &p.Error, &p.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (s *Store) CreateRedemption(ctx context.Context, clientID, partnerID uuid.UUID, amount int64) (Redemption, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Redemption{}, err
	}
	defer tx.Rollback(ctx)
	var active bool
	if err = tx.QueryRow(ctx, `SELECT status='active' FROM partners WHERE id=$1`, partnerID).Scan(&active); errors.Is(err, pgx.ErrNoRows) {
		return Redemption{}, ErrNotFound
	} else if err != nil {
		return Redemption{}, err
	}
	if !active {
		return Redemption{}, ErrForbidden
	}
	command, err := tx.Exec(ctx, `UPDATE wallets SET reserved=reserved+$2,updated_at=now() WHERE user_id=$1 AND balance-reserved >= $2`, clientID, amount)
	if err != nil {
		return Redemption{}, err
	}
	if command.RowsAffected() != 1 {
		return Redemption{}, ErrInsufficientBalance
	}
	r := Redemption{ID: uuid.New(), ClientID: clientID, PartnerID: partnerID, AmountLT: amount, Status: "pending_partner", CreatedAt: time.Now()}
	_, err = tx.Exec(ctx, `INSERT INTO redemptions(id,client_id,partner_id,amount_lt) VALUES($1,$2,$3,$4)`, r.ID, r.ClientID, r.PartnerID, r.AmountLT)
	if err != nil {
		return Redemption{}, err
	}
	return r, tx.Commit(ctx)
}

func (s *Store) ListRedemptions(ctx context.Context, column string, id uuid.UUID, limit, offset int) ([]Redemption, error) {
	if column != "client_id" && column != "partner_id" {
		return nil, errors.New("invalid redemption filter")
	}
	query := `SELECT r.id,r.client_id,u.email,r.partner_id,p.company_name,r.amount_lt,r.status,COALESCE(r.tx_hash,''),COALESCE(r.error,''),r.created_at FROM redemptions r JOIN users u ON u.id=r.client_id JOIN partners p ON p.id=r.partner_id WHERE r.` + column + `=$1 ORDER BY r.created_at DESC LIMIT $2 OFFSET $3`
	rows, err := s.Pool.Query(ctx, query, id, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Redemption, 0)
	for rows.Next() {
		var r Redemption
		if err := rows.Scan(&r.ID, &r.ClientID, &r.ClientEmail, &r.PartnerID, &r.PartnerName, &r.AmountLT, &r.Status, &r.TxHash, &r.Error, &r.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (s *Store) DecideRedemption(ctx context.Context, partnerID, redemptionID uuid.UUID, approve bool) (Redemption, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Redemption{}, err
	}
	defer tx.Rollback(ctx)
	var r Redemption
	err = tx.QueryRow(ctx, `SELECT id,client_id,partner_id,amount_lt,status,created_at FROM redemptions WHERE id=$1 AND partner_id=$2 FOR UPDATE`, redemptionID, partnerID).Scan(&r.ID, &r.ClientID, &r.PartnerID, &r.AmountLT, &r.Status, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Redemption{}, ErrNotFound
	} else if err != nil {
		return Redemption{}, err
	}
	if approve {
		if r.Status == "pending_blockchain" || r.Status == "confirmed" {
			return r, tx.Commit(ctx)
		}
		if r.Status != "pending_partner" {
			return Redemption{}, ErrInvalidState
		}
		r.Status = "pending_blockchain"
		_, err = tx.Exec(ctx, `UPDATE redemptions SET status=$2,updated_at=now() WHERE id=$1`, r.ID, r.Status)
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO operations(id,kind,entity_id,user_id,partner_id,amount_lt) VALUES($1,'burn',$2,$3,$4,$5)`, uuid.New(), r.ID, r.ClientID, r.PartnerID, r.AmountLT)
		}
	} else {
		if r.Status == "rejected" {
			return r, tx.Commit(ctx)
		}
		if r.Status != "pending_partner" {
			return Redemption{}, ErrInvalidState
		}
		r.Status = "rejected"
		_, err = tx.Exec(ctx, `UPDATE redemptions SET status='rejected',updated_at=now() WHERE id=$1`, r.ID)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE wallets SET reserved=reserved-$2,updated_at=now() WHERE user_id=$1`, r.ClientID, r.AmountLT)
		}
	}
	if err != nil {
		return Redemption{}, err
	}
	return r, tx.Commit(ctx)
}

func (s *Store) NextOperation(ctx context.Context) (Operation, error) {
	var op Operation
	err := s.Pool.QueryRow(ctx, `
		SELECT o.id,o.kind,o.entity_id,o.user_id,o.partner_id,o.amount_lt,
			COALESCE(p.amount_rub,0),o.status,COALESCE(o.tx_hash,''),o.attempts
		FROM operations o LEFT JOIN purchases p ON p.id=o.entity_id AND o.kind='mint'
		WHERE o.status IN ('queued','submitted') AND o.next_attempt_at<=now()
		ORDER BY o.created_at LIMIT 1`).Scan(&op.ID, &op.Kind, &op.EntityID, &op.UserID, &op.PartnerID, &op.AmountLT, &op.AmountRUB, &op.Status, &op.TxHash, &op.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return Operation{}, ErrNotFound
	}
	return op, err
}

func (s *Store) MarkSubmitted(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE operations SET status='submitted',tx_hash=$2,attempts=attempts+1,next_attempt_at=now()+interval '250 milliseconds',updated_at=now() WHERE id=$1 AND status='queued'`, id, hash)
	return err
}
func (s *Store) Reschedule(ctx context.Context, id uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, `UPDATE operations SET next_attempt_at=now()+interval '250 milliseconds',updated_at=now() WHERE id=$1`, id)
	return err
}

func (s *Store) RetryLater(ctx context.Context, id uuid.UUID, message string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE operations SET attempts=attempts+1,error=$2,next_attempt_at=now()+interval '1 second',updated_at=now() WHERE id=$1`, id, message)
	return err
}

func (s *Store) ConfirmOperation(ctx context.Context, op Operation, confirmedBalance int64) error {
	if confirmedBalance < 0 {
		return ErrInvalidState
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	command, err := tx.Exec(ctx, `UPDATE operations SET status='confirmed',updated_at=now() WHERE id=$1 AND status='submitted'`, op.ID)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return tx.Commit(ctx)
	}
	if op.Kind == "mint" {
		_, err = tx.Exec(ctx, `UPDATE purchases SET status='confirmed',tx_hash=$2,updated_at=now() WHERE id=$1`, op.EntityID, op.TxHash)
	} else {
		_, err = tx.Exec(ctx, `UPDATE redemptions SET status='confirmed',tx_hash=$2,updated_at=now() WHERE id=$1`, op.EntityID, op.TxHash)
	}
	if err != nil {
		return err
	}
	command, err = tx.Exec(ctx, `
		UPDATE wallets
		SET balance=$2::bigint,
			reserved=LEAST(
				COALESCE((
					SELECT SUM(amount_lt) FROM redemptions
					WHERE client_id=$1 AND status IN ('pending_partner','pending_blockchain')
				),0)::bigint,
				$2::bigint
			),
			updated_at=now()
		WHERE user_id=$1`, op.UserID, confirmedBalance)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *Store) FailOperation(ctx context.Context, op Operation, message string) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE operations SET status='failed',error=$2,attempts=attempts+1,updated_at=now() WHERE id=$1`, op.ID, message)
	if err != nil {
		return err
	}
	if op.Kind == "mint" {
		_, err = tx.Exec(ctx, `UPDATE purchases SET status='failed',error=$2,updated_at=now() WHERE id=$1`, op.EntityID, message)
	} else {
		_, err = tx.Exec(ctx, `UPDATE redemptions SET status='failed',error=$2,updated_at=now() WHERE id=$1`, op.EntityID, message)
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE wallets SET reserved=reserved-$2,updated_at=now() WHERE user_id=$1`, op.UserID, op.AmountLT)
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) ListFailedOperations(ctx context.Context, limit, offset int) ([]map[string]any, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id,kind,entity_id,amount_lt,error,updated_at FROM operations WHERE status='failed' ORDER BY updated_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]map[string]any, 0)
	for rows.Next() {
		var id, entity uuid.UUID
		var kind, msg string
		var amount int64
		var at time.Time
		if err := rows.Scan(&id, &kind, &entity, &amount, &msg, &at); err != nil {
			return nil, err
		}
		result = append(result, map[string]any{"id": id, "kind": kind, "entity_id": entity, "amount_lt": amount, "error": msg, "updated_at": at})
	}
	return result, rows.Err()
}

func (s *Store) RetryOperation(ctx context.Context, id uuid.UUID) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var op Operation
	err = tx.QueryRow(ctx, `SELECT id,kind,entity_id,user_id,partner_id,amount_lt,status FROM operations WHERE id=$1 FOR UPDATE`, id).Scan(&op.ID, &op.Kind, &op.EntityID, &op.UserID, &op.PartnerID, &op.AmountLT, &op.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if op.Status != "failed" {
		return ErrInvalidState
	}
	if op.Kind == "burn" {
		command, err := tx.Exec(ctx, `UPDATE wallets SET reserved=reserved+$2 WHERE user_id=$1 AND balance-reserved >= $2`, op.UserID, op.AmountLT)
		if err != nil {
			return err
		}
		if command.RowsAffected() != 1 {
			return ErrInsufficientBalance
		}
		_, err = tx.Exec(ctx, `UPDATE redemptions SET status='pending_blockchain',error=NULL WHERE id=$1`, op.EntityID)
		if err != nil {
			return err
		}
	} else {
		if _, err = tx.Exec(ctx, `UPDATE purchases SET status='pending',error=NULL WHERE id=$1`, op.EntityID); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE operations SET status='queued',tx_hash=NULL,error=NULL,attempts=0,next_attempt_at=now(),updated_at=now() WHERE id=$1`, id)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func normalizeEmail(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func CalculateBonus(amount int64, percent int) (int64, error) {
	if amount <= 0 || amount > 1_000_000_000 || percent < 1 || percent > 100 {
		return 0, ErrInvalidState
	}
	bonus := amount * int64(percent) / 100
	if bonus < 1 {
		return 0, ErrInvalidState
	}
	return bonus, nil
}
func ethereumAddress() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return "0x" + hex.EncodeToString(raw), nil
}
func (s *Store) newEthereumIdentity() (string, any, error) {
	if s.vault == nil {
		address, err := ethereumAddress()
		return address, nil, err
	}
	address, ciphertext, err := s.vault.Generate()
	if err != nil {
		return "", nil, err
	}
	return address.Hex(), ciphertext, nil
}
func isUnique(err error) bool { return err != nil && strings.Contains(err.Error(), "SQLSTATE 23505") }
