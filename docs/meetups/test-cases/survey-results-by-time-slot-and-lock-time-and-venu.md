# Test cases — Survey results by time slot and lock time and venue

Module: `meetups` · Story: `docs/meetups/stories/survey-results-by-time-slot-and-lock-time-and-venu.md` · SRS: MTG-008, MTG-009, MTG-010, MTG-011, MTG-012, MTG-013 (drawn only)

Risk: **high** — the lock writes the meetup's status, time and venue, and the organizer-only read carries guests' dietary notes. Ownership (404), validation (422), conflict (409) and the organizer-only read are checked at the API as well as on the page.

## Conventions used below

- **Organizer** = the signed-in owner of the meetup, session cookie from the organizer sign-in story. **Other organizer** = a second signed-in organizer who owns a different meetup. **Guest** = a person who answered through the invite link and holds the guest edit token (`X-Edit-Token`).
- **Meetup fixture M1**: created by the create-meetup story with 3 proposed times (A, B, C, in Vietnam time), candidate venue list empty unless a case says otherwise, status `collecting`, `reminder_channel` = the organizer account's default. Answers: 4 guests answered through the survey story (free-slot sets and areas, budgets, favourites and dietary notes as each case states). Set up with `set_db_state` or with the create and answer endpoints; put back what was removed.
- **Page data request** = the organizer-only read of M1 that this story's technical design names. Its path is not fixed here; each case says what it is asked.
- Times in expected results are shown in Vietnam time (UTC+7) whatever the browser zone.
- Money in expected results is VND shown with `.` as thousands separator.
- Error bodies follow the contract envelope: a stable `code` and a `message`.

## Automated and checked cases

### Page and access

**Scenario**: Organizer opens their meetup and sees the results header with three result rows
**Given**: Organizer is signed in and owns M1 (3 proposed times, 4 answers)
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The page shows eyebrow "Meetup", the meetup title as `h1`, status "Collecting answers", the invite-link panel with "Copy link", buttons "Drink orders" and "Split and pay", and exactly 3 result rows, one per proposed time
Traces: SC-1 (MTG-008 AC-1)
Check: render_url

**Scenario**: Another organizer's meetup id shows the not-found message
**Given**: Other organizer is signed in and owns meetup M2; M1 belongs to a different organizer
**When**: Other organizer opens `/meetups/<M1 id>`
**Then**: The page shows "We could not find this meetup" and a "Back to my meetups" link; M1's title and answers are not shown anywhere on the page
Traces: SC-2 (MTG-008 AC-11)
Check: render_url

**Scenario**: A non-existent meetup id shows the same not-found message as another organizer's
**Given**: Organizer is signed in; no meetup has the id `00000000-0000-0000-0000-000000000000`
**When**: Organizer opens `/meetups/00000000-0000-0000-0000-000000000000`
**Then**: The page shows "We could not find this meetup" with "Back to my meetups"
Traces: SC-2 (MTG-008 AC-11)
Check: render_url

**Scenario**: Page data of another organizer's meetup answers 404
**Given**: Other organizer is signed in and does not own M1
**When**: Other organizer requests the page data of M1
**Then**: The response is 404 with the error envelope; the body contains no answer, dietary note or venue of M1
Traces: SC-2 (MTG-008 AC-11)
Check: fetch_url

**Scenario**: Page data of a non-existent meetup answers 404
**Given**: Organizer is signed in; no meetup has the id `00000000-0000-0000-0000-000000000000`
**When**: Organizer requests the page data of `00000000-0000-0000-0000-000000000000`
**Then**: The response is 404 with the error envelope
Traces: SC-2 (MTG-008 AC-11)
Check: fetch_url

**Scenario**: Signed-out visitor is sent to sign-in with the meetup as next
**Given**: No session cookie is present; M1 exists
**When**: The visitor opens `/meetups/<M1 id>`
**Then**: The browser lands on `/sign-in?next=/meetups/<M1 id>`
Traces: SC-4 (MTG-008 AC-1)
Check: render_url

