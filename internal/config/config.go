package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr             string
	DatabaseURL      string
	JWTSecret        string
	AdminEmail       string
	AdminPassword    string
	AdminName        string
	BlockchainMode   string
	MockConfirmDelay time.Duration
	MockFailAll      bool
	EthereumRPCURL   string
	EthereumChainID  int64
	TokenAddress     string
	RegistryAddress  string
	ProgramAddress   string
	AdminPrivateKey  string
	KeyEncryptionKey string
	DeploymentFile   string
}

func Load() (Config, error) {
	delay, err := time.ParseDuration(getenv("MOCK_CONFIRM_DELAY", "1s"))
	if err != nil {
		return Config{}, fmt.Errorf("parse MOCK_CONFIRM_DELAY: %w", err)
	}
	failAll, err := strconv.ParseBool(getenv("MOCK_FAIL_ALL", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("parse MOCK_FAIL_ALL: %w", err)
	}
	chainID, err := strconv.ParseInt(getenv("ETHEREUM_CHAIN_ID", "0"), 10, 64)
	if err != nil || chainID < 0 {
		return Config{}, errors.New("ETHEREUM_CHAIN_ID must be a non-negative integer")
	}
	cfg := Config{
		Addr:             getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		AdminEmail:       getenv("ADMIN_EMAIL", "admin@loyaltyhub.local"),
		AdminPassword:    os.Getenv("ADMIN_PASSWORD"),
		AdminName:        getenv("ADMIN_NAME", "LoyaltyHub Admin"),
		BlockchainMode:   getenv("BLOCKCHAIN_MODE", "ethereum"),
		MockConfirmDelay: delay,
		MockFailAll:      failAll,
		EthereumRPCURL:   os.Getenv("ETHEREUM_RPC_URL"),
		EthereumChainID:  chainID,
		TokenAddress:     os.Getenv("LOYALTY_TOKEN_ADDRESS"),
		RegistryAddress:  os.Getenv("PARTNER_REGISTRY_ADDRESS"),
		ProgramAddress:   os.Getenv("LOYALTY_PROGRAM_ADDRESS"),
		AdminPrivateKey:  getenv("BLOCKCHAIN_ADMIN_PRIVATE_KEY", os.Getenv("BLOCKCHAIN_SIGNER_PRIVATE_KEY")),
		KeyEncryptionKey: os.Getenv("BLOCKCHAIN_KEY_ENCRYPTION_KEY"),
		DeploymentFile:   getenv("ETHEREUM_DEPLOYMENT_FILE", "deployments/local.json"),
	}
	if cfg.DatabaseURL == "" || cfg.JWTSecret == "" || cfg.AdminPassword == "" {
		return Config{}, errors.New("DATABASE_URL, JWT_SECRET and ADMIN_PASSWORD are required")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must contain at least 32 characters")
	}
	if len(cfg.AdminPassword) < 8 {
		return Config{}, errors.New("ADMIN_PASSWORD must contain at least 8 characters")
	}
	if cfg.BlockchainMode == "ethereum" {
		if cfg.EthereumRPCURL == "" || cfg.RegistryAddress == "" || cfg.ProgramAddress == "" || cfg.TokenAddress == "" {
			if err := cfg.loadDeployment(); err != nil {
				return Config{}, err
			}
		}
		if cfg.EthereumRPCURL == "" || cfg.RegistryAddress == "" || cfg.ProgramAddress == "" || cfg.TokenAddress == "" {
			return Config{}, errors.New("ethereum mode requires RPC URL and registry, program and token addresses")
		}
		if cfg.AdminPrivateKey == "" || cfg.KeyEncryptionKey == "" {
			return Config{}, errors.New("ethereum mode requires BLOCKCHAIN_ADMIN_PRIVATE_KEY and BLOCKCHAIN_KEY_ENCRYPTION_KEY")
		}
		return cfg, nil
	}
	if cfg.BlockchainMode != "mock" {
		return Config{}, fmt.Errorf("unsupported BLOCKCHAIN_MODE %q", cfg.BlockchainMode)
	}
	return cfg, nil
}

func (cfg *Config) loadDeployment() error {
	body, err := os.ReadFile(cfg.DeploymentFile)
	if err != nil {
		return fmt.Errorf("read ethereum deployment %s: %w", cfg.DeploymentFile, err)
	}
	var manifest struct {
		ChainID   int64  `json:"chainId"`
		RPCURL    string `json:"rpcUrl"`
		Contracts struct {
			Registry string `json:"PartnerRegistry"`
			Program  string `json:"LoyaltyProgram"`
			Token    string `json:"LoyaltyToken"`
		} `json:"contracts"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		return fmt.Errorf("parse ethereum deployment %s: %w", cfg.DeploymentFile, err)
	}
	if cfg.EthereumRPCURL == "" {
		cfg.EthereumRPCURL = manifest.RPCURL
	}
	if cfg.RegistryAddress == "" {
		cfg.RegistryAddress = manifest.Contracts.Registry
	}
	if cfg.ProgramAddress == "" {
		cfg.ProgramAddress = manifest.Contracts.Program
	}
	if cfg.TokenAddress == "" {
		cfg.TokenAddress = manifest.Contracts.Token
	}
	if cfg.EthereumChainID == 0 {
		cfg.EthereumChainID = manifest.ChainID
	}
	return nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
