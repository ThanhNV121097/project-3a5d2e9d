import type { ReactNode } from "react";
import { T, useContent } from "../editable";
import { formatPrice } from "../lib/format";
import { PARTS } from "../lib/habits";
import { h2, panel, wrap } from "../lib/ui";
import type { HabitsStats } from "../lib/habits-basic-personal-statistics";
import BarList from "./BarList";
import Eyebrow from "./Eyebrow";
import HabitsHistory from "./HabitsHistory";
import HeatGrid from "./HeatGrid";
import PageHead from "./PageHead";
import Select from "./Select";
import SuggestionPanel from "./SuggestionPanel";

function Figure({ k, children }: { k: string; children: ReactNode }) {
  return (
    <div className={`${panel} p-5`}>
      <p className="text-xs text-ink-soft"><T k={k} /></p>
      <p className="mt-2 text-3xl font-semibold tabular-nums">{children}</p>
    </div>
  );
}

interface Row { meetup: string; title: string; amount: number }

function Debts({ k, rows, who }: { k: string; rows: (Row & { name: string })[]; who: string }) {
  return (
    <div>
      <p className="text-xs font-medium text-ink-soft"><T k={k} /></p>
      <ul aria-label={who} className="mt-3 divide-y divide-line border-y border-line">
        {rows.map((d) => (
          <li key={`${d.meetup}-${d.name}`} className="flex items-baseline justify-between gap-4 py-3">
            <span className="min-w-0 break-words"><span className="font-semibold">{d.name}</span> <span className="text-ink-soft">· {d.title}</span></span>
            <span className="shrink-0 tabular-nums">{formatPrice(d.amount)}</span>
          </li>
        ))}
        {rows.length === 0 && <li className="py-3 text-ink-soft">—</li>}
      </ul>
    </div>
  );
}

/** Day-by-part counts as the heat grid reads them: one row per part of the day, seven days across. */
const gridOf = (cells: HabitsStats["free_grid"]): number[][] =>
  PARTS.map((p) => Array.from({ length: 7 }, (_, day) => cells.find((c) => c.day === day && c.part === p.toUpperCase())?.count ?? 0));

/** One person's pattern: figures, usual free times, who owes whom, usual drinks and venues, and the meetups they were at. */
export default function HabitsView({ stats }: { stats: HabitsStats }) {
  const viewing = useContent<string>("pages.habits.viewing");
  const cups = useContent<string>("pages.habits.drinks.unit");
  const visits = useContent<string>("pages.habits.venues.visits");
  const owesTitle = useContent<string>("pages.habits.money.owes");
  const owedTitle = useContent<string>("pages.habits.money.owed");
  const f = stats.figures;
  return (
    <>
      <section className="pb-16 pt-10 lg:pb-24">
        <div className={wrap}>
          <PageHead page="habits">
            <label htmlFor="habits-person" className="text-xs font-medium text-ink-soft">{viewing}</label>
            <Select id="habits-person" className="w-44" value={stats.person} onChange={() => undefined} options={[{ value: stats.person, label: stats.person }]} />
          </PageHead>
          <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Figure k="pages.habits.figures.attended"><span data-count="">{f.meetups}</span></Figure>
            <Figure k="pages.habits.figures.paidBill"><span data-count="">{f.times_paid}</span></Figure>
            <Figure k="pages.habits.figures.owes">{formatPrice(f.you_owe)}</Figure>
            <Figure k="pages.habits.figures.owed">{formatPrice(f.owed_to_you)}</Figure>
          </div>
          {f.meetups >= 2 && <div className="mt-8 empty:hidden"><SuggestionPanel key={stats.person} person={stats.person} /></div>}
          <div className="mt-8 grid grid-cols-[minmax(0,1fr)] items-stretch gap-8 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <div className={`${panel} p-4 sm:p-8`}>
              <T k="pages.habits.free.title" as="h2" className="text-xl font-semibold" />
              <T k="pages.habits.free.lede" as="p" className="mb-6 mt-2 text-sm text-ink-soft" />
              <HeatGrid grid={gridOf(stats.free_grid)} />
            </div>
            <div className={`${panel} flex flex-col gap-8 p-6 sm:p-8`}>
              <T k="pages.habits.money.title" as="h2" className="text-xl font-semibold" />
              <Debts k="pages.habits.money.owes" who={owesTitle} rows={stats.you_owe.map((d) => ({ ...d, name: d.payer }))} />
              <Debts k="pages.habits.money.owed" who={owedTitle} rows={stats.owed_to_you.map((d) => ({ ...d, name: d.person }))} />
            </div>
          </div>
          <div className="mt-8 grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-2">
            <div className={`${panel} p-6 sm:p-8`}>
              <T k="pages.habits.drinks.title" as="h2" className="mb-5 text-xl font-semibold" />
              {stats.top_drinks.length ? <BarList unit={cups} rows={stats.top_drinks.map((d) => [d.name, d.cups])} /> : <T k="pages.habits.drinks.none" as="p" className="text-ink-soft" />}
            </div>
            <div className={`${panel} p-6 sm:p-8`}>
              <T k="pages.habits.venues.title" as="h2" className="mb-5 text-xl font-semibold" />
              {stats.top_venues.length ? <BarList unit={visits} rows={stats.top_venues.map((v) => [v.name, v.visits])} /> : <T k="pages.habits.venues.none" as="p" className="text-ink-soft" />}
            </div>
          </div>
        </div>
      </section>
      {stats.history.length > 0 && (
        <section className="pb-16 lg:pb-24">
          <div className={wrap}>
            <Eyebrow k="pages.habits.history.eyebrow" />
            <T k="pages.habits.history.title" as="h2" className={`mt-6 ${h2}`} />
            <div className="mt-8"><HabitsHistory rows={stats.history} /></div>
          </div>
        </section>
      )}
    </>
  );
}
