import { useCollection } from "../data";
import { useGuest } from "./mock/guest";
import type { Meetup, Response, Venue } from "./types";

/** Everything a guest's three pages need, found from the invite code in the link. */
export function useJoin(code: string | undefined) {
  const found = useCollection<Meetup>("meetups", { where: { code: code ?? "-" }, pageSize: 1 });
  const meetup = found.items[0];
  const answers = useCollection<Response>("responses", { where: { meetup: meetup?.id ?? "-" }, pageSize: 100 });
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const guest = useGuest(code ?? "");
  const me = guest.name.trim().toLowerCase();
  const mine = me ? answers.items.find((r) => r.name.trim().toLowerCase() === me) : undefined;
  const venue = venues.items.find((v) => v.id === (meetup?.venue ?? meetup?.candidate_venues[0]));
  return { meetup, venue, venues: venues.items, answers: answers.items, guest, mine, loading: found.loading };
}
