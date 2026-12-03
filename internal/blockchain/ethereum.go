package blockchain

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"loyaltyhub/internal/blockchain/bindings"
	"loyaltyhub/internal/keyvault"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	commonmath "github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const confirmedHashPrefix = "confirmed:"

type Ethereum struct {
	client         *ethclient.Client
	pool           *pgxpool.Pool
	vault          *keyvault.Vault
	chainID        *big.Int
	adminKey       *ecdsa.PrivateKey
	registry       *bindings.PartnerRegistry
	program        *bindings.LoyaltyProgram
	token          *bindings.LoyaltyToken
	programAddress common.Address
	txMu           sync.Mutex
}

func NewEthereum(ctx context.Context, cfg EthereumConfig) (*Ethereum, error) {
	if cfg.Pool == nil || cfg.Vault == nil {
		return nil, errors.New("ethereum adapter requires PostgreSQL and key vault")
	}
	for name, value := range map[string]string{
		"registry": cfg.RegistryAddress, "program": cfg.ProgramAddress, "token": cfg.TokenAddress,
	} {
		if !common.IsHexAddress(value) {
			return nil, fmt.Errorf("invalid %s contract address %q", name, value)
		}
	}
	adminKey, err := keyvault.ParsePrivateKey(cfg.AdminPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("admin signer: %w", err)
	}
	client, err := ethclient.DialContext(ctx, cfg.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("connect ethereum RPC: %w", err)
	}
	chainID, err := client.ChainID(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("read chain ID: %w", err)
	}
	if cfg.ChainID > 0 && chainID.Cmp(big.NewInt(cfg.ChainID)) != 0 {
		client.Close()
		return nil, fmt.Errorf("unexpected chain ID %s, expected %d", chainID, cfg.ChainID)
	}
	registryAddress := common.HexToAddress(cfg.RegistryAddress)
	programAddress := common.HexToAddress(cfg.ProgramAddress)
	tokenAddress := common.HexToAddress(cfg.TokenAddress)
	for name, address := range map[string]common.Address{
		"registry": registryAddress, "program": programAddress, "token": tokenAddress,
	} {
		code, codeErr := client.CodeAt(ctx, address, nil)
		if codeErr != nil || len(code) == 0 {
			client.Close()
			return nil, fmt.Errorf("%s contract has no code at %s: %w", name, address, codeErr)
		}
	}
	registry, err := bindings.NewPartnerRegistry(registryAddress, client)
	if err != nil {
		client.Close()
		return nil, err
	}
	program, err := bindings.NewLoyaltyProgram(programAddress, client)
	if err != nil {
		client.Close()
		return nil, err
	}
	token, err := bindings.NewLoyaltyToken(tokenAddress, client)
	if err != nil {
		client.Close()
		return nil, err
	}
	call := &bind.CallOpts{Context: ctx}
	linkedRegistry, err := program.Registry(call)
	if err != nil || linkedRegistry != registryAddress {
		client.Close()
		return nil, fmt.Errorf("program registry mismatch: got %s: %w", linkedRegistry, err)
	}
	linkedToken, err := program.Token(call)
	if err != nil || linkedToken != tokenAddress {
		client.Close()
		return nil, fmt.Errorf("program token mismatch: got %s: %w", linkedToken, err)
	}
	owner, err := registry.Owner(call)
	adminAddress := crypto.PubkeyToAddress(adminKey.PublicKey)
	if err != nil || owner != adminAddress {
		client.Close()
		return nil, fmt.Errorf("registry owner is %s, admin signer is %s: %w", owner, adminAddress, err)
	}
	return &Ethereum{
		client: client, pool: cfg.Pool, vault: cfg.Vault, chainID: chainID, adminKey: adminKey,
		registry: registry, program: program, token: token, programAddress: programAddress,
	}, nil
}

func (e *Ethereum) Close() { e.client.Close() }

