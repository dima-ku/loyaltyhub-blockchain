// SPDX-License-Identifier: UNLICENSED
pragma solidity 0.8.39;

import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {SignatureChecker} from "@openzeppelin/contracts/utils/cryptography/SignatureChecker.sol";
import {PartnerRegistry} from "./PartnerRegistry.sol";
import {LoyaltyToken} from "./LoyaltyToken.sol";

contract LoyaltyProgram is EIP712 {
    enum OperationKind { None, Accrual, Redemption }

    struct Operation {
        OperationKind kind;
        address customer;
        bytes32 partnerId;
        uint256 amount;
        uint256 purchaseAmountKopecks;
    }

    struct Allocation {
        bytes32 issuerId;
        uint256 amount;
    }

    struct Redemption {
        bytes32 operationId;
        address customer;
        bytes32 redeemingPartnerId;
        uint256 amount;
        uint256 deadline;
        Allocation[] allocations;
    }

    uint256 public constant MAX_ALLOCATIONS = 32;
    bytes32 private constant ALLOCATION_TYPEHASH = keccak256("Allocation(bytes32 issuerId,uint256 amount)");
    bytes32 private constant REDEMPTION_TYPEHASH = keccak256(
        "Redemption(bytes32 operationId,address customer,bytes32 redeemingPartnerId,uint256 amount,uint256 deadline,Allocation[] allocations)Allocation(bytes32 issuerId,uint256 amount)"
    );

    PartnerRegistry public immutable registry;
    LoyaltyToken public immutable token;

    mapping(bytes32 operationId => Operation operation) public operations;
    mapping(address customer => mapping(bytes32 issuerId => uint256 amount)) public balanceByIssuer;
    mapping(bytes32 debtorId => mapping(bytes32 creditorId => uint256 amount)) public debt;

    error InvalidRegistry();
    error InvalidOperationId();
    error DuplicateOperation(bytes32 operationId);
    error InvalidCustomer();
    error InvalidAmount();
    error InvalidPurchaseAmount();
    error WrongRedeemingPartner(bytes32 partnerId);
    error AuthorizationExpired(uint256 deadline);
    error InvalidCustomerSignature();
    error InvalidAllocationCount(uint256 count);
    error InvalidAllocationOrder();
    error AllocationTotalMismatch();
    error InsufficientBalance(uint256 balance, uint256 required);
    error InsufficientIssuerBalance(bytes32 issuerId, uint256 balance, uint256 required);

    event Accrued(
        bytes32 indexed operationId,
        address indexed customer,
        bytes32 indexed issuingPartnerId,
        uint256 purchaseAmountKopecks,
        uint256 amount
    );
    event Redeemed(
        bytes32 indexed operationId,
        address indexed customer,
        bytes32 indexed redeemingPartnerId,
        uint256 amount
    );
    event AllocationConsumed(bytes32 indexed operationId, bytes32 indexed issuerId, uint256 amount);
    event DebtIncreased(
        bytes32 indexed operationId,
        bytes32 indexed debtorId,
        bytes32 indexed creditorId,
        uint256 amount,
        uint256 resultingDebt
    );

    constructor(PartnerRegistry registry_) EIP712("LoyaltyHub", "1") {
        if (address(registry_).code.length == 0) revert InvalidRegistry();
        registry = registry_;
        token = new LoyaltyToken();
    }

    function accrue(
        bytes32 operationId,
        address customer,
        uint256 purchaseAmountKopecks,
        uint256 amount
    ) external {
        bytes32 issuerId = registry.requireActivePartner(msg.sender);
        _validateOperation(operationId, customer, amount);
        if (purchaseAmountKopecks == 0) revert InvalidPurchaseAmount();

        operations[operationId] = Operation(OperationKind.Accrual, customer, issuerId, amount, purchaseAmountKopecks);
        balanceByIssuer[customer][issuerId] += amount;
        token.mint(customer, amount);

        emit Accrued(operationId, customer, issuerId, purchaseAmountKopecks, amount);
    }

    function redeem(Redemption calldata redemption, bytes calldata customerSignature) external {
        bytes32 partnerId = registry.requireActivePartner(msg.sender);
        if (partnerId != redemption.redeemingPartnerId) revert WrongRedeemingPartner(partnerId);
        _validateOperation(redemption.operationId, redemption.customer, redemption.amount);
        if (block.timestamp > redemption.deadline) revert AuthorizationExpired(redemption.deadline);

        uint256 balance = token.balanceOf(redemption.customer);
        if (redemption.amount > balance) revert InsufficientBalance(balance, redemption.amount);
        bytes32 allocationsHash = _validateAndHashAllocations(redemption);
        bytes32 digest = _hashTypedDataV4(keccak256(abi.encode(
            REDEMPTION_TYPEHASH,
            redemption.operationId,
            redemption.customer,
            partnerId,
            redemption.amount,
            redemption.deadline,
            allocationsHash
        )));
        if (!SignatureChecker.isValidSignatureNow(redemption.customer, digest, customerSignature)) {
            revert InvalidCustomerSignature();
        }

        operations[redemption.operationId] = Operation(
            OperationKind.Redemption, redemption.customer, partnerId, redemption.amount, 0
        );
        _consumeAllocations(redemption, partnerId);
        token.burn(redemption.customer, redemption.amount);

        emit Redeemed(redemption.operationId, redemption.customer, partnerId, redemption.amount);
    }

    function _validateOperation(bytes32 operationId, address customer, uint256 amount) private view {
        if (operationId == bytes32(0)) revert InvalidOperationId();
        if (operations[operationId].kind != OperationKind.None) revert DuplicateOperation(operationId);
        if (customer == address(0)) revert InvalidCustomer();
        if (amount == 0) revert InvalidAmount();
    }

    function _validateAndHashAllocations(Redemption calldata redemption) private pure returns (bytes32) {
        uint256 count = redemption.allocations.length;
        if (count == 0 || count > MAX_ALLOCATIONS) revert InvalidAllocationCount(count);

        bytes32[] memory hashes = new bytes32[](count);
        bytes32 previousIssuer;
        uint256 remaining = redemption.amount;
        for (uint256 i = 0; i < count; ++i) {
            Allocation calldata allocation = redemption.allocations[i];
            if (allocation.issuerId <= previousIssuer) revert InvalidAllocationOrder();
            if (allocation.amount == 0) revert InvalidAmount();
            if (allocation.amount > remaining) revert AllocationTotalMismatch();
            remaining -= allocation.amount;
            previousIssuer = allocation.issuerId;
            hashes[i] = keccak256(abi.encode(ALLOCATION_TYPEHASH, allocation.issuerId, allocation.amount));
        }
        if (remaining != 0) revert AllocationTotalMismatch();
        return keccak256(abi.encodePacked(hashes));
    }

    function _consumeAllocations(Redemption calldata redemption, bytes32 partnerId) private {
        for (uint256 i = 0; i < redemption.allocations.length; ++i) {
            Allocation calldata allocation = redemption.allocations[i];
            bytes32 issuerId = allocation.issuerId;
            uint256 amount = allocation.amount;
            uint256 balance = balanceByIssuer[redemption.customer][issuerId];
            if (amount > balance) revert InsufficientIssuerBalance(issuerId, balance, amount);
            balanceByIssuer[redemption.customer][issuerId] = balance - amount;
            emit AllocationConsumed(redemption.operationId, issuerId, amount);

            if (issuerId != partnerId) {
                uint256 resultingDebt = debt[issuerId][partnerId] + amount;
                debt[issuerId][partnerId] = resultingDebt;
                emit DebtIncreased(redemption.operationId, issuerId, partnerId, amount, resultingDebt);
            }
        }
    }
}