**Scenario**: Signed-out page-data request answers 401
**Given**: No session cookie and no `X-Edit-Token` header; M1 exists
**When**: A request for the page data of M1 is sent
**Then**: The response is 401 with the error envelope; no meetup field is in the body
Traces: SC-4 (MTG-008 AC-1)
Check: fetch_url

**Scenario**: A guest edit token does not open the organizer read
**Given**: No organizer session; a guest of M1 holds a valid edit token for M1
**When**: The guest requests the organizer page data of M1 with `X-Edit-Token` set to that token and no session
**Then**: The response is 401 with the error envelope; the body carries no tallies, no `dietary` and no venue
Traces: SC-18 (MTG-009 AC-3, AC-4)
Check: fetch_url

**Scenario**: Copy link puts the full join address on the clipboard and shows "Copied"
**Given**: Organizer is signed in on M1 whose invite code is `<code>`
**When**: Organizer presses "Copy link"
**Then**: The clipboard holds the full address `<origin>/join/<code>` and the button reads "Copied"; it returns to "Copy link" about two seconds later
Traces: SC-3 (MTG-008 AC-12)
Check: interact_page

**Scenario**: Guest answer shows in counts and bars after the organizer reloads
**Given**: Organizer is signed in on M1 with 4 answers; a guest then changes their answer so that slot B gains one free guest
**When**: Organizer reloads `/meetups/<M1 id>`
**Then**: Slot B's row reads "2 of 4 free" (it previously read "1 of 4 free") and its bar reflects 50%
Traces: SC-5 (MTG-008 AC-10)
Check: interact_page

### Results per slot

**Scenario**: Rows show free counts and bars for three slots
**Given**: M1 with slot A free for 3 of 4 answers, slot B for 1 of 4, slot C for 0 of 4
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The rows read "3 of 4 free" with the "Best" badge, "1 of 4 free" and "0 of 4 free"; their bars are at 75%, 25% and 0% width
Traces: SC-6 (MTG-008 AC-2)
Check: render_url

**Scenario**: Bar widths match the counts exactly
**Given**: The same M1 as the previous case
**When**: Organizer opens `/meetups/<M1 id>` and measures each bar
**Then**: The bar for slot A is 75% of its track width, slot B 25%, slot C 0%
Traces: SC-6 (MTG-008 AC-2)
Check: measure_styles

**Scenario**: Tied slots both show Best and the earlier one is preselected
**Given**: M1 with slot A free for 2 of 4 and slot B free for 2 of 4, slot C for 1 of 4
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: Rows A and B both show "Best"; row A is outlined as selected (`aria-pressed="true"`) and row B is not
Traces: SC-7 (MTG-008 AC-3)
Check: interact_page

**Scenario**: With no answers no slot is Best and none is preselected
**Given**: M1 with 3 proposed times and zero answers
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: No row shows "Best"; no row has `aria-pressed="true"`; each row reads "0 of 0"; each bar is empty (0% width)
Traces: SC-8 (MTG-008 AC-4)
Check: interact_page

**Scenario**: Answer count line reads 4 of 5 with the choose hint while collecting
**Given**: M1 with 5 people in the meetup and 4 answers, status collecting
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The panel reads "4 of 5 answered" followed by " · Choose a row to pick the time."
Traces: SC-9 (MTG-008 AC-5, AC-6)
Check: render_url

**Scenario**: Pressing a row outlines it and fills the lock panel's Time
**Given**: M1 collecting answers; slot C is not the best slot
**When**: Organizer presses the row for slot C
**Then**: Row C has `aria-pressed="true"` with an outline; the lock panel's "Time" shows slot C's day and time in Vietnam time; the previously selected row is no longer pressed
Traces: SC-10 (MTG-008 AC-7)
Check: interact_page

