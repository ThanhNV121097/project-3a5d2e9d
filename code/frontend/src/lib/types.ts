/** The records the pages read, as src/data/schema.json describes them. */
export interface Drink { id: string; name: string; note: string; kind: string; price: number; image: string }
export interface Venue {
  id: string; name: string; area: string; kind: string; tagline: string; blurb: string; good_for: string[];
  group_max: number; seats: number; image: string; image_back: string;
}
export interface MenuItem { id: string; venue: string; name: string; note: string; kind: string; price: number; size_up: number }
export type MeetupStatus = "polling" | "scheduled" | "orders-locked" | "settled";
export interface Meetup {
  id: string; code: string; title: string; description: string; organizer: string; status: MeetupStatus;
  slots: string[]; final_slot?: string; venue?: string; candidate_venues: string[]; people: string[]; payer: string;
  bill_total: number; ship: number; discount: number; tip: number; split_mode: "orders" | "equal" | "custom";
  paid: string[]; reminder_channel: "email" | "zalo"; created_at?: string;
}
export interface Response {
  id: string; meetup: string; name: string; free_slots: string[]; area: string; budget: string;
  favourite: string; dietary: string; rsvp: "going" | "not-going" | "pending";
}
export interface Order {
  id: string; meetup: string; person: string; item: string; size: "M" | "L"; sugar: number;
  ice: "none" | "less" | "regular" | "hot"; note: string; qty: number; price: number;
}
