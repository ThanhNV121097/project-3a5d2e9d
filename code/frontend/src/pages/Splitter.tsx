import { useContent } from "../editable";
import { usePageMeta } from "../seo";
import PageHead from "../components/PageHead";
import SplitTool from "../components/SplitTool";
import { wrap } from "../lib/ui";

const TABLE = [
  { name: "Linh", ordered: 45000 },
  { name: "Minh", ordered: 20000 },
  { name: "Hạnh", ordered: 20000 },
  { name: "Quân", ordered: 22000 },
  { name: "Đức", ordered: 55000 },
];

/** The free bill splitter: no account, no meetup, a sample table of five already on it. */
export default function Splitter() {
  usePageMeta("pages.split.title", "pages.split.description");
  const payer = useContent<string>("pages.split.payer");
  return (
    <section className="pb-16 pt-10 lg:pb-24">
      <div className={wrap}>
        <PageHead page="split" />
        <div className="mt-12">
          <SplitTool seed={TABLE} payer={payer || TABLE[0].name} extras={{ bill: 162000 }} editable />
        </div>
      </div>
    </section>
  );
}
