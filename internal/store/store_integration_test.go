package store_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"loyaltyhub/internal/blockchain"
	"loyaltyhub/internal/store"
	"loyaltyhub/internal/worker"
)

func TestIntegrationFullFlow(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	if !strings.Contains(databaseURL, "_test") {
		t.Fatal("refusing to use a database whose URL does not contain _test")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repository, err := store.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer repository.Close()
	if err := repository.Migrate(ctx, "../../migrations"); err != nil {
		t.Fatal(err)
	}

	suffix := time.Now().Format("150405.000000000")
	client, err := repository.RegisterClient(ctx, "Client", "client-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	_, earningPartner, err := repository.RegisterPartner(ctx, "Owner One", "Earn Co", "earn-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	_, spendingPartner, err := repository.RegisterPartner(ctx, "Owner Two", "Spend Co", "spend-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	chain := blockchain.NewMock(repository.Pool, blockchain.MockOptions{ConfirmDelay: 10 * time.Millisecond})
	for _, partner := range []store.Partner{earningPartner, spendingPartner} {
		if err := chain.ActivatePartner(ctx, partner.ID); err != nil {
			t.Fatal(err)
		}
		if err := repository.SetPartner(ctx, partner.ID, "active", 10); err != nil {
			t.Fatal(err)
		}
	}
	go worker.New(repository, chain, slog.New(slog.NewTextHandler(io.Discard, nil))).Run(ctx)
	purchase, err := repository.CreatePurchase(ctx, earningPartner.ID, "receipt-"+suffix, client.Email, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.CreatePurchase(ctx, earningPartner.ID, "receipt-"+suffix, client.Email, 1000); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("duplicate purchase error = %v, want conflict", err)
	}
	waitFor(t, func() bool {
		items, err := repository.ListPurchases(ctx, earningPartner.ID, 10, 0)
		return err == nil && len(items) > 0 && items[0].ID == purchase.ID && items[0].Status == "confirmed"
	})
	balance, reserved, err := repository.Wallet(ctx, client.ID)
	if err != nil || balance != 100 || reserved != 0 {
		t.Fatalf("wallet after mint = %d/%d, err=%v", balance, reserved, err)
	}
	redemption, err := repository.CreateRedemption(ctx, client.ID, spendingPartner.ID, 40)
	if err != nil {
		t.Fatal(err)
	}
	_, err = repository.DecideRedemption(ctx, spendingPartner.ID, redemption.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		items, err := repository.ListRedemptions(ctx, "client_id", client.ID, 10, 0)
		return err == nil && len(items) > 0 && items[0].ID == redemption.ID && items[0].Status == "confirmed"
	})
	balance, reserved, err = repository.Wallet(ctx, client.ID)
	if err != nil || balance != 60 || reserved != 0 {
		t.Fatalf("wallet after burn = %d/%d, err=%v", balance, reserved, err)
	}
	earn, err := chain.Obligations(ctx, earningPartner.ID)
	if err != nil {
		t.Fatal(err)
	}
	spend, err := chain.Obligations(ctx, spendingPartner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if earn.PayableToPlatform != 100 || spend.ReceivableFromPlatform != 40 {
		t.Fatalf("obligations earn=%+v spend=%+v", earn, spend)
	}
	rejected, err := repository.CreateRedemption(ctx, client.ID, spendingPartner.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repository.DecideRedemption(ctx, spendingPartner.ID, rejected.ID, false); err != nil {
		t.Fatal(err)
	}
	_, reserved, err = repository.Wallet(ctx, client.ID)
	if err != nil || reserved != 0 {
		t.Fatalf("reserved after rejection = %d, err=%v", reserved, err)
	}

	results := make(chan error, 2)
	for range 2 {
		go func() { _, err := repository.CreateRedemption(ctx, client.ID, spendingPartner.ID, 40); results <- err }()
	}
	var successes, insufficient int
	for range 2 {
		err := <-results
		if err == nil {
			successes++
		} else if errors.Is(err, store.ErrInsufficientBalance) {
			insufficient++
		} else {
			t.Fatal(err)
		}
	}
	if successes != 1 || insufficient != 1 {
		t.Fatalf("concurrent reservations: success=%d insufficient=%d", successes, insufficient)
	}
}

func TestIntegrationWalletSyncDuringConfirmedBurn(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	if !strings.Contains(databaseURL, "_test") {
		t.Fatal("refusing to use a database whose URL does not contain _test")
	}
	ctx := context.Background()
	repository, err := store.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer repository.Close()
	if err := repository.Migrate(ctx, "../../migrations"); err != nil {
		t.Fatal(err)
	}

	suffix := time.Now().Format("150405.000000000")
	client, err := repository.RegisterClient(ctx, "Race Client", "race-client-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	_, partner, err := repository.RegisterPartner(ctx, "Race Partner", "Race Co", "race-partner-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	chain := blockchain.NewMock(repository.Pool, blockchain.MockOptions{})
	if err := chain.ActivatePartner(ctx, partner.ID); err != nil {
		t.Fatal(err)
	}
	if err := repository.SetPartner(ctx, partner.ID, "active", 10); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Pool.Exec(ctx, `UPDATE wallets SET balance=100,reserved=0 WHERE user_id=$1`, client.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Pool.Exec(ctx, `
		INSERT INTO mock_wallets(user_id,balance) VALUES($1,100)
		ON CONFLICT(user_id) DO UPDATE SET balance=100`, client.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Pool.Exec(ctx, `UPDATE mock_supply SET total_supply=total_supply+100 WHERE singleton`); err != nil {
		t.Fatal(err)
	}

	redemption, err := repository.CreateRedemption(ctx, client.ID, partner.ID, 70)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.DecideRedemption(ctx, partner.ID, redemption.ID, true); err != nil {
		t.Fatal(err)
	}
	op, err := repository.NextOperation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if op.EntityID != redemption.ID {
		t.Fatalf("NextOperation() entity = %s, want %s", op.EntityID, redemption.ID)
	}
	submitted, err := chain.Submit(ctx, blockchain.Operation{
		ID: op.ID, Kind: op.Kind, UserID: op.UserID, PartnerID: op.PartnerID, AmountLT: op.AmountLT,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.MarkSubmitted(ctx, op.ID, submitted.Hash); err != nil {
		t.Fatal(err)
	}
	op.TxHash = submitted.Hash
	status, err := chain.Status(ctx, submitted.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if status.Status != "confirmed" {
		t.Fatalf("transaction status = %s, want confirmed", status.Status)
	}
	onChainBalance, err := chain.BalanceOf(ctx, client.ID)
	if err != nil || onChainBalance != 30 {
		t.Fatalf("on-chain balance = %d, err=%v, want 30", onChainBalance, err)
	}

	// Reproduce GET /wallet in the window after the burn is mined but before the worker confirms it.
	if err := repository.SyncWalletBalance(ctx, client.ID, onChainBalance); err != nil {
		t.Fatal(err)
	}
	balance, reserved, err := repository.Wallet(ctx, client.ID)
	if err != nil || balance != 100 || reserved != 70 {
		t.Fatalf("wallet during pending confirmation = %d/%d, err=%v, want 100/70", balance, reserved, err)
	}

	if err := repository.ConfirmOperation(ctx, op, onChainBalance); err != nil {
		t.Fatal(err)
	}
	balance, reserved, err = repository.Wallet(ctx, client.ID)
	if err != nil || balance != 30 || reserved != 0 {
		t.Fatalf("wallet after confirmation = %d/%d, err=%v, want 30/0", balance, reserved, err)
	}
	if err := repository.ConfirmOperation(ctx, op, onChainBalance); err != nil {
		t.Fatal(err)
	}
	balance, reserved, err = repository.Wallet(ctx, client.ID)
	if err != nil || balance != 30 || reserved != 0 {
		t.Fatalf("wallet after repeated confirmation = %d/%d, err=%v, want 30/0", balance, reserved, err)
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("condition was not met before timeout")
}
