# LoyaltyHub frontend

LoyaltyHub is a shared loyalty program for independent shops, built as a university project on
topic 17, "Blockchain-Based Loyalty and Reward System". A customer earns LT at one partner and
spends them at another: 1 LT takes 1 RUB off the bill. Every accrual and every spend is a
transaction on a local Ethereum test chain (Anvil, chain ID 31337, no real money), and the contract
records what the partners owe each other. Keys are custodial: the service keeps each customer's
key and signs the redemption when the partner confirms it, so no browser wallet is needed.

This folder holds the web app: the landing, registration and login, the customer dashboard and the
partner dashboard. The contracts and the Go API are in the rest of this repository. The spec is
[docs/specs/001-loyaltyhub-frontend.md](docs/specs/001-loyaltyhub-frontend.md).

## Stack

React 19, React Router 8, Vite 8, TypeScript, `ethers` 6 for read-only chain access, Biome, Vitest.
Fonts are self-hosted through `@fontsource`. The browser talks only to its own origin: `/api` is
proxied to the Go API and `/rpc` to the chain node (by Vite in development, by nginx in the
container).

## Prerequisites

- Node 24 and npm.
- Docker with Compose, for the team stack (PostgreSQL, the Go API, the Anvil chain and the contract
  deploy).
- Windows: the repository root's own `npm ci` (needed only for its contract tests and demo, not for
  Docker) fails in the Anvil package's install script under cmd.exe. Run it with Git Bash as the
  script shell: `npm ci --script-shell "C:\Program Files\Git\usr\bin\bash.exe"`.

## Run the demo from a clean database

1. Start the stack from the repository root. `down -v` deletes all local LoyaltyHub data (database
   and chain); skip it to keep the current data.

   ```sh
   cd ..
   cp .env.example .env            # first time only
   docker compose down -v
   docker compose up --build -d
   ```

   The API answers at http://localhost:8080 (Swagger UI at http://localhost:8080/docs/), the chain
   at http://localhost:8545.

2. Install, seed and start the app:

   ```sh
   cd frontend
   npm ci
   npm run seed -- --env ../.env
   npm run dev
   ```

   Open http://localhost:5173. The seed reads only `ADMIN_EMAIL` and `ADMIN_PASSWORD` from the team
   `.env` and prints no secrets. On a clean database it creates the demo set and prints Mira's
   balance, 40 LT (140 LT earned, 100 LT spent at Larkspur Books). A second run changes nothing.

### Compose service on port 3000

`docker compose up --build -d` at the repository root also builds this folder as the `frontend`
service: the `Dockerfile` builds the app and nginx serves it at http://localhost:3000, proxying
`/api/` to `api:8080` and `/rpc` to `chain:8545` ([deploy/nginx.conf](deploy/nginx.conf)). Seed as
in step 2; `node scripts/seed.mjs --env ../.env` works without `npm ci`.

### Configuration

[.env.example](.env.example) lists the one setting, `VITE_LOYALTY_PROGRAM_ADDRESS`. Leave it unset
after a fresh deploy: the code falls back to the address the team's deploy script gets on a fresh
chain.

## Demo accounts

| Account | Role | Email |
| --- | --- | --- |
| Mira Sokolova | Customer | `mira@demo.loyaltyhub.test` |
| Kettle & Fern (Anton Belov) | Partner, 10% back | `kettle@demo.loyaltyhub.test` |
| Larkspur Books (Olga Rudneva) | Partner, 10% back | `larkspur@demo.loyaltyhub.test` |
| Ninefold Bakery (Pavel Lin) | Partner, 10% back | `ninefold@demo.loyaltyhub.test` |

All four share one password, `demo-pass-2026`: a local test value for these fictional accounts on
the local test chain (`DEMO_PASSWORD` in [scripts/demo-accounts.mjs](scripts/demo-accounts.mjs)),
not a secret. The admin account comes from the team `.env`; admins have no dashboard here and use
the Swagger UI.

## Defense scenario

The session is kept per browser profile, so run the customer and the partner in two windows of
different profiles (or one normal and one private window).

1. Window A: open `/register`, keep Customer, enter a name, an email and a password of at least 8
   characters. The app opens `/dashboard`: 0 LT, the wallet address with the custody note, the three
   partners at 0 LT and an empty history.
2. Window B: log in as Kettle & Fern. In New purchase enter the customer's email and 500 RUB; the
   preview says the customer earns 50 LT. Record purchase: the row shows Writing to chain, then
   Confirmed with a transaction hash.
