import type { CSSProperties, ReactNode } from "react";
import type { Partner } from "../api/types.ts";
import { Footer } from "../components/Footer.tsx";
import { Header } from "../components/Header.tsx";
import { HeroVideo } from "../components/HeroVideo.tsx";
import { Empty, ErrorState, Loading } from "../components/States.tsx";
import { TransitMap } from "../components/TransitMap.tsx";
import { CUSTOMER_COLOR, initial, PARTNER_COLORS, partnerColors } from "../domain/colors.ts";
import "./Landing.css";

/** What the partner section shows; the live route and the static build fill it differently. */
export type PartnersView =
  | { state: "loading" }
  | { state: "error"; error: unknown; retry: () => void }
  | { state: "ready"; partners: Partner[]; demo: boolean };

export interface LandingProps {
  /** Right side of the header: the session navigation, or static links. */
  nav: ReactNode;
  partners: PartnersView;
  /** Primary calls to action: links in the app, a note in the static build. */
  ctas: ReactNode;
  /** The action on the "Become a partner" card. */
  joinCta: ReactNode;
  /** Static build: describe the chain in plain words, without contract identifiers. */
  plainProof: boolean;
  /**
   * The contract's event names, for the proof section when plainProof is false. They come from the
   * live route so the static build holds none of them (scripts/check-static.mjs).
   */
  proofTerms?: ProofTerms;
  /** Hero clips in play order. */
  clips: readonly string[];
}

export interface ProofTerms {
  accrued: string;
  redeemed: string;
  consumed: string;
  debt: string;
}

const KF = PARTNER_COLORS[0] ?? "#00875A";
const LB = PARTNER_COLORS[1] ?? "#2453D6";
const NB = PARTNER_COLORS[2] ?? "#E07800";

/** Spec 001, Behavior 9–15: hero, how it works, partners, proof, value, closing call, footer. */
export function Landing({
  nav,
  partners,
  ctas,
  joinCta,
  plainProof,
  proofTerms,
  clips,
}: LandingProps) {
  return (
    <>
      <Header overlay>{nav}</Header>
      <main className="landing">
        <section className="hero" aria-labelledby="hero-title">
          <HeroVideo clips={clips} />
          <div className="wrap hero-inner">
            <h1 id="hero-title">One loyalty balance across local shops</h1>
            <p className="hero-lede">
              Earn LT at one partner shop and spend them at another: 1&nbsp;LT takes 1&nbsp;RUB off
              the bill.
            </p>
            <div className="cta">{ctas}</div>
          </div>
        </section>

        <HowItWorks />
        <PartnersSection view={partners} joinCta={joinCta} />
        <ProofSection terms={plainProof ? undefined : proofTerms} />
        <ValueSection />

        <section className="closing" aria-labelledby="closing-title">
          <div className="wrap">
            <div>
              <h2 id="closing-title">Try the demo</h2>
              <p>
                Create an account, earn LT at Kettle &amp; Fern and spend them at Larkspur Books.
              </p>
            </div>
            <div className="cta">{ctas}</div>
          </div>
        </section>
      </main>
      <Footer />
    </>
  );
}

