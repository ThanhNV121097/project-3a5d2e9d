# Story: Invite page: survey answers, RSVP, add to calendar: responses

Module: `meetups` · SRS: `docs/meetups/SRS.md` (MTG-004, MTG-005, MTG-006, MTG-007, MTG-009 pt 2)

## User story

As a **guest** (anyone with the invite link, no account), I want to open `/join/:code`, answer the short survey, and after the lock say Going / Not going and add the event to my calendar, so that the group can find a time and the organizer knows who is coming.

## In scope

- `/join/:code` for signed-out visitors: header (eyebrow, "{organizer} invited you to", title h1, description), step pills "Answer / Drinks / Pay" linking to `/join/:code`, `/join/:code/order`, `/join/:code/pay` (the two later routes belong to other stories; here the pill is a link only).
- Survey form (`GuestSurvey`): name, optional contact, free times, area chips, budget chips, usual drink, allergies/diet, "Send my answers"; confirmation "Thanks, {name}" with "Change my answers" reopening the form filled.
- Backend `internal/meetups` guest endpoints: create answer, change own answer (edit token), RSVP, and the read of the guest's own answer; a public read of the meetup by code.
- Edit token: issued once at the first write of a name, stored hashed per (meetup, name), kept in the browser's local storage per meetup, sent as `X-Edit-Token`.
- Locked page (`GuestLocked`): "It is on", time and day on the Vietnam clock, venue link and area, "Are you coming?" with "I am going" / "I cannot make it", "Download .ics" and "Google Calendar" buttons (existing `src/lib/calendar.ts`), "Order my drinks" and "See my share" buttons, and the "Who are you?" selector for an unknown device.
- Rate limit of 20 adds per hour per IP on creating a response (answer, or an RSVP/order that creates a new name).
- Guests never read another guest's response; `dietary` visible only to its author (organizer and admin views are other stories/`data`).
- The "Google Calendar event and invites" block stays drawn in `<AfterLaunch>` ("Coming soon") where the design puts it; nothing connects.

## Out of scope

- Creating the meetup and the invite code (story "Create a meetup and invite link").
- Organizer results, locking time and venue, the organizer RSVP list and allergies tile (story "Survey results by time slot and lock time and venue"). This story reads the locked state only.
- The order and pay pages behind the pills (orders and billing stories); here they are links.
- Sending Google Calendar invites, email or Zalo reminders (AFTER LAUNCH).
- Remembering the optional contact across devices (the contact is kept on the device only, SRS open question 3).
- Deleting an answer; generic `/v1/responses` writes (refused for guests per MTG-005).
- Sign-in, the generic list API and its seed (`auth`, `data`).

## UI scope

Screens: `/join/:code` in four states: unknown code ("This invite link does not work"), survey form, confirmation, locked panel (including "Who are you?"). Components from the approved design: `GuestSteps`, `GuestSurvey`, `GuestLocked`, `Chip`, `Field`, `Select`, `AfterLaunch`. Mock data first (`src/lib/mock/`), replaced by `src/lib/{story-slug}.ts` when the API lands. Only design tokens; times via `slotLabel`/Vietnam zone.

## Assumptions

- A response of a name that exists and whose token matches is changed in place; the same name with another token is 409 on a new answer and 403 on an RSVP.
- Guest errors on a locked or settled meetup: survey write 409; RSVP on a settled meetup 409.
- Area values are the six listed in the SRS; budget values `under-40`, `40-60`, `60-90`, `over-90`.
- Name uniqueness compares trimmed, case-insensitive.

## Acceptance criteria