func (e *Ethereum) ActivatePartner(ctx context.Context, id uuid.UUID) error {
	key, address, err := e.partnerKey(ctx, id)
	if err != nil {
		return err
	}
	partnerID := bytes32FromUUID(id)
	registered, err := e.registry.Partners(&bind.CallOpts{Context: ctx}, partnerID)
	if err != nil {
		return err
	}
	if registered.Signer != (common.Address{}) && registered.Signer != address {
		return fmt.Errorf("partner %s is registered with another signer %s", id, registered.Signer)
	}
	if err := e.ensureFunded(ctx, address); err != nil {
		return err
	}
	if registered.Signer != (common.Address{}) && registered.Active {
		return nil
	}
	e.txMu.Lock()
	defer e.txMu.Unlock()
	opts, err := bind.NewKeyedTransactorWithChainID(e.adminKey, e.chainID)
	if err != nil {
		return err
	}
	opts.Context = ctx
	var tx *types.Transaction
	if registered.Signer == (common.Address{}) {
		tx, err = e.registry.AddPartner(opts, partnerID, address)
	} else {
		tx, err = e.registry.SetPartnerActive(opts, partnerID, true)
	}
	if err != nil {
		return err
	}
	if err := e.waitSuccessful(ctx, tx); err != nil {
		return err
	}
	_ = key
	return nil
}

func (e *Ethereum) DeactivatePartner(ctx context.Context, id uuid.UUID) error {
	partnerID := bytes32FromUUID(id)
	registered, err := e.registry.Partners(&bind.CallOpts{Context: ctx}, partnerID)
	if err != nil {
		return err
	}
	if registered.Signer == (common.Address{}) || !registered.Active {
		return nil
	}
	e.txMu.Lock()
	defer e.txMu.Unlock()
	opts, err := bind.NewKeyedTransactorWithChainID(e.adminKey, e.chainID)
	if err != nil {
		return err
	}
	opts.Context = ctx
	tx, err := e.registry.SetPartnerActive(opts, partnerID, false)
	if err != nil {
		return err
	}
	return e.waitSuccessful(ctx, tx)
}

func (e *Ethereum) Submit(ctx context.Context, op Operation) (Transaction, error) {
	operationID := bytes32FromUUID(op.ID)
	existing, err := e.program.Operations(&bind.CallOpts{Context: ctx}, operationID)
	if err != nil {
		return Transaction{}, err
	}
	if existing.Kind != 0 {
		return Transaction{Hash: confirmedHashPrefix + common.Bytes2Hex(operationID[:]), Status: "confirmed"}, nil
	}
	partnerKey, _, err := e.partnerKey(ctx, op.PartnerID)
	if err != nil {
		return Transaction{}, err
	}
	clientKey, customer, err := e.userKey(ctx, op.UserID)
	if err != nil {
		return Transaction{}, err
	}
	opts, err := bind.NewKeyedTransactorWithChainID(partnerKey, e.chainID)
	if err != nil {
		return Transaction{}, err
	}
	opts.Context = ctx

	e.txMu.Lock()
	defer e.txMu.Unlock()
	var tx *types.Transaction
	switch op.Kind {
	case "mint":
		if op.AmountRUB <= 0 || op.AmountRUB > (1<<63-1)/100 {
			return Transaction{}, errors.New("invalid purchase amount for on-chain accrual")
		}
		tx, err = e.program.Accrue(opts, operationID, customer, big.NewInt(op.AmountRUB*100), big.NewInt(op.AmountLT))
	case "burn":
		redemption, signature, buildErr := e.buildRedemption(ctx, op, customer, clientKey)
		if buildErr != nil {
			return Transaction{}, buildErr
		}
		tx, err = e.program.Redeem(opts, redemption, signature)
	default:
		return Transaction{}, fmt.Errorf("unknown operation kind %q", op.Kind)
	}
	if err != nil {
		return Transaction{}, fmt.Errorf("submit %s transaction: %w", op.Kind, err)
	}
	return Transaction{Hash: tx.Hash().Hex(), Status: "pending"}, nil
}