function HowItWorks() {
  return (
    <section className="sec" id="how" aria-labelledby="how-title">
      <div className="wrap">
        <div className="sec-head">
          <h2 id="how-title">How it works</h2>
          <p>
            A customer collects LT at several partner shops and spends them at one. Each accrual and
            each spend is a transaction on a shared ledger.
          </p>
        </div>

        <div className="story">
          <div className="story-text">
            <p className="tag">Example</p>
            <h3>Mira spends 100&nbsp;LT at Larkspur Books</h3>
            <p className="story-lede">
              She earned them at three shops. The thicker the line, the more of her LT came from
              that shop.
            </p>
          </div>
          <figure className="story-map">
            <TransitMap />
          </figure>
          <ul className="key" aria-label="Map key">
            <li>
              <span className="sw" style={{ background: KF, height: 24 }} />
              <span>Kettle &amp; Fern: 70 LT spent, owes Larkspur 70 RUB</span>
            </li>
            <li>
              <span className="sw" style={{ background: LB }} />
              <span>Larkspur Books: 15 LT of its own, owes nothing</span>
            </li>
            <li>
              <span className="sw" style={{ background: NB }} />
              <span>Ninefold Bakery: 15 LT spent, owes Larkspur 15 RUB</span>
            </li>
            <li>
              <span className="sw sw-debt" />
              <span>Dashed: a debt the contract recorded</span>
            </li>
          </ul>
        </div>

        <ol className="steps">
          <li>
            <h3>Earn</h3>
            <p>
              Pay at a partner and get LT back, for example 10% of the bill at Kettle &amp; Fern.
              The accrual is written to the chain.
            </p>
          </li>
          <li>
            <h3>Spend at any partner</h3>
            <p>
              At another partner, ask to pay part of the bill with LT. The partner confirms at the
              till, and each LT takes 1&nbsp;RUB off.
            </p>
          </li>
          <li>
            <h3>Partners settle</h3>
            <p>
              The contract records who owes whom. Spend Kettle &amp; Fern's LT at Larkspur Books,
              and Kettle &amp; Fern owes Larkspur the same sum in rubles.
            </p>
          </li>
        </ol>

        <div className="note settle-note">
          <p>
            The contract keeps a running total of what each partner owes each other partner. The
            rubles themselves are paid between the shops outside the chain.
          </p>
          <p className="source">
            Source: the team's contract notes (BACKEND.md: "Track payments and settlement
            off-chain").
          </p>
        </div>
      </div>
    </section>
  );
}

/** White or ink text on a partner colour, whichever reads better (ink on orange). */
function textOn(hex: string): string {
  const n = Number.parseInt(hex.slice(1), 16);
  const channel = (shift: number) => {
    const c = ((n >> shift) & 255) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  };
  const luminance = 0.2126 * channel(16) + 0.7152 * channel(8) + 0.0722 * channel(0);
  return luminance > 0.2 ? "#111111" : "#ffffff";
}

function PartnersSection({ view, joinCta }: { view: PartnersView; joinCta: ReactNode }) {
  const demo = view.state === "ready" && view.demo;
  let body: ReactNode;
  if (view.state === "loading") {
    body = [0, 1, 2].map((n) => (
      <div key={n} className="card card-loading">
        <Loading rows={3} label="Loading partners" />
      </div>
    ));
  } else if (view.state === "error") {
    body = (
      <div className="card card-wide">
        <ErrorState error={view.error} onRetry={view.retry} />
      </div>
    );
  } else {
    const active = view.partners
      .filter((p) => p.status === "active")
      .sort((a, b) => a.created_at.localeCompare(b.created_at) || a.id.localeCompare(b.id));
    const colors = partnerColors(active);
    body =
      active.length === 0 ? (
        <div className="card card-wide">
          <Empty>No partner shops are active yet.</Empty>
        </div>
      ) : (
        active.map((p) => {
          const color = colors.get(p.id) ?? "#111111";
          return (
            <article key={p.id} className="card">
              <span
                className="bullet"
                style={{ "--c": color, color: textOn(color) } as CSSProperties}
                aria-hidden="true"
              >
                {initial(p.company_name)}
              </span>
              <h3>{p.company_name}</h3>
              <p className="rate">
                {p.bonus_percent === undefined ? "Rate not set" : `${p.bonus_percent}% back`}
              </p>
            </article>
          );
        })
      );
  }

  return (
    <section className="sec" id="partners" aria-labelledby="partners-title">
      <div className="wrap">
        <div className="sec-head">
          <div>
            {demo && <p className="tag">Demo partners</p>}
            <h2 id="partners-title">Partners</h2>
          </div>
          <p>
            {demo
              ? "Fictional shops from the demo set. LT earned at any of them can be spent at all of them."
              : "Shops in the program now. LT earned at any of them can be spent at all of them."}
          </p>
        </div>
        <div className="partners" aria-busy={view.state === "loading"}>
          {body}
          <article className="card join">
            <h3>Your shop on the map</h3>
            <p className="muted">Give LT to your customers and accept LT from theirs.</p>
            {joinCta}
          </article>
        </div>
      </div>
    </section>
  );
}

interface ProofEvent {
  color: string;
  term: keyof ProofTerms;
  plain: string;
  text: string;
  debt?: boolean;
}

