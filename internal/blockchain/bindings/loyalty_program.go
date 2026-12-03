// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// LoyaltyProgramAllocation is an auto generated low-level Go binding around an user-defined struct.
type LoyaltyProgramAllocation struct {
	IssuerId [32]byte
	Amount   *big.Int
}

// LoyaltyProgramRedemption is an auto generated low-level Go binding around an user-defined struct.
type LoyaltyProgramRedemption struct {
	OperationId        [32]byte
	Customer           common.Address
	RedeemingPartnerId [32]byte
	Amount             *big.Int
	Deadline           *big.Int
	Allocations        []LoyaltyProgramAllocation
}

// LoyaltyProgramMetaData contains all meta data concerning the LoyaltyProgram contract.
var LoyaltyProgramMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractPartnerRegistry\",\"name\":\"registry_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AllocationTotalMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"AuthorizationExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"}],\"name\":\"DuplicateOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"required\",\"type\":\"uint256\"}],\"name\":\"InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"issuerId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"required\",\"type\":\"uint256\"}],\"name\":\"InsufficientIssuerBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"InvalidAllocationCount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAllocationOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCustomer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCustomerSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOperationId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPurchaseAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRegistry\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"}],\"name\":\"WrongRedeemingPartner\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"issuingPartnerId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"purchaseAmountKopecks\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Accrued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"issuerId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"AllocationConsumed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"debtorId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"creditorId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"resultingDebt\",\"type\":\"uint256\"}],\"name\":\"DebtIncreased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"redeemingPartnerId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Redeemed\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_ALLOCATIONS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"purchaseAmountKopecks\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"accrue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"issuerId\",\"type\":\"bytes32\"}],\"name\":\"balanceByIssuer\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"debtorId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"creditorId\",\"type\":\"bytes32\"}],\"name\":\"debt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"}],\"name\":\"operations\",\"outputs\":[{\"internalType\":\"enumLoyaltyProgram.OperationKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"purchaseAmountKopecks\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"operationId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"redeemingPartnerId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"issuerId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"internalType\":\"structLoyaltyProgram.Allocation[]\",\"name\":\"allocations\",\"type\":\"tuple[]\"}],\"internalType\":\"structLoyaltyProgram.Redemption\",\"name\":\"redemption\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"customerSignature\",\"type\":\"bytes\"}],\"name\":\"redeem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractPartnerRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractLoyaltyToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// LoyaltyProgramABI is the input ABI used to generate the binding from.
// Deprecated: Use LoyaltyProgramMetaData.ABI instead.
var LoyaltyProgramABI = LoyaltyProgramMetaData.ABI

// LoyaltyProgram is an auto generated Go binding around an Ethereum contract.
type LoyaltyProgram struct {
	LoyaltyProgramCaller     // Read-only binding to the contract
	LoyaltyProgramTransactor // Write-only binding to the contract
	LoyaltyProgramFilterer   // Log filterer for contract events
}

