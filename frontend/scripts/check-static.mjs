// Checks the public landing build (dist-static/): it must hold no chain code or contract ABI and no
// heavy bookshop clip. Spec 001, Behavior 30 and AC15.
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";

const ROOT = "dist-static";
const FORBIDDEN = [
  "Accrued",
  "AllocationConsumed",
  "DebtIncreased",
  "balanceByIssuer",
  "JsonRpcProvider",
  "0xe7f1725E",
  "/client/wallet",
  "/partner/purchases",
];
const FORBIDDEN_FILES = ["4860892"];

if (!existsSync(join(ROOT, "index.html"))) {
  console.error(`check-static: ${ROOT}/index.html is missing; run vite build --mode static first`);
  process.exit(1);
}

const problems = [];
const walk = (dir) => {
  for (const entry of readdirSync(dir)) {
    const path = join(dir, entry);
    if (statSync(path).isDirectory()) walk(path);
    else {
      if (FORBIDDEN_FILES.some((name) => entry.includes(name))) problems.push(`file ${path}`);
      if (/\.(js|html|css)$/.test(entry)) {
        const text = readFileSync(path, "utf8");
        for (const word of FORBIDDEN) if (text.includes(word)) problems.push(`${word} in ${path}`);
      }
    }
  }
};
walk(ROOT);

if (problems.length) {
  console.error(
    `check-static: the public build holds what it must not:\n  ${problems.join("\n  ")}`,
  );
  process.exit(1);
}
console.log("check-static: dist-static is clean");
