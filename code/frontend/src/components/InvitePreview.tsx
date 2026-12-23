import { T, useContent } from "../editable";
import { useSession } from "../lib/session";
import { fill } from "../lib/text";
import { toSlot } from "../lib/slots";
import { slotLabel } from "../lib/when";
import { panel } from "../lib/ui";
import type { Venue } from "../lib/types";
import type { SlotDraft } from "./SlotFields";

/** What the group will see when they open the link: it fills in as the organizer types. */
export default function InvitePreview({ title, description, slots, venues }: { title: string; description: string; slots: SlotDraft[]; venues: Venue[] }) {
  const session = useSession();
  const days = useContent<string[]>("time.days");
  const invited = useContent<string>("pages.newmeetup.preview.invited");
  const placeholder = useContent<string>("pages.newmeetup.preview.placeholder");
  return (
    <aside className={`${panel} p-6 sm:p-8`} aria-live="polite">
      <p className="text-xs font-medium text-ink-soft"><T k="pages.newmeetup.preview.label" /></p>
      <p className="mt-6 text-sm text-ink-soft">{fill(invited, { name: session?.name || "…" })}</p>
      <p className="mt-2 break-words text-2xl font-semibold leading-tight">{title || placeholder}</p>
      {description && <p className="mt-3 line-clamp-4 break-words text-ink-soft">{description}</p>}
      <p className="mt-8 text-xs font-medium text-ink-soft"><T k="pages.newmeetup.preview.times" /></p>
      <ul className="mt-3 flex flex-col gap-2">
        {slots.filter((s) => s.day && s.time).map((s, i) => (
          <li key={i} className="rounded-sm bg-ground px-4 py-3 text-sm font-medium tabular-nums">{slotLabel(toSlot(s.day, s.time), days)}</li>
        ))}
      </ul>
      {venues.length > 0 && (
        <>
          <p className="mt-8 text-xs font-medium text-ink-soft"><T k="pages.newmeetup.preview.places" /></p>
          <ul className="mt-3 flex flex-wrap gap-2">{venues.map((v) => <li key={v.id} className="rounded-full border border-field px-3 py-1 text-xs">{v.name}</li>)}</ul>
        </>
      )}
      <p aria-hidden="true" className="mt-8 inline-flex h-11 items-center rounded-full bg-accent px-6 text-sm font-semibold text-accent-ink"><T k="pages.newmeetup.preview.answer" /></p>
    </aside>
  );
}
