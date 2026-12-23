import { initials } from "../lib/text";

/** A little tile with a person's initials — no faces, no photographs of people we do not know. */
export default function Initial({ name, size = 36 }: { name: string; size?: number }) {
  return (
    <span aria-hidden="true" style={{ width: size, height: size }}
      className="inline-flex shrink-0 items-center justify-center rounded-sm bg-(--tile) text-xs font-semibold text-ink">
      {initials(name)}
    </span>
  );
}
