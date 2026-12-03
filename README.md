# LoyaltyHub MVP

LoyaltyHub is a shared loyalty program for independent businesses. It combines Solidity contracts, a Go API, PostgreSQL, JWT authentication, and Swagger UI. All values are whole numbers and `1 LT = 1 RUB` of discount value.

The API uses the deployed contracts through Ethereum JSON-RPC by default. Local Docker Compose starts Anvil, deploys `PartnerRegistry`, `LoyaltyProgram`, and `LoyaltyToken`, and then starts the API. A persistent PostgreSQL mock remains available for isolated development and failure testing.

## Quick start

Requirements: Docker and Docker Compose.

```sh
cp .env.example .env
docker compose up --build -d
docker compose ps
```

Local endpoints:

- Swagger UI: <http://localhost:8080/docs/>
- API readiness: <http://localhost:8080/readyz>
- Anvil JSON-RPC: <http://localhost:8545>
- PostgreSQL: `localhost:5432`

Compose starts PostgreSQL, the local Ethereum node, a one-shot contract deployment service, and the API in dependency order. Contract addresses are passed to the API through a shared deployment manifest.

If the Docker volume was previously used in mock mode, reset the demonstration data once before switching to Ethereum:

```sh
docker compose down -v
docker compose up --build -d
```

`docker compose down` preserves PostgreSQL and chain state. `docker compose down -v` permanently removes both local data stores.

## What is Anvil?

Anvil is a local Ethereum node from Foundry. It mines development blocks immediately and provides funded test accounts. It executes the same Solidity bytecode and JSON-RPC calls as an Ethereum-compatible network, but it does not use real money or a public blockchain. Its state is persisted in a Docker volume and restored after a normal restart.

## Business flow

1. A client and two partners register through the API.
2. An administrator activates both partners. The API registers their encrypted custodial signers in `PartnerRegistry`.
3. The first partner records a purchase. The worker submits `LoyaltyProgram.accrue` and waits for a successful receipt.
4. The client requests a redemption at the second partner. LT are reserved in PostgreSQL.
5. The second partner confirms the request. The API creates the EIP-712 authorization, submits `LoyaltyProgram.redeem`, and waits for confirmation.
6. Balances, total supply, issuer allocations, and partner debts are read from the contracts.

The complete Swagger walkthrough, configuration reference, and deployment guide are in [SERVER.md](SERVER.md). Contract methods, signatures, events, and reconciliation rules are documented in [BACKEND.md](BACKEND.md).

## Blockchain modes

The default mode is:

```dotenv
BLOCKCHAIN_MODE=ethereum
```

The fallback mock can be selected without changing application code:

```dotenv
BLOCKCHAIN_MODE=mock
```

Mock mode stores fake transactions, balances, supply, and obligations in PostgreSQL. Ethereum mode treats the contracts as the authoritative source of balances and debts.

## Contract development

Requirements: Node.js 22 or later and npm.

```sh
npm ci
npm test
npm run demo
```

To run the chain and deployment manually instead of through Compose:

```sh
npm run chain
```

In another terminal:

```sh
npm run deploy
```

The default chain ID is `31337`. The deployment script writes addresses and deployment transaction hashes to `deployments/local.json` and reuses a valid existing deployment.

## Tests

```sh
go test ./...
go vet ./...
npm test
docker compose build
```

PostgreSQL and Ethereum integration tests run only when their explicit test environment variables are set. They refuse database URLs whose database name does not contain `_test`.

## Repository layout

```text
cmd/api/                         API process
internal/httpapi/                REST API, JWT middleware, and Swagger
internal/store/                  PostgreSQL repositories and transactions
internal/blockchain/             Ethereum adapter, generated bindings, and mock
internal/keyvault/               AES-256-GCM key encryption
internal/worker/                 asynchronous transaction processing
migrations/                      versioned PostgreSQL schema
contracts/                       Solidity contracts
abi/                             checked-in contract ABI files
scripts/                         contract build, chain, deploy, and demo scripts
test/                            Solidity integration tests
deploy/                          Caddy configuration
```
