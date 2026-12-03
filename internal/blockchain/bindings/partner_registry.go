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

// PartnerRegistryMetaData contains all meta data concerning the PartnerRegistry contract.
var PartnerRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"InactivePartnerSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPartnerId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"}],\"name\":\"PartnerAlreadyExists\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"SignerAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"}],\"name\":\"UnknownPartner\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"PartnerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldSigner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newSigner\",\"type\":\"address\"}],\"name\":\"PartnerSignerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"PartnerStatusChanged\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"addPartner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"partnerIdBySigner\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"}],\"name\":\"partners\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"requireActivePartner\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"setPartnerActive\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"partnerId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"setPartnerSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// PartnerRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use PartnerRegistryMetaData.ABI instead.
var PartnerRegistryABI = PartnerRegistryMetaData.ABI

// PartnerRegistry is an auto generated Go binding around an Ethereum contract.
type PartnerRegistry struct {
	PartnerRegistryCaller     // Read-only binding to the contract
	PartnerRegistryTransactor // Write-only binding to the contract
	PartnerRegistryFilterer   // Log filterer for contract events
}

// PartnerRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type PartnerRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PartnerRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PartnerRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PartnerRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PartnerRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PartnerRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PartnerRegistrySession struct {
	Contract     *PartnerRegistry  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PartnerRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PartnerRegistryCallerSession struct {
	Contract *PartnerRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// PartnerRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PartnerRegistryTransactorSession struct {
	Contract     *PartnerRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// PartnerRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type PartnerRegistryRaw struct {
	Contract *PartnerRegistry // Generic contract binding to access the raw methods on
}

// PartnerRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PartnerRegistryCallerRaw struct {
	Contract *PartnerRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// PartnerRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PartnerRegistryTransactorRaw struct {
	Contract *PartnerRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPartnerRegistry creates a new instance of PartnerRegistry, bound to a specific deployed contract.
func NewPartnerRegistry(address common.Address, backend bind.ContractBackend) (*PartnerRegistry, error) {
	contract, err := bindPartnerRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistry{PartnerRegistryCaller: PartnerRegistryCaller{contract: contract}, PartnerRegistryTransactor: PartnerRegistryTransactor{contract: contract}, PartnerRegistryFilterer: PartnerRegistryFilterer{contract: contract}}, nil
}

// NewPartnerRegistryCaller creates a new read-only instance of PartnerRegistry, bound to a specific deployed contract.
func NewPartnerRegistryCaller(address common.Address, caller bind.ContractCaller) (*PartnerRegistryCaller, error) {
	contract, err := bindPartnerRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryCaller{contract: contract}, nil
}

// NewPartnerRegistryTransactor creates a new write-only instance of PartnerRegistry, bound to a specific deployed contract.
func NewPartnerRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*PartnerRegistryTransactor, error) {
	contract, err := bindPartnerRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryTransactor{contract: contract}, nil
}

// NewPartnerRegistryFilterer creates a new log filterer instance of PartnerRegistry, bound to a specific deployed contract.
func NewPartnerRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*PartnerRegistryFilterer, error) {
	contract, err := bindPartnerRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryFilterer{contract: contract}, nil
}

