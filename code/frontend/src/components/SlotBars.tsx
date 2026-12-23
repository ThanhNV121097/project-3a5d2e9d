import { useEffect, useRef, useState } from "react";
import { T, useContent } from "../editable";
import { useCollection } from "../data";
import { movement } from "../motion";
import { fill } from "../lib/text";
import { tallySlots } from "../lib/slots";
import { slotLabel } from "../lib/when";
import type { Response } from "../lib/types";

/**
 * The survey read by time slot: one bar a slot, longest first in time order,
 * the best slot in orange. The bars fill one after another the first time
 * they scroll into view — the one motion nothing else on the site does.
 * With `onSelect` each row is a choice (the organizer locking a time).
 */
export default function SlotBars({ meetupId, slots, selected, onSelect, names = false }: {
  meetupId: string;
  slots: readonly string[];
  selected?: string;
  onSelect?: (slot: string) => void;
  names?: boolean;
}) {
  const { items } = useCollection<Response>("responses", { where: { meetup: meetupId }, pageSize: 100 });
  const days = useContent<string[]>("time.days");
  const freeText = useContent<string>("band.free");
  const [shown, setShown] = useState(() => movement() === "still");
  const list = useRef<HTMLUListElement>(null);
  useEffect(() => {
    const el = list.current;
    if (shown || !el) return undefined;
    const seen = new IntersectionObserver(([e]) => {
      if (e?.isIntersecting) { setShown(true); seen.disconnect(); }
    }, { threshold: 0.3 });
    seen.observe(el);
    return () => { seen.disconnect(); };
  }, [shown]);

  const rows = tallySlots(slots, items);
  return (
    <ul ref={list} className="flex flex-col gap-5">
      {rows.map((r, i) => {
        const inner = (
          <>
            <span className="flex items-baseline justify-between gap-4">
              <span className="min-w-0 font-medium">
                {slotLabel(r.slot, days)}
                {r.best && <span className="ml-3 rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-ink"><T k="band.best" /></span>}
              </span>
              <span className="shrink-0 text-xs tabular-nums text-ink-soft">{fill(freeText, { n: r.count, total: items.length })}</span>
            </span>
            <span className="mt-2 block h-3 overflow-hidden rounded-full bg-surface">
              <span className={`block h-full rounded-full transition-[width] duration-700 ease-out ${r.best ? "bg-accent" : "bg-(--tile)"}`}
                style={{ width: shown ? `${Math.round(r.share * 100)}%` : "0%", transitionDelay: `${i * 140}ms` }} />
            </span>
            {names && r.names.length > 0 && <span className="mt-2 block text-xs text-ink-soft">{r.names.join(", ")}</span>}
          </>
        );
        return (
          <li key={r.slot}>
            {onSelect ? (
              <button type="button" onClick={() => onSelect(r.slot)} aria-pressed={selected === r.slot} data-testid={`pick-slot-${i}`}
                className={`block w-full rounded border p-4 text-left transition-colors ${selected === r.slot ? "border-accent bg-ground" : "border-line hover:border-field"}`}>
                {inner}
              </button>
            ) : selected === undefined ? inner : (
              <div aria-current={selected === r.slot ? "true" : undefined} className={`rounded border p-4 ${selected === r.slot ? "border-accent bg-ground" : "border-transparent"}`}>{inner}</div>
            )}
          </li>
        );
      })}
    </ul>
  );
}
