# Story — Survey results by time slot and lock time and venue

Module: `meetups` · Priority: P1 · SRS: MTG-008, MTG-009, MTG-010, MTG-011, MTG-012, MTG-013 (drawn only)

## User story

As an **organizer** (signed-in owner of a meetup), I want to read the guests' answers tallied per proposed time, lock one time and one venue, see who is coming and choose how reminders go, so that the group knows when and where to meet.

## In scope

- `/meetups/:id` (signed-in, own meetups only): header (eyebrow "Meetup", title `h1`, status line, description), invite-link panel with "Copy link"/"Copied", buttons "Drink orders" and "Split and pay" (links only).
- "Who is free when" results (`SlotBars`, selectable while collecting answers): count line, "Best" badge, k-of-n, bar, names; best slot (earliest of ties) preselected.
- Four summary tiles (`SurveySummary`): "Where people are", "Budget per drink", "What people want", "Allergies and diets" (dietary visible to the organizer only).
- "Lock the time and the venue" panel (`LockPanel`) and the locked card (`LockedCard`): "Locked in", time, day, venue link/area, line, calendar buttons, and the Google Calendar block drawn in `AfterLaunch`.
- "Who is coming" (`RsvpList`, read-only), "Reminders" panel (`ReminderPanel`): moments, "Send by" Email/Zalo saved on the meetup, "Send a test reminder" drawn in `AfterLaunch`.
- Backend (`internal/meetups`): organizer-only read of the meetup with its tallies, the lock endpoint, the reminder-channel update, with ownership 404, validation and conflict rules. Replaces the page's mock; client `src/lib/meetup-results.ts`.

## Out of scope

- Creating the meetup, invite code, invite-link screen, `/meetups` list (create story).
- The guest survey form, guest RSVP writes, the locked guest page and the calendar link builder `src/lib/calendar.ts` (responses story). The locked card only calls the builder that story provides.
- Creating Google Calendar events, emailing invites, sending reminders, "Send a test reminder" working (AFTER LAUNCH, MTG-013/012 pt 3): drawn, inert, no endpoint, no key.
- Drink orders pages, split/pay pages (their stories); undoing a lock; suggestions (habits).
- Sign-in itself (auth story); generic `/v1/meetups` list/record API (data story).

## UI scope

Screen "Meetup (organizer)" of the approved design in three states: collecting answers (results + lock panel), locked (locked card, rows read-only), and "We could not find this meetup" with "Back to my meetups". Uses `SlotBars`, `SurveySummary`, `LockPanel`, `LockedCard`, `RsvpList`, `ReminderPanel`, `AfterLaunch` and design tokens only; Vietnam time via `slotLabel`/`formatPrice`; works at 320 px.

## Acceptance criteria

**Page and access**

- SC-1 [MTG-008 AC-1]: A meetup with 3 proposed times and 4 answers opened by its organizer shows eyebrow "Meetup", title, status "Collecting answers", the copy-link panel, buttons "Drink orders" and "Split and pay", and 3 result rows.
- SC-2 [MTG-008 AC-11]: Another organizer's or a non-existent id shows "We could not find this meetup" with "Back to my meetups"; `GET` of the page data returns 404.
- SC-3 [MTG-008 AC-12]: Pressing "Copy link" puts the full `/join/<code>` address on the clipboard and the button reads "Copied" for about two seconds.
- SC-4 [MTG-008 AC-1]: A signed-out visitor is sent to `/sign-in?next=/meetups/<id>`; the data call answers 401.
- SC-5 [MTG-008 AC-10]: An answer a guest sent shows in the counts and bars after the organizer reloads.

**Results per slot**

- SC-6 [MTG-008 AC-2]: Slot A free for 3 of 4, B for 1 of 4, C for 0 show "3 of 4 free" with "Best", "1 of 4 free", "0 of 4 free", with bars at 75%, 25%, 0%.
- SC-7 [MTG-008 AC-3]: When two slots tie, both show "Best" and the earlier is preselected.
- SC-8 [MTG-008 AC-4]: With no answers no "Best" shows, no row is preselected and rows show "0 of 0" with empty bars.
- SC-9 [MTG-008 AC-5, AC-6]: With 4 answers and 5 people the panel reads "4 of 5 answered" followed, while collecting answers, by " · Choose a row to pick the time."
- SC-10 [MTG-008 AC-7]: Pressing a row outlines it (`aria-pressed`) and the lock panel's "Time" shows it.
- SC-11 [MTG-008 AC-13]: After the lock rows are not selectable and the locked time is highlighted.
- SC-12 [MTG-008 AC-1]: Rows are in the order proposed, times in Vietnam time whatever the device zone, with the names of who is free.

**Summary tiles and allergies**

