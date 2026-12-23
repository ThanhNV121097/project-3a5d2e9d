import { useSearchParams } from "react-router-dom";
import { useContent } from "../editable";
import { useCollection } from "../data";
import { usePageMeta } from "../seo";
import PageHead from "../components/PageHead";
import VenueFeature from "../components/VenueFeature";
import { fill } from "../lib/text";
import { fromPrice } from "../lib/when";
import { chip, chipOn, wrap } from "../lib/ui";
import type { MenuItem, Venue } from "../lib/types";

export default function Venues() {
  usePageMeta("pages.venues.title", "pages.venues.description");
  const [params, setParams] = useSearchParams();
  const kind = params.get("kind") ?? "";
  const every = useCollection<Venue>("venues", { pageSize: 50 });
  const shown = useCollection<Venue>("venues", { where: kind ? { kind } : {}, pageSize: 50 });
  const menu = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  const kinds = [...new Set(every.items.map((v) => v.kind))];
  const count = useContent<string>(shown.total === 1 ? "pages.venues.count_one" : "pages.venues.count");
  const all = useContent<string>("pages.venues.all");
  const filterLabel = useContent<string>("pages.venues.filter");
  const pick = (k: string) => setParams(k ? { kind: k } : {});
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <PageHead page="venues" tiles />
        <div className="mt-10 flex flex-wrap items-center gap-3" role="group" aria-label={filterLabel}>
          <button type="button" aria-pressed={!kind} onClick={() => pick("")} className={`${chip} ${!kind ? chipOn : ""}`}>{all}</button>
          {kinds.map((k) => (
            <button key={k} type="button" aria-pressed={kind === k} onClick={() => pick(k)} className={`${chip} ${kind === k ? chipOn : ""}`}>{k}</button>
          ))}
          <p className="ml-auto text-xs tabular-nums text-ink-soft" data-testid="venue-count">{fill(count, { n: shown.total })}</p>
        </div>
        <div className="mt-8 flex flex-col gap-8">
          {shown.items.map((v) => <VenueFeature key={v.id} venue={v} from={fromPrice(menu.items, v.id)} />)}
        </div>
      </div>
    </section>
  );
}