func (e *Ethereum) Status(ctx context.Context, hash string) (Transaction, error) {
	if strings.HasPrefix(hash, confirmedHashPrefix) {
		return Transaction{Hash: hash, Status: "confirmed"}, nil
	}
	rawHash := strings.TrimPrefix(hash, "0x")
	if len(rawHash) != 64 {
		return Transaction{}, fmt.Errorf("invalid transaction hash %q", hash)
	}
	if _, err := hex.DecodeString(rawHash); err != nil {
		return Transaction{}, fmt.Errorf("invalid transaction hash %q", hash)
	}
	receipt, err := e.client.TransactionReceipt(ctx, common.HexToHash(hash))
	if errors.Is(err, ethereum.NotFound) {
		return Transaction{Hash: hash, Status: "pending"}, nil
	}
	if err != nil {
		return Transaction{}, err
	}
	if receipt.Status == types.ReceiptStatusSuccessful {
		return Transaction{Hash: hash, Status: "confirmed"}, nil
	}
	return Transaction{Hash: hash, Status: "failed", Error: "ethereum transaction reverted"}, nil
}

func (e *Ethereum) BalanceOf(ctx context.Context, userID uuid.UUID) (int64, error) {
	_, address, err := e.userKey(ctx, userID)
	if err != nil {
		return 0, err
	}
	balance, err := e.token.BalanceOf(&bind.CallOpts{Context: ctx}, address)
	return checkedInt64(balance, err)
}

func (e *Ethereum) TotalSupply(ctx context.Context) (int64, error) {
	supply, err := e.token.TotalSupply(&bind.CallOpts{Context: ctx})
	return checkedInt64(supply, err)
}

func (e *Ethereum) Obligations(ctx context.Context, partnerID uuid.UUID) (Obligation, error) {
	partners, err := e.partnerIDs(ctx)
	if err != nil {
		return Obligation{}, err
	}
	self := bytes32FromUUID(partnerID)
	var result Obligation
	for _, other := range partners {
		if other == self {
			continue
		}
		payable, err := e.program.Debt(&bind.CallOpts{Context: ctx}, self, other)
		if err != nil {
			return Obligation{}, err
		}
		receivable, err := e.program.Debt(&bind.CallOpts{Context: ctx}, other, self)
		if err != nil {
			return Obligation{}, err
		}
		payableValue, err := checkedInt64(payable, nil)
		if err != nil {
			return Obligation{}, err
		}
		receivableValue, err := checkedInt64(receivable, nil)
		if err != nil {
			return Obligation{}, err
		}
		result.PayableToPlatform += payableValue
		result.ReceivableFromPlatform += receivableValue
	}
	result.Net = result.ReceivableFromPlatform - result.PayableToPlatform
	return result, nil
}

func (e *Ethereum) buildRedemption(ctx context.Context, op Operation, customer common.Address, key *ecdsa.PrivateKey) (bindings.LoyaltyProgramRedemption, []byte, error) {
	issuerIDs, err := e.partnerIDs(ctx)
	if err != nil {
		return bindings.LoyaltyProgramRedemption{}, nil, err
	}
	remaining := op.AmountLT
	allocations := make([]bindings.LoyaltyProgramAllocation, 0)
	for _, issuerID := range issuerIDs {
		balance, err := e.program.BalanceByIssuer(&bind.CallOpts{Context: ctx}, customer, issuerID)
		if err != nil {
			return bindings.LoyaltyProgramRedemption{}, nil, err
		}
		available, err := checkedInt64(balance, nil)
		if err != nil {
			return bindings.LoyaltyProgramRedemption{}, nil, err
		}
		if available == 0 {
			continue
		}
		amount := min(available, remaining)
		allocations = append(allocations, bindings.LoyaltyProgramAllocation{IssuerId: issuerID, Amount: big.NewInt(amount)})
		remaining -= amount
		if remaining == 0 {
			break
		}
	}
	if remaining != 0 {
		return bindings.LoyaltyProgramRedemption{}, nil, ErrInsufficientBalance
	}
	if len(allocations) > 32 {
		return bindings.LoyaltyProgramRedemption{}, nil, errors.New("redemption requires more than 32 issuer allocations")
	}
	header, err := e.client.HeaderByNumber(ctx, nil)
	if err != nil {
		return bindings.LoyaltyProgramRedemption{}, nil, err
	}
	deadline := new(big.Int).SetUint64(header.Time + uint64((10 * time.Minute).Seconds()))
	redemption := bindings.LoyaltyProgramRedemption{
		OperationId: bytes32FromUUID(op.ID), Customer: customer,
		RedeemingPartnerId: bytes32FromUUID(op.PartnerID), Amount: big.NewInt(op.AmountLT),
		Deadline: deadline, Allocations: allocations,
	}
	signature, err := e.signRedemption(redemption, key)
	return redemption, signature, err
}