// LoyaltyProgramCaller is an auto generated read-only Go binding around an Ethereum contract.
type LoyaltyProgramCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LoyaltyProgramTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LoyaltyProgramTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LoyaltyProgramFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LoyaltyProgramFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LoyaltyProgramSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LoyaltyProgramSession struct {
	Contract     *LoyaltyProgram   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LoyaltyProgramCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LoyaltyProgramCallerSession struct {
	Contract *LoyaltyProgramCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// LoyaltyProgramTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LoyaltyProgramTransactorSession struct {
	Contract     *LoyaltyProgramTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// LoyaltyProgramRaw is an auto generated low-level Go binding around an Ethereum contract.
type LoyaltyProgramRaw struct {
	Contract *LoyaltyProgram // Generic contract binding to access the raw methods on
}

// LoyaltyProgramCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LoyaltyProgramCallerRaw struct {
	Contract *LoyaltyProgramCaller // Generic read-only contract binding to access the raw methods on
}

// LoyaltyProgramTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LoyaltyProgramTransactorRaw struct {
	Contract *LoyaltyProgramTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLoyaltyProgram creates a new instance of LoyaltyProgram, bound to a specific deployed contract.
func NewLoyaltyProgram(address common.Address, backend bind.ContractBackend) (*LoyaltyProgram, error) {
	contract, err := bindLoyaltyProgram(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgram{LoyaltyProgramCaller: LoyaltyProgramCaller{contract: contract}, LoyaltyProgramTransactor: LoyaltyProgramTransactor{contract: contract}, LoyaltyProgramFilterer: LoyaltyProgramFilterer{contract: contract}}, nil
}

// NewLoyaltyProgramCaller creates a new read-only instance of LoyaltyProgram, bound to a specific deployed contract.
func NewLoyaltyProgramCaller(address common.Address, caller bind.ContractCaller) (*LoyaltyProgramCaller, error) {
	contract, err := bindLoyaltyProgram(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramCaller{contract: contract}, nil
}

// NewLoyaltyProgramTransactor creates a new write-only instance of LoyaltyProgram, bound to a specific deployed contract.
func NewLoyaltyProgramTransactor(address common.Address, transactor bind.ContractTransactor) (*LoyaltyProgramTransactor, error) {
	contract, err := bindLoyaltyProgram(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramTransactor{contract: contract}, nil
}

// NewLoyaltyProgramFilterer creates a new log filterer instance of LoyaltyProgram, bound to a specific deployed contract.
func NewLoyaltyProgramFilterer(address common.Address, filterer bind.ContractFilterer) (*LoyaltyProgramFilterer, error) {
	contract, err := bindLoyaltyProgram(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramFilterer{contract: contract}, nil
}

// bindLoyaltyProgram binds a generic wrapper to an already deployed contract.
func bindLoyaltyProgram(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LoyaltyProgramMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LoyaltyProgram *LoyaltyProgramRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LoyaltyProgram.Contract.LoyaltyProgramCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LoyaltyProgram *LoyaltyProgramRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.LoyaltyProgramTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LoyaltyProgram *LoyaltyProgramRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.LoyaltyProgramTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LoyaltyProgram *LoyaltyProgramCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LoyaltyProgram.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LoyaltyProgram *LoyaltyProgramTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LoyaltyProgram *LoyaltyProgramTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.contract.Transact(opts, method, params...)
}

// MAXALLOCATIONS is a free data retrieval call binding the contract method 0x2f62acbd.
//
// Solidity: function MAX_ALLOCATIONS() view returns(uint256)
func (_LoyaltyProgram *LoyaltyProgramCaller) MAXALLOCATIONS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "MAX_ALLOCATIONS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXALLOCATIONS is a free data retrieval call binding the contract method 0x2f62acbd.
//
// Solidity: function MAX_ALLOCATIONS() view returns(uint256)
func (_LoyaltyProgram *LoyaltyProgramSession) MAXALLOCATIONS() (*big.Int, error) {
	return _LoyaltyProgram.Contract.MAXALLOCATIONS(&_LoyaltyProgram.CallOpts)
}

// MAXALLOCATIONS is a free data retrieval call binding the contract method 0x2f62acbd.
//
// Solidity: function MAX_ALLOCATIONS() view returns(uint256)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) MAXALLOCATIONS() (*big.Int, error) {
	return _LoyaltyProgram.Contract.MAXALLOCATIONS(&_LoyaltyProgram.CallOpts)
}

// BalanceByIssuer is a free data retrieval call binding the contract method 0x497881c4.
//
// Solidity: function balanceByIssuer(address customer, bytes32 issuerId) view returns(uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramCaller) BalanceByIssuer(opts *bind.CallOpts, customer common.Address, issuerId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "balanceByIssuer", customer, issuerId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceByIssuer is a free data retrieval call binding the contract method 0x497881c4.
//
// Solidity: function balanceByIssuer(address customer, bytes32 issuerId) view returns(uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramSession) BalanceByIssuer(customer common.Address, issuerId [32]byte) (*big.Int, error) {
	return _LoyaltyProgram.Contract.BalanceByIssuer(&_LoyaltyProgram.CallOpts, customer, issuerId)
}

// BalanceByIssuer is a free data retrieval call binding the contract method 0x497881c4.
//
// Solidity: function balanceByIssuer(address customer, bytes32 issuerId) view returns(uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) BalanceByIssuer(customer common.Address, issuerId [32]byte) (*big.Int, error) {
	return _LoyaltyProgram.Contract.BalanceByIssuer(&_LoyaltyProgram.CallOpts, customer, issuerId)
}

// Debt is a free data retrieval call binding the contract method 0xd102279b.
//
// Solidity: function debt(bytes32 debtorId, bytes32 creditorId) view returns(uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramCaller) Debt(opts *bind.CallOpts, debtorId [32]byte, creditorId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "debt", debtorId, creditorId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Debt is a free data retrieval call binding the contract method 0xd102279b.
//
// Solidity: function debt(bytes32 debtorId, bytes32 creditorId) view returns(uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramSession) Debt(debtorId [32]byte, creditorId [32]byte) (*big.Int, error) {
	return _LoyaltyProgram.Contract.Debt(&_LoyaltyProgram.CallOpts, debtorId, creditorId)
}

// Debt is a free data retrieval call binding the contract method 0xd102279b.
//
// Solidity: function debt(bytes32 debtorId, bytes32 creditorId) view returns(uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) Debt(debtorId [32]byte, creditorId [32]byte) (*big.Int, error) {
	return _LoyaltyProgram.Contract.Debt(&_LoyaltyProgram.CallOpts, debtorId, creditorId)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_LoyaltyProgram *LoyaltyProgramCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_LoyaltyProgram *LoyaltyProgramSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _LoyaltyProgram.Contract.Eip712Domain(&_LoyaltyProgram.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _LoyaltyProgram.Contract.Eip712Domain(&_LoyaltyProgram.CallOpts)
}

// Operations is a free data retrieval call binding the contract method 0xc74f349b.
//
// Solidity: function operations(bytes32 operationId) view returns(uint8 kind, address customer, bytes32 partnerId, uint256 amount, uint256 purchaseAmountKopecks)
func (_LoyaltyProgram *LoyaltyProgramCaller) Operations(opts *bind.CallOpts, operationId [32]byte) (struct {
	Kind                  uint8
	Customer              common.Address
	PartnerId             [32]byte
	Amount                *big.Int
	PurchaseAmountKopecks *big.Int
}, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "operations", operationId)

	outstruct := new(struct {
		Kind                  uint8
		Customer              common.Address
		PartnerId             [32]byte
		Amount                *big.Int
		PurchaseAmountKopecks *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Kind = *abi.ConvertType(out[0], new(uint8)).(*uint8)
	outstruct.Customer = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.PartnerId = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)
	outstruct.Amount = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.PurchaseAmountKopecks = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Operations is a free data retrieval call binding the contract method 0xc74f349b.
//
// Solidity: function operations(bytes32 operationId) view returns(uint8 kind, address customer, bytes32 partnerId, uint256 amount, uint256 purchaseAmountKopecks)
func (_LoyaltyProgram *LoyaltyProgramSession) Operations(operationId [32]byte) (struct {
	Kind                  uint8
	Customer              common.Address
	PartnerId             [32]byte
	Amount                *big.Int
	PurchaseAmountKopecks *big.Int
}, error) {
	return _LoyaltyProgram.Contract.Operations(&_LoyaltyProgram.CallOpts, operationId)
}

// Operations is a free data retrieval call binding the contract method 0xc74f349b.
//
// Solidity: function operations(bytes32 operationId) view returns(uint8 kind, address customer, bytes32 partnerId, uint256 amount, uint256 purchaseAmountKopecks)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) Operations(operationId [32]byte) (struct {
	Kind                  uint8
	Customer              common.Address
	PartnerId             [32]byte
	Amount                *big.Int
	PurchaseAmountKopecks *big.Int
}, error) {
	return _LoyaltyProgram.Contract.Operations(&_LoyaltyProgram.CallOpts, operationId)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_LoyaltyProgram *LoyaltyProgramCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_LoyaltyProgram *LoyaltyProgramSession) Registry() (common.Address, error) {
	return _LoyaltyProgram.Contract.Registry(&_LoyaltyProgram.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) Registry() (common.Address, error) {
	return _LoyaltyProgram.Contract.Registry(&_LoyaltyProgram.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_LoyaltyProgram *LoyaltyProgramCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LoyaltyProgram.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_LoyaltyProgram *LoyaltyProgramSession) Token() (common.Address, error) {
	return _LoyaltyProgram.Contract.Token(&_LoyaltyProgram.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_LoyaltyProgram *LoyaltyProgramCallerSession) Token() (common.Address, error) {
	return _LoyaltyProgram.Contract.Token(&_LoyaltyProgram.CallOpts)
}

// Accrue is a paid mutator transaction binding the contract method 0x73fa28b5.
//
// Solidity: function accrue(bytes32 operationId, address customer, uint256 purchaseAmountKopecks, uint256 amount) returns()
func (_LoyaltyProgram *LoyaltyProgramTransactor) Accrue(opts *bind.TransactOpts, operationId [32]byte, customer common.Address, purchaseAmountKopecks *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyProgram.contract.Transact(opts, "accrue", operationId, customer, purchaseAmountKopecks, amount)
}

// Accrue is a paid mutator transaction binding the contract method 0x73fa28b5.
//
// Solidity: function accrue(bytes32 operationId, address customer, uint256 purchaseAmountKopecks, uint256 amount) returns()
func (_LoyaltyProgram *LoyaltyProgramSession) Accrue(operationId [32]byte, customer common.Address, purchaseAmountKopecks *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.Accrue(&_LoyaltyProgram.TransactOpts, operationId, customer, purchaseAmountKopecks, amount)
}

// Accrue is a paid mutator transaction binding the contract method 0x73fa28b5.
//
// Solidity: function accrue(bytes32 operationId, address customer, uint256 purchaseAmountKopecks, uint256 amount) returns()
func (_LoyaltyProgram *LoyaltyProgramTransactorSession) Accrue(operationId [32]byte, customer common.Address, purchaseAmountKopecks *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.Accrue(&_LoyaltyProgram.TransactOpts, operationId, customer, purchaseAmountKopecks, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x55b99026.
//
// Solidity: function redeem((bytes32,address,bytes32,uint256,uint256,(bytes32,uint256)[]) redemption, bytes customerSignature) returns()
func (_LoyaltyProgram *LoyaltyProgramTransactor) Redeem(opts *bind.TransactOpts, redemption LoyaltyProgramRedemption, customerSignature []byte) (*types.Transaction, error) {
	return _LoyaltyProgram.contract.Transact(opts, "redeem", redemption, customerSignature)
}

// Redeem is a paid mutator transaction binding the contract method 0x55b99026.
//
// Solidity: function redeem((bytes32,address,bytes32,uint256,uint256,(bytes32,uint256)[]) redemption, bytes customerSignature) returns()
func (_LoyaltyProgram *LoyaltyProgramSession) Redeem(redemption LoyaltyProgramRedemption, customerSignature []byte) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.Redeem(&_LoyaltyProgram.TransactOpts, redemption, customerSignature)
}

// Redeem is a paid mutator transaction binding the contract method 0x55b99026.
//
// Solidity: function redeem((bytes32,address,bytes32,uint256,uint256,(bytes32,uint256)[]) redemption, bytes customerSignature) returns()
func (_LoyaltyProgram *LoyaltyProgramTransactorSession) Redeem(redemption LoyaltyProgramRedemption, customerSignature []byte) (*types.Transaction, error) {
	return _LoyaltyProgram.Contract.Redeem(&_LoyaltyProgram.TransactOpts, redemption, customerSignature)
}

// LoyaltyProgramAccruedIterator is returned from FilterAccrued and is used to iterate over the raw logs and unpacked data for Accrued events raised by the LoyaltyProgram contract.
type LoyaltyProgramAccruedIterator struct {
	Event *LoyaltyProgramAccrued // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LoyaltyProgramAccruedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyProgramAccrued)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LoyaltyProgramAccrued)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LoyaltyProgramAccruedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyProgramAccruedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyProgramAccrued represents a Accrued event raised by the LoyaltyProgram contract.
type LoyaltyProgramAccrued struct {
	OperationId           [32]byte
	Customer              common.Address
	IssuingPartnerId      [32]byte
	PurchaseAmountKopecks *big.Int
	Amount                *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterAccrued is a free log retrieval operation binding the contract event 0x7f1649bdd798355ef20d8d5b322724cab458a5db0ce1fdeab737d7b69a967643.
//
// Solidity: event Accrued(bytes32 indexed operationId, address indexed customer, bytes32 indexed issuingPartnerId, uint256 purchaseAmountKopecks, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) FilterAccrued(opts *bind.FilterOpts, operationId [][32]byte, customer []common.Address, issuingPartnerId [][32]byte) (*LoyaltyProgramAccruedIterator, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var customerRule []interface{}
	for _, customerItem := range customer {
		customerRule = append(customerRule, customerItem)
	}
	var issuingPartnerIdRule []interface{}
	for _, issuingPartnerIdItem := range issuingPartnerId {
		issuingPartnerIdRule = append(issuingPartnerIdRule, issuingPartnerIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.FilterLogs(opts, "Accrued", operationIdRule, customerRule, issuingPartnerIdRule)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramAccruedIterator{contract: _LoyaltyProgram.contract, event: "Accrued", logs: logs, sub: sub}, nil
}

// WatchAccrued is a free log subscription operation binding the contract event 0x7f1649bdd798355ef20d8d5b322724cab458a5db0ce1fdeab737d7b69a967643.
//
// Solidity: event Accrued(bytes32 indexed operationId, address indexed customer, bytes32 indexed issuingPartnerId, uint256 purchaseAmountKopecks, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) WatchAccrued(opts *bind.WatchOpts, sink chan<- *LoyaltyProgramAccrued, operationId [][32]byte, customer []common.Address, issuingPartnerId [][32]byte) (event.Subscription, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var customerRule []interface{}
	for _, customerItem := range customer {
		customerRule = append(customerRule, customerItem)
	}
	var issuingPartnerIdRule []interface{}
	for _, issuingPartnerIdItem := range issuingPartnerId {
		issuingPartnerIdRule = append(issuingPartnerIdRule, issuingPartnerIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.WatchLogs(opts, "Accrued", operationIdRule, customerRule, issuingPartnerIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyProgramAccrued)
				if err := _LoyaltyProgram.contract.UnpackLog(event, "Accrued", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAccrued is a log parse operation binding the contract event 0x7f1649bdd798355ef20d8d5b322724cab458a5db0ce1fdeab737d7b69a967643.
//
// Solidity: event Accrued(bytes32 indexed operationId, address indexed customer, bytes32 indexed issuingPartnerId, uint256 purchaseAmountKopecks, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) ParseAccrued(log types.Log) (*LoyaltyProgramAccrued, error) {
	event := new(LoyaltyProgramAccrued)
	if err := _LoyaltyProgram.contract.UnpackLog(event, "Accrued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LoyaltyProgramAllocationConsumedIterator is returned from FilterAllocationConsumed and is used to iterate over the raw logs and unpacked data for AllocationConsumed events raised by the LoyaltyProgram contract.
type LoyaltyProgramAllocationConsumedIterator struct {
	Event *LoyaltyProgramAllocationConsumed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LoyaltyProgramAllocationConsumedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyProgramAllocationConsumed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LoyaltyProgramAllocationConsumed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LoyaltyProgramAllocationConsumedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyProgramAllocationConsumedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyProgramAllocationConsumed represents a AllocationConsumed event raised by the LoyaltyProgram contract.
type LoyaltyProgramAllocationConsumed struct {
	OperationId [32]byte
	IssuerId    [32]byte
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAllocationConsumed is a free log retrieval operation binding the contract event 0x1789c6f71e5cd71f5281661e20fd68290dbcd8dea73dc8e62ccb4b6e9de8899f.
//
// Solidity: event AllocationConsumed(bytes32 indexed operationId, bytes32 indexed issuerId, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) FilterAllocationConsumed(opts *bind.FilterOpts, operationId [][32]byte, issuerId [][32]byte) (*LoyaltyProgramAllocationConsumedIterator, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var issuerIdRule []interface{}
	for _, issuerIdItem := range issuerId {
		issuerIdRule = append(issuerIdRule, issuerIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.FilterLogs(opts, "AllocationConsumed", operationIdRule, issuerIdRule)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramAllocationConsumedIterator{contract: _LoyaltyProgram.contract, event: "AllocationConsumed", logs: logs, sub: sub}, nil
}

// WatchAllocationConsumed is a free log subscription operation binding the contract event 0x1789c6f71e5cd71f5281661e20fd68290dbcd8dea73dc8e62ccb4b6e9de8899f.
//
// Solidity: event AllocationConsumed(bytes32 indexed operationId, bytes32 indexed issuerId, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) WatchAllocationConsumed(opts *bind.WatchOpts, sink chan<- *LoyaltyProgramAllocationConsumed, operationId [][32]byte, issuerId [][32]byte) (event.Subscription, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var issuerIdRule []interface{}
	for _, issuerIdItem := range issuerId {
		issuerIdRule = append(issuerIdRule, issuerIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.WatchLogs(opts, "AllocationConsumed", operationIdRule, issuerIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyProgramAllocationConsumed)
				if err := _LoyaltyProgram.contract.UnpackLog(event, "AllocationConsumed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAllocationConsumed is a log parse operation binding the contract event 0x1789c6f71e5cd71f5281661e20fd68290dbcd8dea73dc8e62ccb4b6e9de8899f.
//
// Solidity: event AllocationConsumed(bytes32 indexed operationId, bytes32 indexed issuerId, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) ParseAllocationConsumed(log types.Log) (*LoyaltyProgramAllocationConsumed, error) {
	event := new(LoyaltyProgramAllocationConsumed)
	if err := _LoyaltyProgram.contract.UnpackLog(event, "AllocationConsumed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LoyaltyProgramDebtIncreasedIterator is returned from FilterDebtIncreased and is used to iterate over the raw logs and unpacked data for DebtIncreased events raised by the LoyaltyProgram contract.
type LoyaltyProgramDebtIncreasedIterator struct {
	Event *LoyaltyProgramDebtIncreased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LoyaltyProgramDebtIncreasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyProgramDebtIncreased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LoyaltyProgramDebtIncreased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LoyaltyProgramDebtIncreasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyProgramDebtIncreasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyProgramDebtIncreased represents a DebtIncreased event raised by the LoyaltyProgram contract.
type LoyaltyProgramDebtIncreased struct {
	OperationId   [32]byte
	DebtorId      [32]byte
	CreditorId    [32]byte
	Amount        *big.Int
	ResultingDebt *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterDebtIncreased is a free log retrieval operation binding the contract event 0xbf864c6f9010552b7de658cf232e211ce95d7e2831300c4b4e926f691508b558.
//
// Solidity: event DebtIncreased(bytes32 indexed operationId, bytes32 indexed debtorId, bytes32 indexed creditorId, uint256 amount, uint256 resultingDebt)
func (_LoyaltyProgram *LoyaltyProgramFilterer) FilterDebtIncreased(opts *bind.FilterOpts, operationId [][32]byte, debtorId [][32]byte, creditorId [][32]byte) (*LoyaltyProgramDebtIncreasedIterator, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var debtorIdRule []interface{}
	for _, debtorIdItem := range debtorId {
		debtorIdRule = append(debtorIdRule, debtorIdItem)
	}
	var creditorIdRule []interface{}
	for _, creditorIdItem := range creditorId {
		creditorIdRule = append(creditorIdRule, creditorIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.FilterLogs(opts, "DebtIncreased", operationIdRule, debtorIdRule, creditorIdRule)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramDebtIncreasedIterator{contract: _LoyaltyProgram.contract, event: "DebtIncreased", logs: logs, sub: sub}, nil
}

// WatchDebtIncreased is a free log subscription operation binding the contract event 0xbf864c6f9010552b7de658cf232e211ce95d7e2831300c4b4e926f691508b558.
//
// Solidity: event DebtIncreased(bytes32 indexed operationId, bytes32 indexed debtorId, bytes32 indexed creditorId, uint256 amount, uint256 resultingDebt)
func (_LoyaltyProgram *LoyaltyProgramFilterer) WatchDebtIncreased(opts *bind.WatchOpts, sink chan<- *LoyaltyProgramDebtIncreased, operationId [][32]byte, debtorId [][32]byte, creditorId [][32]byte) (event.Subscription, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var debtorIdRule []interface{}
	for _, debtorIdItem := range debtorId {
		debtorIdRule = append(debtorIdRule, debtorIdItem)
	}
	var creditorIdRule []interface{}
	for _, creditorIdItem := range creditorId {
		creditorIdRule = append(creditorIdRule, creditorIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.WatchLogs(opts, "DebtIncreased", operationIdRule, debtorIdRule, creditorIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyProgramDebtIncreased)
				if err := _LoyaltyProgram.contract.UnpackLog(event, "DebtIncreased", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDebtIncreased is a log parse operation binding the contract event 0xbf864c6f9010552b7de658cf232e211ce95d7e2831300c4b4e926f691508b558.
//
// Solidity: event DebtIncreased(bytes32 indexed operationId, bytes32 indexed debtorId, bytes32 indexed creditorId, uint256 amount, uint256 resultingDebt)
func (_LoyaltyProgram *LoyaltyProgramFilterer) ParseDebtIncreased(log types.Log) (*LoyaltyProgramDebtIncreased, error) {
	event := new(LoyaltyProgramDebtIncreased)
	if err := _LoyaltyProgram.contract.UnpackLog(event, "DebtIncreased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LoyaltyProgramEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the LoyaltyProgram contract.
type LoyaltyProgramEIP712DomainChangedIterator struct {
	Event *LoyaltyProgramEIP712DomainChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LoyaltyProgramEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyProgramEIP712DomainChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LoyaltyProgramEIP712DomainChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LoyaltyProgramEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyProgramEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyProgramEIP712DomainChanged represents a EIP712DomainChanged event raised by the LoyaltyProgram contract.
type LoyaltyProgramEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_LoyaltyProgram *LoyaltyProgramFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*LoyaltyProgramEIP712DomainChangedIterator, error) {

	logs, sub, err := _LoyaltyProgram.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramEIP712DomainChangedIterator{contract: _LoyaltyProgram.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_LoyaltyProgram *LoyaltyProgramFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *LoyaltyProgramEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _LoyaltyProgram.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyProgramEIP712DomainChanged)
				if err := _LoyaltyProgram.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_LoyaltyProgram *LoyaltyProgramFilterer) ParseEIP712DomainChanged(log types.Log) (*LoyaltyProgramEIP712DomainChanged, error) {
	event := new(LoyaltyProgramEIP712DomainChanged)
	if err := _LoyaltyProgram.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LoyaltyProgramRedeemedIterator is returned from FilterRedeemed and is used to iterate over the raw logs and unpacked data for Redeemed events raised by the LoyaltyProgram contract.
type LoyaltyProgramRedeemedIterator struct {
	Event *LoyaltyProgramRedeemed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LoyaltyProgramRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyProgramRedeemed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LoyaltyProgramRedeemed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LoyaltyProgramRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyProgramRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyProgramRedeemed represents a Redeemed event raised by the LoyaltyProgram contract.
type LoyaltyProgramRedeemed struct {
	OperationId        [32]byte
	Customer           common.Address
	RedeemingPartnerId [32]byte
	Amount             *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterRedeemed is a free log retrieval operation binding the contract event 0x6f9f39208215a5899092d7c8b3464ef2c190bd9a9cd108c6ec088242cb0c06bd.
//
// Solidity: event Redeemed(bytes32 indexed operationId, address indexed customer, bytes32 indexed redeemingPartnerId, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) FilterRedeemed(opts *bind.FilterOpts, operationId [][32]byte, customer []common.Address, redeemingPartnerId [][32]byte) (*LoyaltyProgramRedeemedIterator, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var customerRule []interface{}
	for _, customerItem := range customer {
		customerRule = append(customerRule, customerItem)
	}
	var redeemingPartnerIdRule []interface{}
	for _, redeemingPartnerIdItem := range redeemingPartnerId {
		redeemingPartnerIdRule = append(redeemingPartnerIdRule, redeemingPartnerIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.FilterLogs(opts, "Redeemed", operationIdRule, customerRule, redeemingPartnerIdRule)
	if err != nil {
		return nil, err
	}
	return &LoyaltyProgramRedeemedIterator{contract: _LoyaltyProgram.contract, event: "Redeemed", logs: logs, sub: sub}, nil
}

// WatchRedeemed is a free log subscription operation binding the contract event 0x6f9f39208215a5899092d7c8b3464ef2c190bd9a9cd108c6ec088242cb0c06bd.
//
// Solidity: event Redeemed(bytes32 indexed operationId, address indexed customer, bytes32 indexed redeemingPartnerId, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) WatchRedeemed(opts *bind.WatchOpts, sink chan<- *LoyaltyProgramRedeemed, operationId [][32]byte, customer []common.Address, redeemingPartnerId [][32]byte) (event.Subscription, error) {

	var operationIdRule []interface{}
	for _, operationIdItem := range operationId {
		operationIdRule = append(operationIdRule, operationIdItem)
	}
	var customerRule []interface{}
	for _, customerItem := range customer {
		customerRule = append(customerRule, customerItem)
	}
	var redeemingPartnerIdRule []interface{}
	for _, redeemingPartnerIdItem := range redeemingPartnerId {
		redeemingPartnerIdRule = append(redeemingPartnerIdRule, redeemingPartnerIdItem)
	}

	logs, sub, err := _LoyaltyProgram.contract.WatchLogs(opts, "Redeemed", operationIdRule, customerRule, redeemingPartnerIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyProgramRedeemed)
				if err := _LoyaltyProgram.contract.UnpackLog(event, "Redeemed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemed is a log parse operation binding the contract event 0x6f9f39208215a5899092d7c8b3464ef2c190bd9a9cd108c6ec088242cb0c06bd.
//
// Solidity: event Redeemed(bytes32 indexed operationId, address indexed customer, bytes32 indexed redeemingPartnerId, uint256 amount)
func (_LoyaltyProgram *LoyaltyProgramFilterer) ParseRedeemed(log types.Log) (*LoyaltyProgramRedeemed, error) {
	event := new(LoyaltyProgramRedeemed)
	if err := _LoyaltyProgram.contract.UnpackLog(event, "Redeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
