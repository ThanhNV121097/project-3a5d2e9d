import { useEffect, useState } from "react";
import { fetchSuggestion, type Suggestion } from "../lib/mock/suggest-time-and-venue-for-the-next-meetup";
import { panel } from "../lib/ui";

const DAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];
const PARTS = { MORNING: "morning", AFTERNOON: "afternoon", EVENING: "evening" } as const;

type State = { status: "loading" | "error" | "hidden" } | { status: "ready"; data: Suggestion };

function Part({ label, value, reason }: { label: string; value: string | null; reason: string }) {
  return (
    <div className="min-w-0 rounded bg-ground p-5">
      <h3 className="text-xs font-medium text-ink-soft">{label}</h3>
      {value && <p className="mt-2 break-words text-xl font-semibold">{value}</p>}
      <p className={`text-sm text-ink-soft ${value ? "mt-2" : "mt-2 text-base text-ink"}`}>{reason}</p>
    </div>
  );
}

function timeText(s: Suggestion): string | null {
  if (s.day === null || s.part === null) return null;
  return `${DAYS[s.day]} ${PARTS[s.part]}`;
}

function Body({ s }: { s: Suggestion }) {
  const time = timeText(s);
  return (
    <div className="mt-6 grid grid-cols-[minmax(0,1fr)] gap-4 sm:grid-cols-2">
      <Part label="Time (Vietnam time)" value={time} reason={time ? s.time_reason : "Not enough answers yet."} />
      <Part label="Venue" value={s.venue_name} reason={s.venue_name ? s.venue_reason : "No venue fits your usual budget yet."} />
    </div>
  );
}

/**
 * A read-only suggestion for the next meetup, worked out from the person's settled meetups.
 * Takes first-paint data as `initial`; remount it (key) when the person changes.
 */
export default function SuggestionPanel({ person, initial }: { person: string; initial?: Suggestion }) {
  const [state, setState] = useState<State>(initial ? { status: "ready", data: initial } : { status: "loading" });

  useEffect(() => {
    if (initial) return;
    let live = true;
    fetchSuggestion(person)
      .then((data) => live && setState(data ? { status: "ready", data } : { status: "hidden" }))
      .catch(() => live && setState({ status: "error" }));
    return () => { live = false; };
  }, [person, initial]);

  if (state.status === "hidden") return null;
  return (
    <section aria-labelledby="suggestion-title" aria-busy={state.status === "loading"} className={`${panel} p-6 sm:p-8`}>
      <p className="text-xs font-medium text-ink">Suggestion</p>
      <span aria-hidden="true" className="mt-2 block h-[2px] w-[18px] bg-accent" />
      <h2 id="suggestion-title" className="mt-6 text-xl font-semibold">For your next meetup</h2>
      {state.status === "loading" && <p className="mt-4 text-sm text-ink-soft">Working out a suggestion from your past meetups…</p>}
      {state.status === "error" && <p role="alert" className="mt-4 text-sm text-danger">The suggestion could not be loaded. The rest of this page is unaffected.</p>}
      {state.status === "ready" && <Body s={state.data} />}
      {state.status === "ready" && <p className="mt-4 text-xs text-ink-soft">Only a suggestion: nothing is created or sent from here.</p>}
    </section>
  );
}
