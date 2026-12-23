# Test cases — Create a meetup and invite link: meetups

Module: `meetups` · Story: `docs/meetups/stories/create-a-meetup-and-invite-link-meetups.md` · Requirements: MTG-001, MTG-002, MTG-003 (SRS §4.1)
Contract: `docs/architecture/services.md` §2.3 (error envelope), §2.5 (validation), §3.2 (`GET /v1/{collection}`, `GET /v1/{collection}/{id}`, generic write routes), §3.5 (`POST /v1/my-meetups`, `GET /v1/my-meetups`)

Risk: **medium-high**. This function writes the organizer's meetups and invite codes, and every later story reads what it creates. Permissions (organizer-only creation, another organizer's meetup hidden) and the stored Vietnam-clock times are covered at the API level; the form and the invite screen are covered in the browser.

## Conventions used below

- **Organizer A** is the seeded organizer (`ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD`, secrets supplied by the system). **Organizer B** is created through `POST /v1/accounts` with `email` = `organizer-b-{{unique}}@example.com`, password `Passw0rd-{{unique}}`, by the sign-up story's flow.
- Seeded records used: venues `hem-24` (name "Hem 24") and at least three more venues from `code/frontend/src/data/venues.json`, in the owner's order; sample meetup `m-sat` (code `sat-4k7x`) is readable by everyone and is excluded from list counts below.
- The business clock is set to `2026-12-23T09:00:00+07:00` for every case that depends on "today" (SC-2, SC-3, SC-11 past-time rule, SC-7).
- "Future" is judged with `bizclock.Now()`; times are sent with `+07:00`.
- Form cases run in the browser at 1440×790 unless stated.

## Cases

**Scenario**: Signed-in organizer sees the New meetup form with every drawn label
**Given**: Organizer A is signed in and the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A opens `/meetups/new`
**Then**: The page shows the eyebrow "New meetup", the title "Open a meetup", the lede "Name it, propose a few times and pick the places you like. You get one link for the whole group.", the fields "Name" and "What is it for?", the section headings "When could it work?" (lede "Add two or more. Your friends tick the ones they can make.") and "Where would you like to go?" (lede "Pick up to three. You choose the final one after the survey."), the button "Create the meetup", the preview heading "What your friends will see", and at 1280 px wide the panel "What happens next" with the lines "You get one invite link to send to the group.", "Friends tick the times they can make. No account." and "You lock the time and venue, then everyone orders."
Traces: SC-1 (MTG-001 AC-1)
Check: render_url

**Scenario**: The form starts with the two default time rows
**Given**: Organizer A is signed in and the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A opens `/meetups/new` and reads the Date and Time inputs of the proposed times
**Then**: Exactly two time rows exist: the first Date is `2026-12-26` and Time `15:00`; the second Date is `2026-12-27` and Time `10:00`
Traces: SC-2 (MTG-001 AC-2)
Check: interact_page

**Scenario**: The last remaining time row cannot be removed
**Given**: Organizer A is on `/meetups/new` with the two default time rows
**When**: A presses "Remove time" on the first row, then reads the remaining row's "Remove time" button
**Then**: After the first press one row is left, and that row's "Remove time" button is disabled
Traces: SC-3 (MTG-001 AC-3)
Check: interact_page

**Scenario**: "Add a time" adds rows up to ten
**Given**: Organizer A is on `/meetups/new` with two time rows
**When**: A presses "Add a time" eight times
**Then**: The form holds exactly ten time rows; a ninth and tenth row exist with empty Date and Time inputs
Traces: SC-3 (MTG-001 AC-3)
Check: interact_page

**Scenario**: A third venue chip is pressed and a fourth press does nothing
**Given**: Organizer A is on `/meetups/new` with no venue chip pressed; the seed holds at least four venues
**When**: A presses the first, second and third venue chips, then presses the fourth
**Then**: After the third press the third chip reads pressed (`aria-pressed="true"`); after the fourth press the fourth chip is not pressed and the first three remain pressed
Traces: SC-4 (MTG-001 AC-4)
Check: interact_page

