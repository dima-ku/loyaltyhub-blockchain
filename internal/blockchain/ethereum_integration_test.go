package blockchain_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"loyaltyhub/internal/blockchain"
	"loyaltyhub/internal/keyvault"
	"loyaltyhub/internal/store"
	"loyaltyhub/internal/worker"
)

func TestEthereumIntegrationFullFlow(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	rpcURL := os.Getenv("TEST_ETHEREUM_RPC_URL")
	if databaseURL == "" || rpcURL == "" {
		t.Skip("TEST_DATABASE_URL and TEST_ETHEREUM_RPC_URL are required")
	}
	if !strings.Contains(databaseURL, "_test") {
		t.Fatal("refusing to use a database whose URL does not contain _test")
	}
	vault, err := keyvault.New(strings.Repeat("33", 32))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repository, err := store.New(ctx, databaseURL, store.WithKeyVault(vault))
	if err != nil {
		t.Fatal(err)
	}
	defer repository.Close()
	if err := repository.Migrate(ctx, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	chain, err := blockchain.NewEthereum(ctx, blockchain.EthereumConfig{
		RPCURL: rpcURL, ChainID: 31337,
		RegistryAddress: os.Getenv("TEST_REGISTRY_ADDRESS"), ProgramAddress: os.Getenv("TEST_PROGRAM_ADDRESS"), TokenAddress: os.Getenv("TEST_TOKEN_ADDRESS"),
		AdminPrivateKey: os.Getenv("TEST_ADMIN_PRIVATE_KEY"), Pool: repository.Pool, Vault: vault,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer chain.Close()

	suffix := time.Now().Format("150405.000000000")
	client, err := repository.RegisterClient(ctx, "Chain Client", "chain-client-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	_, issuer, err := repository.RegisterPartner(ctx, "Issuer", "Chain Issuer", "chain-issuer-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	_, redeemer, err := repository.RegisterPartner(ctx, "Redeemer", "Chain Redeemer", "chain-redeemer-"+suffix+"@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	for _, partner := range []store.Partner{issuer, redeemer} {
		if err := chain.ActivatePartner(ctx, partner.ID); err != nil {
			t.Fatal(err)
		}
		if err := repository.SetPartner(ctx, partner.ID, "active", 10); err != nil {
			t.Fatal(err)
		}
	}
	go worker.New(repository, chain, slog.New(slog.NewTextHandler(io.Discard, nil))).Run(ctx)
	if _, err := repository.CreatePurchase(ctx, issuer.ID, "chain-receipt-"+suffix, client.Email, 1000); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		onChain, err := chain.BalanceOf(ctx, client.ID)
		local, reserved, localErr := repository.Wallet(ctx, client.ID)
		return err == nil && localErr == nil && onChain == 100 && local == 100 && reserved == 0
	})
	redemption, err := repository.CreateRedemption(ctx, client.ID, redeemer.ID, 40)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.DecideRedemption(ctx, redeemer.ID, redemption.ID, true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		onChain, err := chain.BalanceOf(ctx, client.ID)
		local, reserved, localErr := repository.Wallet(ctx, client.ID)
		return err == nil && localErr == nil && onChain == 60 && local == 60 && reserved == 0
	})
	issuerDebt, err := chain.Obligations(ctx, issuer.ID)
	if err != nil {
		t.Fatal(err)
	}
	redeemerDebt, err := chain.Obligations(ctx, redeemer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if issuerDebt.PayableToPlatform != 40 || redeemerDebt.ReceivableFromPlatform != 40 {
		t.Fatalf("on-chain obligations issuer=%+v redeemer=%+v", issuerDebt, redeemerDebt)
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("condition was not met before timeout")
}
