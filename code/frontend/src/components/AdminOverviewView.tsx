import { useContent } from "../editable";
import { usePageMeta } from "../seo";
import { formatDate, formatPrice } from "../lib/format";
import type { AdminOverview } from "../lib/admin-sign-in-and-overview-figures-dashboard";
import { fill } from "../lib/text";
import { useAdminNav } from "../lib/useAdminNav";
import BarList from "./BarList";
import Logo from "./Logo";
import { Panel, Stat } from "./admin";
import OverviewPage, { type StatSpec } from "./admin/OverviewPage";

type Dict = Record<string, string>;
type Rows = [string, number][];

const pair = (label: string, n: number): [string, number] => [label, n];

/** A bar list, or "Nothing yet" when there is nothing to rank or the figures could not be read. */
function Chart({ rows }: { rows: Rows | null | undefined }) {
  const none = useContent<string>("admin.charts.none");
  return rows && rows.some((r) => r[1] > 0) ? <BarList rows={rows} /> : <p className="text-ink-soft">{none}</p>;
}

/** The four cards. Unreadable figures read "Nothing yet", never a zero. */
function useCards(o: AdminOverview | null): StatSpec[] {
  const t = useContent<Dict>("admin.stats");
  const none = useContent<string>("admin.charts.none");
  const figure = (n: number | undefined) => (o ? n : none);
  const note = (template: string, n: number) => (o ? fill(template, { n }) : undefined);
  return [
    { label: t.meetups, value: figure(o?.meetups), note: note(t.meetupsNote, o?.inProgress ?? 0), icon: "bookings", to: "/admin/meetups" },
    { label: t.organizers, value: figure(o?.organizers), icon: "people" },
    { label: t.cups, value: figure(o?.cups), note: note(t.cupsNote, o?.orders ?? 0), icon: "cart", to: "/admin/orders" },
    { label: t.paid, value: figure(o?.fullyPaid), note: note(t.paidNote, o?.settled ?? 0), icon: "check" },
  ];
}

/** Answers, what is still owed, and the three breakdowns under the charts. */
function Extras({ o }: { o: AdminOverview | null }) {
  const x = useContent<Dict>("admin.extras");
  const status = useContent<Dict>("admin.status");
  const none = useContent<string>("admin.charts.none");
  return (
    <>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 [&>*]:min-w-0">
        <Stat label={x.answers} value={o ? o.answers : none} note={o ? x.answersNote : undefined} icon="inbox" />
        <Stat label={x.outstanding} value={o ? formatPrice(o.outstanding) : none} note={o ? x.outstandingNote : undefined} icon="wallet" />
      </div>
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2 [&>*]:min-w-0">
        <Panel title={x.status}><Chart rows={o?.byStatus.map(([s, n]) => pair(status[s], n))} /></Panel>
        <Panel title={x.rsvp}>
          <Chart rows={o && [pair(x.going, o.going), pair(x.notGoing, o.notGoing), pair(x.noAnswer, o.noAnswer)]} />
        </Panel>
      </div>
      <Panel title={x.week}>
        <Chart rows={o?.perWeek.map(([day, n]) => pair(fill(x.weekOf, { date: formatDate(day, "medium") }), n))} />
      </Panel>
    </>
  );
}

/**
 * The figures at a glance. `overview` is what the server worked out; null means it could not be read,
 * and then every card and chart says so in words rather than showing zeros. `pending` draws the frame only.
 */
export default function AdminOverviewView({ overview, pending = false }: { overview: AdminOverview | null; pending?: boolean }) {
  usePageMeta("admin.title");
  const nav = useAdminNav();
  const c = useContent<Dict>("admin.charts");
  const title = useContent<string>("admin.pages.overview");
  const cards = useCards(overview);

  if (pending) return <OverviewPage title={title} nav={nav} brand={<Logo />} stats={[]} />;
  return (
    <OverviewPage title={title} nav={nav} brand={<Logo />} stats={cards}
      panels={[
        { title: c.month, content: <Chart rows={overview?.byMonth} /> },
        { title: c.kind, content: <Chart rows={overview?.byKind} /> },
        { title: c.venue, content: <Chart rows={overview?.byVenue} /> },
      ]}>
      <Extras o={overview} />
    </OverviewPage>
  );
}
