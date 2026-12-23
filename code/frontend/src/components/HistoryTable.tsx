import { T, useContent } from "../editable";
import { formatDate, formatPrice } from "../lib/format";
import { owing } from "../lib/meetups";
import { fill } from "../lib/text";
import { panel } from "../lib/ui";
import type { Meetup } from "../lib/types";
import Icon from "./Icon";

/** Past meetups, newest first: when, what, where, how many, the bill and whether everybody has paid. */
export default function HistoryTable({ meetups, venueName }: { meetups: Meetup[]; venueName: (id?: string) => string }) {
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
          {meetups.map((m) => {
            const owe = owing(m).length;
            return (
              <tr key={m.id} data-record={`meetups:${m.id}`} className="border-b border-line last:border-0">
                <td className="whitespace-nowrap px-6 py-4 tabular-nums">{formatDate(m.final_slot, "medium")}</td>
                <td className="min-w-0 px-3 py-4 font-semibold"><span className="line-clamp-2 break-words">{m.title}</span></td>
                <td className="px-3 py-4 text-ink-soft"><span className="line-clamp-2 break-words">{venueName(m.venue)}</span></td>
                <td className="px-3 py-4 text-right tabular-nums">{m.people.length}</td>
                <td className="whitespace-nowrap px-3 py-4 text-right tabular-nums">{formatPrice(m.bill_total)}</td>
                <td className="whitespace-nowrap px-6 py-4">
                  {owe > 0
                    ? <span className="inline-flex items-center gap-2"><Icon name="alert" size={16} className="text-accent" />{fill(owe === 1 ? owingOne : owingText, { n: owe })}</span>
                    : <span className="inline-flex items-center gap-2"><Icon name="check" size={16} /><T k="pages.meetups.paidAll" /></span>}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
