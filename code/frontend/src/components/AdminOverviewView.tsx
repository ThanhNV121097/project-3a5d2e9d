import type { ReactNode } from "react";
import { useContent } from "../editable";
import { formatDate, formatPrice } from "../lib/format";
import type { AdminOverview } from "../lib/mock/admin-sign-in-and-overview-figures-dashboard";
import { fill } from "../lib/text";
import { useAdminNav } from "../lib/useAdminNav";
import BarList from "./BarList";
import Logo from "./Logo";
import { Panel, Stat } from "./admin";
import OverviewPage from "./admin/OverviewPage";

type Dict = Record<string, string>;

/**
 * The figures at a glance. `overview` is what the server worked out; null means it could not be read,
 * and then every card and chart says so in words rather than showing zeros. `pending` draws the frame only.
 */
export default function AdminOverviewView({ overview: o, pending = false }: { overview: AdminOverview | null; pending?: boolean }) {
  const nav = useAdminNav();
  const t = useContent<Dict>("admin.stats");
  const c = useContent<Dict>("admin.charts");
  const x = useContent<Dict>("admin.extras");
  const status = useContent<Dict>("admin.status");
  const title = useContent<string>("admin.pages.overview");

  const chart = (rows: [string, number][] | undefined): ReactNode =>
    rows && rows.some((r) => r[1] > 0) ? <BarList rows={rows} /> : <p className="text-ink-soft">{c.none}</p>;
  const pair = (label: string, n: number): [string, number] => [label, n];
  const figure = (n: number | undefined) => (o ? n : c.none);
  const note = (template: string, n: number) => (o ? fill(template, { n }) : undefined);

  if (pending) return <OverviewPage title={title} nav={nav} brand={<Logo />} stats={[]} />;

  return (
    <OverviewPage title={title} nav={nav} brand={<Logo />}
      stats={[
        { label: t.meetups, value: figure(o?.meetups), note: note(t.meetupsNote, o?.inProgress ?? 0), icon: "bookings", to: "/admin/meetups" },
        { label: t.organizers, value: figure(o?.organizers), icon: "people" },
        { label: t.cups, value: figure(o?.cups), note: note(t.cupsNote, o?.orders ?? 0), icon: "cart", to: "/admin/orders" },
        { label: t.paid, value: figure(o?.fullyPaid), note: note(t.paidNote, o?.settled ?? 0), icon: "check" },
      ]}
      panels={[
        { title: c.month, content: chart(o?.byMonth) },
        { title: c.kind, content: chart(o?.byKind) },
        { title: c.venue, content: chart(o?.byVenue) },
      ]}>
      <div className="grid gap-3 sm:grid-cols-2">
        <Stat label={x.answers} value={figure(o?.answers)} note={o ? x.answersNote : undefined} icon="inbox" />
        <Stat label={x.outstanding} value={o ? formatPrice(o.outstanding) : c.none} note={o ? x.outstandingNote : undefined} icon="wallet" />
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <Panel title={x.status}>
          {chart(o?.byStatus.map(([s, n]) => pair(status[s], n)))}
        </Panel>
        <Panel title={x.rsvp}>
          {chart(o && [pair(x.going, o.going), pair(x.notGoing, o.notGoing), pair(x.noAnswer, o.noAnswer)])}
        </Panel>
      </div>
      <Panel title={x.week}>
        {chart(o?.perWeek.map(([day, n]) => pair(fill(x.weekOf, { date: formatDate(day, "medium") }), n)))}
      </Panel>
    </OverviewPage>
  );
}
