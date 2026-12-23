import { T } from "../editable";
import { summariseSurvey, type Answer } from "../lib/slots";
import { budgetLabel } from "../lib/survey";
import { panel } from "../lib/ui";

function Tile({ k, children }: { k: string; children: React.ReactNode }) {
  return (
    <div className={`${panel} min-w-0 p-5`}>
      <p className="text-xs font-medium text-ink-soft"><T k={k} /></p>
      <div className="mt-3">{children}</div>
    </div>
  );
}

function Ranked({ rows, label = (s: string) => s }: { rows: [string, number][]; label?: (s: string) => string }) {
  return (
    <ul className="flex flex-col gap-2">
      {rows.slice(0, 4).map(([name, n]) => (
        <li key={name} className="flex items-baseline justify-between gap-3">
          <span className="min-w-0 break-words">{label(name)}</span>
          <span className="text-xs tabular-nums text-ink-soft">{n}</span>
        </li>
      ))}
    </ul>
  );
}

/** What the group said besides when: where, how much, what to drink, and what nobody can eat. */
export default function SurveySummary({ answers }: { answers: readonly Answer[] }) {
  const s = summariseSurvey(answers);
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Tile k="pages.meetup.survey.areas"><Ranked rows={s.areas} /></Tile>
      <Tile k="pages.meetup.survey.budgets"><Ranked rows={s.budgets} label={budgetLabel} /></Tile>
      <Tile k="pages.meetup.survey.drinks"><Ranked rows={s.drinks} /></Tile>
      <Tile k="pages.meetup.survey.dietary">
        {s.dietary.length === 0 ? <T k="pages.meetup.survey.none" as="p" className="text-ink-soft" /> : (
          <ul className="flex flex-col gap-2">{s.dietary.map((d) => <li key={d.name}><span className="font-semibold">{d.name}</span> <span className="break-words text-ink-soft">{d.text}</span></li>)}</ul>
        )}
      </Tile>
    </div>
  );
}
