/** Plain horizontal bars: a label, a bar as long as its count is against the longest, the count at the right. */
export default function BarList({ rows, unit }: { rows: [string, number][]; unit?: string }) {
  const top = Math.max(1, ...rows.map((r) => r[1]));
  return (
    <ul className="flex flex-col gap-4">
      {rows.map(([label, n]) => (
        <li key={label}>
          <div className="flex items-baseline justify-between gap-4">
            <span className="min-w-0 break-words font-medium">{label}</span>
            <span className="shrink-0 text-xs tabular-nums text-ink-soft">{n}{unit ? ` ${unit}` : ""}</span>
          </div>
          <div className="mt-2 h-2 overflow-hidden rounded-full bg-ground"><div className="h-full rounded-full bg-accent" style={{ width: `${(n / top) * 100}%` }} /></div>
        </li>
      ))}
    </ul>
  );
}
