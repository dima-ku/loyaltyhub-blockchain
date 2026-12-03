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

// LoyaltyTokenMetaData contains all meta data concerning the LoyaltyToken contract.
var LoyaltyTokenMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NonTransferable\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyProgram\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"customer\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"program\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
}

// LoyaltyTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use LoyaltyTokenMetaData.ABI instead.
var LoyaltyTokenABI = LoyaltyTokenMetaData.ABI

// LoyaltyToken is an auto generated Go binding around an Ethereum contract.
type LoyaltyToken struct {
	LoyaltyTokenCaller     // Read-only binding to the contract
	LoyaltyTokenTransactor // Write-only binding to the contract
	LoyaltyTokenFilterer   // Log filterer for contract events
}

// LoyaltyTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type LoyaltyTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LoyaltyTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LoyaltyTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LoyaltyTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LoyaltyTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LoyaltyTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LoyaltyTokenSession struct {
	Contract     *LoyaltyToken     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LoyaltyTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LoyaltyTokenCallerSession struct {
	Contract *LoyaltyTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// LoyaltyTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LoyaltyTokenTransactorSession struct {
	Contract     *LoyaltyTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// LoyaltyTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type LoyaltyTokenRaw struct {
	Contract *LoyaltyToken // Generic contract binding to access the raw methods on
}

// LoyaltyTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LoyaltyTokenCallerRaw struct {
	Contract *LoyaltyTokenCaller // Generic read-only contract binding to access the raw methods on
}

// LoyaltyTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LoyaltyTokenTransactorRaw struct {
	Contract *LoyaltyTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLoyaltyToken creates a new instance of LoyaltyToken, bound to a specific deployed contract.
func NewLoyaltyToken(address common.Address, backend bind.ContractBackend) (*LoyaltyToken, error) {
	contract, err := bindLoyaltyToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LoyaltyToken{LoyaltyTokenCaller: LoyaltyTokenCaller{contract: contract}, LoyaltyTokenTransactor: LoyaltyTokenTransactor{contract: contract}, LoyaltyTokenFilterer: LoyaltyTokenFilterer{contract: contract}}, nil
}

// NewLoyaltyTokenCaller creates a new read-only instance of LoyaltyToken, bound to a specific deployed contract.
func NewLoyaltyTokenCaller(address common.Address, caller bind.ContractCaller) (*LoyaltyTokenCaller, error) {
	contract, err := bindLoyaltyToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LoyaltyTokenCaller{contract: contract}, nil
}

// NewLoyaltyTokenTransactor creates a new write-only instance of LoyaltyToken, bound to a specific deployed contract.
func NewLoyaltyTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*LoyaltyTokenTransactor, error) {
	contract, err := bindLoyaltyToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LoyaltyTokenTransactor{contract: contract}, nil
}

// NewLoyaltyTokenFilterer creates a new log filterer instance of LoyaltyToken, bound to a specific deployed contract.
func NewLoyaltyTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*LoyaltyTokenFilterer, error) {
	contract, err := bindLoyaltyToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LoyaltyTokenFilterer{contract: contract}, nil
}

// bindLoyaltyToken binds a generic wrapper to an already deployed contract.
func bindLoyaltyToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LoyaltyTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LoyaltyToken *LoyaltyTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LoyaltyToken.Contract.LoyaltyTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LoyaltyToken *LoyaltyTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.LoyaltyTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LoyaltyToken *LoyaltyTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.LoyaltyTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LoyaltyToken *LoyaltyTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LoyaltyToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LoyaltyToken *LoyaltyTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LoyaltyToken *LoyaltyTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _LoyaltyToken.Contract.Allowance(&_LoyaltyToken.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _LoyaltyToken.Contract.Allowance(&_LoyaltyToken.CallOpts, owner, spender)
}

// Approve is a free data retrieval call binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenCaller) Approve(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (bool, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "approve", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Approve is a free data retrieval call binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenSession) Approve(arg0 common.Address, arg1 *big.Int) (bool, error) {
	return _LoyaltyToken.Contract.Approve(&_LoyaltyToken.CallOpts, arg0, arg1)
}

