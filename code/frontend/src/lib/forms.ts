/**
 * The longest a typed value may be, by the field's type, where the schema
 * gives no `max` of its own. The backend refuses the same lengths, so a
 * value the form let through is never refused after it was sent.
 */
export const MAX_LENGTH: Record<string, number> = {
  text: 200,
  longtext: 5000,
  url: 2048,
  email: 254,
  tel: 20,
  name: 100,
  message: 2000,
};

/**
 * Scrolls to the first field a failed submit marked and puts the cursor in
 * it. A form whose error is below the fold otherwise looks as if the button
 * did nothing.
 */
export function focusFirstInvalid(root: HTMLElement | null): boolean {
  const bad = root?.querySelector<HTMLElement>('[data-invalid="true"], [aria-invalid="true"], :invalid');
  if (!bad) return false;
  bad.scrollIntoView({ block: "center" });
  const target = bad.matches("input, textarea, select, button")
    ? bad
    : bad.querySelector<HTMLElement>("input, textarea, select, button, [tabindex]");
  target?.focus({ preventScroll: true });
  return true;
}
