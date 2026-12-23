import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import { currentStep } from "../lib/meetups";
import { slotLabel } from "../lib/when";
import { btnPrimary, btnSmall, chip, chipOn, panel } from "../lib/ui";
import type { Meetup } from "../lib/types";
import Icon from "./Icon";

/** A meetup in progress: when, where, and the four steps with the one it is on. */
export default function MeetupSummary({ meetup: m, venue, answered }: { meetup: Meetup; venue?: string; answered: number }) {
  const days = useContent<string[]>("time.days");
  const steps = useContent<string[]>("pages.meetups.steps");
  const step = currentStep(m.status);
  return (
    <article data-record={`meetups:${m.id}`} className={`${panel} flex flex-col gap-6 p-6 sm:p-8`}>
      <div className="flex items-start justify-between gap-4">
        <div className="min-w-0">
          <p className="text-xs tabular-nums text-ink-soft">{m.final_slot ? slotLabel(m.final_slot, days) : <T k="pages.meetups.noTime" />}</p>
          <h2 className="mt-2 line-clamp-2 break-words text-2xl font-semibold leading-tight">{m.title}</h2>
          {venue && <p className="mt-2 flex items-center gap-2 text-ink-soft"><Icon name="address" size={16} /><span className="min-w-0 break-words">{venue}</span></p>}
        </div>
        <Link to={`/meetups/${m.id}`} className={`${btnPrimary} ${btnSmall}`}><T k="pages.meetups.open_btn" /></Link>
      </div>
      <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
      <ol className="flex flex-wrap gap-2">
        {steps.map((s, i) => (
          <li key={s} aria-current={i === step ? "step" : undefined}
            className={`${chip} ${i === step ? chipOn : i > step ? "!border-line !text-ink-soft" : ""}`}>
            {i < step && <Icon name="check" size={14} />}{s}
          </li>
        ))}
      </ol>
      <p className="flex shrink-0 items-baseline gap-2 tabular-nums">
        <span data-count="" className="text-3xl font-semibold">{answered}</span>
        <span className="text-xl text-ink-soft">/ {m.people.length}</span>
        <T k="pages.meetups.answeredLabel" className="text-sm text-ink-soft" />
      </p>
      </div>
    </article>
  );
}
