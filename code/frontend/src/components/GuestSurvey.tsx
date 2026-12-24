import { useEffect, useState, type FormEvent } from "react";
import { T, useContent } from "../editable";
import { GuestError, checkName, meetupMoved, sendAnswer } from "../lib/invite-page-survey-answers-rsvp-add-to-calendar-re";
import { saveGuest, setActiveCode, type Guest } from "../lib/mock/guest";
import { fill } from "../lib/text";
import { AREAS, BUDGETS, budgetLabel } from "../lib/survey";
import { slotLabel } from "../lib/when";
import { btnPrimary, chip, chipOn, field, fieldLabel, panel } from "../lib/ui";
import type { Meetup, Response } from "../lib/types";
import Icon from "./Icon";

function Chips({ options, value, onPick }: { options: { value: string; label: string }[]; value: string; onPick: (v: string) => void }) {
  return (
    <div className="flex flex-wrap gap-2">
      {options.map((o) => <button key={o.value} type="button" aria-pressed={value === o.value} onClick={() => onPick(o.value)} className={`${chip} ${value === o.value ? chipOn : ""}`}>{o.label}</button>)}
    </div>
  );
}

/** The few short questions: when, where, how much, what to drink, what to avoid. One person, their own answers. */
const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

export default function GuestSurvey({ meetup, guest, mine, onDone }: { meetup: Meetup; guest: Guest; mine?: Response; onDone: () => void }) {
  const days = useContent<string[]>("time.days");
  const takenText = useContent<string>("pages.join.form.taken");
  const failedText = useContent<string>("pages.join.form.failed");
  const limitedText = useContent<string>("pages.join.form.limited");
  const invalidText = useContent<string>("pages.join.form.invalid");
  const tooLongText = useContent<string>("pages.join.form.tooLong");
  const labels: Record<string, string> = {
    name: useContent<string>("pages.join.form.name"),
    favourite: useContent<string>("pages.join.form.favourite"),
    dietary: useContent<string>("pages.join.form.dietary"),
  };
  const [name, setName] = useState(guest.name);
  const [contact, setContact] = useState(guest.contact);
  const [free, setFree] = useState<string[]>(mine?.free_slots ?? []);
  const [area, setArea] = useState(mine?.area ?? "");
  const [budget, setBudget] = useState(mine?.budget ?? "");
  const [favourite, setFavourite] = useState(mine?.favourite ?? "");
  const [dietary, setDietary] = useState(mine?.dietary ?? "");
  const [problem, setProblem] = useState<{ kind: "taken" | "limited" | "invalid" | "failed"; field: string; code: string } | null>(null);
  // What the server says of the typed name, asked a moment after typing stops: a hint, the write's 409 is the authority.
  const [checked, setChecked] = useState({ name: "", state: "FREE" });
  const who = name.trim();
  const taken = Boolean(who) && !same(who, guest.name) && checked.name === who.toLowerCase() && checked.state === "TAKEN";
  const { id: meetupId, code: meetupCode } = meetup;

  useEffect(() => {
    if (!who || same(who, guest.name)) return undefined;
    const ctl = new AbortController();
    const timer = window.setTimeout(() => {
      checkName({ id: meetupId, code: meetupCode }, who, ctl.signal).then(
        (state) => setChecked({ name: who.toLowerCase(), state }),
        () => undefined,
      );
    }, 400);
    return () => {
      window.clearTimeout(timer);
      ctl.abort();
    };
  }, [who, guest.name, meetupId, meetupCode]);

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (taken) return;
    setProblem(null);
    try {
      await sendAnswer(meetup, who, { free_slots: free, area, budget, favourite: favourite.trim(), dietary: dietary.trim() }, Boolean(mine));
    } catch (err) {
      const e2 = err instanceof GuestError ? err : new GuestError(0);
      if (e2.detail === "SURVEY_CLOSED") {
        // The time was locked while the form was open: show the plan under this name.
        saveGuest(meetup.code, { name: who, contact: contact.trim() });
        meetupMoved();
        return;
      }
      if (e2.status === 429) setProblem({ kind: "limited", field: "", code: "" });
      else if (e2.status === 403 || e2.detail === "NAME_TAKEN") setProblem({ kind: "taken", field: "", code: "" });
      else if (e2.status === 422) setProblem({ kind: "invalid", field: e2.field, code: e2.detail });
      else setProblem({ kind: "failed", field: "", code: "" });
      return;
    }
    saveGuest(meetup.code, { name: who, contact: contact.trim() });
    setActiveCode(meetup.code);
    onDone();
  };
  const toggle = (slot: string) => setFree((f) => (f.includes(slot) ? f.filter((s) => s !== slot) : [...f, slot]));

  return (
    <form onSubmit={submit} className={`${panel} flex flex-col gap-8 p-6 sm:p-8`}>
      <div className="grid gap-5 sm:grid-cols-2">
        <div>
          <label htmlFor="guest-name" className={fieldLabel}><T k="pages.join.form.name" /></label>
          <input id="guest-name" required maxLength={30} autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} aria-invalid={taken || problem?.field === "name"} aria-describedby={taken ? "guest-name-taken" : undefined} className={field} />
          {taken && <p id="guest-name-taken" role="alert" className="mt-2 text-sm text-danger">{takenText}</p>}
        </div>
        <div>
          <label htmlFor="guest-contact" className={fieldLabel}><T k="pages.join.form.contact" /></label>
          <input id="guest-contact" maxLength={80} autoComplete="email" value={contact} onChange={(e) => setContact(e.target.value)} className={field} />
          <T k="pages.join.form.contactHint" as="p" className="mt-2 text-xs text-ink-soft" />
        </div>
      </div>
      <fieldset>
        <legend className={fieldLabel}><T k="pages.join.form.slots" /></legend>
        <T k="pages.join.form.slotsHint" as="p" className="mb-3 text-xs text-ink-soft" />
        <div className="grid gap-3 sm:grid-cols-2">
          {meetup.slots.map((s, i) => (
            <button key={s} type="button" aria-pressed={free.includes(s)} data-testid={`slot-${i}`} onClick={() => toggle(s)}
              className={`flex items-center justify-between gap-3 rounded border p-4 text-left font-medium tabular-nums transition-colors ${free.includes(s) ? "border-accent bg-ground" : "border-field hover:border-accent"}`}>
              {slotLabel(s, days)}
              <span aria-hidden="true" className={`inline-flex h-6 w-6 items-center justify-center rounded-sm ${free.includes(s) ? "bg-accent text-accent-ink" : "border border-field"}`}>{free.includes(s) && <Icon name="check" size={14} />}</span>
            </button>
          ))}
        </div>
      </fieldset>
      <div>
        <p className={fieldLabel}><T k="pages.join.form.area" /></p>
        <Chips options={AREAS.map((a) => ({ value: a, label: a }))} value={area} onPick={setArea} />
      </div>
      <div>
        <p className={fieldLabel}><T k="pages.join.form.budget" /></p>
        <Chips options={BUDGETS.map((b) => ({ value: b, label: budgetLabel(b) }))} value={budget} onPick={setBudget} />
      </div>
      <div className="grid gap-5 sm:grid-cols-2">
        <div>
          <label htmlFor="guest-favourite" className={fieldLabel}><T k="pages.join.form.favourite" /></label>
          <input id="guest-favourite" maxLength={80} aria-invalid={problem?.field === "favourite"} value={favourite} onChange={(e) => setFavourite(e.target.value)} className={field} />
        </div>
        <div>
          <label htmlFor="guest-dietary" className={fieldLabel}><T k="pages.join.form.dietary" /></label>
          <input id="guest-dietary" maxLength={120} aria-invalid={problem?.field === "dietary"} value={dietary} onChange={(e) => setDietary(e.target.value)} className={field} />
        </div>
      </div>
      {problem && (
        <p role="alert" className="text-sm text-danger">
          {problem.kind === "failed" && failedText}
          {problem.kind === "limited" && limitedText}
          {problem.kind === "taken" && takenText}
          {problem.kind === "invalid" && invalidText}
          {problem.kind === "invalid" && problem.code === "TOO_LONG" && labels[problem.field] && ` ${fill(tooLongText, { field: labels[problem.field] })}`}
        </p>
      )}
      <button type="submit" data-testid="submit-survey" disabled={taken} className={`${btnPrimary} self-start`}><T k="pages.join.form.submit" /></button>
    </form>
  );
}
