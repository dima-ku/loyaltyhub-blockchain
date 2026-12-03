# LoyaltyHub Go backend integration

## Deployment and connection

Start a local Anvil node and run `npm run deploy`. The deployment creates `PartnerRegistry`, then `LoyaltyProgram`. The program creates `LoyaltyToken` and is the only address authorized to mint and burn LT. The partner registry starts empty. `npm run demo` uses a separate Anvil instance with its own state. [Quick start](README.md#quick-start)

The backend reads the RPC endpoint and contract addresses from the generated `deployments/local.json`. This example comes from a fresh Anvil deployment with `LOYALTYHUB_PORT=18546`. The default port is `8545`.

```json
{
  "chainId": 31337,
  "rpcUrl": "http://127.0.0.1:18546",
  "admin": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "contracts": {
    "PartnerRegistry": "0x5FbDB2315678afecb367f032d93F642f64180aa3",
    "LoyaltyProgram": "0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512",
    "LoyaltyToken": "0xCafac3dD18aC6c6e92c921884f9E4176737C052c"
  },
  "deploymentTransactions": {
    "PartnerRegistry": "0xac28f9126e682226c14f81ca5c5a9667c6a161a4b24e5b65153dfd71498e2c73",
    "LoyaltyProgram": "0x5ddf0e082ebfde3c7ac383730e3953be3c2c1b3bd7823122481c41ed8db3cf2f"
  }
}
```

On startup, connect with `ethclient.DialContext` and compare `client.ChainID(ctx)` with `chainId` in the manifest. Validate all three addresses and use `CodeAt` to check that each contains deployed code. Verify that `LoyaltyProgram.registry()`, `LoyaltyProgram.token()`, and `LoyaltyToken.program()` point to the corresponding contracts in the manifest. For both deployment hashes, fetch a successful transaction receipt with the expected `contractAddress` and a canonical `blockHash`. Start indexing at the registry deployment block.

Restarting Anvil creates a new chain history. A fresh deployment can reuse the same chain ID and contract addresses because the deployer and its nonces can repeat. Verify chain history before reusing balances, processed operations, or the event cursor. After a reset, redeploy, use separate local storage for the new history, and reset the relevant indexed data and signed transaction queue. Store the environment ID with the cursor, block number, and block hash. Keep client signatures and signed transactions scoped to their original instance, since they may be replayable if the domain parameters match. Use test keys and customer data in the test network.

## ABI and Go bindings

`npm run build` compiles the contracts and updates the ABI files. `npm run abi:check` verifies that the checked-in ABIs match the current contracts. Use these files with `abi.JSON` or to generate typed bindings. The integration was tested with the generator and Go module from `go-ethereum v1.16.9`. [PartnerRegistry ABI](abi/PartnerRegistry.json), [LoyaltyProgram ABI](abi/LoyaltyProgram.json), [LoyaltyToken ABI](abi/LoyaltyToken.json)

Run the following commands from the repository root. You can point the output at the bindings package in your Go project. Pin `github.com/ethereum/go-ethereum v1.16.9` in your Go module.

```sh
mkdir -p ./bindings
for contract in PartnerRegistry LoyaltyProgram LoyaltyToken; do
  go run github.com/ethereum/go-ethereum/cmd/abigen@v1.16.9 \
    --v2 --abi "./abi/$contract.json" --pkg bindings --type "$contract" \
    --out "./bindings/$contract.go"
done
```

In inputs and outputs outside the ABI, use `0x` followed by 40 hex digits for addresses and 64 hex digits for `bytes32`. The Go types for `address`, `bytes32`, and `uint256` are `common.Address`, `[32]byte`, and `*big.Int` respectively. Validate the length before converting. Encode `uint256` values as decimal strings in JSON to preserve precision. LT uses whole units and `decimals() = 0`. The purchase price, `purchaseAmountKopecks`, is a positive integer in kopecks. Express awards and discounts in whole LT. Each LT is worth a discount of 1 RUB.

Each partner has a stable, nonzero `partnerId`. The nonzero `operationId` must be unique across all partners and both operation kinds. Generate and store it with the operation before submitting the transaction. For example, compute the `keccak256` hash of a string that includes the system ID, namespace, operation kind, and unique business ID. Reuse the saved ID for repeat requests for the same business operation. Partner receipt numbers can repeat, so include additional data when deriving the global key.

## Methods

### PartnerRegistry

| Method | Caller | Result |
| --- | --- | --- |
| `addPartner(bytes32 partnerId, address signer)` | Admin | Registers an active partner. The ID and current signer address must be unique. |
| `setPartnerActive(bytes32 partnerId, bool active)` | Admin | Suspends or resumes the partner's ability to award and accept LT. Customers can still redeem LT already issued by this partner at another active partner. |
| `setPartnerSigner(bytes32 partnerId, address signer)` | Admin | Changes the transaction sender and preserves the partner ID, debts, and balances by issuer. |
| `partners(bytes32 partnerId)` | Read | Returns `signer` and `active`. A zero address indicates an unknown ID. |
| `partnerIdBySigner(address signer)` | Read | Returns the ID associated with the current signer address. A zero ID indicates an unregistered signer. Check whether the partner is active separately. |
| `requireActivePartner(address signer)` | Read | Returns the active partner's ID or reverts. |
| `owner()`, `pendingOwner()`, `transferOwnership(address)`, `acceptOwnership()` | Read or administer | Read the current and pending owner addresses or transfer ownership in two steps. |

### LoyaltyProgram and LoyaltyToken

| Contract and method | Result |
| --- | --- |
| `LoyaltyProgram.accrue(bytes32 operationId, address customer, uint256 purchaseAmountKopecks, uint256 amount)` | An active partner records a purchase, mints `amount` LT for the customer, and adds it to the customer's balance for that issuer. |
| `LoyaltyProgram.redeem(Redemption redemption, bytes customerSignature)` | An active partner confirms redemption by submitting the customer's signed authorization. A successful transaction debits the balances by issuer, burns the total LT, and increases the corresponding debts. |
| `LoyaltyProgram.operations(bytes32 operationId)` | Returns `kind, customer, partnerId, amount, purchaseAmountKopecks`. A kind of `0` means missing, `1` means accrual, and `2` means redemption. Redemptions have `purchaseAmountKopecks = 0`. |
| `LoyaltyProgram.balanceByIssuer(address customer, bytes32 issuerId)` | Returns the customer's remaining LT from the given issuer. |
| `LoyaltyProgram.debt(bytes32 debtorId, bytes32 creditorId)` | Returns the gross cumulative amount the issuer owes the redeeming partner in whole rubles. The contract tracks the reverse direction separately. Identical IDs return zero. |
| `LoyaltyProgram.MAX_ALLOCATIONS()` | Returns the maximum number of issuers per redemption, currently 32. |
| `LoyaltyProgram.registry()`, `token()`, `eip712Domain()` | Return the related contract addresses and the signature domain parameters. |
| `LoyaltyToken.balanceOf(address customer)`, `totalSupply()` | Return the customer's current balance and the total LT supply. |
| `LoyaltyToken.name()`, `symbol()`, `decimals()`, `program()` | Return `Loyalty Token`, `LT`, `0`, and the controlling program's address. |

LT's `transfer`, `transferFrom`, and `approve` methods revert with `NonTransferable`. `allowance` returns 0. Only the program can call `mint` and `burn` directly. During redemption, balance changes, token burning, and debt updates are atomic.

## Accrual and redemption confirmation

1. For accrual, authenticate the partner, verify their authorization for the partner ID, and resolve the active partner's current signer. Validate the sale and calculate the LT award off-chain according to the program rules. Sign the `accrue` transaction with the partner's key. The contract accepts the purchase price and LT amount reported by the partner. The partner attests to the sale and handles fiat settlement off-chain.
2. To prepare redemption, check the customer's total balance and `balanceByIssuer`. Build the issuer list from indexed accrual events and reconcile balances against the same block. Use a consistent selection rule, such as sorting by ID and taking available balances until they cover the amount. Before signing, sort the selected entries by the 32 bytes of `issuerId` in ascending order. The array must contain 1 to 32 unique, nonzero IDs. Each amount must be positive and the sum must equal `amount`. If the selection exceeds 32 entries, choose a different set of issuers within the limit or prepare separate operations with separate customer authorizations. Other transactions may change balances after the check.
3. Give the customer the exact EIP-712 payload and display the discount, redeeming partner, and expiration time. The customer signs the structure with their wallet. Use the signature once for its corresponding operation. Keep the signed message off-chain until the partner confirms the purchase.
4. After the redeeming partner confirms the purchase, validate the JWT and their authorization for `redeemingPartnerId`. Compare the signed message with the stored request, check its deadline, and verify the current signer in the registry. Send the `redeem` transaction from the redeeming partner's current Ethereum signer. The Go service validates the JWT. The contract validates the sender and the customer's authorization. Keep admin, partner, and customer wallet keys separate. The transaction sender pays the fee. The customer can sign the message without ETH.

## EIP-712 signatures

Preserve the field order and case. The domain uses `name = "LoyaltyHub"`, `version = "1"`, the actual `chainId`, and the `LoyaltyProgram` address as `verifyingContract`. Express `deadline` in Unix seconds. The contract accepts redemptions while `block.timestamp <= deadline`. On the local network, you can calculate the deadline from the latest block timestamp. The signature covers every field and array element.

```text
EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)
Allocation(bytes32 issuerId,uint256 amount)
Redemption(bytes32 operationId,address customer,bytes32 redeemingPartnerId,uint256 amount,uint256 deadline,Allocation[] allocations)Allocation(bytes32 issuerId,uint256 amount)
```

Set `primaryType` to `Redemption`. The following `message` authorizes a discount of 12 RUB using 7 LT from one issuer and 5 LT from another.

```json
{
  "operationId": "0x0000000000000000000000000000000000000000000000000000000000000010",
  "customer": "0x15d34AAf54267DB7D7c367839AAf71A00a2C6A65",
  "redeemingPartnerId": "0x0000000000000000000000000000000000000000000000000000000000000002",
  "amount": "12",
  "deadline": "1800000600",
  "allocations": [
    {"issuerId": "0x0000000000000000000000000000000000000000000000000000000000000001", "amount": "7"},
    {"issuerId": "0x0000000000000000000000000000000000000000000000000000000000000002", "amount": "5"}
  ]
}
```

To hash the payload in Go, use `apitypes.TypedDataAndHash` from `github.com/ethereum/go-ethereum/signer/core/apitypes`. The snippet uses `chainID` as a `*big.Int`, `programAddress` and `customerAddress` as `common.Address` values, and the message's `operationID`, `partnerID`, and `issuerID` as `common.Hash` values. In this example, `issuerID` is the first issuer, contributing 7 LT. `partnerID` is both the redeeming partner and the second issuer, contributing 5 LT. Load `deadline` as a `*big.Int` from the saved request and preserve the stored order of `allocations` when hashing. Import `github.com/ethereum/go-ethereum/common/math` for the chain ID type in the domain.

```go
typedData := apitypes.TypedData{
    Types: apitypes.Types{
        "EIP712Domain": {
            {Name: "name", Type: "string"},
            {Name: "version", Type: "string"},
            {Name: "chainId", Type: "uint256"},
            {Name: "verifyingContract", Type: "address"},
        },
        "Redemption": {
            {Name: "operationId", Type: "bytes32"},
            {Name: "customer", Type: "address"},
            {Name: "redeemingPartnerId", Type: "bytes32"},
            {Name: "amount", Type: "uint256"},
            {Name: "deadline", Type: "uint256"},
            {Name: "allocations", Type: "Allocation[]"},
        },
        "Allocation": {
            {Name: "issuerId", Type: "bytes32"},
            {Name: "amount", Type: "uint256"},
        },
    },
    PrimaryType: "Redemption",
    Domain: apitypes.TypedDataDomain{
        Name: "LoyaltyHub", Version: "1",
        ChainId: (*math.HexOrDecimal256)(chainID),
        VerifyingContract: programAddress.Hex(),
    },
    Message: apitypes.TypedDataMessage{
        "operationId": operationID.Hex(),
        "customer": customerAddress.Hex(),
        "redeemingPartnerId": partnerID.Hex(),
        "amount": "12",
        "deadline": deadline.String(),
        "allocations": []any{
            map[string]any{"issuerId": issuerID.Hex(), "amount": "7"},
            map[string]any{"issuerId": partnerID.Hex(), "amount": "5"},
        },
    },
}
digest, _, err := apitypes.TypedDataAndHash(typedData)
```

Use the resulting `digest` to verify authorizations locally and sign test payloads. A customer wallet signs the typed data with its own key, for example through `eth_signTypedData_v4`. You can send the signature as a `0x`-prefixed hex string in an HTTP JSON payload. Pass it to the ABI as `[]byte`. A 65-byte EOA signature uses `r || s || v`. Go's `crypto.Sign(digest, testKey)` returns `v = 0/1`. Convert the last byte to `27/28` for the contract and keep it as returned if the wallet already supplies `27/28`. To recover the public key with `crypto.SigToPub`, use a copy with `v = 0/1`. The contract supports ERC-1271 wallets through `SignatureChecker`. For those wallets, pass the original signature bytes as provided and verify them by simulating `redeem`.

The `redeem` ABI takes the tuple `(bytes32 operationId, address customer, bytes32 redeemingPartnerId, uint256 amount, uint256 deadline, (bytes32 issuerId, uint256 amount)[] allocations)` followed by `bytes customerSignature`. Sign the transaction with the actual chain ID using `bind.NewKeyedTransactor(key, chainID)` from `accounts/abi/bind/v2` or an equivalent external signer.

## Events and reconciliation

| Contract | Event | Fields in order |
| --- | --- | --- |
| Registry | `PartnerAdded` | `partnerId`, `signer` |
| Registry | `PartnerStatusChanged` | `partnerId`, `active` |
| Registry | `PartnerSignerChanged` | `partnerId`, `oldSigner`, `newSigner` |
| Program | `Accrued` | `operationId`, `customer`, `issuingPartnerId`, `purchaseAmountKopecks`, `amount` |
| Program | `Redeemed` | `operationId`, `customer`, `redeemingPartnerId`, `amount` |
| Program | `AllocationConsumed` | `operationId`, `issuerId`, `amount`. The program also emits this when the redeeming partner issued the LT. |
| Program | `DebtIncreased` | `operationId`, `debtorId`, `creditorId`, `amount`, `resultingDebt` |
| Token | `Transfer` | `from`, `to`, `value`. Minting uses the zero address as `from`, and burning uses it as `to`. |

First verify the contract address, event signature, and operation kind. Then compare all fields with the saved request. For `Accrued`, check the customer, issuer, purchase price, and LT amount. For `Redeemed`, check the customer, redeeming partner, amount, and complete set of `AllocationConsumed` events. Each `DebtIncreased` event identifies the debtor and creditor for an allocation between different partners. Use the ABI to decode indexed fields from the log topics and the other fields from the log data. The following JSON shows how your API can return a reconciled result. Take the LT amount and debt increase from the matching events.

```json
{
  "operationId": "0x0000000000000000000000000000000000000000000000000000000000000010",
  "kind": "redemption",
  "status": "confirmed",
  "amountLt": "12",
  "debts": [
    {
      "debtorId": "0x0000000000000000000000000000000000000000000000000000000000000001",
      "creditorId": "0x0000000000000000000000000000000000000000000000000000000000000002",
      "deltaRub": "7"
    }
  ]
}
```

You can also include the confirmed transaction hash and block number in the response. The contract records cumulative debt. Track payments and settlement off-chain. Registry data and events expose addresses, operation IDs, and amounts. Keep the link between each operation and customer data in the Go service.

## Transaction submission and errors

| Go API status | When to use it |
| --- | --- |
| `awaiting_customer` | The redemption is ready for the customer's signature. |
| `awaiting_partner` | The customer has authorized redemption and the partner still needs to confirm the purchase. |
| `pending_chain` | The transaction is ready to submit or has been submitted. This includes a submission timeout with an unknown outcome. |
| `confirmed` | A successful canonical transaction and matching events have been found. |
| `rejected` | The customer or partner declined the request before submission. |
| `failed` | The request failed validation, or final reconciliation found no on-chain operation and no remaining active submission attempt. |

- Before submission, insert the operation into the database with a unique business key and `operationId`. Persist the immutable request parameters, authorization, environment, sender, nonce, and signed transaction hash. If you need to retry delivery, you can store the signed bytes in a protected queue.
- Allocate nonces sequentially for each address and environment, even across multiple backend instances. During recovery, reconcile the database with `PendingNonceAt`, the pending transaction order, and confirmed results. When replacing a stuck transaction with the same nonce, you can adjust the fee while keeping the operation parameters the same. Check the receipts for every hash associated with the attempt.
- Before submitting, simulate the transaction with `eth_call` from the actual sender and estimate gas. Simulation only checks the call against the state it runs on. Move the operation to pending after submission. Confirm it when a canonical receipt has `Status = 1` and matching events for `operationId`. A receipt with `Status = 0` means the transaction reverted all state writes and events.
- Treat a submission or receipt timeout as an unknown outcome. Look up the transaction and receipt by their saved hash, then check `operations(operationId)` and the confirmation events. Keep the original ID and wait to confirm the discount until you establish the outcome. A normal retry can resubmit the same signed bytes. If the recorded operation matches, return the existing result. For redemptions, also check issuer allocations in the events because `operations` omits them. Different recorded values under the same ID indicate a conflict.
- Index canonical logs. Store the block number and hash, the transaction hash, and the log index. If a block hash changes, roll back the indexed state to the last common block and replay the logs. Recheck affected operation statuses. On an isolated Anvil instance, one successful canonical block is usually enough. Account for network resets and snapshot reverts.
- If the transaction has definitively reverted and the operation is absent from the contract, reuse its ID for a retry. Obtain a fresh customer authorization if any redemption field changes or the deadline passes. A previous signature for the same ID may remain valid until its `deadline`. If you already shared that signature with a participant, wait for it to expire before issuing a replacement request with different terms.

Decode Solidity errors using the first four bytes of revert data and the argument types in the ABI. Errors raised during partner checks in `accrue` and `redeem` may come from the registry. The table shows how an HTTP-based Go API can map those errors to responses.

| Error | Go backend response |
| --- | --- |
| `InactivePartnerSigner(address)`, `WrongRedeemingPartner(bytes32)`, `OwnableUnauthorizedAccount(address)`, `OnlyProgram()` | Return HTTP 403 because the sender lacks permission. |
| `InvalidCustomerSignature()`, `AuthorizationExpired(uint256)` | Return HTTP 422 and explain the authorization error or prompt for a fresh signature. |
| `InsufficientBalance(uint256,uint256)`, `InsufficientIssuerBalance(bytes32,uint256,uint256)` | Refresh balances and allocations, stop confirmation of the current request, and return HTTP 409. |
| `DuplicateOperation(bytes32)` | Check the recorded operation. Return the existing result if it matches, or HTTP 409 if the data differs. |
| `InvalidOperationId()`, `InvalidCustomer()`, `InvalidAmount()`, `InvalidPurchaseAmount()`, `InvalidAllocationCount(uint256)`, `InvalidAllocationOrder()`, `AllocationTotalMismatch()` | Return HTTP 422 and identify the invalid input. |
| `UnknownPartner(bytes32)`, `PartnerAlreadyExists(bytes32)`, `SignerAlreadyRegistered(address)`, `InvalidPartnerId()`, `InvalidSigner()` | For admin requests, return HTTP 404 for a missing entry, 409 for a conflict, or 422 for invalid input. |
| `NonTransferable()` | Return HTTP 422 because LT does not support the requested action. |

A receipt with `Status = 0` may omit the revert reason. Use simulation results to help diagnose the failure and account for any state changes since execution. Keep connection and RPC diagnostics separate from the business outcome.
