/**
 * How a bill is shared. The organizer types the bill, the delivery fee, a
 * discount and a tip; the app answers what each person owes.
 *
 * Shares are rounded UP to the unit (1.000 ₫ by default) for everybody but the
 * person who paid, who covers the rounding — so the shares always add up to
 * exactly what was paid and nobody is asked for a 667 ₫ coin.
 */
export type SplitMode = "orders" | "equal" | "custom";

export interface SplitPerson { name: string; ordered: number; custom: number }
export interface Extras { bill: number; ship: number; discount: number; tip: number }
export interface SplitResult {
  shares: { name: string; amount: number }[];
  /** What the table has to pay in all. */
  payable: number;
  /** What the shares add up to. */
  assigned: number;
  /** payable − assigned: only ever not zero in custom mode or on a very small bill. */
  gap: number;
}

const sum = (xs: readonly number[]) => xs.reduce((a, b) => a + b, 0);

export function payable(e: Extras): number {
  return Math.max(0, e.bill + e.ship - e.discount + e.tip);
}

/** "1.250.000 ₫" or "1250000" typed into a box → 1250000. Anything else is 0. */
export function parseMoney(text: string): number {
  const digits = text.replace(/[^\d]/g, "");
  return digits ? Number(digits) : 0;
}

export function computeSplit(
  people: readonly SplitPerson[],
  extras: Extras,
  mode: SplitMode,
  opts: { payer?: string; unit?: number } = {},
): SplitResult {
  const pool = payable(extras);
  const unit = opts.unit ?? 1000;
  if (people.length === 0) return { shares: [], payable: pool, assigned: 0, gap: pool };
  if (mode === "custom") {
    const shares = people.map((p) => ({ name: p.name, amount: Math.max(0, Math.round(p.custom)) }));
    const assigned = sum(shares.map((s) => s.amount));
    return { shares, payable: pool, assigned, gap: pool - assigned };
  }
  const byOrders = mode === "orders" && people.some((p) => p.ordered > 0);
  const weights = people.map((p) => (byOrders ? Math.max(0, p.ordered) : 1));
  const total = sum(weights);
  const found = people.findIndex((p) => p.name === opts.payer);
  const payerAt = found >= 0 ? found : people.length - 1;
  const amounts = weights.map((w, i) => (i === payerAt ? 0 : Math.ceil((pool * w) / total / unit) * unit));
  amounts[payerAt] = Math.max(0, pool - sum(amounts));
  const assigned = sum(amounts);
  return { shares: people.map((p, i) => ({ name: p.name, amount: amounts[i] })), payable: pool, assigned, gap: pool - assigned };
}
