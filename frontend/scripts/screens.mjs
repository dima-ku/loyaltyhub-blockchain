// Screenshots of every LoyaltyHub route and dialog at 1440 and 390 px (spec 001, AC11), each with a
// layout check: horizontal overflow, visible text under 15px, buttons under 48px tall, uncaught page
// errors and requests to any host other than the page's own origin. Headless Chrome over the
// DevTools protocol; no dependencies.
//
//   npm run screens [-- --url http://localhost:5173] [--chrome <path to chrome.exe>] [--port <n>]
//
// Needs the app on --url (npm run dev, or the compose frontend on :3000), the team stack up and
// `npm run seed` done. Logs in through the app's /api as the seeded Mira Sokolova and Larkspur Books.
// Writes docs/screens/{1440,390}-<name>.png and exits 1 if any screen has a warning or fails.
import { spawn } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";
import { CUSTOMER, DEMO_PASSWORD, PARTNERS } from "./demo-accounts.mjs";

const { values: args } = parseArgs({
  options: {
    url: { type: "string", default: "http://localhost:5173" },
    chrome: { type: "string" },
    port: { type: "string", default: "0" },
  },
});

const ORIGIN = new URL(args.url).origin;
const OUT_DIR = fileURLToPath(new URL("../docs/screens/", import.meta.url));
const WIDTHS = [
  { width: 1440, height: 900, mobile: false },
  { width: 390, height: 844, mobile: true },
];
const SESSION_KEY = "loyaltyhub.session";
const STEP_TIMEOUT = 20_000;
const MAX_HEIGHT = 12_000;
// The proof panel's final states (spec 001, Behavior 22); anything else is still loading.
const PROOF_DONE =
  /Verified on chain|Recorded on chain|Not found on this chain|reach the local chain|No LoyaltyProgram|Reverted/;

const ACCOUNTS = {
  mira: CUSTOMER.email,
  larkspur: PARTNERS.find((p) => p.key === "lb")?.email,
};

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const warnings = [];
const notes = [];

function fail(message) {
  console.error(`screens: ${message}`);
  process.exit(1);
}

// --- API (through the app's own proxy) -----------------------------------------------------------