func (e *Ethereum) signRedemption(redemption bindings.LoyaltyProgramRedemption, key *ecdsa.PrivateKey) ([]byte, error) {
	items := make([]any, 0, len(redemption.Allocations))
	for _, allocation := range redemption.Allocations {
		items = append(items, map[string]any{
			"issuerId": common.BytesToHash(allocation.IssuerId[:]).Hex(), "amount": allocation.Amount.String(),
		})
	}
	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {{Name: "name", Type: "string"}, {Name: "version", Type: "string"}, {Name: "chainId", Type: "uint256"}, {Name: "verifyingContract", Type: "address"}},
			"Redemption":   {{Name: "operationId", Type: "bytes32"}, {Name: "customer", Type: "address"}, {Name: "redeemingPartnerId", Type: "bytes32"}, {Name: "amount", Type: "uint256"}, {Name: "deadline", Type: "uint256"}, {Name: "allocations", Type: "Allocation[]"}},
			"Allocation":   {{Name: "issuerId", Type: "bytes32"}, {Name: "amount", Type: "uint256"}},
		},
		PrimaryType: "Redemption",
		Domain:      apitypes.TypedDataDomain{Name: "LoyaltyHub", Version: "1", ChainId: (*commonmath.HexOrDecimal256)(e.chainID), VerifyingContract: e.programAddress.Hex()},
		Message: apitypes.TypedDataMessage{
			"operationId": common.BytesToHash(redemption.OperationId[:]).Hex(), "customer": redemption.Customer.Hex(),
			"redeemingPartnerId": common.BytesToHash(redemption.RedeemingPartnerId[:]).Hex(),
			"amount":             redemption.Amount.String(), "deadline": redemption.Deadline.String(), "allocations": items,
		},
	}
	digest, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return nil, err
	}
	signature, err := crypto.Sign(digest, key)
	if err != nil {
		return nil, err
	}
	signature[64] += 27
	return signature, nil
}

func (e *Ethereum) partnerIDs(ctx context.Context) ([][32]byte, error) {
	rows, err := e.pool.Query(ctx, `SELECT id FROM partners`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([][32]byte, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, bytes32FromUUID(id))
	}
	sort.Slice(result, func(i, j int) bool { return bytes.Compare(result[i][:], result[j][:]) < 0 })
	return result, rows.Err()
}

