/** The site's shared class strings: pills, panels, fields. Colours are theme tokens only. */
export const btn =
  "inline-flex h-11 items-center justify-center gap-2 whitespace-nowrap rounded-[var(--radius-pill)] px-6 text-sm font-semibold transition duration-[var(--duration-base)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink disabled:cursor-not-allowed disabled:opacity-50";
export const btnPrimary = `${btn} bg-accent text-accent-ink hover:brightness-110`;
export const btnOutline = `${btn} border border-accent text-ink hover:bg-accent hover:text-accent-ink`;
export const btnSoft = `${btn} bg-surface text-ink hover:bg-(--tile)`;
export const btnSmall = "!h-9 !px-4 !text-xs";

export const panel = "rounded bg-surface shadow-[var(--shadow-md)]";
export const field =
  "h-11 w-full appearance-none rounded-sm border border-field bg-ground px-4 text-ink placeholder:text-ink-soft focus-visible:outline-2 focus-visible:outline-accent disabled:opacity-60";
export const fieldLabel = "mb-2 block text-sm font-medium text-ink-soft";
export const chip =
  "inline-flex h-9 items-center gap-2 whitespace-nowrap rounded-[var(--radius-pill)] border border-field px-4 text-sm font-medium text-ink transition duration-[var(--duration-fast)] hover:border-accent";
export const chipOn = "!border-accent bg-accent !text-accent-ink";
export const rule = "border-t border-line";
export const wrap = "mx-auto max-w-page px-[var(--gutter)]";
export const h1 = "text-[length:var(--size-h1)] leading-[1.2]";
export const h2 = "text-[length:var(--size-h2)] leading-[1.2]";