- SC-13 [MTG-008 AC-8]: Areas District 1 ×3 and District 7 ×1 list "District 1 3" then "District 7 1" (top four, ranked).
- SC-14 [MTG-008 AC-9]: Budget `40-60` ×2 lists "40.000 ₫ – 60.000 ₫" with 2.
- SC-15 [MTG-008 pt 5]: "What people want" lists favourite drinks ranked, top four; with no answers the tiles list nothing ranked.
- SC-16 [MTG-009 AC-1]: Linh's note "no peanuts" shows in "Allergies and diets" as "Linh no peanuts" for the organizer.
- SC-17 [MTG-009 AC-2]: With no notes the tile reads "Nobody has mentioned any."
- SC-18 [MTG-009 AC-3, AC-4]: The organizer-only read includes `dietary`; another guest's device or another organizer cannot obtain it (guest read of responses omits others entirely; other organizer gets 404).

**Lock time and venue**

- SC-19 [MTG-010 AC-1]: With a time picked, the panel shows "Time" with it, the selector shows the first candidate venue, and "Lock time and venue" is enabled.
- SC-20 [MTG-010 AC-2]: With no time picked and no best time the button is disabled and "Pick a time in the results and a venue." shows.
- SC-21 [MTG-010 AC-10]: A meetup with no candidate venues lists all venues in the selector.
- SC-22 [MTG-010 AC-3]: Slot B and venue "Hem 24" locked: status becomes scheduled, `final_slot` is B and `venue` is Hem 24's id.
- SC-23 [MTG-010 AC-4]: After the lock the page shows "Locked in", the time large, the day name, the venue name linked to `/venues/:id` with its area, "Everyone who answered can see this. Drinks can be ordered now." and the calendar buttons; no lock panel.
- SC-24 [MTG-010 AC-5]: Another organizer calling the lock gets 404 and nothing changes.
- SC-25 [MTG-010 AC-6]: A `final_slot` not among the proposed times is refused 422 naming `final_slot`; the meetup stays collecting answers.
- SC-26 [MTG-010 AC-9]: A venue id that does not exist is refused 422 naming `venue`.
- SC-27 [MTG-010 AC-7]: A second lock on a scheduled meetup gets 409; of two simultaneous locks the first wins and the second gets 409.
- SC-28 [MTG-010 failure]: If the save fails the locked card is not shown and a message says it could not be locked.
- SC-29 [MTG-010 AC-8]: After the lock the guest invite page shows the locked plan (data written by this story is what that page reads).

**Google Calendar block (drawn)**

- SC-30 [MTG-013 AC-1]: The locked card shows "Create the Google Calendar event", its text and "Create event and invite" inside `AfterLaunch` with "Coming soon".
- SC-31 [MTG-013 AC-2]: Pressing that button does nothing and sends no request.
- SC-32 [MTG-013 AC-3]: While collecting answers the block is not shown.

**Who is coming**

- SC-33 [MTG-011 AC-1, AC-2]: With 5 people (2 going, 1 not going, 2 silent, one with no response) the panel reads "2 going · 1 not going · 2 waiting" and rows show Going / Not going / "No answer yet".
- SC-34 [MTG-011 AC-3]: After a guest changes to not going, a reload shows "Not going" and an updated summary.
- SC-35 [MTG-011 AC-4]: Rows have no controls; the organizer cannot write another person's RSVP (API 403).

**Reminders**

- SC-36 [MTG-012 AC-1]: A meetup locked at `2026-12-26T15:00:00+07:00` shows "1 day before" Fri 25 15:00 and "1 hour before" Sat 26 14:00 on the Vietnam clock.
- SC-37 [MTG-012 AC-2]: While collecting answers "Reminders are scheduled once the time is locked." shows and no times.
- SC-38 [MTG-012 AC-3]: With channel email, pressing "Zalo" selects it and a reload shows Zalo; the initial option is the organizer's account default.
- SC-39 [MTG-012 AC-4]: "Send a test reminder" is inside a "Coming soon" label and cannot be pressed.
- SC-40 [MTG-012 AC-5, AC-6]: Channel `sms` is refused 422 naming `reminder_channel`; another organizer's change gets 404; if the save fails the previous option stays selected with a "not saved" message.

## Assumptions

- The page data comes from one organizer-only endpoint returning the meetup, tallies' raw answers (free_slots, area, budget, favourite, dietary, name, rsvp) and venues; tallying may be done server- or client-side, but must match the criteria above.
- Locking and the channel change are accepted only from the organizer session; guests' edit tokens never apply.
- The "Drink orders" and "Split and pay" buttons are plain links, working once their stories land.

## Dependencies

- Depends on "Organizer sign-up and sign-in" (session), "Site data from the database" (meetups, responses, venues tables and read rules) and "Create a meetup and invite link: meetups" (meetups exist, code, `reminder_channel`).
- Depends on "Invite page: survey answers, RSVP, add to calendar: responses" for the answers/RSVP written and `src/lib/calendar.ts`.
- No external account or key: Google Calendar and reminder sending are AFTER LAUNCH.