**Scenario**: Locked meetup rows are not selectable and the locked time is highlighted
**Given**: M1 locked to slot B (see the lock case below for how)
**When**: Organizer presses row A and then reloads the page
**Then**: Row A does not change `aria-pressed`; row B is highlighted as the locked time and is the only row marked as such
Traces: SC-11 (MTG-008 AC-13)
Check: interact_page

**Scenario**: Rows keep the proposed order and show Vietnam time with the names of who is free
**Given**: M1 whose proposed times are, in order, slot A 2026-12-26 14:00 +07:00, slot B 2026-12-25 19:00 +07:00, slot C 2026-12-27 09:00 +07:00; the browser zone is set to UTC
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: Rows appear in the order A, B, C; each time reads in Vietnam time (14:00, 19:00, 09:00); each row lists the names of the guests free in that slot
Traces: SC-12 (MTG-008 AC-1)
Check: render_url

### Summary tiles and allergies

**Scenario**: Areas tile ranks districts and lists the top four
**Given**: M1 with answers: area "District 1" ×3 and "District 7" ×1
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The "Where people are" tile lists "District 1 3" followed by "District 7 1"
Traces: SC-13 (MTG-008 AC-8)
Check: render_url

**Scenario**: Budget tile shows the range in VND with its count
**Given**: M1 with 2 answers whose budget is `40-60`
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The "Budget per drink" tile lists "40.000 ₫ – 60.000 ₫" with the count 2
Traces: SC-14 (MTG-008 AC-9)
Check: render_url

**Scenario**: Favourite drinks are ranked and capped at four
**Given**: M1 with answers whose favourites are, by count: Latte 5, Trà đào 4, Bạc xỉu 3, Espresso 2, Matcha 1
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The "What people want" tile lists Latte, Trà đào, Bạc xỉu, Espresso in that order and does not list Matcha
Traces: SC-15 (MTG-008 pt 5)
Check: render_url

**Scenario**: With no answers the summary tiles list nothing ranked
**Given**: M1 with zero answers
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: "Where people are", "Budget per drink" and "What people want" each show no ranked entry
Traces: SC-15 (MTG-008 pt 5)
Check: render_url

**Scenario**: A guest's allergy note shows in the organizer's tile with the guest's name
**Given**: M1 with a guest named "Linh" whose dietary note is "no peanuts"
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The "Allergies and diets" tile shows "Linh no peanuts"
Traces: SC-16 (MTG-009 AC-1)
Check: render_url

**Scenario**: With no dietary notes the allergy tile reads the empty message
**Given**: M1 with 4 answers, none with a dietary note
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The "Allergies and diets" tile reads exactly "Nobody has mentioned any."
Traces: SC-17 (MTG-009 AC-2)
Check: render_url

**Scenario**: Page data for the organizer includes dietary notes
**Given**: Organizer is signed in and owns M1 with a guest note "no peanuts"
**When**: Organizer requests the page data of M1
**Then**: The response is 200; the body includes the `dietary` value "no peanuts" for that guest
Traces: SC-18 (MTG-009 AC-3)
Check: fetch_url

**Scenario**: Another organizer cannot read a meetup's dietary notes
**Given**: Other organizer is signed in and does not own M1
**When**: Other organizer requests the page data of M1
**Then**: The response is 404; the body does not contain "no peanuts" or any `dietary` field
Traces: SC-18 (MTG-009 AC-4)
Check: fetch_url

**Scenario**: Guest's read of responses omits other guests' answers entirely
**Given**: A guest of M1 holds a valid edit token; M1 has 4 answers with dietary notes
**When**: The guest requests the guest read of M1's responses with `X-Edit-Token` set
**Then**: The response does not include any other guest's name, `dietary`, `free_slots` or `area`
Traces: SC-18 (MTG-009 AC-3)
Check: fetch_url

### Lock time and venue

**Scenario**: With a time picked the lock panel shows it, the first candidate venue, and an enabled button
**Given**: Organizer is signed in on M1 with candidate venues V1 "Hem 24" (first) and V2 "Cộng Cà Phê"; the best slot is B
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The lock panel shows "Time" with slot B's time; the venue selector shows "Hem 24" selected; the button "Lock time and venue" is enabled
Traces: SC-19 (MTG-010 AC-1)
Check: interact_page

