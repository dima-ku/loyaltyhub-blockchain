import type { CSSProperties } from "react";
import type { Partner } from "../api/types.ts";
import { colorOf, initial } from "../domain/colors.ts";
import { formatLt } from "../domain/format.ts";

/**
 * The customer's LT by issuing partner, drawn as transit lines whose thickness is the amount
 * (spec 001, Behavior 20). Styles live in src/pages/CustomerDashboard.css (prefix `il-`).
 */
export function IssuerLines({
  partners,
  colors,
  amounts,
}: {
  /** Active partners in colour order. */
  partners: readonly Partner[];
  colors: ReadonlyMap<string, string>;
  /** LT by partner UUID; undefined hides the amounts (still loading, or the chain is down). */
  amounts: ReadonlyMap<string, number> | undefined;
}) {
  const max = amounts ? Math.max(0, ...amounts.values()) : 0;
  return (
    <ul className="il">
      {partners.map((partner) => {
        const amount = amounts?.get(partner.id);
        const color = colorOf(colors, partner.id);
        return (
          <li key={partner.id} style={{ "--c": color } as CSSProperties}>
            <span className="bullet" aria-hidden="true">
              {initial(partner.company_name)}
            </span>
            <span className="il-name">
              <strong>{partner.company_name}</strong>
              {partner.bonus_percent !== undefined && (
                <span className="muted">{partner.bonus_percent}% back</span>
              )}
            </span>
            {amount !== undefined && <strong className="il-amount">{formatLt(amount)}</strong>}
            {amounts && (
              <i
                className={amount ? "il-line" : "il-line zero"}
                style={{ "--h": `${thickness(amount ?? 0, max)}px` } as CSSProperties}
                aria-hidden="true"
              />
            )}
          </li>
        );
      })}
    </ul>
  );
}

/** Line thickness in px: 6 to 30 by share of the largest amount; zero is a 3px baseline. */
function thickness(amount: number, max: number): number {
  if (amount <= 0 || max <= 0) return 3;
  return Math.max(6, Math.round((30 * amount) / max));
}