// bindPartnerRegistry binds a generic wrapper to an already deployed contract.
func bindPartnerRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PartnerRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PartnerRegistry *PartnerRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PartnerRegistry.Contract.PartnerRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PartnerRegistry *PartnerRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.PartnerRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PartnerRegistry *PartnerRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.PartnerRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PartnerRegistry *PartnerRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PartnerRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PartnerRegistry *PartnerRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PartnerRegistry *PartnerRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.contract.Transact(opts, method, params...)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PartnerRegistry *PartnerRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PartnerRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PartnerRegistry *PartnerRegistrySession) Owner() (common.Address, error) {
	return _PartnerRegistry.Contract.Owner(&_PartnerRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PartnerRegistry *PartnerRegistryCallerSession) Owner() (common.Address, error) {
	return _PartnerRegistry.Contract.Owner(&_PartnerRegistry.CallOpts)
}

// PartnerIdBySigner is a free data retrieval call binding the contract method 0x2f6e8a07.
//
// Solidity: function partnerIdBySigner(address signer) view returns(bytes32 partnerId)
func (_PartnerRegistry *PartnerRegistryCaller) PartnerIdBySigner(opts *bind.CallOpts, signer common.Address) ([32]byte, error) {
	var out []interface{}
	err := _PartnerRegistry.contract.Call(opts, &out, "partnerIdBySigner", signer)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PartnerIdBySigner is a free data retrieval call binding the contract method 0x2f6e8a07.
//
// Solidity: function partnerIdBySigner(address signer) view returns(bytes32 partnerId)
func (_PartnerRegistry *PartnerRegistrySession) PartnerIdBySigner(signer common.Address) ([32]byte, error) {
	return _PartnerRegistry.Contract.PartnerIdBySigner(&_PartnerRegistry.CallOpts, signer)
}

// PartnerIdBySigner is a free data retrieval call binding the contract method 0x2f6e8a07.
//
// Solidity: function partnerIdBySigner(address signer) view returns(bytes32 partnerId)
func (_PartnerRegistry *PartnerRegistryCallerSession) PartnerIdBySigner(signer common.Address) ([32]byte, error) {
	return _PartnerRegistry.Contract.PartnerIdBySigner(&_PartnerRegistry.CallOpts, signer)
}

// Partners is a free data retrieval call binding the contract method 0x26e33aa7.
//
// Solidity: function partners(bytes32 partnerId) view returns(address signer, bool active)
func (_PartnerRegistry *PartnerRegistryCaller) Partners(opts *bind.CallOpts, partnerId [32]byte) (struct {
	Signer common.Address
	Active bool
}, error) {
	var out []interface{}
	err := _PartnerRegistry.contract.Call(opts, &out, "partners", partnerId)

	outstruct := new(struct {
		Signer common.Address
		Active bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Signer = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Active = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// Partners is a free data retrieval call binding the contract method 0x26e33aa7.
//
// Solidity: function partners(bytes32 partnerId) view returns(address signer, bool active)
func (_PartnerRegistry *PartnerRegistrySession) Partners(partnerId [32]byte) (struct {
	Signer common.Address
	Active bool
}, error) {
	return _PartnerRegistry.Contract.Partners(&_PartnerRegistry.CallOpts, partnerId)
}

// Partners is a free data retrieval call binding the contract method 0x26e33aa7.
//
// Solidity: function partners(bytes32 partnerId) view returns(address signer, bool active)
func (_PartnerRegistry *PartnerRegistryCallerSession) Partners(partnerId [32]byte) (struct {
	Signer common.Address
	Active bool
}, error) {
	return _PartnerRegistry.Contract.Partners(&_PartnerRegistry.CallOpts, partnerId)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_PartnerRegistry *PartnerRegistryCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PartnerRegistry.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_PartnerRegistry *PartnerRegistrySession) PendingOwner() (common.Address, error) {
	return _PartnerRegistry.Contract.PendingOwner(&_PartnerRegistry.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_PartnerRegistry *PartnerRegistryCallerSession) PendingOwner() (common.Address, error) {
	return _PartnerRegistry.Contract.PendingOwner(&_PartnerRegistry.CallOpts)
}

// RequireActivePartner is a free data retrieval call binding the contract method 0x5fa72965.
//
// Solidity: function requireActivePartner(address signer) view returns(bytes32 partnerId)
func (_PartnerRegistry *PartnerRegistryCaller) RequireActivePartner(opts *bind.CallOpts, signer common.Address) ([32]byte, error) {
	var out []interface{}
	err := _PartnerRegistry.contract.Call(opts, &out, "requireActivePartner", signer)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RequireActivePartner is a free data retrieval call binding the contract method 0x5fa72965.
//
// Solidity: function requireActivePartner(address signer) view returns(bytes32 partnerId)
func (_PartnerRegistry *PartnerRegistrySession) RequireActivePartner(signer common.Address) ([32]byte, error) {
	return _PartnerRegistry.Contract.RequireActivePartner(&_PartnerRegistry.CallOpts, signer)
}

// RequireActivePartner is a free data retrieval call binding the contract method 0x5fa72965.
//
// Solidity: function requireActivePartner(address signer) view returns(bytes32 partnerId)
func (_PartnerRegistry *PartnerRegistryCallerSession) RequireActivePartner(signer common.Address) ([32]byte, error) {
	return _PartnerRegistry.Contract.RequireActivePartner(&_PartnerRegistry.CallOpts, signer)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_PartnerRegistry *PartnerRegistryTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PartnerRegistry.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_PartnerRegistry *PartnerRegistrySession) AcceptOwnership() (*types.Transaction, error) {
	return _PartnerRegistry.Contract.AcceptOwnership(&_PartnerRegistry.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_PartnerRegistry *PartnerRegistryTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _PartnerRegistry.Contract.AcceptOwnership(&_PartnerRegistry.TransactOpts)
}

// AddPartner is a paid mutator transaction binding the contract method 0x1bab6cf5.
//
// Solidity: function addPartner(bytes32 partnerId, address signer) returns()
func (_PartnerRegistry *PartnerRegistryTransactor) AddPartner(opts *bind.TransactOpts, partnerId [32]byte, signer common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.contract.Transact(opts, "addPartner", partnerId, signer)
}

// AddPartner is a paid mutator transaction binding the contract method 0x1bab6cf5.
//
// Solidity: function addPartner(bytes32 partnerId, address signer) returns()
func (_PartnerRegistry *PartnerRegistrySession) AddPartner(partnerId [32]byte, signer common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.AddPartner(&_PartnerRegistry.TransactOpts, partnerId, signer)
}

// AddPartner is a paid mutator transaction binding the contract method 0x1bab6cf5.
//
// Solidity: function addPartner(bytes32 partnerId, address signer) returns()
func (_PartnerRegistry *PartnerRegistryTransactorSession) AddPartner(partnerId [32]byte, signer common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.AddPartner(&_PartnerRegistry.TransactOpts, partnerId, signer)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_PartnerRegistry *PartnerRegistryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PartnerRegistry.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_PartnerRegistry *PartnerRegistrySession) RenounceOwnership() (*types.Transaction, error) {
	return _PartnerRegistry.Contract.RenounceOwnership(&_PartnerRegistry.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_PartnerRegistry *PartnerRegistryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _PartnerRegistry.Contract.RenounceOwnership(&_PartnerRegistry.TransactOpts)
}

// SetPartnerActive is a paid mutator transaction binding the contract method 0xf9bb4eda.
//
// Solidity: function setPartnerActive(bytes32 partnerId, bool active) returns()
func (_PartnerRegistry *PartnerRegistryTransactor) SetPartnerActive(opts *bind.TransactOpts, partnerId [32]byte, active bool) (*types.Transaction, error) {
	return _PartnerRegistry.contract.Transact(opts, "setPartnerActive", partnerId, active)
}

// SetPartnerActive is a paid mutator transaction binding the contract method 0xf9bb4eda.
//
// Solidity: function setPartnerActive(bytes32 partnerId, bool active) returns()
func (_PartnerRegistry *PartnerRegistrySession) SetPartnerActive(partnerId [32]byte, active bool) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.SetPartnerActive(&_PartnerRegistry.TransactOpts, partnerId, active)
}

// SetPartnerActive is a paid mutator transaction binding the contract method 0xf9bb4eda.
//
// Solidity: function setPartnerActive(bytes32 partnerId, bool active) returns()
func (_PartnerRegistry *PartnerRegistryTransactorSession) SetPartnerActive(partnerId [32]byte, active bool) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.SetPartnerActive(&_PartnerRegistry.TransactOpts, partnerId, active)
}

// SetPartnerSigner is a paid mutator transaction binding the contract method 0x68a2f7f1.
//
// Solidity: function setPartnerSigner(bytes32 partnerId, address signer) returns()
func (_PartnerRegistry *PartnerRegistryTransactor) SetPartnerSigner(opts *bind.TransactOpts, partnerId [32]byte, signer common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.contract.Transact(opts, "setPartnerSigner", partnerId, signer)
}

// SetPartnerSigner is a paid mutator transaction binding the contract method 0x68a2f7f1.
//
// Solidity: function setPartnerSigner(bytes32 partnerId, address signer) returns()
func (_PartnerRegistry *PartnerRegistrySession) SetPartnerSigner(partnerId [32]byte, signer common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.SetPartnerSigner(&_PartnerRegistry.TransactOpts, partnerId, signer)
}

// SetPartnerSigner is a paid mutator transaction binding the contract method 0x68a2f7f1.
//
// Solidity: function setPartnerSigner(bytes32 partnerId, address signer) returns()
func (_PartnerRegistry *PartnerRegistryTransactorSession) SetPartnerSigner(partnerId [32]byte, signer common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.SetPartnerSigner(&_PartnerRegistry.TransactOpts, partnerId, signer)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PartnerRegistry *PartnerRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PartnerRegistry *PartnerRegistrySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.TransferOwnership(&_PartnerRegistry.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PartnerRegistry *PartnerRegistryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PartnerRegistry.Contract.TransferOwnership(&_PartnerRegistry.TransactOpts, newOwner)
}

// PartnerRegistryOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the PartnerRegistry contract.
type PartnerRegistryOwnershipTransferStartedIterator struct {
	Event *PartnerRegistryOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *PartnerRegistryOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PartnerRegistryOwnershipTransferStarted)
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
		it.Event = new(PartnerRegistryOwnershipTransferStarted)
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
func (it *PartnerRegistryOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PartnerRegistryOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PartnerRegistryOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the PartnerRegistry contract.
type PartnerRegistryOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_PartnerRegistry *PartnerRegistryFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PartnerRegistryOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryOwnershipTransferStartedIterator{contract: _PartnerRegistry.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_PartnerRegistry *PartnerRegistryFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *PartnerRegistryOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PartnerRegistryOwnershipTransferStarted)
				if err := _PartnerRegistry.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_PartnerRegistry *PartnerRegistryFilterer) ParseOwnershipTransferStarted(log types.Log) (*PartnerRegistryOwnershipTransferStarted, error) {
	event := new(PartnerRegistryOwnershipTransferStarted)
	if err := _PartnerRegistry.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PartnerRegistryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the PartnerRegistry contract.
type PartnerRegistryOwnershipTransferredIterator struct {
	Event *PartnerRegistryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *PartnerRegistryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PartnerRegistryOwnershipTransferred)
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
		it.Event = new(PartnerRegistryOwnershipTransferred)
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
func (it *PartnerRegistryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PartnerRegistryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PartnerRegistryOwnershipTransferred represents a OwnershipTransferred event raised by the PartnerRegistry contract.
type PartnerRegistryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PartnerRegistry *PartnerRegistryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PartnerRegistryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryOwnershipTransferredIterator{contract: _PartnerRegistry.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PartnerRegistry *PartnerRegistryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PartnerRegistryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PartnerRegistryOwnershipTransferred)
				if err := _PartnerRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PartnerRegistry *PartnerRegistryFilterer) ParseOwnershipTransferred(log types.Log) (*PartnerRegistryOwnershipTransferred, error) {
	event := new(PartnerRegistryOwnershipTransferred)
	if err := _PartnerRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PartnerRegistryPartnerAddedIterator is returned from FilterPartnerAdded and is used to iterate over the raw logs and unpacked data for PartnerAdded events raised by the PartnerRegistry contract.
type PartnerRegistryPartnerAddedIterator struct {
	Event *PartnerRegistryPartnerAdded // Event containing the contract specifics and raw log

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
func (it *PartnerRegistryPartnerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PartnerRegistryPartnerAdded)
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
		it.Event = new(PartnerRegistryPartnerAdded)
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
func (it *PartnerRegistryPartnerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PartnerRegistryPartnerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PartnerRegistryPartnerAdded represents a PartnerAdded event raised by the PartnerRegistry contract.
type PartnerRegistryPartnerAdded struct {
	PartnerId [32]byte
	Signer    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPartnerAdded is a free log retrieval operation binding the contract event 0xbd752c7f62cb9ff3e14eecf7c07893b4464406fde0e2b8fca7e71ac6b373886b.
//
// Solidity: event PartnerAdded(bytes32 indexed partnerId, address indexed signer)
func (_PartnerRegistry *PartnerRegistryFilterer) FilterPartnerAdded(opts *bind.FilterOpts, partnerId [][32]byte, signer []common.Address) (*PartnerRegistryPartnerAddedIterator, error) {

	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.FilterLogs(opts, "PartnerAdded", partnerIdRule, signerRule)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryPartnerAddedIterator{contract: _PartnerRegistry.contract, event: "PartnerAdded", logs: logs, sub: sub}, nil
}

// WatchPartnerAdded is a free log subscription operation binding the contract event 0xbd752c7f62cb9ff3e14eecf7c07893b4464406fde0e2b8fca7e71ac6b373886b.
//
// Solidity: event PartnerAdded(bytes32 indexed partnerId, address indexed signer)
func (_PartnerRegistry *PartnerRegistryFilterer) WatchPartnerAdded(opts *bind.WatchOpts, sink chan<- *PartnerRegistryPartnerAdded, partnerId [][32]byte, signer []common.Address) (event.Subscription, error) {

	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.WatchLogs(opts, "PartnerAdded", partnerIdRule, signerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PartnerRegistryPartnerAdded)
				if err := _PartnerRegistry.contract.UnpackLog(event, "PartnerAdded", log); err != nil {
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

// ParsePartnerAdded is a log parse operation binding the contract event 0xbd752c7f62cb9ff3e14eecf7c07893b4464406fde0e2b8fca7e71ac6b373886b.
//
// Solidity: event PartnerAdded(bytes32 indexed partnerId, address indexed signer)
func (_PartnerRegistry *PartnerRegistryFilterer) ParsePartnerAdded(log types.Log) (*PartnerRegistryPartnerAdded, error) {
	event := new(PartnerRegistryPartnerAdded)
	if err := _PartnerRegistry.contract.UnpackLog(event, "PartnerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PartnerRegistryPartnerSignerChangedIterator is returned from FilterPartnerSignerChanged and is used to iterate over the raw logs and unpacked data for PartnerSignerChanged events raised by the PartnerRegistry contract.
type PartnerRegistryPartnerSignerChangedIterator struct {
	Event *PartnerRegistryPartnerSignerChanged // Event containing the contract specifics and raw log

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
func (it *PartnerRegistryPartnerSignerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PartnerRegistryPartnerSignerChanged)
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
		it.Event = new(PartnerRegistryPartnerSignerChanged)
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
func (it *PartnerRegistryPartnerSignerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PartnerRegistryPartnerSignerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PartnerRegistryPartnerSignerChanged represents a PartnerSignerChanged event raised by the PartnerRegistry contract.
type PartnerRegistryPartnerSignerChanged struct {
	PartnerId [32]byte
	OldSigner common.Address
	NewSigner common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPartnerSignerChanged is a free log retrieval operation binding the contract event 0x48d356c79b24768dd1b7003f965f0d3758e134cf1c046d0fc8361df9593e614f.
//
// Solidity: event PartnerSignerChanged(bytes32 indexed partnerId, address indexed oldSigner, address indexed newSigner)
func (_PartnerRegistry *PartnerRegistryFilterer) FilterPartnerSignerChanged(opts *bind.FilterOpts, partnerId [][32]byte, oldSigner []common.Address, newSigner []common.Address) (*PartnerRegistryPartnerSignerChangedIterator, error) {

	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}
	var oldSignerRule []interface{}
	for _, oldSignerItem := range oldSigner {
		oldSignerRule = append(oldSignerRule, oldSignerItem)
	}
	var newSignerRule []interface{}
	for _, newSignerItem := range newSigner {
		newSignerRule = append(newSignerRule, newSignerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.FilterLogs(opts, "PartnerSignerChanged", partnerIdRule, oldSignerRule, newSignerRule)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryPartnerSignerChangedIterator{contract: _PartnerRegistry.contract, event: "PartnerSignerChanged", logs: logs, sub: sub}, nil
}

// WatchPartnerSignerChanged is a free log subscription operation binding the contract event 0x48d356c79b24768dd1b7003f965f0d3758e134cf1c046d0fc8361df9593e614f.
//
// Solidity: event PartnerSignerChanged(bytes32 indexed partnerId, address indexed oldSigner, address indexed newSigner)
func (_PartnerRegistry *PartnerRegistryFilterer) WatchPartnerSignerChanged(opts *bind.WatchOpts, sink chan<- *PartnerRegistryPartnerSignerChanged, partnerId [][32]byte, oldSigner []common.Address, newSigner []common.Address) (event.Subscription, error) {

	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}
	var oldSignerRule []interface{}
	for _, oldSignerItem := range oldSigner {
		oldSignerRule = append(oldSignerRule, oldSignerItem)
	}
	var newSignerRule []interface{}
	for _, newSignerItem := range newSigner {
		newSignerRule = append(newSignerRule, newSignerItem)
	}

	logs, sub, err := _PartnerRegistry.contract.WatchLogs(opts, "PartnerSignerChanged", partnerIdRule, oldSignerRule, newSignerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PartnerRegistryPartnerSignerChanged)
				if err := _PartnerRegistry.contract.UnpackLog(event, "PartnerSignerChanged", log); err != nil {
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

// ParsePartnerSignerChanged is a log parse operation binding the contract event 0x48d356c79b24768dd1b7003f965f0d3758e134cf1c046d0fc8361df9593e614f.
//
// Solidity: event PartnerSignerChanged(bytes32 indexed partnerId, address indexed oldSigner, address indexed newSigner)
func (_PartnerRegistry *PartnerRegistryFilterer) ParsePartnerSignerChanged(log types.Log) (*PartnerRegistryPartnerSignerChanged, error) {
	event := new(PartnerRegistryPartnerSignerChanged)
	if err := _PartnerRegistry.contract.UnpackLog(event, "PartnerSignerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PartnerRegistryPartnerStatusChangedIterator is returned from FilterPartnerStatusChanged and is used to iterate over the raw logs and unpacked data for PartnerStatusChanged events raised by the PartnerRegistry contract.
type PartnerRegistryPartnerStatusChangedIterator struct {
	Event *PartnerRegistryPartnerStatusChanged // Event containing the contract specifics and raw log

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
func (it *PartnerRegistryPartnerStatusChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PartnerRegistryPartnerStatusChanged)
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
		it.Event = new(PartnerRegistryPartnerStatusChanged)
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
func (it *PartnerRegistryPartnerStatusChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PartnerRegistryPartnerStatusChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PartnerRegistryPartnerStatusChanged represents a PartnerStatusChanged event raised by the PartnerRegistry contract.
type PartnerRegistryPartnerStatusChanged struct {
	PartnerId [32]byte
	Active    bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPartnerStatusChanged is a free log retrieval operation binding the contract event 0xd520b37f0d9d8846f887ab5e651fa2adac9bc974c48a57567acf6623f9ac2e85.
//
// Solidity: event PartnerStatusChanged(bytes32 indexed partnerId, bool active)
func (_PartnerRegistry *PartnerRegistryFilterer) FilterPartnerStatusChanged(opts *bind.FilterOpts, partnerId [][32]byte) (*PartnerRegistryPartnerStatusChangedIterator, error) {

	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}

	logs, sub, err := _PartnerRegistry.contract.FilterLogs(opts, "PartnerStatusChanged", partnerIdRule)
	if err != nil {
		return nil, err
	}
	return &PartnerRegistryPartnerStatusChangedIterator{contract: _PartnerRegistry.contract, event: "PartnerStatusChanged", logs: logs, sub: sub}, nil
}

// WatchPartnerStatusChanged is a free log subscription operation binding the contract event 0xd520b37f0d9d8846f887ab5e651fa2adac9bc974c48a57567acf6623f9ac2e85.
//
// Solidity: event PartnerStatusChanged(bytes32 indexed partnerId, bool active)
func (_PartnerRegistry *PartnerRegistryFilterer) WatchPartnerStatusChanged(opts *bind.WatchOpts, sink chan<- *PartnerRegistryPartnerStatusChanged, partnerId [][32]byte) (event.Subscription, error) {

	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}

	logs, sub, err := _PartnerRegistry.contract.WatchLogs(opts, "PartnerStatusChanged", partnerIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PartnerRegistryPartnerStatusChanged)
				if err := _PartnerRegistry.contract.UnpackLog(event, "PartnerStatusChanged", log); err != nil {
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

// ParsePartnerStatusChanged is a log parse operation binding the contract event 0xd520b37f0d9d8846f887ab5e651fa2adac9bc974c48a57567acf6623f9ac2e85.
//
// Solidity: event PartnerStatusChanged(bytes32 indexed partnerId, bool active)
func (_PartnerRegistry *PartnerRegistryFilterer) ParsePartnerStatusChanged(log types.Log) (*PartnerRegistryPartnerStatusChanged, error) {
	event := new(PartnerRegistryPartnerStatusChanged)
	if err := _PartnerRegistry.contract.UnpackLog(event, "PartnerStatusChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
