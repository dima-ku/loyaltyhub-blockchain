import type { Partner } from "../api/types.ts";

/** Line colours, given to partners in order of registration (spec 001, Behavior 8). */
export const PARTNER_COLORS = ["#00875A", "#2453D6", "#E07800", "#00838F", "#8A5A00", "#5B6B00"];
export const CUSTOMER_COLOR = "#D4006E";

export function partnerColors(partners: readonly Partner[]): Map<string, string> {
  const sorted = [...partners].sort(
    (a, b) => a.created_at.localeCompare(b.created_at) || a.id.localeCompare(b.id),
  );
  return new Map(
    sorted.map((p, i) => [p.id, PARTNER_COLORS[i % PARTNER_COLORS.length] ?? "#111111"]),
  );
}

/** A partner's line colour; partners outside the active list are grey. */
export function colorOf(colors: ReadonlyMap<string, string>, partnerId: string): string {
  return colors.get(partnerId) ?? INACTIVE_COLOR;
}

export const INACTIVE_COLOR = "#454545";

/** The first letter of a company name for its station bullet. */
export function initial(name: string): string {
  return (name.trim()[0] ?? "?").toUpperCase();
}
