# LoyaltyHub Server Guide

This service implements a shared loyalty program for independent businesses. A client earns LT from one partner and can redeem them at another. Values are positive whole numbers, and `1 LT = 1 RUB` of discount value.

The default runtime uses the Solidity contracts through Ethereum JSON-RPC. Local development uses Anvil. A persistent PostgreSQL blockchain mock remains available as a fallback.

## Implemented features

- client and partner registration and login;
- `client`, `partner`, and `admin` roles with 24-hour JWT access tokens;
- administrator-controlled partner activation and bonus percentages;
- idempotent purchases, asynchronous LT minting, and unique partner `external_id` values;
- atomic LT reservation while a redemption waits for a partner decision;
- partner confirmation or rejection and asynchronous LT burning;
- on-chain balances, total supply, issuer allocations, and direct partner debts;
- durable PostgreSQL transaction jobs and bounded retries;
- AES-256-GCM encryption for custodial client and partner private keys;
- startup validation of chain ID, contract bytecode, contract links, and registry ownership;
- OpenAPI, Swagger UI, health checks, Docker Compose, and Caddy HTTPS deployment.

Escrow, LT transfers between clients, cash withdrawal, email verification, and password recovery are outside this MVP.

## Local startup

Requirements: Docker and Docker Compose.

```sh
cp .env.example .env
docker compose up --build -d
docker compose ps
```

Endpoints:

- Swagger UI: <http://localhost:8080/docs/>
- OpenAPI document: <http://localhost:8080/openapi.yaml>
- readiness: <http://localhost:8080/readyz>
- Ethereum JSON-RPC: <http://localhost:8545>

The initial administrator is created from `ADMIN_EMAIL`, `ADMIN_PASSWORD`, and `ADMIN_NAME` in `.env`. Replace all development credentials before exposing the service outside localhost.

Useful commands:

```sh
docker compose logs -f api chain  # follow API and Ethereum logs
docker compose restart api        # restart the API without deleting data
docker compose down               # stop and preserve PostgreSQL and chain state
docker compose down -v            # permanently remove local data and chain state
```

The `deploy` container is expected to finish with exit code `0`. It is a one-shot job, not a long-running service.

## Swagger demonstration

Swagger keeps the currently authorized JWT. For an OpenAPI bearer scheme, paste only the `access_token`; Swagger adds the `Bearer` prefix.

1. Call `POST /api/v1/auth/register/client`.
2. Call `POST /api/v1/auth/register/partner` twice to create an issuing partner and a redeeming partner.
3. Log in with the administrator through `POST /api/v1/auth/login`.
4. Call `GET /api/v1/admin/partners`, copy both partner IDs, and activate each with `PATCH /api/v1/admin/partners/{id}` and `{"status":"active","bonus_percent":10}`.
5. Log in as the issuing partner and call `POST /api/v1/partner/purchases` with a unique `external_id`, the client email, and `amount_rub: 1000`.
6. Poll `GET /api/v1/partner/purchases` until the purchase is `confirmed`. The client receives 100 LT at a 10% rate.
7. Log in as the client, call `GET /api/v1/client/wallet`, and create a 40 LT request through `POST /api/v1/client/redemptions` using the second partner ID.
8. The wallet should show `balance: 100`, `reserved: 40`, and `available: 60` while the request is waiting.
9. Log in as the second partner, find the request through `GET /api/v1/partner/redemptions`, and call `POST /api/v1/partner/redemptions/{id}/confirm`.
10. Poll the client wallet until it shows `balance: 60`, `reserved: 0`, and `total_supply: 60`.
11. Call `GET /api/v1/partner/settlements`. The issuing partner has an outgoing 40 RUB debt and the redeeming partner has an incoming 40 RUB debt.

To test rejection, create another redemption and call the `/reject` endpoint. The reservation must be released without an on-chain transaction.