SC-1 [MTG-004 AC-1]: A signed-out visitor opening `/join/sat-4k7x` (collecting answers) sees the eyebrow "You are invited", "{organizer} invited you to", the title as h1, the description, the steps "Answer", "Drinks", "Pay", and the form with every label, hint and chip group.
SC-2 [MTG-004 AC-2]: Typing "Khanh", ticking the first time and pressing "Send my answers" shows "Thanks, Khanh", "Your answers are saved…", the chosen time under "You are free" and "Only you can change your answers."
SC-3 [MTG-004 AC-3]: "Change my answers" shows the form filled with Khanh's saved values; saving again replaces the answer.
SC-4 [MTG-004 AC-4]: An empty name stores nothing and the browser asks for the name.
SC-5 [MTG-004 AC-5]: A 31-character name returns 422 naming `name`; over-long contact, favourite or dietary return 422 naming the field and the form keeps what was typed.
SC-6 [MTG-004 AC-6]: A time not among the meetup's slots returns 422 naming `free_slots`; an unknown area or budget returns 422 naming that field.
SC-7 [MTG-004 AC-7]: `/join/nope` shows h1 "This invite link does not work" and "Ask the organizer for a new one." with no form.
SC-8 [MTG-004 AC-8]: After a guest answers and edits twice, the meetup's `people` holds the name once.
SC-9 [MTG-004 AC-9]: The 21st add request within an hour from one IP returns 429 and the page shows a try-later message; editing with the token is not counted.
SC-10 [MTG-004 AC-10]: A survey write to a locked meetup returns 409 and the page shows the locked panel.
SC-11 [MTG-004 AC-11]: Pressing the "Drinks" pill routes to `/join/sat-4k7x/order`; "Pay" to `/join/sat-4k7x/pay`.
SC-12 [MTG-004 AC-1]: A failed save does not show the confirmation, shows a message that the answers were not saved, and keeps the form values.
SC-13 [MTG-005 AC-1]: The device that answered saves a change to its own answer with its token.
SC-14 [MTG-005 AC-2]: A change for "Khanh" without the token (or with a wrong one) returns 403 and the stored answer is unchanged.
SC-15 [MTG-005 AC-3]: A new answer with the name " khanh " from a device with another token returns 409 and the form says someone with this name has already answered, use a different name.
SC-16 [MTG-005 AC-4]: `GET /v1/responses?meetup=<id>` from a guest's device returns only that guest's own answer (`total` 1) when two guests answered.
SC-17 [MTG-005 AC-8]: The same request with no token and no session on a real meetup returns 200 with no items.
SC-18 [MTG-005 AC-5, AC-7]: A generic `DELETE` or `PUT /v1/responses/<id>` from a guest, with or without the token, returns 401; the guest endpoint offers no delete.
SC-19 [MTG-005 AC-6]: A write carrying another name's response for `rsvp` returns 403.
SC-20 [MTG-005 AC-3]: Two devices claiming the same free name at once: the first write wins, the second gets 409.
SC-21 [MTG-009 AC-3]: Linh's `dietary` is never in a response to another guest's device, and the confirmation and every guest-facing page show only the viewer's own dietary text.
SC-22 [MTG-006 AC-1]: For a locked meetup on Khanh's device, `/join/<code>` shows "It is on", the time and day name, the venue name as a link to `/venues/:id` with its area, both RSVP options and both next-step buttons, and no survey form.
SC-23 [MTG-006 AC-2]: Pressing "I am going" stores rsvp `going` on Khanh's response and shows the option pressed.
SC-24 [MTG-006 AC-3]: Then pressing "I cannot make it" changes rsvp to `not-going`, one option pressed at a time.
SC-25 [MTG-006 AC-4]: On a device the meetup does not know, "Who are you?" and the "Choose your name" selector (listing `people`) show.
SC-26 [MTG-006 AC-5]: Choosing a name in the selector shows the locked panel for that name.
SC-27 [MTG-006 AC-7]: "Order my drinks" routes to `/join/<code>/order`; "See my share" to `/join/<code>/pay` (SC-27 covers both).
SC-28 [MTG-006 AC-9]: Device 2 picking "Khanh" (answered on device 1) and pressing "I am going" gets 403, the stored RSVP is unchanged and the page says the name was answered on another device.
SC-29 [MTG-006 AC-3]: A guest with no answer who presses an RSVP option gets a name-only response created, counted as one add toward the rate limit.
SC-30 [MTG-006 failure]: RSVP on a settled meetup returns 409 and the options are read-only.
SC-31 [MTG-006 AC-10]: A locked time `2026-12-26T15:00:00+07:00` viewed on a UTC device shows 15:00 and "Sat".
SC-32 [MTG-007 AC-1]: On a locked meetup the panel shows "Download .ics" and "Google Calendar".
SC-33 [MTG-007 AC-2]: On a meetup still collecting answers no calendar button shows anywhere on the page.
SC-34 [MTG-007 AC-3]: "Download .ics" downloads `<code>.ics` with summary = title, location = venue name, start = 15:00 +07:00 for a slot at 15:00 +07:00.
SC-35 [MTG-007 AC-4, AC-5]: "Google Calendar" opens a new tab on a Google Calendar address carrying title, date and place; both buttons work with no sign-in.
SC-36 [MTG-004 pt 3 / AfterLaunch]: The Google Calendar event-and-invites option is shown inside `AfterLaunch` as "Coming soon", unusable, and nothing calls Google.

## Dependencies

- "Site data from the database": tables for meetups, responses, venues and the generic reads.
- "Create a meetup and invite link: meetups": the meetup, its code and slots.
- "Survey results by time slot and lock time and venue" sets the locked state; the locked panel here can be tested with seeded locked meetups before that lands.
- No external accounts or keys.
