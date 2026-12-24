import { useCollection } from "../data";
import { useMyAnswer } from "./invite-page-survey-answers-rsvp-add-to-calendar-re";
import { useGuest } from "./mock/guest";
import type { Meetup, Venue } from "./types";

/** Everything a guest's three pages need, found from the invite code in the link. */
export function useJoin(code: string | undefined) {
  const found = useCollection<Meetup>("meetups", { where: { code: code ?? "-" }, pageSize: 1 });
  const meetup = found.items[0];
  const venues = useCollection<Venue>("venues", { pageSize: 50 });
  const guest = useGuest(code ?? "");
  const mine = useMyAnswer(meetup, guest.name);
  const venue = venues.items.find((v) => v.id === (meetup?.venue ?? meetup?.candidate_venues[0]));
  return { meetup, venue, venues: venues.items, guest, mine, loading: found.loading };
}
