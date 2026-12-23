import { useState, type FormEvent } from "react";
import { useSearchParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection } from "../data";
import { businessNow } from "../lib/format";
import { addDays } from "../lib/meetups";
import { createMeetup, MAX_VENUES, MeetupFieldError } from "../lib/mock/create-a-meetup-and-invite-link-meetups";
import { useSession } from "../lib/session";
import { btnPrimary, chip, chipOn, field, fieldLabel, h2 } from "../lib/ui";
import type { Venue } from "../lib/types";
import Icon, { type IconName } from "./Icon";
import InvitePreview from "./InvitePreview";
import PageHead from "./PageHead";
import SlotFields, { type SlotDraft } from "./SlotFields";
import { panel } from "../lib/ui";
import { useContent } from "../editable";

interface Problem { field: string; key: string }

/** What follows the button: the three things the organizer does next, so the form has an end in sight. */
function NextSteps() {
  const steps = useContent<{ icon: IconName; text: string }[]>("pages.newmeetup.next.items");
  return (
    <aside className={`${panel} hidden p-6 lg:block`}>
      <T k="pages.newmeetup.next.title" as="h2" className="text-lg font-semibold" />
      <ul className="mt-4 flex flex-col gap-4">
        {steps.map((s, i) => (
          <li key={s.text} className="flex items-start gap-3"><Icon name={s.icon} size={18} className="mt-0.5 text-accent" /><T k={`pages.newmeetup.next.items.${i}.text`} className="min-w-0" /></li>
        ))}
      </ul>
    </aside>
  );
}

/** The refusal the server names, shown under the part of the form it is about. */
function Refusal({ at, problem, id }: { at: string; problem: Problem | null; id: string }) {
  if (problem?.field !== at) return null;
  return <p id={id} role="alert" className="mt-3 text-sm text-danger"><T k={problem.key} /></p>;
}

export default function NewMeetupForm({ onCreated }: { onCreated: (made: { id: string; code: string }) => void }) {
  const session = useSession();
  const [params] = useSearchParams();
  const venues = useCollection<Venue>("venues", { pageSize: 20 });
  const today = businessNow().day;
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [slots, setSlots] = useState<SlotDraft[]>([{ day: addDays(today, 3), time: "15:00" }, { day: addDays(today, 4), time: "10:00" }]);
  const [picked, setPicked] = useState<string[]>(() => (params.get("venue") ? [params.get("venue") as string] : []));
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<Problem | null>(null);

  const toggle = (id: string) => setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : p.length < MAX_VENUES ? [...p, id] : p));
  const create = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (busy) return;
    setBusy(true);
    setProblem(null);
    try {
      onCreated(await createMeetup({ title, description, slots, venues: picked, organizer: session?.name ?? "" }));
    } catch (err) {
      setProblem(err instanceof MeetupFieldError ? { field: err.field, key: err.key } : { field: "form", key: "pages.newmeetup.errors.failed" });
      setBusy(false);
    }
  };

  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className="mx-auto max-w-page px-[var(--gutter)]">
        <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,400px)] lg:gap-16">
          <div className="flex min-w-0 flex-col gap-12">
            <PageHead page="newmeetup" />
            <form onSubmit={create} aria-busy={busy} className="flex flex-col gap-12">
              <div className="flex flex-col gap-5">
                <div>
                  <label htmlFor="meetup-title" className={fieldLabel}><T k="pages.newmeetup.fields.title" /></label>
                  <input id="meetup-title" required maxLength={80} value={title} onChange={(e) => setTitle(e.target.value)} aria-invalid={problem?.field === "title"} aria-describedby={problem?.field === "title" ? "problem-title" : undefined} className={field} />
                  <Refusal at="title" problem={problem} id="problem-title" />
                </div>
                <div>
                  <label htmlFor="meetup-description" className={fieldLabel}><T k="pages.newmeetup.fields.description" /></label>
                  <textarea id="meetup-description" rows={3} maxLength={300} value={description} onChange={(e) => setDescription(e.target.value)} aria-invalid={problem?.field === "description"} aria-describedby={problem?.field === "description" ? "problem-description" : undefined} className={`${field} !h-auto py-3`} />
                  <Refusal at="description" problem={problem} id="problem-description" />
                </div>
              </div>
              <div>
                <T k="pages.newmeetup.fields.when" as="h2" className={`${h2} !text-xl`} />
                <T k="pages.newmeetup.fields.whenLede" as="p" className="mb-5 mt-2 text-ink-soft" />
                <SlotFields slots={slots} onChange={setSlots} />
                <Refusal at="slots" problem={problem} id="problem-slots" />
              </div>
              <div>
                <T k="pages.newmeetup.fields.where" as="h2" className={`${h2} !text-xl`} />
                <T k="pages.newmeetup.fields.whereLede" as="p" className="mb-5 mt-2 text-ink-soft" />
                <div className="flex flex-wrap gap-2">
                  {venues.items.map((v) => (
                    <button key={v.id} type="button" aria-pressed={picked.includes(v.id)} onClick={() => toggle(v.id)} className={`${chip} !h-auto !whitespace-normal py-2 text-left ${picked.includes(v.id) ? chipOn : ""}`}>{v.name}</button>
                  ))}
                </div>
                <Refusal at="candidate_venues" problem={problem} id="problem-venues" />
              </div>
              <div>
                <button type="submit" disabled={busy} data-testid="create-meetup" className={`${btnPrimary} self-start`}>
                  <T k={busy ? "pages.newmeetup.fields.creating" : "pages.newmeetup.fields.create"} />
                </button>
                <Refusal at="form" problem={problem} id="problem-form" />
              </div>
            </form>
          </div>
          <div className="flex flex-col gap-6 lg:sticky lg:top-24">
            <InvitePreview title={title} description={description} slots={slots} venues={venues.items.filter((v) => picked.includes(v.id))} />
            <NextSteps />
          </div>
        </div>
      </div>
    </section>
  );
}