async function api(method, path, token, body) {
  let response;
  try {
    response = await fetch(`${ORIGIN}/api/v1${path}`, {
      method,
      headers: {
        "content-type": "application/json",
        ...(token ? { authorization: `Bearer ${token}` } : {}),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    fail(`nothing answers at ${ORIGIN}; start the app (npm run dev) or pass --url`);
  }
  const data = await response.json().catch(() => null);
  if (!response.ok) {
    fail(`${method} /api/v1${path}: HTTP ${response.status} ${data?.error?.code ?? ""}`.trim());
  }
  return data;
}

async function login(email) {
  const data = await api("POST", "/auth/login", undefined, { email, password: DEMO_PASSWORD });
  return {
    token: data.access_token,
    user: data.user,
    expiresAt: Date.now() + data.expires_in * 1000,
  };
}

/** Waits while Mira has a spend being written to the chain: the dashboard reads her wallet on
 * mount, and a wallet read during a pending burn can stall the backend (spec 001, Risks). */
async function waitNoPendingBurn(session) {
  const started = Date.now();
  for (;;) {
    const page = await api("GET", "/client/operations?limit=50", session.token);
    if (!page.items.some((item) => item.status === "pending_blockchain")) return page.items;
    if (Date.now() - started > 30_000) {
      fail("Mira has an operation pending on the chain for over 30 s; check the backend worker");
    }
    await sleep(1000);
  }
}

// --- Chrome and the DevTools protocol -------------------------------------------------------------

function findChrome() {
  const candidates = [
    args.chrome,
    process.env.CHROME_PATH,
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
    "/usr/bin/google-chrome",
    "/usr/bin/chromium",
  ].filter(Boolean);
  return candidates.find((path) => existsSync(path)) ?? fail("no Chrome found; pass --chrome");
}

async function launchChrome() {
  const profile = mkdtempSync(join(tmpdir(), "loyaltyhub-screens-"));
  const child = spawn(
    findChrome(),
    [
      "--headless=new",
      `--remote-debugging-port=${args.port}`,
      `--user-data-dir=${profile}`,
      "--hide-scrollbars",
      "--no-first-run",
      "--no-default-browser-check",
      "--disable-extensions",
      "--autoplay-policy=no-user-gesture-required",
      "about:blank",
    ],
    { stdio: ["ignore", "ignore", "pipe"] },
  );
  const exited = new Promise((resolve) => child.once("exit", resolve));
  const close = async () => {
    if (child.exitCode === null) child.kill();
    await Promise.race([exited, sleep(5000)]);
    try {
      rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
    } catch {
      // Chrome may still hold a file of the temp profile on Windows; the OS cleans it up later.
    }
  };
  // Chrome prints "DevTools listening on ws://..." to stderr once it accepts connections.
  let stderr = "";
  const endpoint = await new Promise((resolve) => {
    const timer = setTimeout(() => resolve(null), STEP_TIMEOUT);
    child.stderr.on("data", (chunk) => {
      stderr += chunk;
      const found = stderr.match(/DevTools listening on (ws:\/\/\S+)/);
      if (found) {
        clearTimeout(timer);
        child.stderr.removeAllListeners("data");
        resolve(found[1]);
      }
    });
    exited.then(() => resolve(null));
  });
  if (!endpoint) {
    await close();
    fail(`Chrome did not start${args.port !== "0" ? ` (is port ${args.port} free?)` : ""}`);
  }
  child.stderr.resume();
  return { endpoint, close };
}

function connect(endpoint) {
  const socket = new WebSocket(endpoint);
  let lastId = 0;
  const pending = new Map();
  const listeners = new Set();
  socket.addEventListener("message", (event) => {
    const message = JSON.parse(event.data);
    if (message.id && pending.has(message.id)) {
      const { resolve, reject, method } = pending.get(message.id);
      pending.delete(message.id);
      if (message.error) reject(new Error(`${method}: ${message.error.message}`));
      else resolve(message.result);
    } else if (message.method) {
      for (const listener of listeners) listener(message);
    }
  });
  // If Chrome dies, every waiting call fails instead of hanging the script.
  const failAll = (reason) => {
    for (const { reject } of pending.values()) reject(new Error(reason));
    pending.clear();
  };
  socket.addEventListener("close", () => failAll("DevTools socket closed"));
  socket.addEventListener("error", () => failAll("DevTools socket error"));
  const send = (method, params = {}, sessionId) =>
    new Promise((resolve, reject) => {
      const id = ++lastId;
      const timer = setTimeout(() => {
        pending.delete(id);
        reject(new Error(`${method}: no answer from Chrome in ${STEP_TIMEOUT} ms`));
      }, STEP_TIMEOUT);
      const settle = (fn) => (value) => {
        clearTimeout(timer);
        fn(value);
      };
      pending.set(id, { resolve: settle(resolve), reject: settle(reject), method });
      socket.send(JSON.stringify({ id, method, params, sessionId }));
    });
  const opened = new Promise((resolve, reject) => {
    socket.addEventListener("open", resolve, { once: true });
    socket.addEventListener("error", () => reject(new Error("DevTools socket error")), {
      once: true,
    });
  });
  return opened.then(() => ({ send, listeners, close: () => socket.close() }));
}

/** A tab in its own browser context (own localStorage), optionally logged in. */
async function openTab(cdp, session) {
  const { browserContextId } = await cdp.send("Target.createBrowserContext", {
    disposeOnDetach: true,
  });
  const { targetId } = await cdp.send("Target.createTarget", {
    url: "about:blank",
    browserContextId,
  });
  const { sessionId } = await cdp.send("Target.attachToTarget", { targetId, flatten: true });
  const send = (method, params) => cdp.send(method, params, sessionId);

  const tab = { send, inflight: new Map(), foreign: new Set(), errors: [], loaded: false };
  cdp.listeners.add((message) => {
    if (message.sessionId !== sessionId) return;
    const p = message.params;
    if (message.method === "Network.requestWillBeSent") {
      const url = p.request.url;
      if (/^https?:/.test(url) && new URL(url).origin !== ORIGIN) tab.foreign.add(url);
      // Media streams stay open while a video plays; they do not mean the page is still loading.
      if (p.type !== "Media") tab.inflight.set(p.requestId, Date.now());
    } else if (
      message.method === "Network.loadingFinished" ||
      message.method === "Network.loadingFailed"
    ) {
      tab.inflight.delete(p.requestId);
    } else if (message.method === "Page.loadEventFired") {
      tab.loaded = true;
    } else if (message.method === "Runtime.exceptionThrown") {
      const d = p.exceptionDetails;
      tab.errors.push((d.exception?.description ?? d.text).split("\n")[0]);
    }
  });
  await send("Page.enable");
  await send("Runtime.enable");
  await send("Network.enable");
  if (session) {
    // Runs before the app's own scripts on every load of our origin.
    const value = JSON.stringify(JSON.stringify(session));
    await send("Page.addScriptToEvaluateOnNewDocument", {
      source: `if (location.origin === ${JSON.stringify(ORIGIN)}) localStorage.setItem(${JSON.stringify(SESSION_KEY)}, ${value});`,
    });
  }
  return tab;
}

async function evaluate(tab, expression) {
  const result = await tab.send("Runtime.evaluate", {
    expression: `(async () => { ${IN_PAGE} ${expression} })()`,
    awaitPromise: true,
    returnByValue: true,
  });
  if (result.exceptionDetails) {
    throw new Error(result.exceptionDetails.exception?.description ?? result.exceptionDetails.text);
  }
  return result.result.value;
}

/** Polls an in-page expression until it is truthy. */
async function waitFor(tab, label, expression, timeout = STEP_TIMEOUT) {
  const started = Date.now();
  for (;;) {
    const value = await evaluate(tab, `return ${expression};`).catch(() => false);
    if (value) return value;
    if (Date.now() - started > timeout) throw new Error(`timed out waiting for ${label}`);
    await sleep(150);
  }
}

/** Waits until the page is loaded, fonts and media are ready, no skeleton is shown and the network
 * has been quiet for 500 ms (the dashboards keep polling, so quiet gaps do come). */
async function settle(tab) {
  const started = Date.now();
  let quietSince = 0;
  for (;;) {
    const ready =
      tab.loaded &&
      (await evaluate(tab, "return pageReady();").catch(() => false)) &&
      tab.inflight.size === 0;
    if (!ready) quietSince = 0;
    else if (!quietSince) quietSince = Date.now();
    else if (Date.now() - quietSince >= 500) return;
    if (Date.now() - started > STEP_TIMEOUT)
      throw new Error("the page was still loading after 20 s");
    await sleep(100);
  }
}

// Helpers defined in the page before every evaluation.
const IN_PAGE =
  `const PROOF_DONE = ${PROOF_DONE};` +
  String.raw`
  const shown = (el) => el.checkVisibility({ checkOpacity: true, checkVisibilityCSS: true })
    && el.getBoundingClientRect().width > 1 && el.getBoundingClientRect().height > 1;
  const text = (el) => (el.innerText || el.textContent || "").replace(/\s+/g, " ").trim();
  const describe = (el) => el.tagName.toLowerCase()
    + (typeof el.className === "string" && el.className ? "." + el.className.trim().split(/\s+/)[0] : "")
    + ' "' + (text(el) || el.getAttribute("aria-label") || "").slice(0, 30) + '"';
  const clickables = (root = document) => [...root.querySelectorAll(
    "button, a, [role=button], input[type=submit], input[type=button], summary")].filter(shown);
  const clickByText = (pattern, root) => {
    const el = clickables(root).find((b) =>
      !b.disabled && (pattern.test(text(b)) || pattern.test(b.getAttribute("aria-label") || "")));
    if (el) el.click();
    return Boolean(el);
  };
  const pageReady = () => {
    if (document.readyState !== "complete" || document.fonts.status !== "loaded") return false;
    if (!document.querySelector("#root")?.children.length) return false;
    if ([...document.querySelectorAll(".skeleton, [aria-busy=true]")].some(shown)) return false;
    if ([...document.images].some((img) => shown(img) && !img.complete && img.loading !== "lazy")) return false;
    return [...document.querySelectorAll("video")].every((v) =>
      !shown(v) || v.error || v.readyState >= 2 || v.networkState === HTMLMediaElement.NETWORK_NO_SOURCE);
  };
  // A history row of a spend: a negative amount ("−100 LT") or the word "spend".
  const SPEND_ROW = /−\s?\d|(^|\s)-\d|\bspend\b/i;
  const proofTexts = () => {
    const found = [];
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      if (PROOF_DONE.test(walker.currentNode.textContent) && shown(walker.currentNode.parentElement)) {
        found.push(walker.currentNode);
      }
    }
    return found;
  };
  const setInput = (input, value) => {
    const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set;
    setter.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  };
`;

// The layout rules of spec 001, Behavior 7, measured in the page.
const CHECK = `
  const problems = [];
  const width = window.innerWidth;
  const doc = document.documentElement;
  if (doc.scrollWidth > width) {
    const clipped = (el) => {
      for (let p = el.parentElement; p && p !== document.body; p = p.parentElement) {
        if (getComputedStyle(p).overflowX !== "visible") return true;
      }
      return false;
    };
    const wide = [...document.querySelectorAll("body *")]
      .filter((el) => el.getBoundingClientRect().right > width + 1 && shown(el) && !clipped(el))
      .slice(0, 3).map(describe);
    problems.push("horizontal overflow: page is " + doc.scrollWidth + "px wide; " + wide.join("; "));
  }
  const small = new Set();
  for (const el of document.querySelectorAll("body *")) {
    if (!shown(el)) continue;
    const ownText = [...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim());
    const control = el.matches("input:not([type=hidden]):not([type=radio]):not([type=checkbox]), select, textarea");
    if (!ownText && !control) continue;
    let size = parseFloat(getComputedStyle(el).fontSize);
    // SVG text scales with the drawing: measure what is rendered.
    if (el instanceof SVGElement && el.getScreenCTM()) {
      const m = el.getScreenCTM();
      size *= Math.hypot(m.a, m.b);
    }
    if (size < 14.95) small.add(describe(el) + " " + size.toFixed(1) + "px");
  }
  if (small.size) problems.push("text under 15px: " + [...small].slice(0, 6).join("; "));
  const low = clickables()
    .filter((el) => el.matches("button, [role=button], input, summary, a[class~=btn], a[class*=btn-]"))
    .filter((el) => el.getBoundingClientRect().height < 47.5)
    .map((el) => describe(el) + " " + Math.round(el.getBoundingClientRect().height) + "px");
  if (low.length) problems.push("buttons under 48px: " + low.slice(0, 6).join("; "));
  const alerts = [...document.querySelectorAll("[role=alert]")].filter(shown).map((el) => text(el).slice(0, 80));
  return { problems, alerts, path: location.pathname };
`;

// --- Screens --------------------------------------------------------------------------------------

/** Opens the spend dialog and fills a draft: the first partner, 10 LT (the checklist's draft). */
async function openSpendDialog(tab) {
  if (!(await evaluate(tab, "return clickByText(/^spend\\b/i);"))) {
    throw new Error('no enabled "Spend LT" button on /dashboard');
  }
  await waitFor(tab, "the spend dialog", `!!document.querySelector("dialog[open]")`);
  await evaluate(
    tab,
    `const d = document.querySelector("dialog[open]");
     const choice = [...d.querySelectorAll("input[type=radio], [role=radio]")].find(shown)
       ?? [...d.querySelectorAll("label")].find((l) => shown(l) && l.querySelector("input[type=radio]"));
     choice?.click();
     const amount = [...d.querySelectorAll("input[type=number], input[inputmode=numeric]")].find(shown);
     if (amount) setInput(amount, "10");
     return true;`,
  );
  await waitFor(
    tab,
    "the draft preview",
    `/RUB off/i.test(document.querySelector("dialog[open]")?.innerText ?? "")`,
    3000,
  ).catch(() =>
    notes.push("spend-dialog: the draft preview did not appear; the shot shows the empty dialog"),
  );
  return "viewport";
}

/** Shows the proof of a spend (it has the most events: Redeemed, AllocationConsumed,
 * DebtIncreased), or else of any history row, and waits for the panel's result. */
async function openProofPanel(tab) {
  const opened = await evaluate(
    tab,
    `const rows = [...(document.querySelector("main") ?? document).querySelectorAll("tbody tr")].filter(shown);
     const control = (row) => row.querySelector("button:not([aria-pressed=true]):not(:disabled), a")
       ?? (getComputedStyle(row).cursor === "pointer" ? row : null);
     const spend = rows.find((row) => SPEND_ROW.test(text(row)) && control(row));
     const target = spend ? control(spend) : rows.map(control).find(Boolean);
     target?.click();
     return Boolean(target);`,
  );
  if (!opened) throw new Error("no history row with a proof control on /dashboard");
  // The click starts the panel's chain reads; settle waits for them and for the skeleton to go.
  await settle(tab);
  await waitFor(tab, "the proof panel result", "proofTexts().length > 0");
  await evaluate(
    tab,
    `if (document.querySelector("dialog[open]")) return true;
     const node = proofTexts()[0].parentElement;
     const box = node.closest("aside, section, article, .panel") ?? node;
     window.scrollTo(0, box.getBoundingClientRect().top + window.scrollY - 16);
     return true;`,
  );
  return "viewport";
}

/** Opens the review dialog of the first request awaiting Larkspur; does not decide it. */
async function openConfirmDialog(tab) {
  if (!(await evaluate(tab, "return clickByText(/^review\\b/i);"))) {
    throw new Error('no "Review" button on /business, though a request awaits the partner');
  }
  await waitFor(tab, "the confirm dialog", `!!document.querySelector("dialog[open]")`);
  return "viewport";
}

async function shoot(tab, screen, size) {
  const name = `${size.width}-${screen.name}`;
  await tab.send("Emulation.setDeviceMetricsOverride", {
    width: size.width,
    height: size.height,
    deviceScaleFactor: 1,
    mobile: size.mobile,
  });
  tab.loaded = false;
  tab.inflight.clear();
  tab.foreign.clear();
  tab.errors.length = 0;
  await tab.send("Page.navigate", { url: ORIGIN + screen.path });
  await settle(tab);

  const path = await evaluate(tab, "return location.pathname;");
  if (path !== screen.path) {
    throw new Error(`opened ${screen.path} but landed on ${path} (session not accepted?)`);
  }
  let capture = "full";
  if (screen.action) {
    capture = await screen.action(tab);
    await settle(tab);
  }

  const report = await evaluate(tab, CHECK);
  const problems = [...report.problems];
  for (const url of tab.foreign) problems.push(`request to another host: ${url}`);
  for (const error of tab.errors) problems.push(`page error: ${error}`);
  for (const alert of report.alerts) notes.push(`${name}: shows an error state: ${alert}`);

  let height = size.height;
  let shot;
  if (capture === "full") {
    const metrics = await tab.send("Page.getLayoutMetrics");
    height = Math.max(Math.ceil(Math.min(metrics.cssContentSize.height, MAX_HEIGHT)), size.height);
    shot = await tab.send("Page.captureScreenshot", {
      format: "png",
      captureBeyondViewport: true,
      clip: { x: 0, y: 0, width: size.width, height, scale: 1 },
    });
  } else {
    shot = await tab.send("Page.captureScreenshot", { format: "png" });
  }
  const file = join(OUT_DIR, `${name}.png`);
  writeFileSync(file, Buffer.from(shot.data, "base64"));
  console.log(`docs/screens/${name}.png ${size.width}x${height} at ${report.path}`);
  for (const problem of problems) {
    const line = `WARNING ${name}: ${problem}`;
    console.log(line);
    warnings.push(line);
  }
}

// --- Main -----------------------------------------------------------------------------------------

const mira = await login(ACCOUNTS.mira);
const larkspur = await login(ACCOUNTS.larkspur);
const miraHistory = await waitNoPendingBurn(mira);
const larkspurRequests = await api("GET", "/partner/redemptions?limit=100", larkspur.token);
const hasProof = miraHistory.some((item) => item.tx_hash);
const awaitsLarkspur = larkspurRequests.items.some((item) => item.status === "pending_partner");

const SCREENS = [
  { name: "landing", path: "/" },
  { name: "register", path: "/register" },
  { name: "login", path: "/login" },
  { name: "not-found", path: "/no-such-page" },
  { name: "dashboard", path: "/dashboard", as: "mira" },
  { name: "spend-dialog", path: "/dashboard", as: "mira", action: openSpendDialog },
  {
    name: "proof-panel",
    path: "/dashboard",
    as: "mira",
    action: openProofPanel,
    missing: !hasProof && "Mira has no operation with a tx_hash; run npm run seed",
  },
  { name: "business", path: "/business", as: "larkspur" },
  {
    name: "confirm-dialog",
    path: "/business",
    as: "larkspur",
    action: openConfirmDialog,
    skip:
      !awaitsLarkspur &&
      "no request awaits Larkspur Books; request a spend there as Mira to include it",
  },
];

mkdirSync(OUT_DIR, { recursive: true });
const chrome = await launchChrome();
try {
  const cdp = await connect(chrome.endpoint);
  const tabs = {
    anonymous: await openTab(cdp),
    mira: await openTab(cdp, mira),
    larkspur: await openTab(cdp, larkspur),
  };
  for (const screen of SCREENS) {
    if (screen.missing) {
      console.log(`WARNING ${screen.name}: ${screen.missing}`);
      warnings.push(screen.missing);
      continue;
    }
    if (screen.skip) {
      notes.push(`${screen.name}: skipped, ${screen.skip}`);
      continue;
    }
    for (const size of WIDTHS) {
      try {
        await shoot(tabs[screen.as ?? "anonymous"], screen, size);
      } catch (error) {
        const line = `WARNING ${size.width}-${screen.name}: ${error.message}`;
        console.log(line);
        warnings.push(line);
      }
    }
  }
  // Chrome may drop the socket before it answers Browser.close.
  await Promise.race([cdp.send("Browser.close").catch(() => {}), sleep(2000)]);
  cdp.close();
} finally {
  await chrome.close();
}

for (const note of notes) console.log(`note: ${note}`);
if (warnings.length) {
  console.log(`screens: ${warnings.length} warning(s)`);
  process.exit(1);
}
console.log("screens: all screens pass the layout check");
