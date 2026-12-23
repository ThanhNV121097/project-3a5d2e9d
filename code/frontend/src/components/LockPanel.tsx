import { useState } from "react";
import { T, useContent } from "../editable";
import { saveRecord, type Row } from "../data";
import { slotLabel } from "../lib/when";
import { btnPrimary, fieldLabel, panel } from "../lib/ui";
import type { Meetup, Venue } from "../lib/types";
import Icon from "./Icon";
import Select from "./Select";

/** Lock in the final time and venue: the time picked in the results, the venue chosen from those proposed. */
export default function LockPanel({ meetup, slot, venues }: { meetup: Meetup; slot?: string; venues: Venue[] }) {
  const [venue, setVenue] = useState(meetup.candidate_venues[0] ?? venues[0]?.id ?? "");
  const choose = useContent<string>("pages.meetup.lock.choose");
  const days = useContent<string[]>("time.days");
  const ready = Boolean(slot && venue);
  const lock = () => {
    if (!slot || !venue) return;
    void saveRecord("meetups", { ...(meetup as unknown as Row), status: "scheduled", final_slot: slot, venue });
  };
  return (
    <div className={`${panel} p-6 sm:p-8`}>
      <T k="pages.meetup.lock.title" as="h2" className="text-xl font-semibold" />
      <div className="mt-6 grid gap-6 sm:grid-cols-2">
        <div>
          <p className={fieldLabel}><T k="pages.meetup.lock.picked" /></p>
          <p className="text-lg font-semibold tabular-nums">{slot ? slotLabel(slot, days) : "—"}</p>
        </div>
        <div>
          <label htmlFor="lock-venue" className={fieldLabel}><T k="pages.meetup.lock.venue" /></label>
          <Select id="lock-venue" value={venue} onChange={setVenue} placeholder={choose} options={venues.map((v) => ({ value: v.id, label: v.name }))} />
        </div>
      </div>
      <button type="button" data-testid="lock-time" disabled={!ready} onClick={lock} className={`${btnPrimary} mt-8`}><Icon name="lock" size={16} /><T k="pages.meetup.lock.button" /></button>
      {!ready && <T k="pages.meetup.lock.need" as="p" className="mt-3 text-xs text-ink-soft" />}
    </div>
  );
}
