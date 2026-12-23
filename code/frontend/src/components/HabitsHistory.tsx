import { T, useContent } from "../editable";
import { formatDate, formatPrice } from "../lib/format";
import { fill } from "../lib/text";
import { panel } from "../lib/ui";
import type { HabitsStats } from "../lib/mock/habits-basic-personal-statistics";
import Icon from "./Icon";

/** Every settled meetup the person was at, newest first: when, what, where, how many, the bill and whether everybody has paid. */
export default function HabitsHistory({ rows }: { rows: HabitsStats["history"] }) {
  const owingText = useContent<string>("pages.meetups.owing");
  const owingOne = useContent<string>("pages.meetups.owing_one");
  return (
    <div className={`${panel} overflow-x-auto`}>
      <table className="w-full min-w-[640px] text-left">
        <thead>
          <tr className="border-b border-line text-xs text-ink-soft">
            <th scope="col" className="px-6 py-4 font-medium"><T k="pages.meetups.cols.date" /></th>
            <th scope="col" className="px-3 py-4 font-medium"><T k="pages.meetups.cols.name" /></th>
            <th scope="col" className="px-3 py-4 font-medium"><T k="pages.meetups.cols.venue" /></th>
            <th scope="col" className="px-3 py-4 text-right font-medium"><T k="pages.meetups.cols.people" /></th>
            <th scope="col" className="px-3 py-4 text-right font-medium"><T k="pages.meetups.cols.total" /></th>
            <th scope="col" className="px-6 py-4 font-medium"><T k="pages.meetups.cols.status" /></th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.meetup} className="border-b border-line last:border-0">
              <td className="whitespace-nowrap px-6 py-4 tabular-nums">{formatDate(r.date, "medium")}</td>
              <td className="min-w-0 break-words px-3 py-4 font-semibold">{r.title}</td>
              <td className="min-w-0 break-words px-3 py-4 text-ink-soft">{r.venue_name}</td>
              <td className="px-3 py-4 text-right tabular-nums">{r.people_count}</td>
              <td className="whitespace-nowrap px-3 py-4 text-right tabular-nums">{formatPrice(r.bill_total)}</td>
              <td className="whitespace-nowrap px-6 py-4">
                {r.still_owe_count > 0
                  ? <span className="inline-flex items-center gap-2"><Icon name="alert" size={16} className="text-accent" />{fill(r.still_owe_count === 1 ? owingOne : owingText, { n: r.still_owe_count })}</span>
                  : <span className="inline-flex items-center gap-2"><Icon name="check" size={16} /><T k="pages.meetups.paidAll" /></span>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
