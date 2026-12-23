/** GLOWING SWOOSH: a gold and magenta light streak across the hero's lower right corner. Still. */
const CURVES = [
  "M-40 250 C 150 300, 380 230, 700 20",
  "M-40 268 C 160 318, 400 252, 700 48",
  "M-40 286 C 170 330, 410 276, 700 80",
];

function Streaks({ className }: { className: string }) {
  return (
    <svg viewBox="0 0 660 340" className={className} fill="none" aria-hidden="true">
      <defs>
        <linearGradient id="swoosh-line" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" style={{ stopColor: "var(--glow-magenta)", stopOpacity: 0 }} />
          <stop offset="0.45" style={{ stopColor: "var(--glow-magenta)" }} />
          <stop offset="0.8" style={{ stopColor: "var(--glow-gold)" }} />
          <stop offset="1" style={{ stopColor: "var(--glow-gold)", stopOpacity: 0 }} />
        </linearGradient>
      </defs>
      {CURVES.map((d, i) => (
        <path key={d} d={d} stroke="url(#swoosh-line)" strokeWidth={i === 1 ? 3 : 1.5} strokeLinecap="round" opacity={i === 1 ? 1 : 0.6} />
      ))}
    </svg>
  );
}

export default function Swoosh({ className = "" }: { className?: string }) {
  return (
    <div aria-hidden="true" className={`pointer-events-none absolute ${className}`}>
      <Streaks className="absolute inset-0 h-full w-full opacity-70 blur-md" />
      <Streaks className="absolute inset-0 h-full w-full" />
    </div>
  );
}