**Scenario**: With no time picked and no best slot the lock button is disabled with the hint
**Given**: Organizer is signed in on M1 with zero answers, so no slot is Best and no time is picked
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The button "Lock time and venue" is disabled; the text "Pick a time in the results and a venue." is shown
Traces: SC-20 (MTG-010 AC-2)
Check: interact_page

**Scenario**: A meetup with no candidate venues lists all venues in the selector
**Given**: M1 with an empty candidate venue list; the venues table holds V1 "Hem 24" and V2 "Cộng Cà Phê"
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The venue selector lists both "Hem 24" and "Cộng Cà Phê"
Traces: SC-21 (MTG-010 AC-10)
Check: interact_page

**Scenario**: Locking slot B at venue Hem 24 saves status, final slot and venue
**Given**: Organizer is signed in on M1 collecting answers; slot B is proposed; venue "Hem 24" exists with id `<V1 id>`
**When**: Organizer picks slot B, selects "Hem 24" and presses "Lock time and venue"
**Then**: The lock request is accepted; a page-data request for M1 then returns status `scheduled`, `final_slot` equal to slot B's time (+07:00) and `venue` equal to `<V1 id>`
Traces: SC-22 (MTG-010 AC-3)
Check: interact_page

**Scenario**: Lock request with a chosen slot and venue is accepted by the API and saved
**Given**: Organizer is signed in and owns M1 collecting answers; slot B and venue V1 are valid
**When**: Organizer sends the lock request for M1 with `final_slot` = slot B and `venue` = `<V1 id>`
**Then**: The response is 200; reading M1 back shows `status` "scheduled", `final_slot` = slot B, `venue` = `<V1 id>`
Traces: SC-22 (MTG-010 AC-3)
Check: fetch_url

**Scenario**: After the lock the page shows the locked card and no lock panel
**Given**: M1 locked to slot B at venue Hem 24 (area "Quận 1")
**When**: Organizer reloads `/meetups/<M1 id>`
**Then**: The page shows "Locked in"; the time in large type; the day name; the venue name "Hem 24" as a link to `/venues/<V1 id>` with the area "Quận 1"; the line "Everyone who answered can see this. Drinks can be ordered now."; the calendar buttons; and no "Lock time and venue" panel
Traces: SC-23 (MTG-010 AC-4)
Check: render_url

**Scenario**: Another organizer's lock is refused 404 and nothing changes
**Given**: Other organizer is signed in and does not own M1 collecting answers
**When**: Other organizer sends the lock request for M1 with `final_slot` = slot B and `venue` = `<V1 id>`
**Then**: The response is 404 with the error envelope; a page-data read of M1 still shows status "collecting", with `final_slot` and `venue` empty
Traces: SC-24 (MTG-010 AC-5)
Check: fetch_url

**Scenario**: A slot not among the proposed times is refused 422 naming final_slot
**Given**: Organizer is signed in on M1 collecting answers; M1's proposed times are A, B, C
**When**: Organizer sends the lock request with `final_slot` set to a time that is not A, B or C
**Then**: The response is 422 with code `VALIDATION_FAILED` whose details name `final_slot`; M1 stays "collecting" with `final_slot` and `venue` empty
Traces: SC-25 (MTG-010 AC-6)
Check: fetch_url

**Scenario**: A venue id that does not exist is refused 422 naming venue
**Given**: Organizer is signed in on M1 collecting answers; slot B is proposed; no venue has the id `00000000-0000-0000-0000-000000000000`
**When**: Organizer sends the lock request with `final_slot` = slot B and `venue` = `00000000-0000-0000-0000-000000000000`
**Then**: The response is 422 with code `VALIDATION_FAILED` whose details name `venue`; M1 stays "collecting"
Traces: SC-26 (MTG-010 AC-9)
Check: fetch_url