## Configuration

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | PostgreSQL DSN; Compose creates it automatically |
| `JWT_SECRET` | JWT HMAC secret, at least 32 characters |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ADMIN_NAME` | initial administrator credentials |
| `HTTP_ADDR` | API listen address, default `:8080` |
| `BLOCKCHAIN_MODE` | `ethereum` by default or fallback `mock` |
| `ETHEREUM_DEPLOYMENT_FILE` | local deployment manifest; `/chain/local.json` in Compose |
| `ETHEREUM_RPC_URL` | external JSON-RPC endpoint for production |
| `ETHEREUM_CHAIN_ID` | expected production chain ID |
| `PARTNER_REGISTRY_ADDRESS` | deployed `PartnerRegistry` address |
| `LOYALTY_PROGRAM_ADDRESS` | deployed `LoyaltyProgram` address |
| `LOYALTY_TOKEN_ADDRESS` | deployed `LoyaltyToken` address |
| `BLOCKCHAIN_ADMIN_PRIVATE_KEY` | private key of the `PartnerRegistry` owner |
| `BLOCKCHAIN_KEY_ENCRYPTION_KEY` | 32-byte AES master key encoded as 64 hex characters or base64 |
| `MOCK_CONFIRM_DELAY` | confirmation delay used only in mock mode |
| `MOCK_FAIL_ALL` | inject failures for all newly submitted mock transactions |

Ethereum startup validates the configured chain ID, bytecode at all three addresses, `LoyaltyProgram.registry()`, `LoyaltyProgram.token()`, and the `PartnerRegistry` owner. A mismatch stops startup instead of silently using the wrong network.

Client and partner private keys are generated independently and stored only as AES-GCM ciphertext. The encryption key is not stored in PostgreSQL. Losing `BLOCKCHAIN_KEY_ENCRYPTION_KEY` makes all encrypted custodial wallets unrecoverable. For a real commercial deployment, replace this educational vault with KMS, HSM, or an external signer.

## State and status transitions

LT awards are calculated as `floor(amount_rub × bonus_percent / 100)`. A purchase that would award zero LT is rejected.

- purchase: `pending` → `confirmed` or `failed`;
- redemption: `pending_partner` → `pending_blockchain` → `confirmed`;
- alternative redemption outcomes: `rejected` or `failed`.

In Ethereum mode, balances, total supply, partner status, and debts are authoritative on-chain values. PostgreSQL stores the business entities, reservations, encrypted keys, transaction jobs, and a local wallet projection. Wallet reads synchronize the projection with `balanceOf` before returning it.

The operation UUID is converted to a stable `bytes32` contract ID. The contracts reject duplicate IDs across accrual and redemption operations.

## Tests

Unit and HTTP tests do not require PostgreSQL or Ethereum:

```sh
go test ./...
go vet ./...
```

Contract tests compile the Solidity sources, verify the checked-in ABI files, start a temporary Anvil node, and exercise accrual and redemption:

```sh
npm ci
npm test
```

The PostgreSQL integration test requires an explicitly named test database:

```sh
docker run --rm -d --name loyaltyhub-test-db \
  -e POSTGRES_USER=loyaltyhub \
  -e POSTGRES_PASSWORD=test \
  -e POSTGRES_DB=loyaltyhub_test \
  -p 55432:5432 postgres:17-alpine

TEST_DATABASE_URL='postgres://loyaltyhub:test@localhost:55432/loyaltyhub_test?sslmode=disable' \
  go test ./internal/store -run Integration -v

docker stop loyaltyhub-test-db
```

The Ethereum integration test additionally requires a deployed temporary contract set and the `TEST_ETHEREUM_*` variables. It refuses any database URL whose database name does not contain `_test`.

## Ubuntu VPS deployment

The production Compose profile runs the API, PostgreSQL, and Caddy. It intentionally does not run Anvil. Production must use an external Ethereum-compatible RPC endpoint and contracts deployed to that network.

### 1. Prepare DNS and firewall

Point the domain A record to the VPS IPv4 address. Add an AAAA record only when IPv6 is configured. Open only SSH, HTTP, and HTTPS:

```sh
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow 443/udp
sudo ufw enable
```

Do not expose PostgreSQL port `5432` publicly.

### 2. Install Docker

Install Docker Engine and Compose using the official Ubuntu instructions: <https://docs.docker.com/engine/install/ubuntu/>.

```sh
sudo usermod -aG docker "$USER"
```

Log in again and verify `docker version` and `docker compose version`.

### 3. Configure secrets and contracts

Upload the project to `/opt/loyaltyhub`, then create the production environment:

```sh
cd /opt/loyaltyhub
cp .env.prod.example .env.prod
chmod 600 .env.prod
```

Generate independent secrets:

```sh
openssl rand -hex 32    # JWT_SECRET
openssl rand -hex 24    # POSTGRES_PASSWORD
openssl rand -base64 24 # ADMIN_PASSWORD
openssl rand -hex 32    # BLOCKCHAIN_KEY_ENCRYPTION_KEY
```

Set the external RPC URL, expected chain ID, three deployed contract addresses, and the registry owner key. Keep `BLOCKCHAIN_ADMIN_PRIVATE_KEY` in the platform secret store, not in source control.

Back up `BLOCKCHAIN_KEY_ENCRYPTION_KEY` separately from PostgreSQL. Both are required to restore custodial wallets.

### 4. Start and verify

```sh
docker compose --env-file .env.prod -f compose.prod.yaml up -d --build
docker compose --env-file .env.prod -f compose.prod.yaml ps
docker compose --env-file .env.prod -f compose.prod.yaml logs -f api caddy
curl -fsS https://loyalty.example.com/readyz
```

Caddy obtains and renews TLS certificates automatically. Swagger is intentionally public for the educational demonstration, but a real deployment should restrict it through VPN, authentication, or network policy.

### 5. Update and roll back

Create a PostgreSQL backup before each update, retain the previous application image, and then run:

```sh
docker compose --env-file .env.prod -f compose.prod.yaml build api
docker compose --env-file .env.prod -f compose.prod.yaml up -d
curl -fsS https://loyalty.example.com/readyz
```

Migrations are forward-only. Roll back the application image only when the previous version remains compatible with the migrated schema.

### 6. Back up and restore PostgreSQL

```sh
mkdir -p backups && chmod 700 backups
docker compose --env-file .env.prod -f compose.prod.yaml exec -T db \
  pg_dump -U loyaltyhub -d loyaltyhub -Fc > "backups/loyaltyhub-$(date +%F-%H%M).dump"
```

For restoration, stop the API, recreate the target database, restore the dump with `pg_restore`, and then start the API. Restoration overwrites data, so preserve the current database first.

## Scaling note

The educational MVP runs one transaction worker. Before horizontal scaling, claim jobs with `FOR UPDATE SKIP LOCKED` or move the worker into a dedicated process. Ethereum nonce allocation must also be coordinated per signer across instances.
