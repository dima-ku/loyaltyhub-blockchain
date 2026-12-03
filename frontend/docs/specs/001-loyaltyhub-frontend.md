# 001 — LoyaltyHub frontend

Status: approved for build (go-ahead in `docs/decisions.md`, 2026-12-04; independent review of two
reviewers applied the same day) · Date: 2026-12-04

## Problem
LoyaltyHub (topic 17, «Blockchain-Based Loyalty and Reward System») has contracts and a Go API in the
team repo `D:/study/loyaltyhub-blockchain`, but no user interface. The team checklist
(`materials/team-mvp-checklist.txt`, section 3) needs a landing, registration and login, a customer
dashboard and a partner dashboard on the real API, plus a demo set and a defense scenario. The
defense is an online call with screen sharing, within days. All Q&A outcomes this spec rests on
are in `docs/decisions.md`.

## Scope
- In:
  - Routes `/`, `/register`, `/login`, `/dashboard` (customer), `/business` (partner), and a 404
    page. English UI, light theme, Transit-map visual direction (`design/concepts/transit-map/`).
  - A hero on `/` that plays four stock clips in turn (`public/video/`).
  - The real API through a same-origin proxy: `/api` → `http://localhost:8080` (path kept);
    read-only chain access through `/rpc` → `http://localhost:8545/` (path rewritten to `/`:
    Anvil answers 404 on any other path).
  - An on-chain proof panel and pairwise settlements read from the contracts with `ethers` 6.
  - `scripts/seed.mjs`: the demo set (three fictional partners, one customer with history).
  - `scripts/screens.mjs`: screenshots of every route and dialog at 1440 and 390 px.
  - A Dockerfile and nginx config, and `compose.frontend.yaml` that adds a `frontend` service to
    the team's `compose.yaml`.
  - A static landing build for Vercel (`npm run build:static`, project `loyaltyhubitmo`).
  - Publishing: a private GitHub repository `LoyaltyHubItmo` and one PR to the team repo.
- Out (non-goals): admin UI (Swagger covers it); customer signing in the browser (custodial keys,
  decision b); Russian UI, dark theme, a presentation section on the site; the short defense
  presentation itself (a separate deliverable, decision c); escrow; password recovery; pagination
  past the API's first 50 items (100 for partners); any change in the sibling clone
  `D:/study/loyaltyhub-blockchain`.

## Behavior

### Shared
1. Session: `POST /api/v1/auth/login` returns `{access_token, expires_in, user}`. The app stores
   `{token, user, expiresAt}` in `localStorage["loyaltyhub.session"]`; an expired or unparsable
   entry is treated as no session and removed. Log out removes it. Any `401` from a request sent
   with a token clears the session and sends the user to `/login?next=<path>`.
2. Route guards: `/dashboard` needs role `client`, `/business` needs role `partner`. No session →
   `/login?next=…`. The wrong role is redirected to that role's home (`client` → `/dashboard`,
   `partner` → `/business`). `admin` gets no dashboard: login shows "Admin accounts use the API's
   Swagger UI at http://localhost:8080/docs/" and stores nothing.