**Scenario**: The venue in the address starts pressed and appears in the preview
**Given**: The seed holds venue `hem-24` named "Hem 24"
**When**: A opens `/meetups/new?venue=hem-24`
**Then**: The chip "Hem 24" reads pressed, and under the heading "Possible places" in the preview the text "Hem 24" is shown
Traces: SC-5 (MTG-001 AC-5)
Check: interact_page

**Scenario**: Typed name replaces the placeholder in the preview
**Given**: Organizer A is on `/meetups/new` and the preview shows "Your meetup's name"
**When**: A types "Friday drinks" into the "Name" field
**Then**: The preview shows "Friday drinks" and no longer shows "Your meetup's name"
Traces: SC-6 (MTG-001 AC-6)
Check: interact_page

**Scenario**: A valid create call stores a polling meetup with the organizer as its only person
**Given**: Organizer A is signed in; A's saved reminder channel is `email` (no channel set); the business clock reads `2026-12-23T09:00:00+07:00`; the seed holds venue `hem-24`
**When**: A sends `POST /v1/my-meetups` with body `{"title":"Friday drinks","description":"","slots":["2026-12-26T15:00:00+07:00","2026-12-27T10:00:00+07:00"],"candidate_venues":["hem-24"]}`, then `GET /v1/my-meetups?state=open`
**Then**: The create answers `201` with `Location: /v1/meetups/{id}` and a body with `status` "polling", `organizer` and `payer` equal to A's account name, `people` equal to `[A's account name]`, `slots` equal to `["2026-12-26T15:00:00+07:00","2026-12-27T10:00:00+07:00"]`, `candidate_venues` equal to `["hem-24"]`; the list contains that meetup with the same values
Traces: SC-7 (MTG-001 AC-7)
Check: fetch_url

**Scenario**: An empty Name is refused by the browser and nothing is created
**Given**: Organizer A is on `/meetups/new`; the Name field is empty; the page has made no request yet
**When**: A presses "Create the meetup"
**Then**: The browser stops the submit at the Name field (its validity message is shown, and the field reports `valueMissing`); no `POST /v1/my-meetups` request is sent, and the form still shows the two default time rows
Traces: SC-8 (MTG-001 AC-8)
Check: interact_page

**Scenario**: A 81-character name or a 301-character description is refused with 422 naming the field
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` with title of 81 "a" characters and valid slots, then with title "Friday drinks" and a description of 301 "a" characters
**Then**: Each request answers `422` with `error.code` `VALIDATION_FAILED`; the first names `details[].field` "title" with code `TOO_LONG`, the second names `details[].field` "description" with code `TOO_LONG`; `GET /v1/my-meetups?state=open` shows no new meetup
Traces: SC-9 (MTG-001 AC-9)
Check: fetch_url

**Scenario**: An 80-character name and a 300-character description are accepted
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` with title of 80 "a" characters, description of 300 "b" characters and valid slots
**Then**: The request answers `201`; the body's `title` is the 80-character string and its `description` is the 300-character string
Traces: SC-9 (MTG-001 AC-9 boundary)
Check: fetch_url

**Scenario**: A signed-out visitor opening the form is sent to sign-in
**Given**: No session cookie is present in the browser
**When**: The visitor opens `/meetups/new`
**Then**: The browser lands on the path `/sign-in` with the query `next=/meetups/new`
Traces: SC-10 (MTG-001 AC-10)
Check: interact_page

**Scenario**: Creating a meetup without an organizer session answers 401
**Given**: No session cookie is sent with the request
**When**: The client sends `POST /v1/my-meetups` with a valid body (title "Friday drinks", one future slot `2026-12-26T15:00:00+07:00`, `candidate_venues` `[]`)
**Then**: The response is `401` with `error.code` `UNAUTHENTICATED`; `GET /v1/my-meetups?state=open` as organizer A shows no meetup titled "Friday drinks" created by this call
Traces: SC-10 (MTG-001 AC-10; contract §3.5 Auth organizer)
Check: fetch_url

**Scenario**: Invalid times are refused with 422 naming the field and nothing is created
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` three times with title "Friday drinks": (1) slots `["2026-12-22T15:00:00+07:00"]`, (2) slots `["2026-12-26T15:00:00+07:00","2026-12-26T15:00:00+07:00"]`, (3) eleven distinct future slots; then `GET /v1/my-meetups?state=open`
**Then**: Request 1 answers `422` with detail field `slots[0]` code `IN_THE_PAST`; request 2 answers `422` with detail field `slots[1]` code `NOT_UNIQUE`; request 3 answers `422` with a detail naming `slots` code `TOO_MANY`; none of the three creates a meetup, so the list holds no meetup titled "Friday drinks"
Traces: SC-11 (MTG-001 failure: past, repeated, more than 10 times; contract §3.5 table)
Check: fetch_url

