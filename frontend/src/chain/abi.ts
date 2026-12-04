// Human-readable fragments of the team's contracts, only what the app reads. Signatures and indexed
// flags match abi/LoyaltyProgram.json and abi/LoyaltyToken.json of the team repo (commit 17b511a).

export const PROGRAM_ABI = [
  "event Accrued(bytes32 indexed operationId, address indexed customer, bytes32 indexed issuingPartnerId, uint256 purchaseAmountKopecks, uint256 amount)",
  "event Redeemed(bytes32 indexed operationId, address indexed customer, bytes32 indexed redeemingPartnerId, uint256 amount)",
  "event AllocationConsumed(bytes32 indexed operationId, bytes32 indexed issuerId, uint256 amount)",
  "event DebtIncreased(bytes32 indexed operationId, bytes32 indexed debtorId, bytes32 indexed creditorId, uint256 amount, uint256 resultingDebt)",
  "function balanceByIssuer(address customer, bytes32 issuerId) view returns (uint256)",
  "function debt(bytes32 debtorId, bytes32 creditorId) view returns (uint256)",
  "function token() view returns (address)",
] as const;

export const TOKEN_ABI = [
  "event Transfer(address indexed from, address indexed to, uint256 value)",
  "function balanceOf(address account) view returns (uint256)",
] as const;
