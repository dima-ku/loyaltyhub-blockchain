import { type CSSProperties, useEffect, useRef, useState } from "react";
import { api } from "../api/endpoints.ts";
import type { Partner, PartnerStatus, Purchase, Redemption } from "../api/types.ts";
import { useSession } from "../auth/SessionContext.tsx";
import { ConfirmRedemptionDialog, type Decision } from "../components/ConfirmRedemptionDialog.tsx";
import { Dialog } from "../components/Dialog.tsx";
import { Footer } from "../components/Footer.tsx";
import { Header } from "../components/Header.tsx";
import { ProofPanel } from "../components/ProofPanel.tsx";
import { PurchaseForm } from "../components/PurchaseForm.tsx";
import { SessionNav } from "../components/SessionNav.tsx";
import { SettlementMap } from "../components/SettlementMap.tsx";
import { Empty, ErrorState, Loading } from "../components/States.tsx";
import { StatusBadge } from "../components/StatusBadge.tsx";
import { colorOf, initial, partnerColors } from "../domain/colors.ts";
import { formatDateTime, formatLt, formatRub } from "../domain/format.ts";
import { isPending } from "../domain/status.ts";
import { useQuery } from "../hooks/useQuery.ts";
import "./PartnerDashboard.css";

/** The partner account's own status (not an operation status, so not in domain/status.ts). */
const ACCOUNT: Record<PartnerStatus, { label: string; tone: string; note?: string }> = {
  active: { label: "Active", tone: "success" },
  pending: {
    label: "Waiting for activation by the LoyaltyHub admin",
    tone: "waiting",
    note: "You can record purchases once the admin activates your account and sets your bonus percent.",
  },
  inactive: {
    label: "Suspended",
    tone: "error",
    note: "Your account is suspended, so purchases are off. Contact the LoyaltyHub admin.",
  },
};

const byNewest = (a: { created_at: string }, b: { created_at: string }) =>
  Date.parse(b.created_at) - Date.parse(a.created_at);

function signedRub(amount: number): string {
  if (amount > 0) return `+${formatRub(amount)}`;
  if (amount < 0) return `−${formatRub(-amount)}`;
  return formatRub(0);
}

interface ProofTarget {
  hash: string;
  title: string;
}

