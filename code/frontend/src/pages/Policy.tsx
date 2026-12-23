import PolicyPage from "../components/PolicyPage";
import { wrap } from "../lib/ui";

/** The four policy pages: the orange-rule label, the page heading and ruled rows of words on the page's own edge; no picture. */
export default function Policy({ name }: { name: "returns" | "delivery" | "privacy" | "terms" }) {
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}><PolicyPage name={name} /></div>
    </section>
  );
}
