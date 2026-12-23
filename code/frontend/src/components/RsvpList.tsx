import { T, useContent } from "../editable";
import { fill } from "../lib/text";
import { panel } from "../lib/ui";
import type { Meetup, Response } from "../lib/types";
import Icon, { type IconName } from "./Icon";
import Initial from "./Initial";

const MARK: Record<Response["rsvp"], IconName> = { going: "check", "not-going": "close", pending: "hours" };

/** Who is coming: each person's own answer, read-only here — only they can change it. */
export default function RsvpList({ meetup, responses }: { meetup: Meetup; responses: Response[] }) {
  const summary = useContent<string>("pages.meetup.rsvp.summary");
  const words = useContent<Record<Response["rsvp"], string>>("pages.meetup.rsvp.states");
  const by = (name: string) => responses.find((r) => r.name === name)?.rsvp ?? "pending";
  const count = (s: Response["rsvp"]) => meetup.people.filter((p) => by(p) === s).length;
  return (
    <div className={`${panel} p-6`} data-testid="rsvp-list">
      <T k="pages.meetup.rsvp.title" as="h2" className="text-xl font-semibold" />
      <p className="mt-2 text-xs tabular-nums text-ink-soft">{fill(summary, { going: count("going"), not: count("not-going"), pending: count("pending") })}</p>
      <ul className="mt-4 divide-y divide-line">
        {meetup.people.map((p) => (
          <li key={p} className="flex items-center gap-3 py-3">
            <Initial name={p} />
            <span className="min-w-0 flex-1 break-words font-medium">{p}</span>
            <span className={`inline-flex items-center gap-2 text-xs ${by(p) === "going" ? "text-ink" : "text-ink-soft"}`}><Icon name={MARK[by(p)]} size={14} />{words[by(p)]}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
