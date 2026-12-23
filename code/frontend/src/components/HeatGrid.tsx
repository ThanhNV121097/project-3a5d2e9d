import { useContent } from "../editable";

/** Seven days by three parts of the day; the darker the cell, the more often this person has been free then. */
export default function HeatGrid({ grid }: { grid: number[][] }) {
  const days = useContent<string[]>("time.days");
  const parts = useContent<string[]>("time.parts");
  const top = Math.max(1, ...grid.flat());
  return (
    <div role="table" className="grid grid-cols-[auto_repeat(7,minmax(0,1fr))] gap-1.5" data-testid="heat-grid">
      <span />
      {days.map((d) => <span key={d} role="columnheader" className="pb-1 text-center text-sm text-ink-soft">{d}</span>)}
      {grid.map((row, p) => (
        <div key={parts[p]} role="row" className="contents">
          <span role="rowheader" className="flex items-center pr-3 text-sm text-ink-soft">{parts[p]}</span>
          {row.map((n, d) => (
            <div key={d} role="cell" className="flex h-16 items-center justify-center rounded-sm text-xl font-semibold tabular-nums text-ink"
              style={{ background: n > 0 ? `color-mix(in srgb, var(--accent) ${Math.round(15 + (55 * n) / top)}%, var(--ground))` : "var(--ground)" }}>
              {n || ""}
            </div>
          ))}
        </div>
      ))}
    </div>
  );
}
