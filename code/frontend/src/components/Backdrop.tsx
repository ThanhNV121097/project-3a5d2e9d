/** STAR GLOW: four-point flares and soft bokeh on the violet ground. Still, and never over the words. */
const STARS: { top: number; left: number; size: number; opacity: number }[] = [
  { top: 9, left: 5, size: 14, opacity: 0.55 }, { top: 24, left: 31, size: 9, opacity: 0.4 }, { top: 14, left: 47, size: 12, opacity: 0.5 },
  { top: 41, left: 92, size: 22, opacity: 0.7 }, { top: 58, left: 4, size: 26, opacity: 0.65 }, { top: 77, left: 52, size: 10, opacity: 0.4 },
  { top: 96, left: 88, size: 18, opacity: 0.55 }, { top: 119, left: 12, size: 12, opacity: 0.45 }, { top: 142, left: 66, size: 9, opacity: 0.4 },
  { top: 171, left: 94, size: 16, opacity: 0.5 }, { top: 196, left: 22, size: 20, opacity: 0.6 }, { top: 238, left: 78, size: 12, opacity: 0.45 },
  { top: 266, left: 8, size: 10, opacity: 0.4 }, { top: 292, left: 58, size: 16, opacity: 0.5 },
];

const BOKEH: { top: number; left: number; size: number }[] = [
  { top: 6, left: 58, size: 360 }, { top: 52, left: -6, size: 300 }, { top: 108, left: 80, size: 340 }, { top: 176, left: 6, size: 380 }, { top: 244, left: 70, size: 320 },
];

function Flare({ size }: { size: number }) {
  return (
    <svg viewBox="0 0 24 24" width={size} height={size} fill="currentColor" aria-hidden="true">
      <path d="M12 0c.7 6.6 3.8 10.3 12 12-8.2 1.7-11.3 5.4-12 12-.7-6.6-3.8-10.3-12-12C8.2 10.3 11.3 6.6 12 0z" />
    </svg>
  );
}

export default function Backdrop() {
  return (
    <div aria-hidden="true" className="pointer-events-none absolute inset-0 z-0 overflow-hidden">
      {BOKEH.map((b, i) => (
        <span key={i} className="absolute rounded-full bg-(--tile) opacity-20 blur-3xl"
          style={{ top: `${b.top}svh`, left: `${b.left}%`, width: b.size, height: b.size }} />
      ))}
      {STARS.map((s, i) => (
        <span key={i} className="absolute text-ink" style={{ top: `${s.top}svh`, left: `${s.left}%`, opacity: s.opacity }}>
          <Flare size={s.size} />
        </span>
      ))}
    </div>
  );
}