// Approve is a free data retrieval call binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Approve(arg0 common.Address, arg1 *big.Int) (bool, error) {
	return _LoyaltyToken.Contract.Approve(&_LoyaltyToken.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _LoyaltyToken.Contract.BalanceOf(&_LoyaltyToken.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _LoyaltyToken.Contract.BalanceOf(&_LoyaltyToken.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_LoyaltyToken *LoyaltyTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_LoyaltyToken *LoyaltyTokenSession) Decimals() (uint8, error) {
	return _LoyaltyToken.Contract.Decimals(&_LoyaltyToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Decimals() (uint8, error) {
	return _LoyaltyToken.Contract.Decimals(&_LoyaltyToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_LoyaltyToken *LoyaltyTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_LoyaltyToken *LoyaltyTokenSession) Name() (string, error) {
	return _LoyaltyToken.Contract.Name(&_LoyaltyToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Name() (string, error) {
	return _LoyaltyToken.Contract.Name(&_LoyaltyToken.CallOpts)
}

// Program is a free data retrieval call binding the contract method 0xc860ebc6.
//
// Solidity: function program() view returns(address)
func (_LoyaltyToken *LoyaltyTokenCaller) Program(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "program")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Program is a free data retrieval call binding the contract method 0xc860ebc6.
//
// Solidity: function program() view returns(address)
func (_LoyaltyToken *LoyaltyTokenSession) Program() (common.Address, error) {
	return _LoyaltyToken.Contract.Program(&_LoyaltyToken.CallOpts)
}

// Program is a free data retrieval call binding the contract method 0xc860ebc6.
//
// Solidity: function program() view returns(address)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Program() (common.Address, error) {
	return _LoyaltyToken.Contract.Program(&_LoyaltyToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_LoyaltyToken *LoyaltyTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_LoyaltyToken *LoyaltyTokenSession) Symbol() (string, error) {
	return _LoyaltyToken.Contract.Symbol(&_LoyaltyToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Symbol() (string, error) {
	return _LoyaltyToken.Contract.Symbol(&_LoyaltyToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenSession) TotalSupply() (*big.Int, error) {
	return _LoyaltyToken.Contract.TotalSupply(&_LoyaltyToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LoyaltyToken *LoyaltyTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _LoyaltyToken.Contract.TotalSupply(&_LoyaltyToken.CallOpts)
}

// Transfer is a free data retrieval call binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenCaller) Transfer(opts *bind.CallOpts, arg0 common.Address, arg1 *big.Int) (bool, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "transfer", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Transfer is a free data retrieval call binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenSession) Transfer(arg0 common.Address, arg1 *big.Int) (bool, error) {
	return _LoyaltyToken.Contract.Transfer(&_LoyaltyToken.CallOpts, arg0, arg1)
}

// Transfer is a free data retrieval call binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenCallerSession) Transfer(arg0 common.Address, arg1 *big.Int) (bool, error) {
	return _LoyaltyToken.Contract.Transfer(&_LoyaltyToken.CallOpts, arg0, arg1)
}

// TransferFrom is a free data retrieval call binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address , address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenCaller) TransferFrom(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (bool, error) {
	var out []interface{}
	err := _LoyaltyToken.contract.Call(opts, &out, "transferFrom", arg0, arg1, arg2)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// TransferFrom is a free data retrieval call binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address , address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenSession) TransferFrom(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (bool, error) {
	return _LoyaltyToken.Contract.TransferFrom(&_LoyaltyToken.CallOpts, arg0, arg1, arg2)
}

// TransferFrom is a free data retrieval call binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address , address , uint256 ) pure returns(bool)
func (_LoyaltyToken *LoyaltyTokenCallerSession) TransferFrom(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (bool, error) {
	return _LoyaltyToken.Contract.TransferFrom(&_LoyaltyToken.CallOpts, arg0, arg1, arg2)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address customer, uint256 amount) returns()
func (_LoyaltyToken *LoyaltyTokenTransactor) Burn(opts *bind.TransactOpts, customer common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyToken.contract.Transact(opts, "burn", customer, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address customer, uint256 amount) returns()
func (_LoyaltyToken *LoyaltyTokenSession) Burn(customer common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.Burn(&_LoyaltyToken.TransactOpts, customer, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x9dc29fac.
//
// Solidity: function burn(address customer, uint256 amount) returns()
func (_LoyaltyToken *LoyaltyTokenTransactorSession) Burn(customer common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.Burn(&_LoyaltyToken.TransactOpts, customer, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address customer, uint256 amount) returns()
func (_LoyaltyToken *LoyaltyTokenTransactor) Mint(opts *bind.TransactOpts, customer common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyToken.contract.Transact(opts, "mint", customer, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address customer, uint256 amount) returns()
func (_LoyaltyToken *LoyaltyTokenSession) Mint(customer common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.Mint(&_LoyaltyToken.TransactOpts, customer, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address customer, uint256 amount) returns()
func (_LoyaltyToken *LoyaltyTokenTransactorSession) Mint(customer common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LoyaltyToken.Contract.Mint(&_LoyaltyToken.TransactOpts, customer, amount)
}

// LoyaltyTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the LoyaltyToken contract.
type LoyaltyTokenApprovalIterator struct {
	Event *LoyaltyTokenApproval // Event containing the contract specifics and raw log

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
func (it *LoyaltyTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyTokenApproval)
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
		it.Event = new(LoyaltyTokenApproval)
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
func (it *LoyaltyTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyTokenApproval represents a Approval event raised by the LoyaltyToken contract.
type LoyaltyTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LoyaltyToken *LoyaltyTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*LoyaltyTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _LoyaltyToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &LoyaltyTokenApprovalIterator{contract: _LoyaltyToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LoyaltyToken *LoyaltyTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *LoyaltyTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _LoyaltyToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyTokenApproval)
				if err := _LoyaltyToken.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LoyaltyToken *LoyaltyTokenFilterer) ParseApproval(log types.Log) (*LoyaltyTokenApproval, error) {
	event := new(LoyaltyTokenApproval)
	if err := _LoyaltyToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LoyaltyTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the LoyaltyToken contract.
type LoyaltyTokenTransferIterator struct {
	Event *LoyaltyTokenTransfer // Event containing the contract specifics and raw log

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
func (it *LoyaltyTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LoyaltyTokenTransfer)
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
		it.Event = new(LoyaltyTokenTransfer)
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
func (it *LoyaltyTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LoyaltyTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LoyaltyTokenTransfer represents a Transfer event raised by the LoyaltyToken contract.
type LoyaltyTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LoyaltyToken *LoyaltyTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*LoyaltyTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LoyaltyToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &LoyaltyTokenTransferIterator{contract: _LoyaltyToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LoyaltyToken *LoyaltyTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *LoyaltyTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LoyaltyToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LoyaltyTokenTransfer)
				if err := _LoyaltyToken.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LoyaltyToken *LoyaltyTokenFilterer) ParseTransfer(log types.Log) (*LoyaltyTokenTransfer, error) {
	event := new(LoyaltyTokenTransfer)
	if err := _LoyaltyToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
