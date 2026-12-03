import { type CSSProperties, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api/endpoints.ts";
import type { HistoryItem, Wallet } from "../api/types.ts";
import { useSession } from "../auth/SessionContext.tsx";
import { balancesByIssuer } from "../chain/reads.ts";
import { Footer } from "../components/Footer.tsx";
import { Header } from "../components/Header.tsx";
import { IssuerLines } from "../components/IssuerLines.tsx";
import { CopyButton, ProofPanel } from "../components/ProofPanel.tsx";
import { SessionNav } from "../components/SessionNav.tsx";
import { SpendDialog } from "../components/SpendDialog.tsx";
import { Empty, ErrorState, Loading } from "../components/States.tsx";
import { StatusBadge } from "../components/StatusBadge.tsx";
import { colorOf, initial, partnerColors } from "../domain/colors.ts";
import { formatDateTime, formatLt, formatLtDelta, formatRub, shortHex } from "../domain/format.ts";
import { isPending } from "../domain/status.ts";
import { useQuery } from "../hooks/useQuery.ts";
import "./CustomerDashboard.css";

/** A history response and when its request started, to tell answers before and after an action. */
interface HistorySnapshot {
  items: HistoryItem[];
  startedAt: number;
  /** The API returned every item (fewer than its page limit), so totals over them are true. */
  complete: boolean;
}

export function CustomerDashboard() {
  const { session } = useSession();
  const address = session?.user.ethereum_address ?? "";

  const partnersQuery = useQuery("partners", (signal) => api.partners(signal));
  const partners = useMemo(
    () =>
      (partnersQuery.data?.items ?? [])
        .filter((p) => p.status === "active")
        .sort((a, b) => a.created_at.localeCompare(b.created_at) || a.id.localeCompare(b.id)),
    [partnersQuery.data],
  );
  const colors = useMemo(() => partnerColors(partners), [partners]);

  const history = useQuery<HistorySnapshot>(
    "history",
    async (signal) => {
      const startedAt = Date.now();
      const page = await api.history(signal);
      return { items: page.items, startedAt, complete: page.items.length < page.limit };
    },
    { pollMs: (data) => (data?.items.some((i) => isPending(i.status)) ? 2000 : null) },
  );

  // The wallet (spec 001, Behavior 5): on mount, after the customer's spend request, and once
  // whenever a history item leaves a pending status; never polled, never on focus, and never
  // while a history item is pending_blockchain (each wallet call makes the backend overwrite its
  // balance with the chain's, which races the confirmation of a burn). `want` holds the time of
  // the latest reason to load: a history answer requested after it, with no burn in flight,
  // releases the load.
  const wallet = useWallet();
  const [want, setWant] = useState<number | null>(0);
  const [settled, setSettled] = useState(0);
  const lastStatuses = useRef<Map<string, string> | null>(null);
  const wantWallet = useCallback(() => setWant((w) => Math.max(w ?? 0, Date.now())), []);

  useEffect(() => {
    const snapshot = history.data;
    if (!snapshot) return;
    const before = lastStatuses.current;
    lastStatuses.current = new Map(snapshot.items.map((i) => [i.id, i.status]));
    if (!before) return;
    // An item that was pending, or that we had not seen, is now final: balances changed.
    const changed = snapshot.items.some((i) => {
      const was = before.get(i.id);
      return (was === undefined || isPending(was)) && !isPending(i.status);
    });
    if (changed) {
      setWant((w) => Math.max(w ?? 0, snapshot.startedAt));
      setSettled((n) => n + 1);
    }
  }, [history.data]);

  const loadWallet = wallet.load;
  useEffect(() => {
    if (want === null) return;
    const snapshot = history.data;
    if (!snapshot) {
      // The history failed before its first answer: nothing tells us about a burn in flight.
      if (history.error) {
        setWant(null);
        loadWallet();
      }
      return;
    }
    if (snapshot.startedAt < want) return;
    if (snapshot.items.some((i) => i.status === "pending_blockchain")) return;
    setWant(null);
    loadWallet();
  }, [want, history.data, history.error, loadWallet]);

  // Balance by issuer reads the chain directly (no backend call); it changes only when an
  // operation becomes final.
  const partnerIds = partners.map((p) => p.id);
  const issuers = useQuery(
    `issuers:${address}:${partnerIds.join(",")}:${settled}`,
    () => balancesByIssuer(address, partnerIds),
    { enabled: Boolean(address) && partnerIds.length > 0 },
  );

  const [spendOpen, setSpendOpen] = useState(false);
  const refetchHistory = history.refetch;
  // A wallet load waits for a fresh history answer, so ask for one.
  const reloadWallet = useCallback(() => {
    wantWallet();
    refetchHistory();
  }, [wantWallet, refetchHistory]);

  // The proof shows the chosen row, or by default the newest one with a hash.
  const items = history.data?.items ?? [];
  const [chosenId, setChosenId] = useState<string | null>(null);
  const withHash = items.filter((i) => i.tx_hash !== "");
  const selected = withHash.find((i) => i.id === chosenId) ?? withHash[0];
  const proofRef = useRef<HTMLElement>(null);
  const choose = (id: string) => {
    setChosenId(id);
    // Stacked layout: the proof is below the history, so bring it into view.
    if (window.matchMedia("(max-width: 1100px)").matches) {
      const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      proofRef.current?.scrollIntoView({ behavior: reduce ? "auto" : "smooth", block: "start" });
    }
  };

  const holds = items.filter((i) => i.kind === "redemption" && isPending(i.status));
  const writing = holds.some((i) => i.status === "pending_blockchain");

  return (
    <>
      <Header>
        <SessionNav />
      </Header>
      <main className="wrap cd">
        <section className="panel cd-bal" aria-labelledby="h-bal">
          <h1 id="h-bal">Your balance</h1>
          <BalanceBlock
            wallet={wallet}
            onRetry={reloadWallet}
            onSpend={() => setSpendOpen(true)}
            holds={holds}
            writing={writing}
            colors={colors}
          />
          {address && (
            <div className="cd-wallet">
              <h2 className="cd-h3">Your LoyaltyHub wallet</h2>
              <p className="cd-address">
                <span className="mono" title={address}>
                  {shortHex(address, 6, 4)}
                </span>
                <CopyButton value={address} label="Copy the wallet address" />
              </p>
              <p>
                LoyaltyHub keeps this wallet's key and signs your redemption when the partner
                confirms it.
              </p>
            </div>
          )}
        </section>

        <section className="panel cd-iss" aria-labelledby="h-iss">
          <h2 id="h-iss">Partners and your LT by issuer</h2>
          <p className="muted cd-lede">
            Each LT remembers the partner that issued it. When you spend, the contract uses this to
            work out what the partners owe each other.
          </p>
          {partnersQuery.loading ? (
            <Loading rows={3} label="Loading partners" />
          ) : partnersQuery.error && !partnersQuery.data ? (
            <ErrorState error={partnersQuery.error} onRetry={partnersQuery.refetch} />
          ) : partners.length === 0 ? (
            <Empty>No partners are active yet.</Empty>
          ) : (
            <>
              {issuers.error ? (
                <div className="cd-notice" role="status">
                  <span>Can't reach the local chain, so the amounts by issuer are hidden.</span>
                  <button type="button" className="btn btn-small" onClick={issuers.refetch}>
                    Retry
                  </button>
                </div>
              ) : null}
              <IssuerLines
                partners={partners}
                colors={colors}
                amounts={issuers.error ? undefined : issuers.data}
              />
              {!issuers.error && issuers.loading && address && (
                <p className="muted cd-reading">Reading the amounts from the chain…</p>
              )}
            </>
          )}
          {history.data?.complete && items.length > 0 && <Totals items={items} />}
        </section>

        <section className="panel cd-hist" aria-labelledby="h-hist">
          <div className="panel-head">
            <h2 id="h-hist">History</h2>
            {items.some((i) => isPending(i.status)) && (
              <span className="muted">Updating every 2 seconds</span>
            )}
          </div>
          {history.loading ? (
            <Loading rows={4} label="Loading history" />
          ) : history.error && !history.data ? (
            <ErrorState error={history.error} onRetry={history.refetch} />
          ) : items.length === 0 ? (
            <Empty>
              No operations yet. Buy something at a partner and give your email at the till to earn
              LT.
            </Empty>
          ) : (
            <HistoryTable
              items={items}
              colors={colors}
              selectedId={selected?.id}
              onChoose={choose}
            />
          )}
        </section>

        <aside className="panel cd-proof" aria-labelledby="h-proof" ref={proofRef}>
          <h2 id="h-proof">Proof on the chain</h2>
          {history.loading ? (
            <Loading rows={4} label="Loading" />
          ) : selected ? (
            <ProofPanel
              txHash={selected.tx_hash}
              partners={partners}
              colors={colors}
              wallet={
                address && wallet.data ? { address, apiBalance: wallet.data.balance } : undefined
              }
              title={operationTitle(selected)}
            />
          ) : history.error && !history.data ? (
            <Empty>The proof appears when the history loads.</Empty>
          ) : (
            <Empty>Once an operation is written to the chain, its proof appears here.</Empty>
          )}
        </aside>
      </main>
      <Footer />

      <SpendDialog
        open={spendOpen}
        onClose={() => setSpendOpen(false)}
        partners={partners}
        colors={colors}
        available={wallet.data?.available ?? 0}
        onRequested={() => {
          setSpendOpen(false);
          reloadWallet();
        }}
        onInsufficient={reloadWallet}
        writing={writing}
      />
    </>
  );
}

interface WalletState {
  data: Wallet | undefined;
  error: unknown;
  loading: boolean;
  load: () => void;
}

/** GET /client/wallet only when `load` is called: no polling and no refetch on focus. */
function useWallet(): WalletState {
  const [state, setState] = useState<{ data?: Wallet; error: unknown }>({ error: null });
  const [run, setRun] = useState(0);

  useEffect(() => {
    if (run === 0) return;
    const controller = new AbortController();
    setState((s) => ({ data: s.data, error: null }));
    api.wallet(controller.signal).then(
      (data) => {
        if (!controller.signal.aborted) setState({ data, error: null });
      },
      (error: unknown) => {
        if (!controller.signal.aborted) setState((s) => ({ data: s.data, error }));
      },
    );
    return () => controller.abort();
  }, [run]);

  const load = useCallback(() => setRun((n) => n + 1), []);
  return {
    data: state.data,
    error: state.error,
    loading: state.data === undefined && !state.error,
    load,
  };
}

function BalanceBlock({
  wallet,
  onRetry,
  onSpend,
  holds,
  writing,
  colors,
}: {
  wallet: WalletState;
  onRetry: () => void;
  onSpend: () => void;
  holds: HistoryItem[];
  /** A spend is being written to the chain: no new request until it lands (spec 001, Risks). */
  writing: boolean;
  colors: ReadonlyMap<string, string>;
}) {
  if (wallet.error) return <ErrorState error={wallet.error} onRetry={onRetry} />;
  if (!wallet.data) return <Loading rows={3} label="Loading your balance" />;

  const { balance, reserved, available } = wallet.data;
  return (
    <>
      <p className={String(balance).length > 3 ? "cd-big long" : "cd-big"}>
        {balance}
        <span> LT</span>
      </p>
      <div className="cd-split">
        <p>
          <span className="muted">Available</span>
          <strong>{formatLt(available)}</strong>
        </p>
        <p>
          <span className="muted">Reserved</span>
          <strong>{formatLt(reserved)}</strong>
        </p>
      </div>
      {holds.map((hold) => (
        <div
          key={hold.id}
          className="cd-hold"
          style={{ "--c": colorOf(colors, hold.partner_id) } as CSSProperties}
        >
          <span className="bullet" aria-hidden="true">
            {initial(hold.partner_name)}
          </span>
          <p>
            <strong>
              {formatLt(Math.abs(hold.amount_lt))} at {hold.partner_name}
            </strong>
          </p>
          <StatusBadge status={hold.status} />
          <p className="muted">
            Requested {formatDateTime(hold.created_at)}.{" "}
            {hold.status === "pending_partner"
              ? `${hold.partner_name} confirms it at the till.`
              : "The partner confirmed it; the spend is being written to the chain."}
          </p>
        </div>
      ))}
      <p className="cd-rate">1 LT = 1 RUB off at any partner</p>
      <div className="cd-spend">
        <button
          type="button"
          className="btn btn-primary cd-spend-btn"
          disabled={available <= 0 || writing}
          aria-describedby={available <= 0 || writing ? "spend-hint" : undefined}
          onClick={onSpend}
        >
          Spend LT
        </button>
        {(available <= 0 || writing) && (
          <p className="muted" id="spend-hint">
            {writing
              ? "Your spend is being written to the chain. Spend LT opens again in a moment."
              : reserved > 0
                ? "All your LT are reserved by open requests."
                : "Nothing to spend yet: earn LT with a purchase at any partner."}
          </p>
        )}
      </div>
    </>
  );
}

/** Earned, spent and saved over the confirmed history (shown only when the history is complete). */
function Totals({ items }: { items: HistoryItem[] }) {
  let earned = 0;
  let spent = 0;
  for (const item of items) {
    if (item.status !== "confirmed") continue;
    if (item.kind === "accrual") earned += item.amount_lt;
    else spent += Math.abs(item.amount_lt);
  }
  return (
    <div className="cd-totals">
      <p>
        <span className="muted">Earned</span>
        <strong>{formatLt(earned)}</strong>
      </p>
      <p>
        <span className="muted">Spent</span>
        <strong>{formatLt(spent)}</strong>
      </p>
      <p>
        <span className="muted">Saved</span>
        <strong>{formatRub(spent)}</strong>
      </p>
    </div>
  );
}

function HistoryTable({
  items,
  colors,
  selectedId,
  onChoose,
}: {
  items: HistoryItem[];
  colors: ReadonlyMap<string, string>;
  selectedId: string | undefined;
  onChoose: (id: string) => void;
}) {
  return (
    <table className="table stack cd-table">
      <thead>
        <tr>
          <th>Operation</th>
          <th className="num">Amount</th>
          <th>Status</th>
          <th>Proof</th>
        </tr>
      </thead>
      <tbody>
        {items.map((item) => {
          const hasHash = item.tx_hash !== "";
          const isSelected = hasHash && item.id === selectedId;
          return (
            // The row's Show button is the keyboard path; the click on the row is a shortcut.
            <tr
              key={item.id}
              className={hasHash ? "selectable" : undefined}
              aria-selected={hasHash ? isSelected : undefined}
              onClick={hasHash ? () => onChoose(item.id) : undefined}
              style={{ "--c": colorOf(colors, item.partner_id) } as CSSProperties}
            >
              <td data-l="">
                <span className="cd-op">
                  <span
                    className={item.kind === "redemption" ? "cd-stop out" : "cd-stop"}
                    aria-hidden="true"
                  />
                  <span>
                    <strong>{operationName(item)}</strong>
                    <span className="cd-date">{formatDateTime(item.created_at)}</span>
                  </span>
                </span>
              </td>
              <td data-l="Amount" className="num cd-amount">
                {formatLtDelta(item.amount_lt)}
              </td>
              <td data-l="Status">
                <StatusBadge status={item.status} />
              </td>
              <td data-l="Proof">
                {hasHash ? (
                  <button
                    type="button"
                    className={isSelected ? "btn btn-small btn-ink" : "btn btn-small"}
                    aria-pressed={isSelected}
                    onClick={(event) => {
                      event.stopPropagation();
                      onChoose(item.id);
                    }}
                  >
                    {isSelected ? "Shown" : "Show"}
                  </button>
                ) : (
                  <span className="muted">{isPending(item.status) ? "Not yet" : "None"}</span>
                )}
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}

function operationName(item: HistoryItem): string {
  return `${item.kind === "redemption" ? "Spend at" : "Purchase at"} ${item.partner_name}`;
}

function operationTitle(item: HistoryItem): string {
  const verb = item.kind === "redemption" ? "spent" : "earned";
  return `${formatLt(Math.abs(item.amount_lt))} ${verb} at ${item.partner_name}, ${formatDateTime(item.created_at)}`;
}
