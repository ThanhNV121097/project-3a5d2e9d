import { T } from "../editable";
import { formatPrice } from "../lib/format";
import { totalsByItem, totalsByPerson } from "../lib/drinks";
import { useChoiceText } from "../lib/useChoiceText";
import { panel } from "../lib/ui";
import type { MenuItem, Order } from "../lib/types";
import Grid from "./Grid";
import Initial from "./Initial";

/** What was ordered, read two ways: each person's cups with their price, or each drink with how many and for whom. */
export default function OrderSheet({ orders, items, view, waiting }: { orders: Order[]; items: MenuItem[]; view: "person" | "item"; waiting: string[] }) {
  const text = useChoiceText();
  const name = (id: string) => items.find((i) => i.id === id)?.name ?? id;
  if (view === "person") {
    const rows = totalsByPerson(orders);
    return (
      <>
        <Grid count={rows.length} max={3} phone={1}>
          {rows.map((r) => (
            <div key={r.person} data-record={`orders:${r.person}`} className={`${panel} flex h-full min-w-0 flex-col p-5`}>
              <div className="flex items-center gap-3">
                <Initial name={r.person} />
                <p className="min-w-0 flex-1 font-semibold">{r.person}</p>
              </div>
              <p className="mt-3 text-right text-lg font-semibold tabular-nums">{formatPrice(r.total)}</p>
              <ul className="mt-3 divide-y divide-line border-t border-line">
                {r.lines.map((l) => (
                  <li key={l.id} className="py-3">
                    <div className="flex items-start justify-between gap-3">
                      <span className="min-w-0 font-medium">{l.qty > 1 ? `${l.qty} × ` : ""}{name(l.item)}</span>
                      <span className="shrink-0 text-sm tabular-nums">{formatPrice(l.price * l.qty)}</span>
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
  // Most cups first, ties by drink name; each name once, alphabetical.
  const rows = totalsByItem(orders)
    .map((r) => ({ ...r, people: [...new Set(r.people)].sort((a, b) => a.localeCompare(b)) }))
    .sort((a, b) => b.qty - a.qty || name(a.item).localeCompare(name(b.item)));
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
          {rows.map((r) => (
            <tr key={r.key} className="border-b border-line align-top last:border-0">
              <td className="px-6 py-4 text-right text-lg font-semibold tabular-nums">{r.qty}</td>
              <td className="min-w-0 px-3 py-4"><span className="block break-words font-semibold">{name(r.item)}</span><span className="block text-xs text-ink-soft">{text({ size: r.size as "M" | "L", sugar: r.sugar, ice: r.ice as Order["ice"], note: "" })}</span></td>
              <td className="min-w-0 break-words px-3 py-4 text-ink-soft">{r.people.join(", ")}</td>
              <td className="whitespace-nowrap px-6 py-4 text-right tabular-nums">{formatPrice(r.total)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
