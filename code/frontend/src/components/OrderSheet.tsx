import { T } from "../editable";
import { formatPrice } from "../lib/format";
import type { OrderTotals } from "../lib/organizer-drink-totals-and-lock-orders";
import { useChoiceText } from "../lib/useChoiceText";
import { panel } from "../lib/ui";
import Grid from "./Grid";
import Initial from "./Initial";

/** What was ordered, read two ways: each person's cups with their price, or each drink with how many and for whom. The server sorts and sums; this draws them in the order received. */
export default function OrderSheet({ totals, view }: { totals: OrderTotals; view: "person" | "item" }) {
  const text = useChoiceText();
  if (view === "person") {
    const rows = totals.by_person;
    const waiting = totals.waiting_for;
    return (
      <>
        <Grid count={rows.length} max={3} phone={1}>
          {rows.map((r) => (
            <div key={r.name} data-record={`orders:${r.name}`} className={`${panel} flex h-full min-w-0 flex-col p-5`}>
              <div className="flex items-center gap-3">
                <Initial name={r.name} />
                <p className="min-w-0 flex-1 font-semibold">{r.name}</p>
              </div>
              <p className="mt-3 text-right text-lg font-semibold tabular-nums">{formatPrice(r.total)}</p>
              <ul className="mt-3 divide-y divide-line border-t border-line">
                {r.lines.map((l, i) => (
                  <li key={i} className="py-3">
                    <div className="flex items-start justify-between gap-3">
                      <span className="min-w-0 font-medium">{l.qty > 1 ? `${l.qty} × ` : ""}{l.item_name}</span>
                      <span className="shrink-0 text-sm tabular-nums">{formatPrice(l.line_total)}</span>
                    </div>
                    <span className="mt-1 block break-words text-sm text-ink-soft">{text(l)}</span>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </Grid>
        {waiting.length > 0 && (
          <p className="mt-6 text-sm text-ink-soft"><T k="pages.orders.waiting" /> {waiting.join(", ")}</p>
        )}
      </>
    );
  }
  return (
    <div className={`${panel} overflow-x-auto`}>
      <table className="w-full min-w-[560px] text-left">
        <thead>
          <tr className="border-b border-line text-xs text-ink-soft">
            <th scope="col" className="w-20 px-6 py-4 text-right font-medium"><T k="pages.orders.cols.qty" /></th>
            <th scope="col" className="px-3 py-4 font-medium"><T k="pages.orders.cols.drink" /></th>
            <th scope="col" className="px-3 py-4 font-medium"><T k="pages.orders.cols.who" /></th>
            <th scope="col" className="px-6 py-4 text-right font-medium"><T k="pages.orders.cols.amount" /></th>
          </tr>
        </thead>
        <tbody>
          {totals.by_drink.map((r) => (
            <tr key={[r.item, r.size, r.sugar, r.ice].join("|")} className="border-b border-line align-top last:border-0">
              <td className="px-6 py-4 text-right text-lg font-semibold tabular-nums">{r.cups}</td>
              <td className="min-w-0 px-3 py-4"><span className="block break-words font-semibold">{r.item_name}</span><span className="block text-xs text-ink-soft">{text({ size: r.size, sugar: r.sugar, ice: r.ice, note: "" })}</span></td>
              <td className="min-w-0 break-words px-3 py-4 text-ink-soft">{r.for.join(", ")}</td>
              <td className="whitespace-nowrap px-6 py-4 text-right tabular-nums">{formatPrice(r.amount)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
