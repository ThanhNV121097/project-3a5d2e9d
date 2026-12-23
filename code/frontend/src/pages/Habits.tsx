import { useState } from "react";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import { habitsFor, type Debt } from "../lib/habits";
import { formatPrice } from "../lib/format";
import { useSession } from "../lib/session";
import { h2, panel, wrap } from "../lib/ui";
import type { Meetup, MenuItem, Order, Response, Venue } from "../lib/types";
import BarList from "../components/BarList";
import Eyebrow from "../components/Eyebrow";
import HeatGrid from "../components/HeatGrid";
import HistoryTable from "../components/HistoryTable";
import PageHead from "../components/PageHead";
import Select from "../components/Select";
import SuggestionPanel from "../components/SuggestionPanel";

const sum = (d: Debt[]) => d.reduce((n, x) => n + x.amount, 0);

function Figure({ k, children }: { k: string; children: React.ReactNode }) {
  return (
    <div className={`${panel} p-5`}>
      <p className="text-xs text-ink-soft"><T k={k} /></p>
      <p className="mt-2 text-3xl font-semibold tabular-nums">{children}</p>
    </div>
  );
}

function Debts({ k, rows, other }: { k: string; rows: Debt[]; other: "to" | "person" }) {
  return (
    <div>
      <p className="text-xs font-medium text-ink-soft"><T k={k} /></p>
      <ul className="mt-3 divide-y divide-line border-y border-line">
        {rows.map((d) => (
          <li key={`${d.meetup}-${d.person}`} className="flex items-baseline justify-between gap-4 py-3">
            <span className="min-w-0 break-words"><span className="font-semibold">{d[other]}</span> <span className="text-ink-soft">· {d.title}</span></span>
            <span className="shrink-0 tabular-nums">{formatPrice(d.amount)}</span>
          </li>
        ))}
        {rows.length === 0 && <li className="py-3 text-ink-soft">—</li>}
      </ul>
    </div>
  );
}

/** What the history says about one person: usual free times, usual drinks, usual places, who pays and who owes. */
export default function Habits() {
  usePageMeta("pages.habits.title", "pages.habits.description");
  const session = useSession();
  const meetups = useCollection<Meetup>("meetups", { pageSize: 100 });
  const orders = useCollection<Order>("orders", { pageSize: 300 });
  const answers = useCollection<Response>("responses", { pageSize: 300 });
  const items = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const viewing = useContent<string>("pages.habits.viewing");
  const [picked, setPicked] = useState("");
  const people = [...new Set(meetups.items.flatMap((m) => m.people))].sort((a, b) => a.localeCompare(b));
  const me = picked || (people.includes(session?.name ?? "") ? (session?.name as string) : meetups.items[0]?.organizer ?? people[0] ?? "");
  const h = habitsFor(me, { meetups: meetups.items, orders: orders.items, responses: answers.items, items: items.items });
  const venueName = (id?: string) => venues.items.find((v) => v.id === id)?.name ?? "—";
  const past = meetups.items.filter((m) => m.status === "settled" && m.people.includes(me)).sort((a, b) => new Date(b.final_slot ?? 0).getTime() - new Date(a.final_slot ?? 0).getTime());

  return (
    <>
      <section className="pb-16 pt-10 lg:pb-24">
        <div className={wrap}>
          <PageHead page="habits">
            <label htmlFor="habits-person" className="text-xs font-medium text-ink-soft">{viewing}</label>
            <Select id="habits-person" className="w-44" value={me} onChange={setPicked} options={people.map((p) => ({ value: p, label: p }))} />
          </PageHead>
          <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Figure k="pages.habits.figures.attended"><span data-count="">{h.attended}</span></Figure>
            <Figure k="pages.habits.figures.paidBill"><span data-count="">{h.paidBill}</span></Figure>
            <Figure k="pages.habits.figures.owes">{formatPrice(sum(h.owes))}</Figure>
            <Figure k="pages.habits.figures.owed">{formatPrice(sum(h.owed))}</Figure>
          </div>
          {past.length >= 2 && <div className="mt-8"><SuggestionPanel key={me} person={me} /></div>}
          <div className="mt-8 grid grid-cols-[minmax(0,1fr)] items-stretch gap-8 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <div className={`${panel} p-4 sm:p-8`}>
              <T k="pages.habits.free.title" as="h2" className="text-xl font-semibold" />
              <T k="pages.habits.free.lede" as="p" className="mb-6 mt-2 text-sm text-ink-soft" />
              <HeatGrid grid={h.grid} />
            </div>
            <div className={`${panel} flex flex-col gap-8 p-6 sm:p-8`}>
              <T k="pages.habits.money.title" as="h2" className="text-xl font-semibold" />
              <Debts k="pages.habits.money.owes" rows={h.owes} other="to" />
              <Debts k="pages.habits.money.owed" rows={h.owed} other="person" />
            </div>
          </div>
          <div className="mt-8 grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-2">
            <div className={`${panel} p-6 sm:p-8`}>
              <T k="pages.habits.drinks.title" as="h2" className="mb-5 text-xl font-semibold" />
              {h.drinks.length ? <BarList rows={h.drinks} /> : <T k="pages.habits.drinks.none" as="p" className="text-ink-soft" />}
            </div>
            <div className={`${panel} p-6 sm:p-8`}>
              <T k="pages.habits.venues.title" as="h2" className="mb-5 text-xl font-semibold" />
              {h.venues.length ? <BarList rows={h.venues.map(([id, n]) => [venueName(id), n])} /> : <T k="pages.habits.venues.none" as="p" className="text-ink-soft" />}
            </div>
          </div>
        </div>
      </section>
      {past.length > 0 && (
        <section className="pb-16 lg:pb-24">
          <div className={wrap}>
            <Eyebrow k="pages.habits.history.eyebrow" />
            <T k="pages.habits.history.title" as="h2" className={`mt-6 ${h2}`} />
            <div className="mt-8"><HistoryTable meetups={past} venueName={venueName} /></div>
          </div>
        </section>
      )}
    </>
  );
}
