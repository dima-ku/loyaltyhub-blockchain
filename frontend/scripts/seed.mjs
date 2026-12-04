// Demo set for LoyaltyHub (spec 001, Behavior 28): three fictional partners and one customer with
// history, created through the team's API. Safe to run twice: the second run creates nothing.
//
//   npm run seed -- --env ../.env [--api http://localhost:8080]
//
// From the team .env it reads only ADMIN_EMAIL and ADMIN_PASSWORD. It never prints passwords,
// tokens or keys. All accounts are local test accounts.
import { readFileSync } from "node:fs";
import { parseArgs } from "node:util";
import { CUSTOMER, DEMO_PASSWORD, PARTNERS } from "./demo-accounts.mjs";

const { values: args } = parseArgs({
  options: {
    env: { type: "string", default: "../.env" },
    api: { type: "string", default: "http://localhost:8080" },
  },
});

const BONUS_PERCENT = 10;
const SPEND_LT = 100;
const SPEND_AT = "lb";

const base = `${args.api.replace(/\/$/, "")}/api/v1`;
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function readAdmin(path) {
  let text;
  try {
    text = readFileSync(path, "utf8");
  } catch {
    fail(`cannot read ${path}; pass --env <path to the team .env>`);
  }
  const value = (name) => text.match(new RegExp(`^${name}=(.*)$`, "m"))?.[1]?.trim();
  const email = value("ADMIN_EMAIL");
  const password = value("ADMIN_PASSWORD");
  if (!email || !password) fail(`ADMIN_EMAIL and ADMIN_PASSWORD must be set in ${path}`);
  return { email, password };
}

function fail(message) {
  console.error(`seed: ${message}`);
  process.exit(1);
}

async function call(method, path, body, token) {
  let response;
  try {
    response = await fetch(base + path, {
      method,
      headers: {
        "content-type": "application/json",
        ...(token ? { authorization: `Bearer ${token}` } : {}),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    fail(`the API at ${args.api} is not reachable; start the team stack first`);
  }
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = null;
  }
  return { status: response.status, data };
}

async function login(email, password) {
  const r = await call("POST", "/auth/login", { email, password });
  if (r.status !== 200)
    fail(`login failed for ${email}: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
  return r.data;
}

/** Registers the account, or accepts that it exists (409), then logs in. */
async function ensureAccount(path, body) {
  const r = await call("POST", path, body);
  if (r.status !== 201 && r.status !== 409) {
    fail(`register ${body.email}: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
  }
  return { created: r.status === 201, session: await login(body.email, DEMO_PASSWORD) };
}

async function waitFor(label, read, isDone, timeoutMs = 60_000) {
  const started = Date.now();
  for (;;) {
    const value = await read();
    if (isDone(value)) return value;
    if (Date.now() - started > timeoutMs) fail(`timed out waiting for ${label}`);
    await sleep(500);
  }
}

const admin = readAdmin(args.env);
let created = 0;

// 1. Accounts.
const partners = {};
for (const p of PARTNERS) {
  const { created: isNew, session } = await ensureAccount("/auth/register/partner", {
    representative_name: p.rep,
    company_name: p.company,
    email: p.email,
    password: DEMO_PASSWORD,
  });
  if (isNew) created++;
  if (!session.user.partner_id) fail(`${p.email} is not a partner account`);
  partners[p.key] = { ...p, token: session.access_token, id: session.user.partner_id };
}
const customer = await ensureAccount("/auth/register/client", {
  name: CUSTOMER.name,
  email: CUSTOMER.email,
  password: DEMO_PASSWORD,
});
if (customer.created) created++;
const mira = customer.session;

// 2. Activation at 10%.
const adminToken = (await login(admin.email, admin.password)).access_token;
const list = await call("GET", "/admin/partners?limit=100", undefined, adminToken);
if (list.status !== 200) fail(`admin partner list: HTTP ${list.status}`);
for (const p of Object.values(partners)) {
  const row = list.data.items.find((item) => item.id === p.id);
  if (row?.status === "active" && row.bonus_percent === BONUS_PERCENT) continue;
  const r = await call(
    "PATCH",
    `/admin/partners/${p.id}`,
    { status: "active", bonus_percent: BONUS_PERCENT },
    adminToken,
  );
  if (r.status !== 200)
    fail(`activate ${p.company}: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
  created++;
}

// 3. Purchases for Mira, one per partner.
for (const p of Object.values(partners)) {
  const r = await call(
    "POST",
    "/partner/purchases",
    { external_id: p.receipt, client_email: CUSTOMER.email, amount_rub: p.amountRub },
    p.token,
  );
  if (r.status === 201) created++;
  else if (r.status !== 409)
    fail(`purchase at ${p.company}: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
  const done = await waitFor(
    `${p.company} purchase`,
    async () => (await call("GET", "/partner/purchases?limit=100", undefined, p.token)).data,
    (page) => {
      const item = page?.items?.find((x) => x.external_id === p.receipt);
      return item && item.status !== "pending";
    },
  );
  const item = done.items.find((x) => x.external_id === p.receipt);
  if (item.status !== "confirmed")
    fail(`${p.company} purchase ended ${item.status}: ${item.error}`);
}

// 4. One 100 LT spend at Larkspur Books, confirmed by Larkspur. Never poll Mira's wallet while the
// burn is pending: the backend can stall on that race (spec 001, Risks).
const shop = partners[SPEND_AT];
const mine = await call("GET", "/client/redemptions?limit=100", undefined, mira.access_token);
let request = mine.data?.items?.find(
  (x) =>
    x.partner_id === shop.id &&
    x.amount_lt === SPEND_LT &&
    x.status !== "rejected" &&
    x.status !== "failed",
);
if (!request) {
  const r = await call(
    "POST",
    "/client/redemptions",
    { partner_id: shop.id, amount_lt: SPEND_LT },
    mira.access_token,
  );
  if (r.status !== 201) fail(`spend request: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
  request = r.data;
  created++;
}
if (request.status === "pending_partner") {
  const r = await call("POST", `/partner/redemptions/${request.id}/confirm`, undefined, shop.token);
  if (r.status !== 200) fail(`confirm: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
}
const settled = await waitFor(
  "the spend confirmation",
  async () => (await call("GET", "/partner/redemptions?limit=100", undefined, shop.token)).data,
  (page) => {
    const item = page?.items?.find((x) => x.id === request.id);
    return item && item.status !== "pending_partner" && item.status !== "pending_blockchain";
  },
);
const final = settled.items.find((x) => x.id === request.id);
if (final.status !== "confirmed") fail(`the spend ended ${final.status}: ${final.error}`);

// 5. Summary: everything is final now, so one wallet read is safe.
const wallet = await call("GET", "/client/wallet", undefined, mira.access_token);
if (wallet.status !== 200) fail(`wallet: HTTP ${wallet.status} ${wallet.data?.error?.code ?? ""}`);
console.log(
  `seed: ${created === 0 ? "nothing to do, demo set already in place" : `${created} changes made`}`,
);
console.log(
  `  ${CUSTOMER.name}: balance ${wallet.data?.balance} LT, available ${wallet.data?.available} LT`,
);
for (const p of Object.values(partners)) {
  const r = await call("GET", "/partner/settlements", undefined, p.token);
  if (r.status !== 200)
    fail(`settlements of ${p.company}: HTTP ${r.status} ${r.data?.error?.code ?? ""}`);
  const s = r.data;
  console.log(
    `  ${p.company}: to pay ${s?.payable_to_platform} RUB, to receive ${s?.receivable_from_platform} RUB`,
  );
}
console.log(`  Log in at /login with the demo emails in README.md.`);
