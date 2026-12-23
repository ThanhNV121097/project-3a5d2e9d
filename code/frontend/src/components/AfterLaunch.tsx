import type { ReactNode } from "react";
import { useContent } from "../editable";

/**
 * A FEATURE THAT IS SHOWN NOW AND CONNECTED AFTER LAUNCH.
 *
 * The owner's rule: the first build connects nothing that needs the owner's
 * key, account or decision — paying by card or MoMo, a carrier's delivery
 * price, signing in with Google. The brief marks each such line AFTER LAUNCH,
 * and the page draws it in its place anyway, so the owner sees where it will
 * be, inside this:
 *
 *   <AfterLaunch><PaymentOption name="Card (Visa / Mastercard)" /></AfterLaunch>
 *
 * It shows its children as they will look, dimmed, with a "Coming soon" label
 * (content.json's site.soon, edited in the Studio), and nobody can use them:
 * a disabled fieldset disables every control inside, and `inert` keeps the
 * keyboard, a click and a screen reader out. The walk presses nothing in it.
 * When the owner adds the feature after launch, its story removes the wrapper
 * and connects what was inside.
 */
export default function AfterLaunch({ children, label, className = "" }: {
  children: ReactNode;
  /** The words on the label; content.json's site.soon when not given. */
  label?: string;
  className?: string;
}) {
  const soon = useContent<string | undefined>("site.soon");
  const words = label ?? (soon || "Coming soon");
  return (
    <div data-after-launch="" aria-disabled="true" className={`relative ${className}`}>
      <fieldset disabled inert className="m-0 min-w-0 border-0 p-0 opacity-55 grayscale select-none">
        {children}
      </fieldset>
      <span className="pointer-events-none absolute top-2 right-2 rounded-full bg-ink px-2.5 py-1 text-xs font-medium text-ground">
        {words}
      </span>
    </div>
  );
}
