import { formatPrice } from "./format";

/** The budget choices on the survey, as a range of money written the one way the site writes it. */
export const BUDGETS = ["under-40", "40-60", "60-90", "over-90"] as const;

export function budgetLabel(key: string): string {
  switch (key) {
    case "under-40": return `≤ ${formatPrice(40000)}`;
    case "40-60": return `${formatPrice(40000)} – ${formatPrice(60000)}`;
    case "60-90": return `${formatPrice(60000)} – ${formatPrice(90000)}`;
    case "over-90": return `≥ ${formatPrice(90000)}`;
    default: return key;
  }
}

/** The areas a survey offers; "Anywhere" is the answer of somebody who does not mind. */
export const AREAS = ["District 1", "District 3", "District 7", "Bình Thạnh", "Phú Nhuận", "Anywhere"] as const;
