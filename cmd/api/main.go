package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"loyaltyhub/internal/auth"
	"loyaltyhub/internal/blockchain"
	"loyaltyhub/internal/config"
	"loyaltyhub/internal/httpapi"
	"loyaltyhub/internal/keyvault"
	"loyaltyhub/internal/store"
	"loyaltyhub/internal/worker"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		log.Error("configuration", "error", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	var vault *keyvault.Vault
	var storeOptions []store.Option
	if cfg.BlockchainMode == "ethereum" {
		vault, err = keyvault.New(cfg.KeyEncryptionKey)
		if err != nil {
			log.Error("key vault", "error", err)
			os.Exit(1)
		}
		storeOptions = append(storeOptions, store.WithKeyVault(vault))
	}
	repository, err := store.New(ctx, cfg.DatabaseURL, storeOptions...)
	if err != nil {
		log.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer repository.Close()
	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	if err = repository.Migrate(ctx, migrationsDir); err != nil {
		log.Error("migrations", "error", err)
		os.Exit(1)
	}
	if err = repository.BootstrapAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword, cfg.AdminName); err != nil {
		log.Error("bootstrap admin", "error", err)
		os.Exit(1)
	}

	var chain blockchain.Client
	var ethereumClient *blockchain.Ethereum
	if cfg.BlockchainMode == "ethereum" {
		ethereumClient, err = blockchain.NewEthereum(ctx, blockchain.EthereumConfig{
			RPCURL: cfg.EthereumRPCURL, ChainID: cfg.EthereumChainID,
			TokenAddress: cfg.TokenAddress, RegistryAddress: cfg.RegistryAddress, ProgramAddress: cfg.ProgramAddress,
			AdminPrivateKey: cfg.AdminPrivateKey, Pool: repository.Pool, Vault: vault,
		})
		if err != nil {
			log.Error("ethereum adapter", "error", err)
			os.Exit(1)
		}
		defer ethereumClient.Close()
		chain = ethereumClient
		activePartners, listErr := repository.ActivePartnerIDs(ctx)
		if listErr != nil {
			log.Error("list active partners", "error", listErr)
			os.Exit(1)
		}
		for _, partnerID := range activePartners {
			if activateErr := chain.ActivatePartner(ctx, partnerID); activateErr != nil {
				log.Error("sync active partner with registry", "partner_id", partnerID, "error", activateErr)
				os.Exit(1)
			}
		}
	} else {
		chain = blockchain.NewMock(repository.Pool, blockchain.MockOptions{ConfirmDelay: cfg.MockConfirmDelay, FailAll: cfg.MockFailAll})
	}
	go worker.New(repository, chain, log).Run(ctx)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.New(repository, chain, auth.New(cfg.JWTSecret), log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		log.Info("LoyaltyHub started", "addr", cfg.Addr, "blockchain_mode", cfg.BlockchainMode)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("HTTP server", "error", err)
			cancel()
		}
	}()
	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown", "error", err)
	}
}