**Scenario**: Too many venues and an unknown venue are refused with 422 and nothing is created
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`; the seed holds at least four venues, and `no-such-venue` is not a venue id
**When**: A sends `POST /v1/my-meetups` with title "Friday drinks", valid slots and (1) `candidate_venues` of four existing venue ids, (2) `candidate_venues` `["no-such-venue"]`; then `GET /v1/my-meetups?state=open`
**Then**: Request 1 answers `422` with detail field `candidate_venues` code `TOO_MANY`; request 2 answers `422` with detail field `candidate_venues[0]` code `UNKNOWN_REFERENCE`; the list holds no meetup titled "Friday drinks"
Traces: SC-11 (MTG-001 failure: more than 3 venues, non-existent venue id; contract §3.5 table)
Check: fetch_url

**Scenario**: A failed create keeps the form filled and says the meetup could not be created
**Given**: Organizer A is on `/meetups/new`; A has typed "Friday drinks" in Name and typed the description "Bring a jacket"; the database is made unavailable with `set_db_available` (the service stays up)
**When**: A presses "Create the meetup"
**Then**: A message says the meetup could not be created; the Name field still reads "Friday drinks", the description still reads "Bring a jacket", and the two default time rows are still shown; the invite-link screen is not shown. After `set_db_available` restores the database, the same form can be submitted again
Traces: SC-12 (MTG-001 upstream failure; contract §2.3 `UNAVAILABLE` 503 for a refused database)
Check: interact_page

**Scenario**: The new meetup stores the organizer's saved reminder channel
**Given**: Organizer A is signed in; A's account row has `reminder_channel` set to `zalo` (arranged with `set_db_state`)
**When**: A sends `POST /v1/my-meetups` with title "Friday drinks", one future slot `2026-12-26T15:00:00+07:00` and `candidate_venues` `[]`
**Then**: The response is `201` and its body has `reminder_channel` `zalo` and `split_mode` `orders`; `GET /v1/my-meetups?state=open` shows the same two values for that meetup. Afterwards `set_db_state` restores A's `reminder_channel` to its original value
Traces: SC-13 (MTG-001 pt 5)
Check: fetch_url

**Scenario**: With no saved reminder channel the new meetup stores email
**Given**: Organizer B is signed in (account created for this case); B's account row has `reminder_channel` null (arranged with `set_db_state`)
**When**: B sends `POST /v1/my-meetups` with title "Quick coffee", one future slot `2026-12-26T15:00:00+07:00` and `candidate_venues` `[]`
**Then**: The response is `201` with `reminder_channel` `email` and `split_mode` `orders`
Traces: SC-13 (MTG-001 pt 5 default)
Check: fetch_url

**Scenario**: A meetup titled "Saturday catch-up" gets a code in the invite format
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` with title "Saturday catch-up", one future slot `2026-12-26T15:00:00+07:00` and `candidate_venues` `[]`
**Then**: The response `code` matches `^[a-z0-9-]{1,12}-[a-z0-9]{4}$`, has at most 20 characters, and begins with `saturdaycatc-` (the title's letters and digits cut to 12)
Traces: SC-14 (MTG-002 AC-1)
Check: fetch_url

**Scenario**: Two meetups never share an invite code
**Given**: Organizer A has created a meetup whose code is `saturdaycatc-` plus four characters, recorded from SC-14
**When**: A creates a second meetup with the same title "Saturday catch-up" and records its `code`
**Then**: The second `code` differs from the first, and both are readable by id with `GET /v1/meetups/{id}` as A. The collision retry and the unique constraint on `code` are not forced by this case (see the not-checked list)
Traces: SC-15 (MTG-002 AC-2)
Check: fetch_url

**Scenario**: A title of only symbols gets a code starting with meetup-
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` with title "☕☕", one future slot `2026-12-26T15:00:00+07:00` and `candidate_venues` `[]`
**Then**: The response is `201` and its `code` starts with `meetup-` followed by four characters from `[a-z0-9]`, and the code is at most 20 characters
Traces: SC-16 (MTG-002 failure)
Check: fetch_url

**Scenario**: The invite screen shows the link and its buttons after creation
**Given**: Organizer A is signed in on `/meetups/new` with the title "Saturday catch-up", the default two time rows and no venue chip pressed
**When**: A presses "Create the meetup"
**Then**: The screen shows the eyebrow "Ready", the title "Your invite link", the lede "Send it to the group chat. Friends open it on their phone, with no account.", the link text `/join/<code>` where `<code>` is the stored code, and the buttons "Copy link", "Open the meetup" and "Make another"
Traces: SC-17 (MTG-002 AC-3)
Check: interact_page

**Scenario**: Copy link puts the full invite address on the clipboard and reads Copied
**Given**: The invite screen of SC-17 is shown for code `<code>` on host `<host>`
**When**: A presses "Copy link" and reads the button text immediately, then reads it again after 2.5 seconds
**Then**: Immediately the button reads "Copied"; the clipboard holds `<host>/join/<code>`; after 2.5 seconds the button no longer reads "Copied" (it returns to "Copy link")
Traces: SC-18 (MTG-002 AC-4)
Check: interact_page

**Scenario**: A refused clipboard still shows Copied and keeps the link visible
**Given**: The invite screen of SC-17 is shown for code `<code>`; clipboard write access is denied for the page
**When**: A presses "Copy link"
**Then**: The button reads "Copied" and the text `/join/<code>` stays visible on the page
Traces: SC-19 (MTG-002 failure: clipboard denied)
Check: interact_page

**Scenario**: Open the meetup navigates to the meetup's route
**Given**: The invite screen of SC-17 is shown for a meetup with id `<id>` (from the create response)
**When**: A presses "Open the meetup"
**Then**: The browser path becomes `/meetups/<id>`
Traces: SC-20 (MTG-002 AC-5)
Check: interact_page

**Scenario**: Make another shows an empty form
**Given**: The invite screen of SC-17 is shown after creating "Saturday catch-up"
**When**: A presses "Make another"
**Then**: The form at `/meetups/new` is shown with the Name field empty, the description empty, and the two default time rows; no venue chip is pressed
Traces: SC-21 (MTG-002 AC-6)
Check: interact_page

**Scenario**: An edit that sends code leaves the stored code unchanged
**Given**: A meetup of organizer A exists with id `<id>` and stored `code` `<code>`; the requester holds the admin session (the generic `PUT` route is an admin route; organizers have none for meetups)
**When**: The admin sends `PUT /v1/meetups/<id>` with body `{"title":"Saturday catch-up","code":"changed-0000"}`, then `GET /v1/meetups/<id>` as the admin
**Then**: The `PUT` answers `422` with `error.code` `VALIDATION_FAILED` and detail field `code` code `NOT_ALLOWED` (the field is readonly on the schema); the subsequent read returns `code` equal to `<code>`, unchanged
Traces: SC-22 (MTG-002 AC-7; contract §2.5 readonly field rule, §3.2 generic write)
Check: fetch_url

**Scenario**: The organizer's list holds only the organizer's own meetups
**Given**: Organizer A has 2 open meetups "Friday drinks" and "Team lunch"; Organizer B has 1 open meetup "Quick coffee" (all created through `POST /v1/my-meetups` for the case)
**When**: A sends `GET /v1/my-meetups?state=open` and `GET /v1/meetups`; B sends `GET /v1/my-meetups?state=open`
**Then**: A's `GET /v1/my-meetups` lists exactly 2 items, both titled "Friday drinks" or "Team lunch", none titled "Quick coffee"; A's `GET /v1/meetups` contains A's two meetups and none of B's ("Quick coffee" absent), the seeded sample meetups aside; B's list holds only "Quick coffee"
Traces: SC-23 (MTG-003 AC-1, AC-12; DATA-002 AC-15)
Check: fetch_url

**Scenario**: The My meetups page shows the drawn headings, lede and buttons
**Given**: Organizer A is signed in and has at least one open meetup
**When**: A opens `/meetups`
**Then**: The page shows the eyebrow "Your meetups", the title "What is coming up", the lede "Every meetup you organize and the ones you took part in, with the step each one is on.", the heading "Drinks groups order most", and the primary button "New meetup"
Traces: SC-24 (MTG-003 pt 1)
Check: render_url

**Scenario**: Open meetups are listed soonest first, settled ones left out of the cards
**Given**: Organizer A has three open meetups: "Late" with `final_slot` `2026-12-30T15:00:00+07:00`, "Early" with slots `["2026-12-26T10:00:00+07:00"]` and no `final_slot`, "Mid" with slots `["2026-12-28T09:00:00+07:00"]` and no `final_slot`; and one settled meetup "Old" (arranged with `set_db_state`, status `settled`)
**When**: A opens `/meetups`
**Then**: The cards appear in the order "Early" (12-26 10:00), "Mid" (12-28 09:00), "Late" (12-30 15:00); "Old" is not in the card list
Traces: SC-25 (MTG-003 pt 2)
Check: render_url

**Scenario**: The open list is sorted by the locked time, else the first proposed time, through the API
**Given**: The three meetups of SC-25 exist for organizer A
**When**: A sends `GET /v1/my-meetups?state=open`
**Then**: The `items` order is "Early", "Mid", "Late"; each item carries `answered_count` and `people_count`; "Old" is absent
Traces: SC-25 (MTG-003 pt 2; contract §3.5 `GET /v1/my-meetups`)
Check: fetch_url

**Scenario**: A scheduled meetup's card shows the Time and venue step filled and Survey ticked
**Given**: Organizer A has one meetup "Friday drinks" in status `scheduled` with `final_slot` `2026-12-26T15:00:00+07:00` and `venue` `hem-24` (arranged with `set_db_state`)
**When**: A opens `/meetups`
**Then**: The card's four steps read "Survey", "Time and venue", "Drinks", "Settle up" (render_url text); the step labelled "Time and venue" has a filled background (computed background-color not transparent) and the steps labelled "Drinks" and "Settle up" have none; the step labelled "Survey" is ticked (its check mark is shown)
Traces: SC-26 (MTG-003 AC-2)
Check: measure_styles (selector: the card's step elements, named by their labels)

**Scenario**: A card shows the answered count, the progress bar and its fill
**Given**: Organizer A has one open meetup "Friday drinks" with 5 people (A plus four names) and 3 survey answers from guests (created through `POST /v1/responses` for the case)
**When**: A opens `/meetups`
**Then**: The card shows the text "3 / 5" and "answered the survey"; the progress bar of the card has an inner fill whose computed width is 60% of the bar's width
Traces: SC-27 (MTG-003 AC-3)
Check: render_url

**Scenario**: A card without a locked time shows Time not locked yet
**Given**: Organizer A has one open meetup "Friday drinks" in status `polling` with no `final_slot`
**When**: A opens `/meetups`
**Then**: The card shows the text "Time not locked yet" and does not show a time of day
Traces: SC-28 (MTG-003 AC-4)
Check: render_url

**Scenario**: A locked time shows as 15:00 on the Vietnam clock
**Given**: Organizer A has one open meetup "Friday drinks" in status `scheduled` with `final_slot` `2026-12-26T15:00:00+07:00`
**When**: A opens `/meetups`
**Then**: The card shows "15:00" for that meetup; `GET /v1/my-meetups?state=open` returns `final_slot` as `2026-12-26T15:00:00+07:00`. The device zone of the browser cannot be changed by this instrument, so the "whatever the device zone" part is covered by the stored offset only
Traces: SC-29 (MTG-003 AC-5)
Check: render_url

**Scenario**: With no open meetup the Nothing in progress panel shows
**Given**: Organizer A is signed in and has one settled meetup and no open meetup (arranged with `set_db_state`)
**When**: A opens `/meetups`
**Then**: The panel "Nothing in progress" shows with the text "Start a meetup and send the link to the group." and a button "Start a meetup"
Traces: SC-30 (MTG-003 AC-6)
Check: render_url

**Scenario**: One settled meetup appears in the History table
**Given**: Organizer A has one settled meetup "Friday drinks" with `final_slot` `2026-12-26T15:00:00+07:00`, venue `hem-24`, and one open meetup (arranged with `set_db_state`)
**When**: A opens `/meetups`
**Then**: The page shows the eyebrow "History", the title "Past meetups", and a table whose column headers read "Date", "Meetup", "Venue", "People", "Bill", "Status"; one row shows "Friday drinks" and "Hem 24"
Traces: SC-31 (MTG-003 AC-7)
Check: render_url

**Scenario**: The History section is hidden when no meetup is settled
**Given**: Organizer A has one open meetup and no settled meetup
**When**: A opens `/meetups`
**Then**: The text "History" and "Past meetups" do not appear on the page; the open meetup's card is shown
Traces: SC-32 (MTG-003 AC-8)
Check: render_url

**Scenario**: A settled meetup with every non-payer share ticked shows All paid
**Given**: Organizer A has one settled meetup "Friday drinks" whose `paid` list holds every person except the payer (arranged with `set_db_state`)
**When**: A opens `/meetups`
**Then**: The history row for "Friday drinks" shows the Status "All paid"
Traces: SC-33 (MTG-003 AC-13; the "All paid" rule itself belongs to billing and is only read here)
Check: render_url

**Scenario**: A card's Open button navigates to the meetup's route
**Given**: Organizer A has one open meetup with id `<id>` shown as a card
**When**: A presses the card's "Open" button
**Then**: The browser path becomes `/meetups/<id>`
Traces: SC-34 (MTG-003 AC-11)
Check: interact_page

**Scenario**: Another organizer's meetup id shows the not-found state
**Given**: Organizer B has a meetup with id `<B-id>` (not a sample); Organizer A is signed in
**When**: A opens `/meetups/<B-id>`
**Then**: The page shows "We could not find this meetup" and a button "Back to my meetups"; the meetup's title is not shown
Traces: SC-35 (MTG-003 AC-9)
Check: render_url

**Scenario**: Organizer A's session gets 404 for another organizer's meetup without the invite code
**Given**: Organizer B has a meetup with id `<B-id>` and code `<B-code>`; Organizer A's session is active
**When**: A sends `GET /v1/meetups/<B-id>`
**Then**: The response is `404` with `error.code` `NOT_FOUND`; the body holds no meetup fields
Traces: SC-36 (MTG-003 AC-10; DATA-003 pt 4)
Check: fetch_url

**Scenario**: The invite code gives only public fields, and a wrong code is 404
**Given**: Organizer B has a meetup with id `<B-id>` and code `<B-code>` (not a sample); Organizer A's session is active
**When**: A sends `GET /v1/meetups/<B-id>?code=<B-code>`, then `GET /v1/meetups/<B-id>?code=wrong-0000`
**Then**: The first answers `200` with the public fields `id`, `code`, `title`, `description`, `organizer`, `payer`, `status`, `slots`, `final_slot`, `venue`, `candidate_venues`, `people`, `updated_at`, and the body has no `bill_total`, `paid` or `reminder_channel` key; the second answers `404` with `error.code` `NOT_FOUND`
Traces: SC-36 (MTG-003 AC-10; DATA-003 AC-6, AC-7)
Check: fetch_url

**Scenario**: A signed-out visitor opening My meetups is sent to sign-in
**Given**: No session cookie is present in the browser
**When**: The visitor opens `/meetups`
**Then**: The browser lands on the path `/sign-in` with the query `next=/meetups`
Traces: SC-37 (MTG-003 failure: not permitted)
Check: interact_page

**Scenario**: An id that does not exist shows the same not-found state
**Given**: Organizer A is signed in; the id `m-does-not-exist` is not a meetup
**When**: A opens `/meetups/m-does-not-exist`
**Then**: The page shows "We could not find this meetup" and "Back to my meetups", the same as for another organizer's meetup in SC-35
Traces: SC-37 (MTG-003 failure: not found)
Check: render_url

**Scenario**: A new organizer with no meetups sees the empty panel and no history
**Given**: Organizer B has been created for this case and has no meetups
**When**: B opens `/meetups`
**Then**: The panel "Nothing in progress" shows with the text "Start a meetup and send the link to the group." and the button "Start a meetup"; the text "History" does not appear on the page
Traces: SC-38 (MTG-003 failure: empty)
Check: render_url

**Scenario**: A create body with a field the contract does not define is refused with 400
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` with a valid body plus `"status":"scheduled"`, then again with `"reminder_channel":"zalo"`, and once more with `"code":"mine-0000"`
**Then**: Each request answers `400` with `error.code` `MALFORMED_REQUEST` and detail code `UNKNOWN_FIELD` naming the field; no meetup is created by any of the three
Traces: contract (POST /v1/my-meetups; §2.5 unknown field rule)
Check: fetch_url

**Scenario**: A create body with the wrong content type is refused with 400
**Given**: Organizer A is signed in
**When**: A sends `POST /v1/my-meetups` with `Content-Type: text/plain` and the valid JSON body of SC-7
**Then**: The response is `400` with `error.code` `MALFORMED_REQUEST`; no meetup is created
Traces: contract (POST /v1/my-meetups; §2.1 content type)
Check: fetch_url

**Scenario**: A create with an empty or blank title is refused with 422 naming the title
**Given**: Organizer A is signed in; the business clock reads `2026-12-23T09:00:00+07:00`
**When**: A sends `POST /v1/my-meetups` with `title` "" and then with `title` "   " (spaces only), each with a valid slot
**Then**: Each answers `422` with `error.code` `VALIDATION_FAILED` and detail field `title` code `REQUIRED`; no meetup is created
Traces: contract (POST /v1/my-meetups table row `title` 1–80; §2.5 trimmed length)
Check: fetch_url

**Scenario**: An organizer cannot use the admin's generic create route
**Given**: Organizer A is signed in
**When**: A sends `POST /v1/meetups` with a valid meetup body
**Then**: The response is `403` with `error.code` `PERMISSION_DENIED`; no meetup is created
Traces: contract (POST /v1/my-meetups note: `POST /v1/meetups` answers an organizer 403; §3.2 auth admin)
Check: fetch_url

**Scenario**: The open list rejects a missing or unknown state
**Given**: Organizer A is signed in
**When**: A sends `GET /v1/my-meetups` with no `state`, then `GET /v1/my-meetups?state=closed`, then `GET /v1/my-meetups?state=open&page=0`
**Then**: Each answers `422` with `error.code` `VALIDATION_FAILED`; the first two name `state`, the third names `page`
Traces: contract (GET /v1/my-meetups table; §2.4 page rule)
Check: fetch_url

**Scenario**: The settled list is newest first
**Given**: Organizer A has two settled meetups: "Old" with `final_slot` `2026-11-20T15:00:00+07:00` and "New" with `final_slot` `2026-12-10T15:00:00+07:00` (arranged with `set_db_state`, each with a venue)
**When**: A sends `GET /v1/my-meetups?state=settled`
**Then**: The `items` order is "New" then "Old"; no open meetup appears in the list
Traces: contract (GET /v1/my-meetups `state=settled`; MTG-003 pt 4)
Check: fetch_url

**Scenario**: The organizer's list answers 401 without a session
**Given**: No session cookie is sent
**When**: The client sends `GET /v1/my-meetups?state=open`
**Then**: The response is `401` with `error.code` `UNAUTHENTICATED`
Traces: contract (GET /v1/my-meetups table: UNAUTHENTICATED 401)
Check: fetch_url

## Not checked here

- **Collision retry and unique constraint on `code` (SC-15, the retry half).** The suffix is four random characters from the server's random source; no tool can force a collision without a seam in the code. The case above checks distinct codes; the retry loop and the unique index are a manual code-review check. `Check: manual` — the reviewer reads `CreateMeetup`'s retry loop and the `meetups.code` unique index in the migration.
- **Clipboard denial in a real browser (SC-19)** is written as `interact_page`; if the instrument cannot deny clipboard access, the case is reported UNVERIFIED with that reason.
- **Detail page content of `/meetups/:id`** (locking time and venue, survey results) belongs to story "Survey results by time slot and lock time and venue"; the not-found state here is read only.
- **The invite page `/join/:code`** and survey answers belong to story "Invite page ... responses"; `GET /v1/meetups?code=` is read here only where SC-36 and the API cases need it.
- **Venues and seed data** belong to "Site data from the database"; the venue ids used above (`hem-24` and three more) are taken from that seed.
- **Sign-in and the redirect mechanics** belong to "Organizer sign-up and sign-in"; SC-10 and the My meetups sign-out case read the redirect only.
- **"All paid" ticking logic (SC-33)** belongs to billing; this story reads the stored status.
- **AFTER LAUNCH:** the Google Calendar event and the email/Zalo reminders are not built and are not tested here (MTG-012 pt 2, MTG-013).

## Coverage (SC-n → cases)

| Criterion | Cases |
|---|---|
| SC-1 | Signed-in organizer sees the New meetup form with every drawn label |
| SC-2 | The form starts with the two default time rows |
| SC-3 | The last remaining time row cannot be removed; "Add a time" adds rows up to ten |
| SC-4 | A third venue chip is pressed and a fourth press does nothing |
| SC-5 | The venue in the address starts pressed and appears in the preview |
| SC-6 | Typed name replaces the placeholder in the preview |
| SC-7 | A valid create call stores a polling meetup with the organizer as its only person |
| SC-8 | An empty Name is refused by the browser and nothing is created |
| SC-9 | 81-character name / 301-character description refused; 80 / 300 accepted |
| SC-10 | Signed-out visitor sent to sign-in; create without session answers 401 |
| SC-11 | Invalid times; too many or unknown venues refused, nothing created |
| SC-12 | A failed create keeps the form filled and says the meetup could not be created |
| SC-13 | Saved reminder channel stored; email by default; split mode orders |
| SC-14 | Code matches the invite format |
| SC-15 | Two meetups never share a code (retry half: not checked here) |
| SC-16 | Symbol-only title gets a code starting `meetup-` |
| SC-17 | Invite screen shows eyebrow, title, lede, link and buttons |
| SC-18 | Copy link puts the address on the clipboard and reads Copied for about two seconds |
| SC-19 | Refused clipboard still reads Copied and keeps the link visible |
| SC-20 | Open the meetup navigates to `/meetups/<id>` |
| SC-21 | Make another shows an empty form |
| SC-22 | An edit that sends `code` is refused and the stored code is unchanged |
| SC-23 | Organizer A sees only A's meetups in both lists |
| SC-24 | My meetups page headings, lede, drink tiles and New meetup button |
| SC-25 | Open meetups soonest first; settled ones not in the cards |
| SC-26 | Scheduled card shows Time and venue filled and Survey ticked |
| SC-27 | Card shows `3 / 5`, "answered the survey" and a 60% bar |
| SC-28 | Card without locked time shows "Time not locked yet" |
| SC-29 | Locked time shows as 15:00 on the Vietnam clock |
| SC-30 | "Nothing in progress" panel with its text and "Start a meetup" |
| SC-31 | History table with the six columns and a settled row |
| SC-32 | No history section without a settled meetup |
| SC-33 | Settled meetup with all shares ticked shows "All paid" |
| SC-34 | Card's Open button navigates to `/meetups/<id>` |
| SC-35 | Another organizer's meetup id shows the not-found state |
| SC-36 | 404 without the code; public fields only with the code; wrong code 404 |
| SC-37 | Signed out redirected to sign-in; unknown id shows the same not-found state |
| SC-38 | No meetups at all: empty panel and no history |

Contract cases with no SC number: `POST /v1/my-meetups` unknown field → 400; wrong content type → 400; blank title → 422; `POST /v1/meetups` by an organizer → 403; `GET /v1/my-meetups` state and page validation → 422; settled list order; `GET /v1/my-meetups` 401.

## Summary

- Criteria SC-1 to SC-38: 38 of 38 covered, each with at least one case.
- Cases: 54. Every case is automated (fetch_url, render_url, interact_page or measure_styles); the SC-15 retry half is listed under Not checked here with its reason.
- Roles: organizer (allowed and denied: another organizer, visitor), admin (SC-22 generic route), visitor (signed out).
- Ambiguities in the requirements, reported not resolved: the drawn lede "Add two or more." conflicts with a one-time meetup being valid (SRS open question 6); the device-zone part of SC-29 cannot be varied by the instruments.