**Scenario**: A second lock on a scheduled meetup is refused 409
**Given**: M1 already locked to slot B at venue V1
**When**: Organizer sends the lock request for M1 with `final_slot` = slot C and `venue` = `<V1 id>`
**Then**: The response is 409 with code `CONFLICT`; M1 keeps `final_slot` = slot B
Traces: SC-27 (MTG-010 AC-7)
Check: fetch_url

**Scenario**: Lock request carrying a field the contract does not define is refused 400
**Given**: Organizer is signed in on M1 collecting answers
**When**: Organizer sends the lock request with `final_slot`, `venue` and an extra field `status_override` set to "scheduled"
**Then**: The response is 400 with code `MALFORMED_REQUEST` naming `status_override`; M1 stays "collecting" with `final_slot` empty; the field is not ignored silently
Traces: contract (malformed request rule)
Check: fetch_url

**Scenario**: Save failure on lock shows that the meetup could not be locked and no locked card
**Given**: Organizer is signed in on M1 collecting answers with slot B and venue V1 chosen and the page open; then the database is made unavailable with `set_db_available` off
**When**: Organizer presses "Lock time and venue"
**Then**: The page shows a message that the meetup could not be locked; the "Locked in" card is not shown; the lock panel is still shown with slot B and V1 still selected; after the database is restored, a reload shows status "collecting"
Traces: SC-28 (MTG-010 failure)
Check: interact_page

**Scenario**: Lock failure with a dependency refused returns 503 on the lock request
**Given**: Organizer is signed in on M1 collecting answers; the database is made unavailable with `set_db_available` off
**When**: Organizer sends the lock request with `final_slot` = slot B and `venue` = `<V1 id>`
**Then**: The response is 503 with code `UNAVAILABLE`; M1 is not changed after the database is restored
Traces: SC-28 (MTG-010 failure)
Check: fetch_url

**Scenario**: Guest invite page shows the locked plan after the lock
**Given**: M1 locked to slot B at venue Hem 24 by the organizer
**When**: A guest opens the invite link `/join/<code>` for M1
**Then**: The guest page shows the locked time for slot B and the venue "Hem 24"
Traces: SC-29 (MTG-010 AC-8)
Check: render_url

### Google Calendar block (drawn)

**Scenario**: The locked card shows the Google Calendar block inside AfterLaunch
**Given**: M1 locked to slot B at venue Hem 24
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The locked card shows "Create the Google Calendar event" with its explanatory text and a button "Create event and invite" inside an element marked "Coming soon"
Traces: SC-30 (MTG-013 AC-1)
Check: render_url

**Scenario**: Pressing the Google Calendar button does nothing and sends no request
**Given**: M1 locked; the Google Calendar block is shown with "Create event and invite"
**When**: Organizer presses "Create event and invite"
**Then**: No request leaves the page (no network request is recorded); no status text changes; the page remains as before
Traces: SC-31 (MTG-013 AC-2)
Check: interact_page

**Scenario**: While collecting answers the Google Calendar block is not shown
**Given**: M1 collecting answers
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The text "Create the Google Calendar event" and the button "Create event and invite" do not appear on the page
Traces: SC-32 (MTG-013 AC-3)
Check: render_url

### Who is coming

**Scenario**: RSVP panel counts going, not going and waiting
**Given**: M1 with 5 people: 2 going, 1 not going, 2 silent (no answer yet), and one with no response recorded
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The panel reads "2 going · 1 not going · 2 waiting"; the rows show "Going", "Not going" and "No answer yet" for the matching people
Traces: SC-33 (MTG-011 AC-1, AC-2)
Check: render_url

**Scenario**: A guest's changed RSVP shows after the organizer reloads
**Given**: M1 where guest "Linh" was "Going"; Linh changes to not going through the guest RSVP
**When**: Organizer reloads `/meetups/<M1 id>`
**Then**: Linh's row reads "Not going"; the summary now counts one fewer "going" and one more "not going"
Traces: SC-34 (MTG-011 AC-3)
Check: interact_page