3. Errors: an API error body `{error:{code,message},request_id}` becomes an `ApiError`. The UI
   shows an English message per code, chosen in `src/domain/errors.ts`:
   - `invalid_credentials`: "Wrong email or password".
   - `validation_error`, `invalid_json`: the API's own message, above the form. Client rules
     (Behavior 16, 19, 24) catch field errors before sending.
   - `conflict`: on register "This email is already registered. Log in instead."; on purchase
     "This receipt number is already used."; elsewhere "Already exists".
   - `insufficient_balance`: "Not enough available LT".
   - `invalid_state`: on purchase "The amount is too small to earn 1 LT"; on confirm/reject "This
     request was already decided."; elsewhere "This action is not possible in the current state".
   - `forbidden`: on purchase "Your partner account is not active"; on spend "This partner is not
     active"; elsewhere "Your account cannot do this".
   - `not_found`: on purchase "No LoyaltyHub customer with this email"; elsewhere "Not found.
     Refresh the page."
   - `unauthorized`: "Your session has ended. Log in again."
   - `internal_error`, `not_ready`, a network failure, or any non-2xx response without the JSON
     error body (the proxy's 502 when the API is down, an HTML page): "The service is
     unavailable. Try again." with no request ID. Any other code: the API's message.
   The request ID, when the body has one, is shown in small print under the message.
4. Statuses: one mapping in `src/domain/status.ts`, used everywhere.

   | API value | Label | Tone | Checklist term |
   | --- | --- | --- | --- |
   | purchase `pending`, redemption `pending_blockchain` | Writing to chain | progress | ожидает подтверждения |
   | redemption `pending_partner` | Awaiting partner | waiting | ожидает подтверждения |
   | `confirmed` | Confirmed | success | подтверждено |
   | `rejected` | Rejected | neutral | отклонено |
   | `failed` | Failed | error | ошибка |

   The checklist's «черновик» is the spend dialog before it is submitted; the API has no draft.
   An unknown value renders as its raw text with the neutral tone.
5. Refresh rules (`src/hooks/useQuery.ts`):
   - A list holding a `pending`, `pending_partner` or `pending_blockchain` item refetches every 2 s.
   - The partner's incoming requests refetch every 5 s.
   - Lists refetch on window focus. Polling stops when the page unmounts.
   - **The customer's wallet (`GET /client/wallet`) is never polled and never refetched on focus.**
     It loads on mount, after the customer's own spend request, and once each time a history item
     leaves a pending status — and never while any history item is `pending_blockchain`. Reason:
     every wallet call makes the backend overwrite its balance with the chain's, and doing that
     between a mined burn and the backend's confirmation stalls its transaction worker (see Risks).
6. Every data block has a loading state (skeleton rows), an empty state with one plain sentence,
   and an error state with the message and a Retry button. One failing block does not blank the
   page.
7. Layout: base text 18px, nothing below 15px, buttons at least 48px tall, visible focus rings,
   dialogs are native `<dialog>` (Esc closes, focus returns). No horizontal scroll at 390 px.
   Fonts are self-hosted (`@fontsource`): Overpass 600/800, Public Sans 400/600, Overpass Mono 500.
   The app sends no request to any host other than its own origin.
8. Partner colours: active partners (from `GET /partners`) sorted by `created_at` ascending, ties
   by ID, take `#00875A`, `#2453D6`, `#E07800`, `#00838F`, `#8A5A00`, `#5B6B00` in order, cycling
   after six. A partner that is not in the active list gets `#454545`. The customer accent is
   `#D4006E`.

### `/` landing
9. Header: wordmark, links Partners and How it works (anchors), Log in, Register. With a session
   the right side shows the user's dashboard link, name and Log out instead.
10. Hero, full first screen: the four clips play in turn, about 4 s each, cross-fading 600 ms,
    `muted playsinline`, preloading only the next clip. A dark scrim keeps the white title
    readable: "One loyalty balance across local shops", a one-line value statement, buttons
    Create account (`/register`) and Log in (`/login`). A Pause/Play button (`aria-pressed`) stops
    and resumes the sequence. Under `prefers-reduced-motion: reduce`, or when a clip fails to load,
    the hero shows the still `public/video/poster.jpg` and plays nothing. `poster.jpg` is a frame
    of `6683943-hd_1280_720_25fps.mp4` captured once in headless Chrome (video drawn to a canvas,
    JPEG 1280×720, at most 200 KB) and committed.
11. How it works: the transit map from the Transit-map mock (A → customer → B, line thickness by
    LT, dashed debts back to B) with the demo story's numbers, labelled "Example", and three steps:
    earn, spend at any partner, partners settle. The token animation runs once, is complete at
    rest, off under reduced motion. Copy says debts are recorded by the contract and paid in rubles
    off-chain (source: `BACKEND.md`, "Track payments and settlement off-chain").
12. Partners: live `GET /api/v1/partners`, each with its line colour, name and "N% back", and a
    "Become a partner" card linking to `/register?type=partner`.
13. Proof on the chain: what anyone with access to the chain node can check with a transaction
    hash (the block, the events of accrual, redemption and debt, balances in the token contract);
    the local test network (chain ID 31337, no real money); the custody note (the service keeps
    customer keys and signs the redemption authorization when the partner confirms).
14. For customers / for businesses: value statements from the checklist's Business part. Every
    blockchain claim on the site names its source (the team's contract or test, or a measurement
    on the local chain, e.g. "about 0.5 s on the local test chain, measured 2026-12-03") or is
    labelled "Assumption". No claims about fees.
15. Closing call to action and the shared footer: "University project, topic 17", team roles
    (Blockchain, Go backend, Frontend & business), "Demo data on a local test network",
    "Video: Pexels".

### `/register`, `/login`
16. Register has a Customer / Partner switch (`?type=partner` preselects Partner). Customer:
    name, email, password. Partner: representative name, company name, email, password.
    Client-side rules match the API: non-empty names, email `x@y.z`, password at least 8. Errors
    show under their fields; the submit button shows progress and is disabled while sending.
    Success logs in with the same credentials and opens the role's home.
17. Login: email and password, then `next` (when it belongs to the role's home) or the role's home.

### `/dashboard` (customer)
18. Balance block: `GET /client/wallet` → large `balance` LT, `reserved`, `available`, "1 LT = 1
    RUB off at any partner", the wallet address (`user.ethereum_address`, shortened, copy button)
    and the custody note: "LoyaltyHub keeps this wallet's key and signs your redemption when the
    partner confirms it." A primary Spend LT button opens the spend dialog; it is disabled with a
    hint when `available` is 0.
19. Spend dialog: pick an active partner (cards with colours), enter whole LT from 1 to
    `available`, see "N RUB off at <partner>" and the available balance after the request. An
    amount above `available` shows "Not enough available LT" under the field and blocks submit.
    The dialog states that the partner confirms the request at the till. Submit → `POST
    /client/redemptions`; the request appears as Awaiting partner and the wallet reloads. A server
    `409 insufficient_balance` shows the same message and reloads the wallet.
20. Partners and balance by issuer: every active partner is listed with its colour, name and the
    LT it issued that the customer still holds, from `LoyaltyProgram.balanceByIssuer(address,
    partnerBytes32)`, drawn as transit lines whose thickness is the amount; zero draws a thin grey
    baseline. If the chain is unreachable the partners stay listed and a one-line notice replaces
    the amounts.
21. History: `GET /client/operations`: date, partner, amount, status badge. `amount_lt` is signed
    (redemptions negative): render `+N LT` or `−N LT` from its sign. A row opens the proof panel
    only when `tx_hash` is non-empty.
22. Proof panel (`src/components/ProofPanel.tsx`, used by both dashboards):
    - A `tx_hash` that is not `0x` plus 64 hex digits (the backend's `confirmed:<operationId>`
      form) shows "Recorded on chain; transaction hash not kept" and makes no RPC call.
    - Otherwise it reads the receipt and its block and shows "Verified on chain" with block number
      and time, the shortened hash (full on hover, copy button), and the decoded events of
      logs whose address is the LoyaltyProgram: `Accrued` (partner, purchase RUB = kopecks / 100,
      LT), `Redeemed` (partner, LT), `AllocationConsumed` (issuer, LT), `DebtIncreased` (debtor →
      creditor, RUB, resulting debt). Partner IDs map to names through the partner list; unknown
      ones show as `Partner 0x1234…`.
    - The customer's panel also shows `LoyaltyToken.balanceOf(wallet)` (token address from
      `LoyaltyProgram.token()`) next to the API balance: "matches" or "differs".
    - States: loading; "Not found on this chain (was the chain reset?)"; "Can't reach the local
      chain"; "No LoyaltyProgram at the configured address"; "Reverted" for receipt status 0.

### `/business` (partner)
23. Profile strip: company name, status, bonus percent. Status `pending` shows "Waiting for
    activation by the LoyaltyHub admin"; `inactive` shows "Suspended"; both disable the purchase
    form.
24. Purchase form: receipt number (prefilled `R-YYMMDD-XXXX`, editable), customer email, amount in
    RUB (whole, 1 to 1 000 000 000), live preview "Customer earns ⌊amount × pct / 100⌋ LT"; a
    preview of 0 blocks submit with "Too small to earn 1 LT at N%". Submit → `POST
    /partner/purchases`; the purchase shows Writing to chain until it is Confirmed or Failed, and
    the form gets a fresh receipt number.
25. Purchases: `GET /partner/purchases`: date, receipt, customer email, RUB, LT, status, proof.
26. Incoming requests: `GET /partner/redemptions`, Awaiting partner first with a count, then the
    rest newest first. Review opens the confirm dialog: LT and the equal RUB discount, customer
    email, this partner, request date and ID, and the note that the request is not linked to a
    receipt in the API, so the cashier checks the bill. Confirm → `POST
    /partner/redemptions/{id}/confirm`; Reject (asks once more) → `…/reject`. A `409
    invalid_state` refetches the list and says the request was already decided.
27. Settlements: `GET /partner/settlements` totals (to pay, to receive, net) in their own block;
    if that call fails the block shows its error state (the API reads the totals from the chain).
    From the chain, `LoyaltyProgram.debt(self, other)` and `debt(other, self)` for every other
    active partner, drawn as transit lines into and out of this partner's station. RPC errors hide
    the pairs with a one-line notice. If the pairs' sums differ from the API totals, a line says
    "Includes partners that are no longer active".

### Demo data, run, publish
28. `npm run seed -- --env <path to the team .env>` against `http://localhost:8080` (flag
    `--api`). From the team `.env` it reads only `ADMIN_EMAIL` and `ADMIN_PASSWORD`; it never
    prints passwords, tokens or keys.
    - Registers, or logs in when the email exists, partners Kettle & Fern, Larkspur Books, Ninefold
      Bakery and customer Mira Sokolova (fictional; emails under `demo.loyaltyhub.test`; one test
      password in the script, documented in README as a local test value).
    - Activates the three partners at 10% through the admin API.
    - Purchases for Mira: Kettle & Fern 800 RUB (80 LT, receipt `SEED-KF-1`), Larkspur Books 400 RUB
      (40 LT, `SEED-LB-1`), Ninefold Bakery 200 RUB (20 LT, `SEED-NB-1`). A `409 conflict` on a
      receipt counts as already created. It waits for Confirmed by polling the partners' purchases.
    - Redemption: it lists Mira's redemptions; only if none of 100 LT at Larkspur Books exists does
      it request one. It confirms the request as Larkspur only while it is `pending_partner`, and
      waits for Confirmed by polling Larkspur's incoming requests, never Mira's wallet.
    - It prints Mira's balance (one wallet call after everything is final) and each partner's
      settlement totals. A second run creates nothing and exits 0.
29. `compose.frontend.yaml` adds service `frontend`: `build: { context: ../blockchain-project }`
    (paths in an override resolve against the first `-f` file, the team repo), the app's
    `Dockerfile` (`npm ci && npm run build`, then nginx serving `dist` on port 80, published as
    `3000`), `depends_on: { api: { condition: service_started }, chain: { condition:
    service_healthy } }`, `restart: unless-stopped`. `deploy/nginx.conf`: `location /api/ {
    proxy_pass http://api:8080; }`, `location = /rpc { proxy_pass http://chain:8545/; }`, and the
    SPA fallback to `index.html`. Run from this folder:
    `docker compose -f ../loyaltyhub-blockchain/compose.yaml -f compose.frontend.yaml up -d --build`.
30. `npm run build:static` (Vite mode `static`) builds `dist-static/`: only the landing, with the
    partner list from `src/data/demoPartners.ts` marked "Demo partners", and Create account / Log
    in opening a note that the dashboards run on a local test network. In static mode the proof
    section describes accrual, redemption and debt in plain words, with no contract or event
    identifiers. The build contains no `ethers` or ABI code and not the 9.2 MB bookshop clip (the
    hero plays the other three). Only the built `dist-static/` is uploaded to Vercel (project
    `loyaltyhubitmo`); no source files.
31. GitHub: `gh repo create LoyaltyHubItmo --private --source . --push` in the user's account, at
    a commit where `npm run check` is green. The team PR is made from a fresh clone of
    `dima-ku/loyaltyhub-blockchain` outside `D:/study/` (or a fork), never from the sibling clone:
    branch `feat/frontend` adds `frontend/` (this app without `design/`, `materials/` and
    screenshots) and the `frontend` service in `compose.yaml` with build context `./frontend`.
    The PR is opened, not merged.

## Interfaces and files
- Config: `package.json` (scripts `dev`, `build`, `build:static`, `preview`, `test`, `typecheck`,
  `lint`, `format`, `check`, `seed`, `screens`), `vite.config.ts` (proxies `/api`, `/rpc` with the
  rewrite; mode `static`), `tsconfig.json`, `biome.json`, `index.html`, `vercel.json`,
  `Dockerfile`, `deploy/nginx.conf`, `compose.frontend.yaml`, `.env.example`
  (`VITE_LOYALTY_PROGRAM_ADDRESS`; the code falls back to
  `0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512` when it is unset).
- `src/api/`: `client.ts` (`createApiClient`, `ApiError`), `types.ts` (User, Partner, Wallet,
  Purchase, Redemption, HistoryItem, Settlement, Page<T>), `endpoints.ts` (`api`, one typed
  function per endpoint used; `onUnauthorized`).
- `src/auth/`: `session.ts` (parse/load/save/clear, `homeFor`, `afterLogin`),
  `SessionContext.tsx`, `RequireRole.tsx`.
- `src/chain/`: `provider.ts` (`JsonRpcProvider(origin + "/rpc", 31337, {staticNetwork})`,
  `ChainError`, `chainRead`), `abi.ts` (the four event fragments with their `indexed` flags,
  `balanceByIssuer`, `debt`, `token()`, `balanceOf`), `ids.ts` (`uuidToBytes32`: the UUID's 16
  bytes then 16 zero bytes, as the backend's `bytes32FromUUID`), `proof.ts`, `reads.ts`.
- `src/domain/`: `status.ts`, `errors.ts`, `bonus.ts`, `format.ts`, `colors.ts`.
- `src/hooks/useQuery.ts`.
- `src/pages/`: `Landing.tsx` (presentational, used by both modes), `LandingRoute.tsx` (live API),
  `StaticLanding.tsx` (demo data), `Register.tsx`, `Login.tsx`, `CustomerDashboard.tsx`,
  `PartnerDashboard.tsx`, `NotFound.tsx`. `src/components/`: `Header`, `SessionNav`, `Footer`,
  `HeroVideo`, `TransitMap`, `StatusBadge`, `ProofPanel`, `SpendDialog`,
  `ConfirmRedemptionDialog`, `PurchaseForm`, `Dialog`, `States`.
- `src/theme/global.css`; `src/main.tsx` (static mode mounts only `StaticLanding`);
  `src/data/demoPartners.ts`.
- `scripts/seed.mjs`, `scripts/screens.mjs`, `scripts/check-static.mjs`; `public/video/*.mp4`,
  `public/video/poster.jpg`; `README.md` (run, demo accounts, defense scenario).

## Acceptance criteria
- [ ] AC1: `npm run check` (tsc, biome, vitest, `vite build`, `vite build --mode static`, then
  `scripts/check-static.mjs`) exits 0.
- [ ] AC2: With the team stack up and `npm run seed` done, a new customer registers at `/register`,
  lands on `/dashboard`, and sees 0 LT, the wallet address with the custody note, the three seeded
  partners at 0 LT, and the empty history state.
- [ ] AC2b: `/register?type=partner` preselects Partner; a new partner registers, lands on
  `/business`, sees "Waiting for activation by the LoyaltyHub admin" with the purchase form
  disabled, and its lists show their empty states.
- [ ] AC3: Kettle & Fern logs in and creates a purchase of 500 RUB for that customer's email; the
  row shows Writing to chain, then Confirmed with a hash; the customer's balance becomes 50 LT.
- [ ] AC4: The customer requests 30 LT at Larkspur Books; the request shows Awaiting partner and the
  balance block shows reserved 30, available 20.
- [ ] AC5: Larkspur Books sees the request in Incoming requests; the dialog shows 30 LT, 30 RUB off,
  the customer's email, Larkspur Books and the request date; Confirm leads to Confirmed.
- [ ] AC5b: The customer requests 5 LT at Ninefold Bakery; Ninefold rejects it after the second
  prompt; both dashboards show Rejected, and the customer's reserved and available return to their
  values before the request.
- [ ] AC6: The customer then has balance 20 LT and a −30 LT Confirmed history row; Larkspur's
  settlements show receivable increased by 30 and a Kettle & Fern → Larkspur Books pair of at
  least 30 RUB read from the chain.
- [ ] AC7: The proof panel for the AC5 redemption shows its block number, a `Redeemed` 30 LT event,
  `AllocationConsumed` events summing to 30 and `DebtIncreased` events matching the cross-partner
  part. With the chain stopped (`docker compose stop chain`), the proof panel shows "Can't reach the
  local chain", the balance-by-issuer notice replaces the amounts, the balance block shows its error
  state with Retry (the API reads the balance from the chain), and History still loads;
  `docker compose start chain` brings every block back.
- [ ] AC8: `/dashboard` and `/business` without a session redirect to `/login?next=…`; a partner
  opening `/dashboard` lands on `/business`. Setting `expiresAt` in
  `localStorage["loyaltyhub.session"]` to a past time and reloading `/dashboard` leads to
  `/login?next=/dashboard`; replacing `token` with an invalid string and reloading leads there too
  (server `401`) and clears the entry.
- [ ] AC9: Wrong password, an already-registered email, a reused receipt number and an unknown
  customer email each show their message from Behavior 3; an amount above `available` in the spend
  dialog shows "Not enough available LT" and blocks submit.
- [ ] AC10: With the API stopped, `/` shows the partner list error state with Retry and the rest of
  the landing renders.
- [ ] AC11: `npm run screens` logs in through the API as the seeded Mira and Larkspur Books, and
  writes `docs/screens/{1440,390}-<name>.png` for `/`, `/register`, `/login`, `/dashboard`,
  `/business`, the 404 page, the spend dialog, the confirm dialog and the proof panel. It reports
  no horizontal overflow, no visible text under 15px and no button under 48px tall. Each screen was
  also checked in the built-in browser.
- [ ] AC12: The hero cycles the four clips; Pause stops it and Play resumes; with reduced motion
  emulated the poster shows and no `<video>` plays.
- [ ] AC13: After `docker compose down -v && docker compose up --build -d` in the team repo, `npm run
  seed` exits 0 and prints Mira's balance 40 LT and Larkspur's receivable equal to 100 minus the LT
  taken from Larkspur's own issue (the backend picks the issuers, so the 70/15/15 story split may
  differ); a second run exits 0 and creates nothing.
- [ ] AC14: The combined compose command from Behavior 29 serves the app at
  `http://localhost:3000`; the AC3–AC6 flow works there.
- [ ] AC15: `dist-static/` contains none of `Accrued`, `AllocationConsumed`, `DebtIncreased`,
  `balanceByIssuer`, `JsonRpcProvider`, `0xe7f1725E`, `/client/wallet`, `/partner/purchases` and no
  `4860892` clip. The
  production URL printed by Vercel for project `loyaltyhubitmo`, checked in the built-in browser at
  1440 and 390 px, shows the demo partners and a working hero, and its network log holds only its
  own origin.
- [ ] AC16: In the browser's network log for every route, all requests go to the page's own origin.
- [ ] AC17: `README.md` lists the commands to run the demo from a clean database and the defense
  scenario steps; following them from scratch reproduces AC2–AC6.
- [ ] AC18: `gh repo view LoyaltyHubItmo --json visibility` prints `PRIVATE` and its `main` matches
  the local `main`; the team PR is open and its diff touches only `frontend/` and the `frontend`
  service in `compose.yaml`.

## Verification
- Automated: `npm run check` exits 0. Tests in `src/**/*.test.ts` (node environment):
  `domain/status.test.ts`, `domain/errors.test.ts`, `domain/bonus.test.ts`,
  `domain/format.test.ts`, `domain/colors.test.ts`, `chain/ids.test.ts` (matches the backend for a
  known UUID), `chain/proof.test.ts` (decodes a recorded receipt), `auth/session.test.ts` (expiry,
  bad JSON, safe `next`), `api/client.test.ts` (error body parsing, 401 hook, proxy errors, with an
  injected `fetch`).
- End to end: team stack up (`docker compose up --build -d` in the team repo), `npm run seed`,
  `npm run dev`; in the built-in browser run AC2–AC9 and record the screenshots; then the compose
  variant (AC14); then the static build and Vercel (AC15).

## Goal condition
All acceptance criteria in docs/specs/001-loyaltyhub-frontend.md hold, `npm run check` exits 0 and
the end-to-end run (AC2–AC9) is shown with browser screenshots in the conversation; no file in the
sibling clone `D:/study/loyaltyhub-blockchain` is changed, and the only change on the team's GitHub
is the one open PR. Stop after 60 turns.

## Risks and open questions
- **Backend race (for the backend developer).** `GET /client/wallet` and `POST /client/redemptions`
  call `SyncWalletBalance` (`internal/store/store.go:334`), which sets the wallet to the chain's
  balance. If that runs after a burn is mined but before `ConfirmOperation`
  (`store.go:573`, `balance=balance-$2,reserved=reserved-$2`), the burn is subtracted twice; when
  the spend is more than half the balance the `wallets` CHECK fails, the confirmation rolls back,
  and the worker retries that oldest operation forever, so every later operation stays pending.
  The window is about 250–450 ms after submission. The frontend avoids wallet calls while a burn is
  pending (Behavior 5); the backend fix belongs to the backend developer.
- Chain resets: after `docker compose down -v` old `tx_hash` values point to nothing; the proof
  panel says so instead of failing.
- Contract addresses come from `VITE_LOYALTY_PROGRAM_ADDRESS` or the deterministic address of a
  fresh Anvil deploy (confirmed in the compose manifest, 2026-12-04). A different deploy breaks the
  proof panel; it checks for code at the address and reports it.
- The backend picks redemption issuers by partner ID order, so live numbers differ from the
  70/15/15 story; the landing's story is labelled "Example".
- The API's settlement totals include partners that are no longer active; the pairs drawn from the
  chain cover active partners only (Behavior 27).
- A moving hero costs bitrate in a video call; the clips are darkened and Pause is one click away.
- Vercel CLI must be logged in on this machine; if not, publishing waits for the user.
