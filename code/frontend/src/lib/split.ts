/**
 * How a bill is shared. The organizer types the bill, the delivery fee, a
 * discount and a tip; the app answers what each person owes.
 *
 * Shares are rounded UP to the unit (1.000 ₫ by default) for everybody but the
 * person who paid, who covers the rounding — so the shares always add up to
 * exactly what was paid and nobody is asked for a 667 ₫ coin. When the payer's
 * left-over would be negative they pay 0 and the others give the excess back,
 * one unit each, the largest round-up first (ties: further down the list).
 *
 * This is the preview between a keystroke and the server's answer, and the whole
 * engine of the stand-alone /split. A meetup's own figures are the server's
 * (src/lib/split-the-bill-qr-transfer-and-mark-paid.ts); the rule is the same.
 * Amounts go through BigInt: a bill of 12 digits times a weight of 12 digits
 * is beyond 2^53.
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
  /** payable − assigned: only ever not zero in custom mode. */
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

const ceilDiv = (a: bigint, b: bigint) => (a + b - 1n) / b;

/** Every share but the payer's, rounded up to the unit; the payer's is what is left. */
function evenShares(weights: readonly bigint[], pool: number, payerAt: number, unit: number): number[] {
  const n = weights.length;
  const total = weights.reduce((a, b) => a + b, 0n);
  const P = BigInt(pool);
  const U = BigInt(unit);
  const round = weights.map((w, i) => (i === payerAt ? 0n : ceilDiv(P * w, total * U) * U));
  // How far each round-up went past the exact share, scaled by the total weight.
  const over = weights.map((w, i) => (i === payerAt ? 0n : round[i] * total - P * w));
  let others = round.reduce((a, b) => a + b, 0n);
  const order = Array.from({ length: n }, (_, i) => i)
    .filter((i) => i !== payerAt)
    .sort((a, b) => (over[a] === over[b] ? b - a : over[a] > over[b] ? -1 : 1));
  while (others > P) {
    let moved = false;
    for (const i of order) {
      if (others <= P) break;
      if (round[i] >= U) {
        round[i] -= U;
        others -= U;
        moved = true;
      }
    }
    if (!moved) break;
  }
  const amounts = round.map(Number);
  amounts[payerAt] = Number(P - others);
  return amounts;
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
  const found = people.findIndex((p) => p.name === opts.payer);
  const payerAt = found >= 0 ? found : 0;
  let amounts: number[];
  if (people.length === 1) {
    amounts = [pool];
  } else {
    const byOrders = mode === "orders" && people.some((p) => p.ordered > 0);
    const weights = people.map((p) => BigInt(byOrders ? Math.max(0, Math.round(p.ordered)) : 1));
    amounts = evenShares(weights, pool, payerAt, unit);
  }
  const assigned = sum(amounts);
  return { shares: people.map((p, i) => ({ name: p.name, amount: amounts[i] })), payable: pool, assigned, gap: pool - assigned };
}
