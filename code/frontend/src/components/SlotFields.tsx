import { T, useContent } from "../editable";
import { addDays } from "../lib/meetups";
import { MAX_SLOTS } from "../lib/mock/create-a-meetup-and-invite-link-meetups";
import { btnSmall, btnSoft, field, fieldLabel } from "../lib/ui";
import Icon from "./Icon";

export interface SlotDraft { day: string; time: string }

/** The times the organizer proposes: a date and an hour each, as many as they like. */
export default function SlotFields({ slots, onChange }: { slots: SlotDraft[]; onChange: (s: SlotDraft[]) => void }) {
  const remove = useContent<string>("pages.newmeetup.fields.removeSlot");
  const set = (i: number, patch: Partial<SlotDraft>) => onChange(slots.map((s, at) => (at === i ? { ...s, ...patch } : s)));
  const last = slots[slots.length - 1];
  return (
    <div className="flex flex-col gap-4">
      {slots.map((s, i) => (
        <div key={i} className="grid grid-cols-[minmax(0,1fr)_8.5rem_2.5rem] items-end gap-3">
          <div className="min-w-0">
            <label htmlFor={`slot-day-${i}`} className={fieldLabel}><T k="pages.newmeetup.fields.date" /></label>
            <input id={`slot-day-${i}`} type="date" required value={s.day} onChange={(e) => set(i, { day: e.target.value })} className={`${field} !px-3`} />
          </div>
          <div className="min-w-0">
            <label htmlFor={`slot-time-${i}`} className={fieldLabel}><T k="pages.newmeetup.fields.time" /></label>
            <input id={`slot-time-${i}`} type="time" required value={s.time} onChange={(e) => set(i, { time: e.target.value })} className={`${field} !px-3`} />
          </div>
          <button type="button" aria-label={`${remove} ${i + 1}`} disabled={slots.length <= 1} onClick={() => onChange(slots.filter((_, at) => at !== i))}
            className="inline-flex h-11 w-10 shrink-0 items-center justify-center rounded-full text-ink-soft hover:text-ink disabled:opacity-40">
            <Icon name="close" size={18} />
          </button>
        </div>
      ))}
      <button type="button" data-testid="add-slot" disabled={slots.length >= MAX_SLOTS} onClick={() => onChange([...slots, { day: addDays(last?.day ?? "2026-01-01", 1), time: last?.time ?? "15:00" }])}
        className={`${btnSoft} ${btnSmall} self-start`}><Icon name="plus" size={16} /> <T k="pages.newmeetup.fields.addSlot" /></button>
    </div>
  );
}
