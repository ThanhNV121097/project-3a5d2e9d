import { useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { fill } from "../lib/text";
import type { SplitResult } from "../lib/split";

/** How much of the bill has come back: the payer's own share counts as paid, everyone else is ticked off by hand. */
export default function PaidProgress({ result, paid, payer }: { result: SplitResult; paid: string[]; payer: string }) {
  const collectedText = useContent<string>("pages.msplit.collected");
  const waiting = useContent<string>("pages.msplit.waiting");
  const waitingOne = useContent<string>("pages.msplit.waiting_one");
  const allPaid = useContent<string>("pages.msplit.allPaid");
  const isPaid = (name: string) => name === payer || paid.includes(name);
  const got = result.shares.filter((s) => isPaid(s.name)).reduce((n, s) => n + s.amount, 0);
  const left = result.shares.filter((s) => !isPaid(s.name)).length;
  const pct = result.assigned > 0 ? Math.round((got / result.assigned) * 100) : 0;
  return (
    <div className="mt-5" data-testid="paid-progress">
      <div className="flex items-baseline justify-between gap-4 text-sm">
        <span className="tabular-nums">{fill(collectedText, { a: formatPrice(got), b: formatPrice(result.assigned) })}</span>
        <span className="text-ink-soft">{left === 0 ? allPaid : fill(left === 1 ? waitingOne : waiting, { n: left })}</span>
      </div>
      <div className="mt-2 h-2 overflow-hidden rounded-full bg-ground"><div className="h-full rounded-full bg-accent transition-[width] duration-500" style={{ width: `${pct}%` }} /></div>
    </div>
  );
}
