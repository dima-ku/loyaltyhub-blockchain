import type { CSSProperties } from "react";
import type { Partner, Settlement } from "../api/types.ts";
import { ChainError } from "../chain/provider.ts";
import { type PairDebt, pairwiseDebts } from "../chain/reads.ts";
import { colorOf, initial } from "../domain/colors.ts";
import { formatRub } from "../domain/format.ts";
import { useQuery } from "../hooks/useQuery.ts";
import "../pages/PartnerDashboard.css";
import { Loading } from "./States.tsx";

const MIN_W = 6;
const MAX_W = 28;

interface Line {
  dir: "in" | "out";
  color: string;
  amount: number;
}

/** Thickness of a debt line: the largest debt on the map is MAX_W, others in proportion. */
function width(amount: number, max: number): number {
  return Math.round(MIN_W + ((MAX_W - MIN_W) * amount) / Math.max(max, 1));
}

/**
 * Debts between this partner and every other active partner, read from
 * LoyaltyProgram.debt in both directions and drawn as transit lines into and out of this
 * partner's station (spec 001, Behavior 27).
 */
export function SettlementMap({
  selfId,
  selfName,
  partners,
  colors,
  totals,
}: {
  selfId: string;
  selfName: string;
  /** Active partners, sorted or not; this partner is skipped. */
  partners: readonly Partner[];
  colors: ReadonlyMap<string, string>;
  /** The API's totals; when the pairs add up to something else, a line says why. */
  totals?: Settlement;
}) {
  const others = partners
    .filter((p) => p.id !== selfId)
    .sort((a, b) => a.created_at.localeCompare(b.created_at) || a.id.localeCompare(b.id));
  const ids = others.map((p) => p.id);
  const totalsKey = totals
    ? `${totals.payable_to_platform}/${totals.receivable_from_platform}`
    : "";
  const key = `debts:${selfId}:${ids.join(",")}:${totalsKey}`;

  const debts = useQuery(key, async () => ({ key, rows: await pairwiseDebts(selfId, ids) }), {
    enabled: ids.length > 0,
  });

  if (ids.length === 0) {
    return <p className="state muted">No other active partners yet, so there are no debts.</p>;
  }
  if (debts.loading) return <Loading rows={3} label="Reading debts from the chain" />;
  if (debts.error || !debts.data) {
    const message =
      debts.error instanceof ChainError ? debts.error.message : "Can't reach the local chain";
    return (
      <div className="smap-notice" role="alert">
        <span>{message}, so the partner pairs are hidden.</span>
        <button type="button" className="btn btn-small" onClick={debts.refetch}>
          Retry
        </button>
      </div>
    );
  }

  const byId = new Map<string, PairDebt>(debts.data.rows.map((row) => [row.partnerId, row]));
  const selfColor = colorOf(colors, selfId);
  const max = Math.max(0, ...debts.data.rows.flatMap((row) => [row.payable, row.receivable]));
  const sumPayable = debts.data.rows.reduce((sum, row) => sum + row.payable, 0);
  const sumReceivable = debts.data.rows.reduce((sum, row) => sum + row.receivable, 0);
  const differs =
    totals !== undefined &&
    debts.data.key === key &&
    (sumPayable !== totals.payable_to_platform ||
      sumReceivable !== totals.receivable_from_platform);

  return (
    <div className="smap-wrap">
      {differs && <p className="smap-notice">Includes partners that are no longer active.</p>}
      {max === 0 && <p className="muted">No debts with other partners yet.</p>}

      <div className="smap">
        <ul className="smap-rows">
          {others.map((partner) => {
            const row = byId.get(partner.id) ?? {
              partnerId: partner.id,
              payable: 0,
              receivable: 0,
            };
            const color = colorOf(colors, partner.id);
            const lines: Line[] = [];
            if (row.receivable > 0) lines.push({ dir: "in", color, amount: row.receivable });
            if (row.payable > 0) lines.push({ dir: "out", color: selfColor, amount: row.payable });
            return (
              <li key={partner.id} className="smap-row">
                <span
                  className="bullet"
                  style={{ "--c": color } as CSSProperties}
                  aria-hidden="true"
                >
                  {initial(partner.company_name)}
                </span>
                <span className="smap-track" aria-hidden="true">
                  {lines.length === 0 ? (
                    <i className="smap-line none" />
                  ) : (
                    lines.map((line) => (
                      <i
                        key={line.dir}
                        className={`smap-line ${line.dir}`}
                        style={
                          {
                            "--c": line.color,
                            "--w": `${width(line.amount, max)}px`,
                          } as CSSProperties
                        }
                      />
                    ))
                  )}
                </span>
                <p className="smap-text">
                  {row.receivable > 0 && (
                    <span>
                      <strong>{partner.company_name}</strong> owes you{" "}
                      <strong className="nowrap">{formatRub(row.receivable)}</strong>
                    </span>
                  )}
                  {row.payable > 0 && (
                    <span>
                      You owe <strong>{partner.company_name}</strong>{" "}
                      <strong className="nowrap">{formatRub(row.payable)}</strong>
                    </span>
                  )}
                  {lines.length === 0 && (
                    <span>
                      <strong>{partner.company_name}</strong>: no debts either way
                    </span>
                  )}
                </p>
              </li>
            );
          })}
        </ul>
        <div className="smap-self" aria-hidden="true">
          <span className="bullet" style={{ "--c": selfColor } as CSSProperties}>
            {initial(selfName)}
          </span>
        </div>
      </div>
      <p className="smap-self-name">{selfName} (you)</p>

      <p className="smap-key muted">
        <span className="smap-swatch" aria-hidden="true" />
        Dashed lines are debts the contract recorded, in the colour of the partner who owes. The
        arrow points to the partner who is owed; a thicker line is a larger debt. Partners pay them
        in rubles outside the chain.
      </p>
    </div>
  );
}
