import { Link } from "react-router-dom";
import { T, useContent } from "../editable";
import Icon from "../components/Icon";
import PolicyPage from "../components/PolicyPage";
import { wrap } from "../lib/ui";

const NAMES = ["privacy", "terms", "returns", "delivery"] as const;
type Name = (typeof NAMES)[number];

/** The other policies, one tap away: the pages are short and people read two of them. */
function Others({ current }: { current: Name }) {
  const label = useContent<string>("policies.others");
  return (
    <nav aria-label={label} className="min-w-0">
      <p className="text-xs font-medium text-ink-soft">{label}</p>
      <ul className="mt-3 divide-y divide-line border-y border-line">
        {NAMES.filter((n) => n !== current).map((n) => (
          <li key={n}>
            <Link to={`/policies/${n}`} className="flex items-center justify-between gap-4 py-3 font-medium transition-colors hover:text-accent">
              <T k={`policies.${n}.title`} className="min-w-0 break-words" />
              <Icon name="arrow" size={16} />
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}

/** The four policy pages: the orange-rule label, the page heading and ruled rows of words on the page's own edge; no picture. */
export default function Policy({ name }: { name: Name }) {
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}><PolicyPage name={name} aside={<Others current={name} />} /></div>
    </section>
  );
}
