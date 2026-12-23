import { usePageMeta } from "../seo";
import PolicyPage from "../components/PolicyPage";
import { wrap } from "../lib/ui";

/** The four policy pages: words only, set in the display face, no picture. */
export default function Policy({ name }: { name: "returns" | "delivery" | "privacy" | "terms" }) {
  usePageMeta(`policies.${name}.title`, `policies.${name}.description`);
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}><PolicyPage name={name} /></div>
    </section>
  );
}
