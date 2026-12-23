import { useContent } from "../editable";
import LogoMark from "./LogoMark";

/** The mark in the accent beside the name in the display face; the owner's own logo, when they give one, is used as it is. */
export default function Logo({ className = "" }: { className?: string }) {
  const src = useContent<string>("site.logo");
  const name = useContent<string>("site.name");
  if (src) {
    return <img src={src} alt={name} className={`h-8 w-auto ${className}`} />;
  }
  return (
    <span className={`inline-flex items-center gap-2 font-display text-xl font-semibold text-accent ${className}`}>
      <LogoMark className="h-8 w-8" />
      <span>{name}</span>
    </span>
  );
}
