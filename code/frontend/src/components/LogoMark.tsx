/**
 * The mark: three rounded bars of different heights — votes on three time
 * slots, the tallest one locked in. The same shape is public/favicon.svg.
 */
export default function LogoMark({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={className} aria-hidden="true" fill="currentColor">
      <rect x="3" y="11" width="7" height="18" rx="3.5" />
      <rect x="12.5" y="3" width="7" height="26" rx="3.5" />
      <rect x="22" y="16" width="7" height="13" rx="3.5" />
    </svg>
  );
}
