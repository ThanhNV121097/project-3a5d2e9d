import { useContent } from "../editable";

/** Seven days by three parts of the day; the darker the cell, the more often this person has been free then. */
export default function HeatGrid({ grid }: { grid: number[][] }) {
  const days = useContent<string[]>("time.days");
  const parts = useContent<string[]>("time.parts");
  const top = Math.max(1, ...grid.flat());
  return (
    <div role="table" className="grid grid-cols-[auto_repeat(7,minmax(0,1fr))] gap-1.5" data-testid="heat-grid">
      <span />
      {days.map((d) => <span key={d} role="columnheader" className="pb-1 text-center text-xs text-ink-soft">{d}</span>)}
      {grid.map((row, p) => (
        <div key={parts[p]} role="row" className="contents">
          <span role="rowheader" className="flex items-center pr-3 text-xs text-ink-soft">{parts[p]}</span>
          {row.map((n, d) => (
            <div key={d} role="cell" className="relative flex h-12 items-center justify-center overflow-hidden rounded-sm bg-ground text-sm font-semibold tabular-nums">
              {n > 0 && <span aria-hidden="true" className="absolute inset-0 bg-accent" style={{ opacity: 0.2 + (0.8 * n) / top }} />}
              <span className={`relative ${n / top > 0.6 ? "text-accent-ink" : "text-ink"}`}>{n || ""}</span>
            </div>
          ))}
        </div>
      ))}
    </div>
  );
}
