package blockchain

import (
	"context"
	"errors"
	"time"

	"loyaltyhub/internal/keyvault"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInsufficientBalance = errors.New("blockchain balance is insufficient")

type Operation struct {
	ID        uuid.UUID
	Kind      string
	UserID    uuid.UUID
	PartnerID uuid.UUID
	AmountLT  int64
	AmountRUB int64
}

type Transaction struct {
	Hash   string
	Status string
	Error  string
}

type Obligation struct {
	PayableToPlatform      int64 `json:"payable_to_platform"`
	ReceivableFromPlatform int64 `json:"receivable_from_platform"`
	Net                    int64 `json:"net"`
}

type Client interface {
	ActivatePartner(context.Context, uuid.UUID) error
	DeactivatePartner(context.Context, uuid.UUID) error
	Submit(context.Context, Operation) (Transaction, error)
	Status(context.Context, string) (Transaction, error)
	BalanceOf(context.Context, uuid.UUID) (int64, error)
	TotalSupply(context.Context) (int64, error)
	Obligations(context.Context, uuid.UUID) (Obligation, error)
}

type EthereumConfig struct {
	RPCURL          string
	ChainID         int64
	TokenAddress    string
	RegistryAddress string
	ProgramAddress  string
	AdminPrivateKey string
	Pool            *pgxpool.Pool
	Vault           *keyvault.Vault
}

type MockOptions struct {
	ConfirmDelay time.Duration
	FailAll      bool
}
