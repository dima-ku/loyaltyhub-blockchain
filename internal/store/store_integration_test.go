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
