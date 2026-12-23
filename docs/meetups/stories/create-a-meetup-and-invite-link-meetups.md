# Story — Create a meetup and invite link: meetups

Module: `meetups` · Requirements: MTG-001, MTG-002, MTG-003 (SRS `docs/meetups/SRS.md` §4.1)

## User story

As an **organizer** (signed-in account), I want to open a meetup with a name, proposed times and candidate venues, get one invite link to send, and see my own meetups with the step each is on, so that my group can answer and I can pick up where I left off.

## In scope

- `/meetups/new` (NewMeetup): form, live preview, "What happens next" panel, invite-link screen after creation.
- `POST /v1/meetups` (organizer session): validates, creates the meetup with status `polling`, organizer/payer/people = the account name, split mode `orders`, the organizer's saved reminder channel (`email` default), and a unique server-made `code`.
- `/meetups` (My meetups): open meetups as cards, empty state, "History / Past meetups" table of settled ones.
- Organizer-scoped `GET /v1/meetups` (list) and `GET /v1/meetups/:id` (404 for another organizer's meetup unless the request carries the invite code, per DATA-003 pt 4), with per-meetup answered/total counts.
- The code is immutable after creation.
- Times shown and stored on the Vietnam clock (`+07:00`).
- Replaces this story's mock with the real API client `src/lib/meetups.ts`.

## Out of scope

- Meetup detail page `/meetups/:id` content, locking time and venue, survey results: story "Survey results by time slot and lock time and venue". "Open the meetup" only navigates to the route.
- The invite page `/join/:code`, survey answers, edit tokens, RSVP: story "Invite page ... responses". AC MTG-002 AC-8 is proven there.
- Sign-in/sign-up and the redirect guard mechanics: story "Organizer sign-up and sign-in" (this story relies on its session and `/sign-in?next=`).
- Venues/drinks tables, seed and generic collection routes: story "Site data from the database".
- Editing meetups after creation beyond what the generic API already offers; settling and paid ticks (billing); "Drinks groups order most" tiles data beyond the existing design.
- Google Calendar event, email/Zalo reminder sending: AFTER LAUNCH.
- MTG-003 pt 4 "{n} still owe" status variants and the "All paid" ticking logic (billing); this story renders the Status from the stored data only.

## UI scope

Screens from the approved design: NewMeetup form (default, field error, submitting, create-failed with form kept), invite-link screen (ready, copied), MyMeetups (cards, empty, history, loading, error). Uses existing components and tokens only (`panel`, `field`, `chip`/`chipOn`, `btnPrimary`, `btnOutline`, `Eyebrow`); no new tokens. Copy is read from `content.json` keys already in the design. Phone: single column, preview below form.

## Acceptance criteria

**Create form (MTG-001)**

- SC-1 [MTG-001 AC-1]: Signed in, `/meetups/new` shows eyebrow "New meetup", title "Open a meetup", the lede, "Name" and "What is it for?" fields, both section headings with ledes, "Create the meetup", the preview "What your friends will see" and (at 1024px+) the "What happens next" panel with its three lines.
- SC-2 [MTG-001 AC-2]: On 2026-12-23 the form starts with two time rows: 2026-12-26 15:00 and 2026-12-27 10:00 (Vietnam time).
- SC-3 [MTG-001 AC-3]: With one time row left its "Remove time" button is disabled; "Add a time" adds a row up to 10.
- SC-4 [MTG-001 AC-4]: Pressing a third venue chip presses it; a fourth press does nothing.
- SC-5 [MTG-001 AC-5]: `/meetups/new?venue=<id>` starts that venue's chip pressed and shows it under "Possible places" in the preview.
- SC-6 [MTG-001 AC-6]: Typing "Friday drinks" in Name shows it in the preview in place of the "Your meetup's name" placeholder.
- SC-7 [MTG-001 AC-7]: A valid form creates a meetup with status `polling`, organizer = signed-in name, people = [organizer], and slots stored with `+07:00` offset (e.g. `2026-12-26T15:00:00+07:00`).
- SC-8 [MTG-001 AC-8]: An empty Name creates nothing; the browser asks for the name.
- SC-9 [MTG-001 AC-9]: A name of 81 characters or a description of 301 is refused 422 naming the field; 80 characters is accepted.
- SC-10 [MTG-001 AC-10]: A signed-out visitor opening `/meetups/new` is sent to `/sign-in?next=/meetups/new`; the API answers 401 without an organizer session.
- SC-11 [MTG-001 failure]: A past time, a repeated time, more than 10 times, more than 3 venues, or a non-existent venue id is refused 422 naming the field and nothing is created.
- SC-12 [MTG-001 failure]: When the create call fails the form stays filled in and a message says the meetup could not be created.
- SC-13 [MTG-001 pt 5]: The new meetup stores the organizer's saved reminder channel, or `email` when none, and split mode `orders`.

**Invite code and link (MTG-002)**

- SC-14 [MTG-002 AC-1]: A meetup titled "Saturday catch-up" gets a code matching `^[a-z0-9-]{1,12}-[a-z0-9]{4}$`, at most 20 characters.
- SC-15 [MTG-002 AC-2]: A colliding code is retried; no two meetups share a code (unique constraint).
- SC-16 [MTG-002 failure]: A title of only symbols (e.g. "☕☕") gets a code starting `meetup-`.
- SC-17 [MTG-002 AC-3]: After creation the screen shows eyebrow "Ready", title "Your invite link", the lede, the link `/join/<code>`, "Copy link", "Open the meetup" and "Make another".
- SC-18 [MTG-002 AC-4]: "Copy link" puts host + `/join/<code>` on the clipboard and the button reads "Copied" for about two seconds.
- SC-19 [MTG-002 failure]: If the clipboard is denied the button still reads "Copied" and the link stays visible.
- SC-20 [MTG-002 AC-5]: "Open the meetup" navigates to `/meetups/<id>`.
- SC-21 [MTG-002 AC-6]: "Make another" shows an empty form.
- SC-22 [MTG-002 AC-7]: An edit that sends `code` leaves the stored code unchanged.

**My meetups and history (MTG-003)**

- SC-23 [MTG-003 AC-1, AC-12]: Organizer A with 2 open meetups and B with 1: A's `/meetups` shows two cards and `GET /v1/meetups` returns only A's meetups.
- SC-24 [MTG-003 pt 1]: `/meetups` shows eyebrow "Your meetups", title "What is coming up", the lede, the drink tiles and a primary "New meetup" button.
- SC-25 [MTG-003 pt 2]: Open meetups are ordered soonest first by locked time, else first proposed time; settled ones are not in the card list.
- SC-26 [MTG-003 AC-2]: A card for status `scheduled` shows "Time and venue" filled and "Survey" ticked among the four steps (polling → Survey, orders-locked → Drinks, settled → Settle up).
- SC-27 [MTG-003 AC-3]: With 3 of 5 people answered a card shows `3 / 5`, "answered the survey" and a bar filled to 60%.
- SC-28 [MTG-003 AC-4]: A card without a locked time shows "Time not locked yet".
- SC-29 [MTG-003 AC-5]: A locked time `2026-12-26T15:00:00+07:00` shows as 15:00 on the Vietnam clock whatever the device zone.
- SC-30 [MTG-003 AC-6]: With no open meetup the panel "Nothing in progress", its text and a "Start a meetup" button show.
- SC-31 [MTG-003 AC-7]: With one settled meetup, "History" / "Past meetups" and a table row (Date, Meetup, Venue, People, Bill, Status), newest first, show.
- SC-32 [MTG-003 AC-8]: With no settled meetup no history section shows.
- SC-33 [MTG-003 AC-13]: A settled meetup with every non-payer share ticked shows Status "All paid".
- SC-34 [MTG-003 AC-11]: A card's "Open" button navigates to `/meetups/<id>`.
- SC-35 [MTG-003 AC-9]: Opening another organizer's `/meetups/<id>` shows "We could not find this meetup" with "Back to my meetups".
- SC-36 [MTG-003 AC-10]: A's session calling `GET /v1/meetups/<B's id>` gets 404; a request that also carries B's invite code gets only the public fields.
- SC-37 [MTG-003 failure]: Signed out, `/meetups` redirects to `/sign-in?next=/meetups`; an id that does not exist shows the same not-found state as B's meetup.
- SC-38 [MTG-003 failure]: With no meetups at all the "Nothing in progress" panel shows and no history.

## Assumptions (decided by PM)

- Time inputs are interpreted as Vietnam time and sent as RFC 3339 with `+07:00`; "future" is judged with `bizclock.Now()`.
- A failed list load shows an error message with a retry button (not specified in the SRS).
- Create is rate limited only by the organizer session; no extra per-account cap on how many meetups one organizer can create.

## Dependencies

- "Site data from the database": `meetups` and `venues` tables, seed, `/v1/venues`.
- "Organizer sign-up and sign-in": sessions, account name, saved reminder channel, `/sign-in?next=` redirect.
- Later stories read what this one creates: "Invite page ... responses", "Survey results ... lock time and venue".