**Scenario**: RSVP rows have no controls
**Given**: M1 with 5 people in the RSVP list
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The RSVP list contains no button, checkbox, radio or input element
Traces: SC-35 (MTG-011 AC-4)
Check: interact_page

**Scenario**: Organizer cannot write another person's RSVP
**Given**: Organizer is signed in and owns M1; guest "Linh" has RSVP "going"
**When**: Organizer sends a write of Linh's RSVP to "not going" for M1 with the organizer session and no guest edit token
**Then**: The response is 403 with the error envelope; Linh's RSVP stays "going"
Traces: SC-35 (MTG-011 AC-4)
Check: fetch_url

### Reminders

**Scenario**: Locked meetup lists the two reminder moments on the Vietnam clock
**Given**: M1 locked to a time of `2026-12-26T15:00:00+07:00`
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The reminders panel shows "1 day before" with "Fri 25 15:00" and "1 hour before" with "Sat 26 14:00"
Traces: SC-36 (MTG-012 AC-1)
Check: render_url

**Scenario**: While collecting answers the reminders panel shows the scheduled-later message
**Given**: M1 collecting answers
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The reminders panel shows "Reminders are scheduled once the time is locked." and no reminder moment text such as "1 day before" or "1 hour before"
Traces: SC-37 (MTG-012 AC-2)
Check: render_url