func (e *Ethereum) userKey(ctx context.Context, id uuid.UUID) (*ecdsa.PrivateKey, common.Address, error) {
	var address, ciphertext *string
	err := e.pool.QueryRow(ctx, `SELECT ethereum_address,ethereum_key_ciphertext FROM users WHERE id=$1`, id).Scan(&address, &ciphertext)
	if err != nil {
		return nil, common.Address{}, err
	}
	if address == nil || ciphertext == nil || *ciphertext == "" {
		generatedAddress, encrypted, err := e.vault.Generate()
		if err != nil {
			return nil, common.Address{}, err
		}
		_, err = e.pool.Exec(ctx, `UPDATE users SET ethereum_address=$2,ethereum_key_ciphertext=$3 WHERE id=$1`, id, generatedAddress.Hex(), encrypted)
		if err != nil {
			return nil, common.Address{}, err
		}
		addressValue, encryptedValue := generatedAddress.Hex(), encrypted
		address, ciphertext = &addressValue, &encryptedValue
	}
	key, err := e.vault.Decrypt(*ciphertext)
	if err != nil {
		return nil, common.Address{}, err
	}
	derived := crypto.PubkeyToAddress(key.PublicKey)
	if !common.IsHexAddress(*address) || derived != common.HexToAddress(*address) {
		return nil, common.Address{}, errors.New("stored customer address does not match encrypted private key")
	}
	return key, derived, nil
}

func (e *Ethereum) partnerKey(ctx context.Context, id uuid.UUID) (*ecdsa.PrivateKey, common.Address, error) {
	var address, ciphertext *string
	err := e.pool.QueryRow(ctx, `SELECT ethereum_signer_address,ethereum_key_ciphertext FROM partners WHERE id=$1`, id).Scan(&address, &ciphertext)
	if err != nil {
		return nil, common.Address{}, err
	}
	if address == nil || ciphertext == nil || *ciphertext == "" {
		generatedAddress, encrypted, err := e.vault.Generate()
		if err != nil {
			return nil, common.Address{}, err
		}
		_, err = e.pool.Exec(ctx, `UPDATE partners SET ethereum_signer_address=$2,ethereum_key_ciphertext=$3 WHERE id=$1`, id, generatedAddress.Hex(), encrypted)
		if err != nil {
			return nil, common.Address{}, err
		}
		addressValue, encryptedValue := generatedAddress.Hex(), encrypted
		address, ciphertext = &addressValue, &encryptedValue
	}
	key, err := e.vault.Decrypt(*ciphertext)
	if err != nil {
		return nil, common.Address{}, err
	}
	derived := crypto.PubkeyToAddress(key.PublicKey)
	if !common.IsHexAddress(*address) || derived != common.HexToAddress(*address) {
		return nil, common.Address{}, errors.New("stored partner address does not match encrypted private key")
	}
	return key, derived, nil
}

func (e *Ethereum) ensureFunded(ctx context.Context, address common.Address) error {
	balance, err := e.client.BalanceAt(ctx, address, nil)
	if err != nil {
		return err
	}
	minimum := new(big.Int).Exp(big.NewInt(10), big.NewInt(16), nil)
	if balance.Cmp(minimum) >= 0 {
		return nil
	}
	e.txMu.Lock()
	defer e.txMu.Unlock()
	adminAddress := crypto.PubkeyToAddress(e.adminKey.PublicKey)
	nonce, err := e.client.PendingNonceAt(ctx, adminAddress)
	if err != nil {
		return err
	}
	gasPrice, err := e.client.SuggestGasPrice(ctx)
	if err != nil {
		return err
	}
	tx := types.NewTransaction(nonce, address, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), 21_000, gasPrice, nil)
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(e.chainID), e.adminKey)
	if err != nil {
		return err
	}
	if err := e.client.SendTransaction(ctx, signed); err != nil {
		return err
	}
	return e.waitSuccessful(ctx, signed)
}

func (e *Ethereum) waitSuccessful(ctx context.Context, tx *types.Transaction) error {
	receipt, err := bind.WaitMined(ctx, e.client, tx)
	if err != nil {
		return err
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return fmt.Errorf("ethereum transaction %s reverted", tx.Hash())
	}
	return nil
}

func bytes32FromUUID(id uuid.UUID) [32]byte {
	var result [32]byte
	copy(result[:16], id[:])
	return result
}

func checkedInt64(value *big.Int, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	if value == nil || !value.IsInt64() || value.Sign() < 0 {
		return 0, errors.New("on-chain value does not fit a non-negative int64")
	}
	return value.Int64(), nil
}
