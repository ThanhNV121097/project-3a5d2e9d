import { useContent } from "../editable";
import { useCollection } from "../data";
import { cupsOf } from "../lib/drinks";
import { owing } from "../lib/meetups";
import type { Meetup, MenuItem, Order } from "../lib/types";
import BarList from "./BarList";

/** An example of the overview's first screen, worked out from the same records: shown at the door only while the design is being looked at. */
export default function AdminPreview() {
  const meetups = useCollection<Meetup>("meetups", { pageSize: 200 });
  const orders = useCollection<Order>("orders", { pageSize: 500 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const t = useContent<Record<string, string>>("admin.stats");
  const c = useContent<Record<string, string>>("admin.charts");
  const title = useContent<string>("admin.preview.title");

  const settled = meetups.items.filter((m) => m.status === "settled");
  const kinds = new Map<string, number>();
  orders.items.forEach((o) => {
    const k = items.items.find((i) => i.id === o.item)?.kind ?? "";
    if (k) kinds.set(k, (kinds.get(k) ?? 0) + o.qty);
  });
  const rows = [...kinds.entries()].sort((a, b) => b[1] - a[1]).slice(0, 2);
  const figures: [string, number][] = [
    [t.meetups, meetups.total],
    [t.cups, cupsOf(orders.items)],
    [t.paid, settled.filter((m) => owing(m).length === 0).length],
  ];
  return (
    <div data-testid="admin-preview" className="mt-6 border-t border-line pt-5">
      <p className="text-sm font-semibold">{title}</p>
      <dl className="mt-4 grid grid-cols-3 gap-4">
        {figures.map(([label, value]) => (
          <div key={label} className="min-w-0">
            <dt className="text-xs text-ink-soft">{label}</dt>
            <dd className="mt-1 text-2xl font-semibold tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>
      {rows.length > 0 && (
        <>
          <p className="mt-5 text-xs font-medium text-ink-soft">{c.kind}</p>
          <div className="mt-3"><BarList rows={rows} /></div>
        </>
      )}
    </div>
  );
}
