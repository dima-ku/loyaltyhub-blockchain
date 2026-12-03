/** Shortens a 0x-prefixed hash or address for display: 0x66c5…9d0b. */
export function shortHex(value: string, head = 4, tail = 4): string {
  if (!value.startsWith("0x") || value.length <= 2 + head + tail + 1) return value;
  return `${value.slice(0, 2 + head)}…${value.slice(-tail)}`;
}

/** Whole LT with a thin grouping, e.g. 1 250 LT. */
export function formatLt(amount: number): string {
  return `${formatInt(amount)} LT`;
}

/** Whole rubles, e.g. 1 250 RUB. */
export function formatRub(amount: number): string {
  return `${formatInt(amount)} RUB`;
}

function formatInt(amount: number): string {
  return new Intl.NumberFormat("en-US").format(amount).replace(/,/g, " ");
}

/** A signed LT delta for history rows: +80 LT, −100 LT. */
export function formatLtDelta(amount: number): string {
  if (amount === 0) return "0 LT";
  return `${amount > 0 ? "+" : "−"}${formatInt(Math.abs(amount))} LT`;
}

/** Date and time in the viewer's locale, short: 3 Dec 2026, 21:42. */
export function formatDateTime(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return new Intl.DateTimeFormat("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}
