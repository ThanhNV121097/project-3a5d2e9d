import { useState, type FormEvent } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { T, useContent } from "../editable";
import { saveRecord, useCollection } from "../data";
import { usePageMeta } from "../seo";
import { businessNow } from "../lib/format";
import { slugCode, addDays } from "../lib/meetups";
import { toSlot } from "../lib/slots";
import { useSession } from "../lib/session";
import { btnOutline, btnPrimary, chip, chipOn, field, fieldLabel, h1, h2, panel, wrap } from "../lib/ui";
import type { Venue } from "../lib/types";
import CopyLink from "../components/CopyLink";
import Eyebrow from "../components/Eyebrow";
import Icon, { type IconName } from "../components/Icon";
import InvitePreview from "../components/InvitePreview";
import PageHead from "../components/PageHead";
import SlotFields, { type SlotDraft } from "../components/SlotFields";

function Done({ code, id, again }: { code: string; id: string; again: () => void }) {
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={`${wrap} max-w-3xl`} data-testid="meetup-created">
        <Eyebrow k="pages.newmeetup.done.eyebrow" />
        <T k="pages.newmeetup.done.title" as="h1" className={`mt-6 ${h1}`} />
        <T k="pages.newmeetup.done.lede" as="p" className="mt-4 max-w-[52ch] text-ink-soft" />
        <div className="mt-8"><CopyLink code={code} /></div>
        <div className="mt-8 flex flex-wrap gap-3">
          <Link to={`/meetups/${id}`} className={btnPrimary}><T k="pages.newmeetup.done.open" /></Link>
          <button type="button" onClick={again} className={btnOutline}><T k="pages.newmeetup.done.another" /></button>
        </div>
      </div>
    </section>
  );
}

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

export default function NewMeetup() {
  usePageMeta("pages.newmeetup.title", "pages.newmeetup.description");
  const session = useSession();
  const [params] = useSearchParams();
  const venues = useCollection<Venue>("venues", { pageSize: 20 });
  const today = businessNow().day;
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [slots, setSlots] = useState<SlotDraft[]>([{ day: addDays(today, 3), time: "15:00" }, { day: addDays(today, 4), time: "10:00" }]);
  const [picked, setPicked] = useState<string[]>(() => (params.get("venue") ? [params.get("venue") as string] : []));
  const [done, setDone] = useState<{ code: string; id: string } | null>(null);

  const toggle = (id: string) => setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : p.length < 3 ? [...p, id] : p));
  const create = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const code = slugCode(title, Math.random().toString(36).slice(2, 6));
    const me = session?.name ?? "";
    const saved = await saveRecord("meetups", {
      id: "", title: title.trim(), code, description: description.trim(), organizer: me, status: "polling",
      slots: slots.filter((s) => s.day && s.time).map((s) => toSlot(s.day, s.time)), candidate_venues: picked, people: me ? [me] : [], payer: me,
      bill_total: 0, ship: 0, discount: 0, tip: 0, split_mode: "orders", paid: [], reminder_channel: "email", _source: "owner",
    });
    setDone({ code, id: saved.id });
  };

  if (done) return <Done {...done} again={() => { setDone(null); setTitle(""); setDescription(""); }} />;
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,400px)] lg:gap-16">
          <div className="flex min-w-0 flex-col gap-12">
          <PageHead page="newmeetup" />
          <form onSubmit={create} className="flex flex-col gap-12">
            <div className="flex flex-col gap-5">
              <div>
                <label htmlFor="meetup-title" className={fieldLabel}><T k="pages.newmeetup.fields.title" /></label>
                <input id="meetup-title" required maxLength={80} value={title} onChange={(e) => setTitle(e.target.value)} className={field} />
              </div>
              <div>
                <label htmlFor="meetup-description" className={fieldLabel}><T k="pages.newmeetup.fields.description" /></label>
                <textarea id="meetup-description" rows={3} maxLength={300} value={description} onChange={(e) => setDescription(e.target.value)} className={`${field} !h-auto py-3`} />
              </div>
            </div>
            <div>
              <T k="pages.newmeetup.fields.when" as="h2" className={`${h2} !text-xl`} />
              <T k="pages.newmeetup.fields.whenLede" as="p" className="mb-5 mt-2 text-ink-soft" />
              <SlotFields slots={slots} onChange={setSlots} />
            </div>
            <div>
              <T k="pages.newmeetup.fields.where" as="h2" className={`${h2} !text-xl`} />
              <T k="pages.newmeetup.fields.whereLede" as="p" className="mb-5 mt-2 text-ink-soft" />
              <div className="flex flex-wrap gap-2">
                {venues.items.map((v) => (
                  <button key={v.id} type="button" aria-pressed={picked.includes(v.id)} onClick={() => toggle(v.id)} className={`${chip} !h-auto !whitespace-normal py-2 text-left ${picked.includes(v.id) ? chipOn : ""}`}>{v.name}</button>
                ))}
              </div>
            </div>
            <button type="submit" data-testid="create-meetup" className={`${btnPrimary} self-start`}><T k="pages.newmeetup.fields.create" /></button>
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
