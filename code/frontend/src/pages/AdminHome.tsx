import { useContent } from "../editable";
import { useCollection } from "../data";
import { cupsOf } from "../lib/drinks";
import { owing } from "../lib/meetups";
import { fill } from "../lib/text";
import { useAdminNav } from "../lib/useAdminNav";
import type { Meetup, MenuItem, Order, Venue } from "../lib/types";
import AdminGate from "../components/AdminGate";
import BarList from "../components/BarList";
import Logo from "../components/Logo";
import OverviewPage from "../components/admin/OverviewPage";

/** The figures at a glance: how many meetups, how many cups, how many bills are fully paid, and where they happen. */
export default function AdminHome() {
  const nav = useAdminNav();
  const meetups = useCollection<Meetup>("meetups", { pageSize: 200 });
  const orders = useCollection<Order>("orders", { pageSize: 500 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const t = useContent<Record<string, string>>("admin.stats");
  const c = useContent<Record<string, string>>("admin.charts");
  const title = useContent<string>("admin.pages.overview");

  const settled = meetups.items.filter((m) => m.status === "settled");
  const count = (keys: string[]): [string, number][] => {
    const map = new Map<string, number>();
    keys.filter(Boolean).forEach((k) => map.set(k, (map.get(k) ?? 0) + 1));
    return [...map.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
  };
  const kinds = new Map<string, number>();
  orders.items.forEach((o) => { const k = items.items.find((i) => i.id === o.item)?.kind ?? ""; if (k) kinds.set(k, (kinds.get(k) ?? 0) + o.qty); });
  const chart = (rows: [string, number][]) => (rows.length ? <BarList rows={rows} /> : <p className="text-ink-soft">{c.none}</p>);

  return (
    <AdminGate>
      <OverviewPage title={title} nav={nav} brand={<Logo />}
        stats={[
          { label: t.meetups, value: meetups.total, note: fill(t.meetupsNote, { n: meetups.items.filter((m) => m.status !== "settled").length }), icon: "bookings", to: "/admin/meetups" },
          { label: t.organizers, value: new Set(meetups.items.map((m) => m.organizer)).size, icon: "people" },
          { label: t.cups, value: cupsOf(orders.items), note: fill(t.cupsNote, { n: orders.total }), icon: "cart", to: "/admin/orders" },
          { label: t.paid, value: settled.filter((m) => owing(m).length === 0).length, note: fill(t.paidNote, { n: settled.length }), icon: "check" },
        ]}
        panels={[
          { title: c.month, content: chart(count(meetups.items.map((m) => (m.final_slot ?? m.slots[0] ?? "").slice(0, 7)))) },
          { title: c.kind, content: chart([...kinds.entries()].sort((a, b) => b[1] - a[1])) },
          { title: c.venue, content: chart(count(meetups.items.map((m) => venues.items.find((v) => v.id === m.venue)?.name ?? ""))) },
        ]} />
    </AdminGate>
  );
}