**Scenario**: Choosing Zalo saves it and a reload keeps it
**Given**: M1 locked; the reminder channel is "Email" (the organizer's account default)
**When**: Organizer presses "Zalo" in the "Send by" choice and then reloads the page
**Then**: After the press "Zalo" is selected; after the reload "Zalo" is still selected and a page-data read of M1 returns `reminder_channel` "zalo"
Traces: SC-38 (MTG-012 AC-3)
Check: interact_page

**Scenario**: The initial reminder channel is the organizer's account default
**Given**: Organizer's account default channel is "Email"; M1 locked with no channel changed
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: "Email" is the selected "Send by" option
Traces: SC-38 (MTG-012 AC-3)
Check: interact_page

**Scenario**: The test-reminder button sits in a Coming soon label and cannot be pressed
**Given**: M1 locked
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: "Send a test reminder" appears inside an element marked "Coming soon"; the button is disabled or inert; pressing it sends no request
Traces: SC-39 (MTG-012 AC-4)
Check: interact_page

**Scenario**: Reminder channel sms is refused 422 naming reminder_channel
**Given**: Organizer is signed in and owns M1; M1's `reminder_channel` is "email"
**When**: Organizer sends a channel change for M1 with `reminder_channel` = "sms"
**Then**: The response is 422 with code `VALIDATION_FAILED` whose details name `reminder_channel`; M1 keeps "email"
Traces: SC-40 (MTG-012 AC-5)
Check: fetch_url

**Scenario**: Another organizer's channel change is refused 404
**Given**: Other organizer is signed in and does not own M1; M1's `reminder_channel` is "email"
**When**: Other organizer sends a channel change for M1 with `reminder_channel` = "zalo"
**Then**: The response is 404 with the error envelope; M1 keeps "email"
Traces: SC-40 (MTG-012 AC-6)
Check: fetch_url

**Scenario**: A failed channel save keeps the previous option and shows not saved
**Given**: Organizer is signed in on M1 locked with channel "Email" selected; the database is made unavailable with `set_db_available` off
**When**: Organizer presses "Zalo" in "Send by"
**Then**: "Email" stays selected (not "Zalo"); the text "not saved" is shown beside the choice; after the database is restored and the page reloads, "Email" is still selected
Traces: SC-40 (MTG-012 AC-6)
Check: interact_page

**Scenario**: A channel change request carrying an undefined field is refused 400
**Given**: Organizer is signed in and owns M1
**When**: Organizer sends a channel change for M1 with `reminder_channel` = "zalo" and an extra field `send_test` = true
**Then**: The response is 400 with code `MALFORMED_REQUEST` naming `send_test`; M1 keeps its previous `reminder_channel`
Traces: contract (malformed request rule)
Check: fetch_url

## Not checked here

- **SC-27, simultaneous locks**: "of two simultaneous locks the first wins and the second gets 409" needs two requests landing at the same instant; no instrument in this pipeline can time that. The sequential case above (second lock on a scheduled meetup gets 409) covers the rule the conflict depends on. Owner: test, by a concurrency check if the team adds one.
- **SC-29 depends on the responses story**: the guest invite page is built by "Invite page: survey answers, RSVP, add to calendar: responses". The case above is written here because this story's lock data is what that page reads; it can only pass once that story has merged. Checked there as well.
- **Guest edit-token write rules for RSVP and survey** (guests editing their own answers) belong to the responses story, not this one.
- **Drink orders and split pages** ("Drink orders" and "Split and pay" buttons): this story checks that the buttons are plain links present on the page (SC-1); where they lead is their stories' case.
- **Undoing a lock** is out of scope for this story and has no case.
- **Google Calendar event creation, invite emails and reminder sending** are AFTER LAUNCH: drawn only, covered by the drawn-block cases (SC-30, SC-31, SC-39); no delivery is checked.

## Coverage check (story plan SC-1 to SC-40)

| Criterion | Case(s) |
|---|---|
| SC-1 | Organizer opens their meetup and sees the results header; Rows keep the proposed order |
| SC-2 | Another organizer's meetup id; Non-existent id; page data 404 (both) |
| SC-3 | Copy link |
| SC-4 | Signed-out redirect; signed-out 401 |
| SC-5 | Guest answer shows after reload |
| SC-6 | Three slots counts; bar widths |
| SC-7 | Tied slots |
| SC-8 | No answers |
| SC-9 | 4 of 5 answered |
| SC-10 | Row press fills Time |
| SC-11 | Locked rows not selectable |
| SC-12 | Order, Vietnam time, names |
| SC-13 | Areas tile |
| SC-14 | Budget tile |
| SC-15 | Favourites ranked; no answers |
| SC-16 | Allergy note shown |
| SC-17 | Empty allergy message |
| SC-18 | Page data includes dietary; other organizer 404; guest read omits others; guest token 401 |
| SC-19 | Lock panel enabled with first venue |
| SC-20 | Disabled button with hint |
| SC-21 | Empty candidate venues lists all |
| SC-22 | Lock via page; lock via API |
| SC-23 | Locked card on reload |
| SC-24 | Other organizer lock 404 |
| SC-25 | final_slot not proposed 422 |
| SC-26 | venue unknown 422 |
| SC-27 | Second lock 409 (simultaneous case in Not checked here) |
| SC-28 | Save failure on the page; 503 on the request |
| SC-29 | Guest invite page shows locked plan |
| SC-30 | Drawn block in AfterLaunch |
| SC-31 | Drawn button sends nothing |
| SC-32 | Block hidden while collecting |
| SC-33 | RSVP counts and labels |
| SC-34 | Changed RSVP after reload |
| SC-35 | No controls; organizer write of another RSVP 403 |
| SC-36 | Reminder moments |
| SC-37 | Scheduled-later message |
| SC-38 | Zalo saved; default Email |
| SC-39 | Test reminder inert |
| SC-40 | sms 422; other organizer 404; failed save keeps Email |

Every criterion SC-1 to SC-40 has at least one case. SC-27's simultaneity clause is the one part with no case, and it is listed under Not checked here.

## Summary

- Cases: 57 scenarios in total, 1 risk level (high), instruments: `render_url`, `interact_page`, `fetch_url`, `measure_styles`; no `manual` cases.
- Contract rules covered: 401 for no session, 403 for a wrong or missing guest token on guest routes, 404 for another organizer's meetup, 422 `VALIDATION_FAILED` naming the field, 400 `MALFORMED_REQUEST` for an undefined field, 409 `CONFLICT`, 503 `UNAVAILABLE` for a refused database.
