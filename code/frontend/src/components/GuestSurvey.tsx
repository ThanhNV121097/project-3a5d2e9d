import { useState, type FormEvent } from "react";
import { T, useContent } from "../editable";
import { saveRecord, type Row } from "../data";
import { saveGuest, setActiveCode, type Guest } from "../lib/mock/guest";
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

export default function GuestSurvey({ meetup, guest, mine, answers = [], onDone }: { meetup: Meetup; guest: Guest; mine?: Response; answers?: Response[]; onDone: () => void }) {
  const days = useContent<string[]>("time.days");
  const takenText = useContent<string>("pages.join.form.taken");
  const failedText = useContent<string>("pages.join.form.failed");
  const [name, setName] = useState(guest.name);
  const [contact, setContact] = useState(guest.contact);
  const [free, setFree] = useState<string[]>(mine?.free_slots ?? []);
  const [area, setArea] = useState(mine?.area ?? "");
  const [budget, setBudget] = useState(mine?.budget ?? "");
  const [favourite, setFavourite] = useState(mine?.favourite ?? "");
  const [dietary, setDietary] = useState(mine?.dietary ?? "");
  const [failed, setFailed] = useState(false);
  // Another device's answer under this name: the write would be refused, so say so before it is tried.
  const taken = Boolean(name.trim()) && !same(name, guest.name) && answers.some((r) => same(r.name, name));

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (taken) return;
    const who = name.trim();
    setFailed(false);
    try {
      await saveRecord("responses", { id: mine?.id ?? "", meetup: meetup.id, name: who, free_slots: free, area, budget, favourite: favourite.trim(), dietary: dietary.trim(), rsvp: mine?.rsvp ?? "pending", _source: "owner" } as Row);
      if (!meetup.people.includes(who)) await saveRecord("meetups", { ...(meetup as unknown as Row), people: [...meetup.people, who] });
    } catch {
      setFailed(true);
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
          <input id="guest-name" required maxLength={30} autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} aria-invalid={taken} aria-describedby={taken ? "guest-name-taken" : undefined} className={field} />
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
          <input id="guest-favourite" maxLength={80} value={favourite} onChange={(e) => setFavourite(e.target.value)} className={field} />
        </div>
        <div>
          <label htmlFor="guest-dietary" className={fieldLabel}><T k="pages.join.form.dietary" /></label>
          <input id="guest-dietary" maxLength={120} value={dietary} onChange={(e) => setDietary(e.target.value)} className={field} />
        </div>
      </div>
      {failed && <p role="alert" className="text-sm text-danger">{failedText}</p>}
      <button type="submit" data-testid="submit-survey" disabled={taken} className={`${btnPrimary} self-start`}><T k="pages.join.form.submit" /></button>
    </form>
  );
}
