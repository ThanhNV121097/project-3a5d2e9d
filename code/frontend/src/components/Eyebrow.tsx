import { T } from "../editable";

/** The template's ORANGE RULE: a small label with a 2×18 orange bar under it. */
export default function Eyebrow({ k, className = "" }: { k: string; className?: string }) {
  return (
    <div className={className}>
      <T k={k} as="p" className="text-xs font-medium text-ink" />
      <span aria-hidden="true" className="mt-2 block h-[2px] w-[18px] bg-accent" />
    </div>
  );
}