const PROOF_EVENTS: ProofEvent[] = [
  {
    color: CUSTOMER_COLOR,
    term: "redeemed",
    plain: "Spend",
    text: "100 LT from Mira at Larkspur Books",
  },
  { color: KF, term: "consumed", plain: "LT used", text: "70 LT issued by Kettle & Fern" },
  { color: LB, term: "consumed", plain: "LT used", text: "15 LT issued by Larkspur Books" },
  { color: NB, term: "consumed", plain: "LT used", text: "15 LT issued by Ninefold Bakery" },
  {
    color: KF,
    term: "debt",
    plain: "Debt added",
    text: "Kettle & Fern owes Larkspur Books 70 RUB",
    debt: true,
  },
  {
    color: NB,
    term: "debt",
    plain: "Debt added",
    text: "Ninefold Bakery owes Larkspur Books 15 RUB",
    debt: true,
  },
];

/** With terms it names the contract's events; without them it says the same in plain words. */
function ProofSection({ terms }: { terms?: ProofTerms }) {
  return (
    <section className="sec" aria-labelledby="proof-title">
      <div className="wrap proof">
        <div>
          <h2 id="proof-title">Proof on the chain</h2>
          <p className="proof-lede">
            Every accrual and every spend is a transaction on a shared ledger. Anyone with access to
            the chain node can check it with the transaction hash:
          </p>
          <ul className="checks">
            <li>The block that holds the operation, and its time</li>
            {terms ? (
              <li>
                The events: <code>{terms.accrued}</code> for an accrual;{" "}
                <code>{terms.redeemed}</code> and <code>{terms.consumed}</code> for a spend, with
                the LT taken from each shop
              </li>
            ) : (
              <li>The accrual or the spend, and how many LT came from each shop</li>
            )}
            {terms ? (
              <li>
                The debts the spend added between partners: <code>{terms.debt}</code>
              </li>
            ) : (
              <li>The debts the spend added between partners</li>
            )}
            <li>Each customer's LT balance, as the token contract holds it</li>
          </ul>
          <div className="note proof-note">
            <p>
              <strong>Local test network.</strong> The demo runs on a local Ethereum test chain
              (Anvil, chain ID 31337). No real money moves.
            </p>
            <p>
              <strong>Custodial keys.</strong> LoyaltyHub keeps each customer's wallet key and signs
              the redemption authorization with it when the partner confirms. No browser wallet is
              needed; customers trust the service with that key.
            </p>
          </div>
        </div>

        <article className="ledger" aria-labelledby="ledger-title">
          <p className="tag">Example</p>
          <div className="ledger-head">
            <h3 id="ledger-title">Block 9</h3>
            <p>Mira spends 100 LT at Larkspur Books</p>
          </div>
          <p className="tx">
            Transaction{" "}
            <span
              className="hash"
              title="0x66c53f0a8e21b74d9c061fa5e8327b4cd0196ae752f8c3b10e94a7d241f69d0b"
            >
              0x66c5…9d0b
            </span>
          </p>
          <ol className="events">
            {PROOF_EVENTS.map((e) => (
              <li
                key={e.text}
                className={e.debt ? "debt" : undefined}
                style={{ "--c": e.color } as CSSProperties}
              >
                <b>{terms ? terms[e.term] : e.plain}</b>
                <span>{e.text}</span>
              </li>
            ))}
          </ol>
        </article>
      </div>
    </section>
  );
}

function ValueSection() {
  return (
    <section className="sec" aria-label="Value">
      <div className="wrap value">
        <div className="for-customers">
          <h3>For customers</h3>
          <ul>
            <li>One LT balance for every partner shop</li>
            <li>Spend at any partner: 1 LT takes 1 RUB off the bill</li>
            <li>
              A history of every operation; each confirmed one links to its transaction on the chain
              <span className="source">
                Source: the team's API returns the hash once an operation is confirmed
              </span>
            </li>
            <li>No browser wallet to install: the service keeps your wallet key</li>
          </ul>
        </div>
        <div className="for-business">
          <h3>For businesses</h3>
          <ul>
            <li>Customers of other partners come to spend their LT with you</li>
            <li>
              A loyalty program without building your own: join and give LT from the first sale
            </li>
            <li>
              The contract computes what partners owe each other
              <span className="source">Source: the team's contract demo run, 2026-12-03</span>
            </li>
            <li>
              An accrual is on the chain about half a second after the sale
              <span className="source">Measured on the local test chain, 2026-12-03</span>
            </li>
            <li>You confirm each spend at the till before it is written to the chain</li>
          </ul>
        </div>
      </div>
    </section>
  );
}