3. Window A: reload. The balance is 50 LT, and Kettle & Fern's line shows 50 LT.
4. Window A: Spend LT, pick Larkspur Books, enter 30. The dialog shows "30 RUB off at Larkspur
   Books" and the balance left. Request spend: the history row shows Awaiting partner, the balance
   block reserved 30 and available 20.
5. Window B: log out, log in as Larkspur Books. Incoming requests shows one awaiting request.
   Review shows 30 LT, 30 RUB off, the customer's email, Larkspur Books and the request date.
   Confirm: the backend signs the redemption with the customer's custodial key and sends it to the
   chain; the request goes from Writing to chain to Confirmed.
6. Window A: the balance is 20 LT and the history has a −30 LT Confirmed row. Show on that row
   opens the proof panel: "Verified on chain", the block, a `Redeemed` 30 LT event, the
   `AllocationConsumed` events (which partners' LT were spent) and a `DebtIncreased` event for
   Kettle & Fern owing Larkspur Books; the token contract balance matches the API balance.
7. Window B: Settlements shows 30 RUB more to receive and the Kettle & Fern line into Larkspur
   Books, read from the contract.

A rejected spend works the same way: request 5 LT at Ninefold Bakery, reject it as Ninefold Bakery
(the app asks twice), and the customer's reserved and available LT return to their earlier values.

## Project layout

```
src/
  api/          typed API client, error body parsing
  auth/         session storage, route guards
  chain/        read-only chain access: proof panel data, LT by issuer, debts between partners
  components/   header, footer, dialogs, proof panel, transit map, status badge, states
  domain/       statuses, error messages, bonus maths, formatting, partner colours
  hooks/        useQuery: loading, polling and refetch rules
  pages/        one component per route
  data/         demo partners for the static landing
  theme/        global.css: tokens and shared classes
public/video/   hero clips and the poster frame
scripts/        seed.mjs, demo-accounts.mjs, screens.mjs, check-static.mjs
deploy/         nginx.conf for the container
docs/specs/     the frontend spec
```

## Checks

```sh
npm run check
```

It runs `tsc`, `biome check`, `vitest run`, the app build, the static build and
`scripts/check-static.mjs`. Unit tests sit next to the code as `*.test.ts`.

## Screenshots

```sh
npm run screens                                  # app at http://localhost:5173
npm run screens -- --url http://localhost:3000   # the compose variant
```

Needs the app running, the team stack up and the seed done, plus Chrome or Edge (`--chrome <path>`
otherwise). The script logs in through the API as Mira and Larkspur Books and writes
`docs/screens/{1440,390}-<name>.png` for the landing, register, login, dashboard, business, 404,
spend dialog, confirm dialog and proof panel screens. The confirm dialog needs a request awaiting
Larkspur Books; without one the script skips it with a note. Each screen is checked for horizontal
overflow, visible text under 15px, buttons under 48px, page errors and requests to other hosts; any
of these prints a `WARNING` line and the script exits 1.

## Static landing

```sh
npm run build:static
```

builds `dist-static/`: the landing only, with the demo partners from `src/data/demoPartners.ts`
marked as demo data. Create account and Log in explain that the dashboards run on a local test
network. The build holds no chain code or contract ABI and not the 9.2 MB bookshop clip;
`scripts/check-static.mjs` verifies that. Any static host can serve the folder with a fallback to
`index.html`.

## Known backend race

For the backend developer, at team commit `17b511a`. `GET /client/wallet` and
`POST /client/redemptions` call `SyncWalletBalance` (`internal/store/store.go`, line 330), which
sets the wallet balance to the chain's. If that runs after a spend's burn is mined but before
`ConfirmOperation` subtracts the same amount (line 573), the burn is subtracted twice. When the
spend is more than half the balance, the `wallets` CHECK constraint fails, the confirmation rolls
back, and the worker retries that operation, so later operations stay pending. The window is a few
hundred milliseconds after the partner confirms. The frontend never reads the wallet while a spend
is being written to the chain; the fix belongs in the backend. Details: spec 001, "Risks and open
questions".

## Credits

- Hero clips from Pexels (Pexels licence): [barista at an espresso
  machine](https://www.pexels.com/video/barista-working-on-espresso-machine-6683369/),
  [cashless payment at a café](https://www.pexels.com/video/a-customer-doing-a-cashless-payment-at-a-cafe-6683943/),
  [a desk in a bookshop](https://www.pexels.com/video/a-woman-is-sitting-at-a-desk-in-a-store-4860892/),
  [a baker handing over an order](https://www.pexels.com/video/a-baker-giving-order-to-his-customer-5261362/).
- Fonts: Overpass, Overpass Mono and Public Sans (SIL Open Font License 1.1), via `@fontsource`.
