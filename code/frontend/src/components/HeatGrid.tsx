import { useContent } from "../editable";

/** Seven days by three parts of the day; the darker the cell, the more often this person has been free then. An empty cell is a wash with a dot, so the grid reads as a grid before anything is counted. */
export default function HeatGrid({ grid }: { grid: number[][] }) {
  const days = useContent<string[]>("time.days");
  const parts = useContent<string[]>("time.parts");
  const top = Math.max(1, ...grid.flat());
  return (
    <div role="table" className="grid grid-cols-[auto_repeat(7,minmax(0,1fr))] gap-1 sm:gap-1.5" data-testid="heat-grid">
      <span />
      {days.map((d) => <span key={d} role="columnheader" className="whitespace-nowrap pb-1 text-center text-xs text-ink-soft sm:text-sm">{d}</span>)}
      {grid.map((row, p) => (
        <div key={parts[p]} role="row" className="contents">
          <span role="rowheader" className="flex items-center whitespace-nowrap pr-2 text-xs text-ink-soft sm:pr-3 sm:text-sm">{parts[p]}</span>
          {row.map((n, d) => (
            <div key={d} role="cell" className={`flex h-12 items-center justify-center rounded-sm text-base font-semibold tabular-nums sm:h-16 sm:text-xl ${n > 0 ? "text-ink" : "text-ink-soft"}`}
              style={{ background: n > 0 ? `color-mix(in srgb, var(--accent) ${Math.round(15 + (55 * n) / top)}%, var(--ground))` : "var(--wash)" }}>
              {n || "·"}
            </div>
          ))}
        </div>
      ))}
    </div>
  );
}
