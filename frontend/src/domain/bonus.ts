/** LT a purchase earns, as the backend computes it: floor(amount_rub × bonus_percent / 100). */
export function bonusFor(amountRub: number, percent: number): number {
  if (!Number.isInteger(amountRub) || amountRub <= 0) return 0;
  if (!Number.isInteger(percent) || percent < 1 || percent > 100) return 0;
  return Math.floor((amountRub * percent) / 100);
}

/** The smallest bill that earns at least 1 LT at this rate. */
export function minBillFor(percent: number): number {
  if (!Number.isInteger(percent) || percent < 1 || percent > 100) return 0;
  return Math.ceil(100 / percent);
}

/** A receipt number for the purchase form: R-YYMMDD-XXXX. */
export function receiptNumber(now: Date, random: () => number = Math.random): string {
  const yy = String(now.getFullYear() % 100).padStart(2, "0");
  const mm = String(now.getMonth() + 1).padStart(2, "0");
  const dd = String(now.getDate()).padStart(2, "0");
  const suffix = Math.floor(random() * 36 ** 4)
    .toString(36)
    .toUpperCase()
    .padStart(4, "0");
  return `R-${yy}${mm}${dd}-${suffix}`;
}