/** /business: purchases, incoming requests and settlements of one partner (spec 001, 23–27). */
export function PartnerDashboard() {
  const { session } = useSession();
  const profile = useQuery("partner-profile", (signal) => api.partnerProfile(signal));
  const partners = useQuery("partners", (signal) => api.partners(signal));
  const purchases = useQuery("partner-purchases", (signal) => api.purchases(signal), {
    pollMs: (page) => (page?.items.some((p) => isPending(p.status)) ? 2000 : null),
  });
  const incoming = useQuery("partner-redemptions", (signal) => api.incomingRedemptions(signal), {
    // Every 5 s for new requests; every 2 s while a confirmed one is being written to the chain.
    pollMs: (page) => (page?.items.some((r) => r.status === "pending_blockchain") ? 2000 : 5000),
  });
  const settlements = useQuery("partner-settlements", (signal) => api.settlements(signal));

  const [reviewing, setReviewing] = useState<Redemption | null>(null);
  const [proof, setProof] = useState<ProofTarget | null>(null);
  const [lastPurchase, setLastPurchase] = useState<Purchase | undefined>(undefined);
  const [decided, setDecided] = useState<{ decision: Decision; redemption: Redemption } | null>(
    null,
  );

  // A redemption here that reaches Confirmed changes the debts: reload the totals.
  const confirmedIds = useRef<Set<string> | null>(null);
  const refetchSettlements = settlements.refetch;
  useEffect(() => {
    if (!incoming.data) return;
    const now = new Set(
      incoming.data.items.filter((r) => r.status === "confirmed").map((r) => r.id),
    );
    const before = confirmedIds.current;
    confirmedIds.current = now;
    if (before && [...now].some((id) => !before.has(id))) refetchSettlements();
  }, [incoming.data, refetchSettlements]);

  const me = profile.data;
  const selfId = me?.id ?? session?.user.partner_id ?? "";
  const active: readonly Partner[] = partners.data?.items ?? [];
  const colors = partnerColors(active);
  const selfColor = colorOf(colors, selfId);
  const company = me?.company_name ?? "Your business";
  const account = me ? (ACCOUNT[me.status] ?? ACCOUNT.inactive) : null;

  const requests = [...(incoming.data?.items ?? [])].sort(byNewest);
  const awaiting = requests.filter((r) => r.status === "pending_partner");
  const decidedRequests = requests.filter((r) => r.status !== "pending_partner");
  // Requests waiting for this partner come first; so does the line about the last decision.
  const incomingFirst = awaiting.length > 0 || decided !== null;
  const decidedLive = decided
    ? (requests.find((r) => r.id === decided.redemption.id) ?? decided.redemption)
    : null;
  const recent = lastPurchase
    ? (purchases.data?.items.find((p) => p.id === lastPurchase.id) ?? lastPurchase)
    : undefined;

  const disabledReason = !me
    ? "Loading your account…"
    : me.status === "active"
      ? undefined
      : (ACCOUNT[me.status]?.note ?? ACCOUNT.inactive.note);

  function onDecided(decision: Decision, redemption: Redemption) {
    setReviewing(null);
    setDecided({ decision, redemption });
    incoming.refetch();
  }

  const incomingPanel = (
    <section
      className={awaiting.length > 0 ? "panel pd-incoming is-hot" : "panel pd-incoming"}
      aria-labelledby="pd-incoming-title"
    >
      <div className="panel-head">
        <h2 id="pd-incoming-title">Incoming requests</h2>
        {awaiting.length > 0 && <span className="pd-count">{awaiting.length} awaiting you</span>}
      </div>
      {decided && decidedLive && (
        <div
          className={decided.decision === "rejected" ? "pd-decided is-rejected" : "pd-decided"}
          role="status"
        >
          <p>
            {decided.decision === "confirmed"
              ? `Confirmed: take ${formatRub(decidedLive.amount_lt)} off the bill.`
              : `Rejected. The customer keeps the ${formatLt(decidedLive.amount_lt)}.`}
          </p>
          {decided.decision === "confirmed" && <StatusBadge status={decidedLive.status} />}
        </div>
      )}
      {incoming.loading ? (
        <Loading rows={2} label="Loading requests" />
      ) : incoming.error && !incoming.data ? (
        <ErrorState error={incoming.error} onRetry={incoming.refetch} />
      ) : requests.length === 0 ? (
        <Empty>
          No requests yet. When a customer spends LT at {company}, the request appears here for you
          to confirm at the till.
        </Empty>
      ) : (
        <div className="table-wrap">
          <table className="table stack pd-table">
            <thead>
              <tr>
                <th scope="col">Requested</th>
                <th scope="col">Customer</th>
                <th scope="col" className="num">
                  LT
                </th>
                <th scope="col" className="num">
                  Discount
                </th>
                <th scope="col">Status</th>
                <th scope="col">
                  <span className="visually-hidden">Action</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {[...awaiting, ...decidedRequests].map((r) => (
                <tr
                  key={r.id}
                  className={r.status === "pending_partner" ? "pd-awaiting" : undefined}
                >
                  <td data-l="Requested">{formatDateTime(r.created_at)}</td>
                  <td data-l="Customer" className="pd-email">
                    {r.client_email || "—"}
                  </td>
                  <td data-l="LT" className="num">
                    {formatLt(r.amount_lt)}
                  </td>
                  <td data-l="Discount" className="num">
                    {formatRub(r.amount_lt)}
                  </td>
                  <td data-l="Status">
                    <StatusBadge status={r.status} />
                  </td>
                  <td
                    data-l={r.status === "pending_partner" ? "Action" : "Proof"}
                    className="pd-action"
                  >
                    {r.status === "pending_partner" ? (
                      <button
                        type="button"
                        className="btn btn-small btn-primary"
                        onClick={() => {
                          setDecided(null);
                          setReviewing(r);
                        }}
                      >
                        Review
                      </button>
                    ) : r.tx_hash ? (
                      <button
                        type="button"
                        className="btn btn-small"
                        onClick={() =>
                          setProof({
                            hash: r.tx_hash ?? "",
                            title: `Redemption of ${formatLt(r.amount_lt)} at ${company}, ${formatDateTime(r.created_at)}`,
                          })
                        }
                      >
                        Proof
                      </button>
                    ) : (
                      <span className="muted">—</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );

  return (
    <>
      <Header>
        <SessionNav />
      </Header>
      <main className="wrap pd">
        <section className="pd-profile" aria-labelledby="pd-title">
          <span
            className="bullet pd-station"
            style={{ "--c": selfColor } as CSSProperties}
            aria-hidden="true"
          >
            {initial(company)}
          </span>
          <div className="pd-who">
            <p className="pd-kicker">Partner dashboard</p>
            <h1 id="pd-title">{company}</h1>
          </div>
          {profile.loading ? (
            <Loading rows={1} label="Loading your account" />
          ) : profile.error && !me ? (
            <ErrorState error={profile.error} onRetry={profile.refetch} />
          ) : me && account ? (
            <dl className="pd-account">
              <div>
                <dt>Status</dt>
                <dd>
                  <span className={`badge tone-${account.tone} pd-account-badge`}>
                    {account.label}
                  </span>
                </dd>
              </div>
              <div>
                <dt>Bonus</dt>
                <dd className="pd-big">
                  {me.bonus_percent ? `${me.bonus_percent}% back` : "Not set yet"}
                </dd>
              </div>
            </dl>
          ) : null}
        </section>

        {incomingFirst && incomingPanel}

        <section className="panel pd-new" aria-label="New purchase">
          <PurchaseForm
            percent={me?.status === "active" ? me.bonus_percent : undefined}
            disabledReason={disabledReason}
            recent={recent}
            onCreated={(purchase) => {
              setLastPurchase(purchase);
              purchases.refetch();
            }}
          />
        </section>

        <section className="panel pd-settle" aria-labelledby="pd-settle-title">
          <div className="panel-head">
            <h2 id="pd-settle-title">Settlements</h2>
          </div>
          {settlements.loading ? (
            <Loading rows={2} label="Loading settlement totals" />
          ) : settlements.error && !settlements.data ? (
            <ErrorState error={settlements.error} onRetry={settlements.refetch} />
          ) : settlements.data ? (
            <div className="pd-totals">
              <p>
                <span className="muted">To pay</span>
                <strong>{formatRub(settlements.data.payable_to_platform)}</strong>
              </p>
              <p>
                <span className="muted">To receive</span>
                <strong>{formatRub(settlements.data.receivable_from_platform)}</strong>
              </p>
              <p>
                <span className="muted">Net</span>
                <strong>{signedRub(settlements.data.net)}</strong>
              </p>
            </div>
          ) : null}

          <h3 className="pd-sub">Debts with other partners</h3>
          {partners.loading || !selfId ? (
            <Loading rows={3} label="Loading partners" />
          ) : partners.error && !partners.data ? (
            <ErrorState error={partners.error} onRetry={partners.refetch} />
          ) : (
            <SettlementMap
              selfId={selfId}
              selfName={company}
              partners={active}
              colors={colors}
              totals={settlements.data}
            />
          )}
        </section>

        <section className="panel pd-purchases" aria-labelledby="pd-purchases-title">
          <div className="panel-head">
            <h2 id="pd-purchases-title">Purchases</h2>
          </div>
          {purchases.loading ? (
            <Loading rows={3} label="Loading purchases" />
          ) : purchases.error && !purchases.data ? (
            <ErrorState error={purchases.error} onRetry={purchases.refetch} />
          ) : !purchases.data?.items.length ? (
            <Empty>No purchases yet. Record the first one with the form above.</Empty>
          ) : (
            <div className="table-wrap">
              <table className="table stack pd-table">
                <thead>
                  <tr>
                    <th scope="col">Date</th>
                    <th scope="col">Receipt</th>
                    <th scope="col">Customer</th>
                    <th scope="col" className="num">
                      Bill
                    </th>
                    <th scope="col" className="num">
                      LT
                    </th>
                    <th scope="col">Status</th>
                    <th scope="col" className="pd-action">
                      Proof
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {[...purchases.data.items].sort(byNewest).map((p) => (
                    <tr key={p.id}>
                      <td data-l="Date">{formatDateTime(p.created_at)}</td>
                      <td data-l="Receipt" className="mono">
                        {p.external_id}
                      </td>
                      <td data-l="Customer" className="pd-email">
                        {p.client_email || "—"}
                      </td>
                      <td data-l="Bill" className="num">
                        {formatRub(p.amount_rub)}
                      </td>
                      <td data-l="LT" className="num">
                        +{formatLt(p.bonus_lt)}
                      </td>
                      <td data-l="Status">
                        <StatusBadge status={p.status} />
                      </td>
                      <td data-l="Proof" className="pd-action">
                        {p.tx_hash ? (
                          <button
                            type="button"
                            className="btn btn-small"
                            onClick={() =>
                              setProof({
                                hash: p.tx_hash ?? "",
                                title: `Purchase ${p.external_id}, ${formatDateTime(p.created_at)}`,
                              })
                            }
                          >
                            Proof
                          </button>
                        ) : (
                          <span className="muted">—</span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        {!incomingFirst && incomingPanel}
      </main>
      <Footer />

      <ConfirmRedemptionDialog
        redemption={reviewing}
        partnerName={company}
        onClose={() => setReviewing(null)}
        onDecided={onDecided}
        onStale={incoming.refetch}
      />
      <Dialog open={proof !== null} title="Proof on the chain" onClose={() => setProof(null)}>
        {proof && (
          <ProofPanel txHash={proof.hash} partners={active} colors={colors} title={proof.title} />
        )}
      </Dialog>
    </>
  );
}
