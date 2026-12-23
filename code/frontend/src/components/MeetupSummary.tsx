import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { currentStep } from "../lib/meetups";
import { slotLabel } from "../lib/when";
import { btnPrimary, chip, chipOn, panel } from "../lib/ui";
import type { Meetup } from "../lib/types";
import Icon from "./Icon";

/** A meetup in progress: when, where and the four steps on the left; how many have answered, and the way in, in a column of their own on the right. */
export default function MeetupSummary({ meetup: m, venue, answered }: { meetup: Meetup; venue?: string; answered: number }) {
  const days = useContent<string[]>("time.days");
  const steps = useContent<string[]>("pages.meetups.steps");
  const step = currentStep(m.status);
  const total = m.people.length;
  const share = total ? Math.min(100, Math.round((answered / total) * 100)) : 0;
  return (
    <article data-record={`meetups:${m.id}`} className={`${panel} grid grid-cols-[minmax(0,1fr)] gap-8 p-6 sm:p-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,18rem)] lg:gap-12`}>
      <div className="flex min-w-0 flex-col gap-8">
        <div>
          <p className="text-xs tabular-nums text-ink-soft">{m.final_slot ? slotLabel(m.final_slot, days) : <T k="pages.meetups.noTime" />}</p>
          <h2 className="mt-2 break-words text-2xl font-semibold leading-tight">{m.title}</h2>
          {venue && <p className="mt-2 flex items-center gap-2 text-ink-soft"><Icon name="address" size={16} /><span className="min-w-0 break-words">{venue}</span></p>}
        </div>
        <ol className="mt-auto flex flex-wrap gap-2">
          {steps.map((s, i) => (
            <li key={s} aria-current={i === step ? "step" : undefined}
              className={`${chip} ${i === step ? chipOn : i > step ? "!border-line !text-ink-soft" : ""}`}>
              {i < step && <Icon name="check" size={14} />}{s}
            </li>
          ))}
        </ol>
      </div>
      <div className="flex min-w-0 flex-col gap-4 border-t border-line pt-6 lg:border-l lg:border-t-0 lg:pl-12 lg:pt-0">
        <p className="flex items-baseline gap-2 tabular-nums">
          <span data-count="" className="text-5xl font-semibold leading-none">{answered}</span>
          <span className="text-2xl text-ink-soft">/ {total}</span>
        </p>
        <T k="pages.meetups.answeredLabel" as="p" className="text-sm text-ink-soft" />
        <div aria-hidden="true" className="h-2 overflow-hidden rounded-full bg-ground">
          <div className="h-full rounded-full bg-accent" style={{ width: `${share}%` }} />
        </div>
        <Link to={`/meetups/${m.id}`} className={`${btnPrimary} mt-auto w-full`}><T k="pages.meetups.open_btn" /></Link>
      </div>
    </article>
  );
}
