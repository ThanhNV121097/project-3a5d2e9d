import { Link, useParams } from "react-router-dom";
import { T } from "../editable";
import { useCollection, useRecord } from "../data";
import { useRecordMeta } from "../seo";
import Eyebrow from "../components/Eyebrow";
import Icon from "../components/Icon";
import ProductGallery from "../components/ProductGallery";
import RelatedRow from "../components/RelatedRow";
import VenueCard from "../components/VenueCard";
import { formatPrice } from "../lib/format";
import { fromPrice } from "../lib/when";
import { btnOutline, btnPrimary, chip, h1, h2, wrap } from "../lib/ui";
import type { MenuItem, Venue } from "../lib/types";

function MenuTable({ kind, rows }: { kind: string; rows: MenuItem[] }) {
  return (
    <div className="mt-10">
      <h3 className="text-xl capitalize">{kind}</h3>
      <table className="mt-3 w-full text-left">
        <thead>
          <tr className="border-b border-line text-xs text-ink-soft">
            <th scope="col" className="py-2 font-medium"><T k="pages.venue.drink" /></th>
            <th scope="col" className="w-28 py-2 text-right font-medium"><T k="pages.venue.m" /></th>
            <th scope="col" className="w-28 py-2 text-right font-medium"><T k="pages.venue.l" /></th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.id} data-record={`menu_items:${r.id}`} className="border-b border-line align-top">
              <td className="min-w-0 break-words py-4 pr-4"><span className="font-semibold">{r.name}</span><span className="block text-ink-soft">{r.note}</span></td>
              <td className="py-4 text-right tabular-nums">{formatPrice(r.price)}</td>
              <td className="py-4 text-right tabular-nums">{r.size_up > 0 ? formatPrice(r.price + r.size_up) : "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Figure({ k, children }: { k: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="text-xs text-ink-soft"><T k={k} /></dt>
      <dd className="mt-1 text-xl font-semibold tabular-nums sm:text-2xl">{children}</dd>
    </div>
  );
}

export default function VenuePage() {
  const { id } = useParams();
  const { item: v } = useRecord<Venue>("venues", id);
  const menu = useCollection<MenuItem>("menu_items", { where: { venue: id ?? "" }, pageSize: 60 });
  const every = useCollection<MenuItem>("menu_items", { pageSize: 100 });
  useRecordMeta(v ? { name: v.name, description: v.blurb, image: v.image } : null);
  if (!v) {
    return (
      <section className={`${wrap} py-24`}>
        <T k="pages.venue.missing" as="h1" className={h1} />
        <Link to="/venues" className={`${btnOutline} mt-8`}><T k="pages.venue.missingLink" /></Link>
      </section>
    );
  }
  const kinds = [...new Set(menu.items.map((m) => m.kind))];
  return (
    <>
      <section className="pb-16 pt-8 lg:pb-24">
        <div className={wrap}>
          <Link to="/venues" className="inline-flex items-center gap-2 text-xs text-ink-soft hover:text-ink"><Icon name="back" size={16} /><T k="pages.venue.back" /></Link>
          <div data-record={`venues:${v.id}`} className="mt-8 grid grid-cols-[minmax(0,1fr)] items-stretch gap-10 lg:grid-cols-2 lg:gap-16">
            <div className="lg:order-2">
              <ProductGallery images={[v.image, v.image_back]} alt={v.name} aspect="1/1" />
            </div>
            <div className="flex min-w-0 flex-col">
              <p className="text-xs font-medium text-accent">{v.kind}</p>
              <span aria-hidden="true" className="mt-2 block h-[2px] w-[18px] bg-accent" />
              <h1 className={`mt-6 break-words ${h1}`}>{v.name}</h1>
              <p className="mt-4 flex items-start gap-2 text-ink-soft"><Icon name="address" size={16} className="mt-1" /><span className="min-w-0 break-words">{v.area}</span></p>
              <p className="mt-6 max-w-[52ch] break-words">{v.blurb}</p>
              <dl className="mt-8 grid grid-cols-[repeat(3,minmax(0,1fr))] gap-4 border-y border-line py-5">
                <Figure k="pages.venue.from">{formatPrice(fromPrice(menu.items, v.id))}</Figure>
                <Figure k="pages.venue.group">{v.group_max}</Figure>
                <Figure k="pages.venue.seats">{v.seats}</Figure>
              </dl>
              <p className="mt-6 text-xs font-medium text-ink-soft"><T k="pages.venue.goodFor" /></p>
              <ul className="mt-3 flex flex-wrap gap-2">
                {v.good_for.map((g) => <li key={g} className={`${chip} cursor-default`}>{g}</li>)}
              </ul>
              <Link to={`/meetups/new?venue=${v.id}`} data-magnetic="" className={`${btnPrimary} mt-8 self-start lg:mt-auto`}><T k="pages.venue.plan" /></Link>
            </div>
          </div>
        </div>
      </section>

      <section className="bg-(--accent-soft) py-16 lg:py-24">
        <div className={wrap}>
          <Eyebrow k="pages.venue.menu" />
          <T k="pages.venue.menuTitle" as="h2" className={`mt-6 ${h2}`} />
          <T k="pages.venue.menuLede" as="p" className="mt-4 max-w-[56ch] text-ink-soft" />
          <div className="max-w-3xl">{kinds.map((k) => <MenuTable key={k} kind={k} rows={menu.items.filter((m) => m.kind === k)} />)}</div>
        </div>
      </section>

      <section className="py-16 lg:py-24">
        <div className={wrap}>
          <RelatedRow<Venue> collection="venues" exclude={v.id} max={4} title={<T k="pages.venue.others" as="span" className={h2} />}>
            {(row) => <VenueCard key={row.id} venue={row} from={fromPrice(every.items, row.id)} />}
          </RelatedRow>
        </div>
      </section>
    </>
  );
}
