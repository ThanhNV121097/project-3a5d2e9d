import { usePageMeta } from "../seo";
import { useCollection } from "../data";
import PageHead from "../components/PageHead";
import SplitTool from "../components/SplitTool";
import { totalOf, totalsByPerson } from "../lib/drinks";
import { wrap } from "../lib/ui";
import type { Order } from "../lib/types";

/** The free bill splitter: no account, no meetup. It opens on a sample table so it already shows numbers. */
export default function Splitter() {
  usePageMeta("pages.split.title", "pages.split.description");
  const { items, loading } = useCollection<Order>("orders", { where: { meetup: "m-reunion" }, pageSize: 50 });
  const seed = totalsByPerson(items).map((r) => ({ name: r.person, ordered: r.total }));
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <PageHead page="split" tiles />
        <div className="mt-12 min-h-[28rem]">
          {!loading && <SplitTool seed={seed} payer={seed[0]?.name ?? ""} extras={{ bill: totalOf(items) }} editable />}
        </div>
      </div>
    </section>
  );
}
