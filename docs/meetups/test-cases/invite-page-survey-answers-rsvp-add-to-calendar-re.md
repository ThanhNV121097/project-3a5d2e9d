# Test cases — Invite page: survey answers, RSVP, add to calendar: responses

Module: `meetups` · Story: `docs/meetups/stories/invite-page-survey-answers-rsvp-add-to-calendar-re.md` · SRS: `docs/meetups/SRS.md` (MTG-004, MTG-005, MTG-006, MTG-007, MTG-009 pt 2)

Risk: high. The page takes personal answers (contact, dietary text) from anonymous visitors, writes data, and decides who may change what. Every guest denial and every failure path named in the story has its own case.

Criteria covered: SC-1 to SC-36 of the story plan (each has at least one case whose `Traces:` line names it). Cases marked `Traces: contract (...)` come from the service contract (`docs/architecture/services.md` §2.5, §3.5) and are not story criteria.

## Fixtures and arrangements

The sample meetup `m-sat` from `code/frontend/src/data/meetups.json` is the fixture: code `sat-4k7x`, title "Saturday catch-up", organizer "Linh", description "First weekend with everyone back in town. Pick a time and a place and we lock it on Thursday night.", slots `2026-12-26T10:00:00+07:00`, `2026-12-26T15:00:00+07:00`, `2026-12-27T09:30:00+07:00`, `2026-12-27T16:00:00+07:00`, candidate venues `hem-24`, `san-thuong-chin`, `tra-nha-may`, people `Linh, Minh, Hạnh, Quân, Trang, Đức`.

Before each case the tester calls `set_db_state` to put `m-sat` into one of three states. Each state also removes any answer a previous case created (Khanh, Dana and the rate-limit names).

- **F1 polling**: status `polling`, `final_slot` and `venue` null. Responses: `r-sat-h` for Hạnh (free_slots `2026-12-26T15:00:00+07:00`, area `District 3`, budget `40-60`, favourite `Cold brew`, dietary `no peanuts`, edit token `T_HANH` stored hashed) and `r-sat-q` for Quân (free_slots `2026-12-27T09:30:00+07:00`, area `Anywhere`, budget `under-40`, dietary empty, edit token `T_QUAN` stored hashed). Minh and Trang have no response.
- **F2 locked**: F1 plus status `scheduled`, `final_slot` `2026-12-26T15:00:00+07:00`, `venue` `hem-24` (name `Hẻm 24`, area `District 3, HCMC`).
- **F3 settled**: F2 plus status `settled`.

The tokens `T_HANH`, `T_QUAN` and `T_K` (Khanh, created inside a case) are the values the tester sends as `X-Edit-Token`. "Device" means a fresh browser context: its local storage holds only the tokens that device was given.

Rate-limit cases restart the backend first so the in-memory counter starts at zero. The tester restarts the backend on request.

Each case that names a guest's device states which token that device holds. A device with no token is a fresh browser context.

## Automated coverage

Page cases use the instruments named in each `Check:` line. Visible copy is checked word for word where the story gives it.

---

## Survey form on the invite page (MTG-004)

**Scenario**: Signed-out visitor sees the invite header, steps and the complete survey form
**Given**: F1 (polling); a fresh device
**When**: the visitor opens `/join/sat-4k7x`
**Then**: The eyebrow reads "You are invited"; the line reads "Linh invited you to"; the `h1` is "Saturday catch-up"; the description is shown; the step pills "Answer", "Drinks", "Pay" are shown in that order, and the "Answer" pill is the filled one; the form shows the field labels "Your name" and "Email or phone (optional)", the hint "Leave one and your usual drink and free times are remembered at the next meetup.", the group label "When are you free?" with the hint "Tick every time you can make." and four time toggles (the four slots of `m-sat`, day and time in Vietnam time); "Which area suits you?" with the six chips District 1, District 3, District 7, Bình Thạnh, Phú Nhuận, Anywhere; "Budget per drink" with the four chips "≤ 40.000 ₫", "40.000 ₫ – 60.000 ₫", "60.000 ₫ – 90.000 ₫", "≥ 90.000 ₫"; the labels "What do you usually drink?" and "Allergies or things you avoid"; and the button "Send my answers".
Traces: SC-1 (MTG-004 AC-1)
Check: render_url

**Scenario**: Guest answers the survey on the page and sees the confirmation
**Given**: F1; a fresh device
**When**: the visitor types "Khanh" into "Your name", ticks the first time toggle (2026-12-26 10:00 Vietnam time), and presses "Send my answers"
**Then**: The confirmation shows "Thanks, Khanh"; the line "Your answers are saved. We tell you when the time is locked." shows; under "You are free" the first time is shown; the line "Only you can change your answers." shows; and the button "Change my answers" is shown. The form is no longer shown.
Traces: SC-2 (MTG-004 AC-2)
Check: interact_page

**Scenario**: Guest answer is stored by the survey write
**Given**: F1
**When**: `POST /v1/responses` is sent with body `{"meetup":"m-sat","name":"Khanh","free_slots":["2026-12-26T10:00:00+07:00"]}` and no token
**Then**: `201`; the body is the response record with `name` "Khanh", `meetup` "m-sat", `rsvp` "pending", `free_slots` holding `2026-12-26T10:00:00+07:00`, and an `edit_token` string of 43 base64url characters, returned once.
Traces: SC-2 (MTG-004 AC-2), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: Changing the answer shows the form filled with the saved values and replaces the answer
**Given**: F1, and Khanh's answer created by `POST /v1/responses` with `free_slots` `["2026-12-26T10:00:00+07:00"]`, `area` "District 1", `budget` "40-60", `favourite` "Cold brew", `dietary` "" (the device holds that token)
**When**: the visitor presses "Change my answers", checks the form, changes "Which area suits you?" to "Anywhere" and presses "Send my answers"
**Then**: Before the change, the form shows "Your name" = "Khanh", the first time toggle ticked, the chip "District 1" pressed, the chip "40.000 ₫ – 60.000 ₫" pressed and "What do you usually drink?" = "Cold brew". After the change the confirmation "Thanks, Khanh" shows, and after a reload "Change my answers" shows the chip "Anywhere" pressed (the saved change).
Traces: SC-3 (MTG-004 AC-3), SC-13 (MTG-005 AC-1, the device's own change as the visitor sees it)
Check: interact_page

**Scenario**: Saving again replaces the answer in place
**Given**: Khanh's answer as in the previous case (token `T_K` held)
**When**: `PUT /v1/meetups/m-sat/answers/Khanh` is sent with `X-Edit-Token: T_K` and body `{"free_slots":["2026-12-27T09:30:00+07:00"],"area":"Anywhere","budget":"","favourite":"","dietary":""}`
**Then**: `200`; the body is the response with `area` "Anywhere" and `free_slots` holding only `2026-12-27T09:30:00+07:00`; a following `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_K` returns Khanh's answer with those values and `total` 1.
Traces: SC-3 (MTG-004 AC-3), SC-13 (MTG-005 AC-1)
Check: fetch_url

**Scenario**: Empty name stores nothing and the browser asks for the name
**Given**: F1; a fresh device
**When**: the visitor leaves "Your name" empty, ticks a time and presses "Send my answers"
**Then**: The browser refuses to submit and shows its required-field message on "Your name"; no confirmation shows; and a following `GET /v1/meetups/m-sat` (or `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_QUAN`) shows no new response: a following `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_QUAN` returns `total` 1 (Quân's own answer only).
Traces: SC-4 (MTG-004 AC-4)
Check: interact_page

**Scenario**: Empty name is refused by the survey write with 422
**Given**: F1
**When**: `POST /v1/responses` is sent with body `{"meetup":"m-sat","name":"","free_slots":[]}`
**Then**: `422` `VALIDATION_FAILED`; `details` holds `{"field":"name","code":"REQUIRED"}`; nothing is stored.
Traces: SC-4 (MTG-004 AC-4), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: A 31-character name is refused with 422 naming `name`
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` of exactly 31 characters (the letter "K" repeated 31 times) and valid other fields
**Then**: `422` `VALIDATION_FAILED`; `details` holds `{"field":"name","code":"TOO_LONG"}`; nothing is stored.
Traces: SC-5 (MTG-004 AC-5)
Check: fetch_url

**Scenario**: A 30-character name is accepted at the limit
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` of exactly 30 characters (the letter "K" repeated 30 times) and valid other fields
**Then**: `201` and the stored `name` is the same 30 characters.
Traces: SC-5 (MTG-004 AC-5, boundary)
Check: fetch_url

**Scenario**: Over-long favourite and dietary are refused with 422 naming each field
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` "Khanh", `favourite` of 81 characters and `dietary` of 121 characters
**Then**: `422` `VALIDATION_FAILED`; `details` holds `{"field":"favourite","code":"TOO_LONG"}` and `{"field":"dietary","code":"TOO_LONG"}`; nothing is stored.
Traces: SC-5 (MTG-004 AC-5)
Check: fetch_url

**Scenario**: The contact field holds at most 80 characters on the page
**Given**: F1; a fresh device
**When**: the visitor types 81 characters into "Email or phone (optional)"
**Then**: The field's `maxlength` is 80 and its value holds exactly the first 80 characters typed.
Traces: SC-5 (MTG-004 AC-5)
Check: interact_page

**Scenario**: A refused write keeps what was typed on the page
**Given**: F1; a fresh device; the next write to the backend is arranged to answer `422` `VALIDATION_FAILED` with `details` `{"field":"favourite","code":"TOO_LONG"}`
**When**: the visitor types "Khanh" into "Your name", "Cold brew with extra oat milk" into "What do you usually drink?", ticks the first time and presses "Send my answers"
**Then**: The page shows a message that names the favourite field as too long; no confirmation shows; the name field still holds "Khanh", the drink field still holds "Cold brew with extra oat milk" and the first time toggle is still ticked.
Traces: SC-5 (MTG-004 AC-5), SC-12 (MTG-004 failure)
Check: interact_page

**Scenario**: A time that is not one of the meetup's slots is refused with 422 naming `free_slots`
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` "Khanh" and `free_slots` `["2026-12-26T12:00:00+07:00"]`
**Then**: `422` `VALIDATION_FAILED`; `details` holds an entry whose `field` is `free_slots[0]` and whose `code` is `NOT_IN_MEETUP`; nothing is stored.
Traces: SC-6 (MTG-004 AC-6)
Check: fetch_url

**Scenario**: An unknown area or budget is refused with 422 naming that field
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` "Khanh", `area` "Mars" and `budget` "100-200"
**Then**: `422` `VALIDATION_FAILED`; `details` holds `{"field":"area","code":"NOT_ALLOWED"}` and `{"field":"budget","code":"NOT_ALLOWED"}`; nothing is stored.
Traces: SC-6 (MTG-004 AC-6)
Check: fetch_url

**Scenario**: An unknown invite code shows the "does not work" state with no form
**Given**: no meetup has the code `nope`
**When**: the visitor opens `/join/nope`
**Then**: The `h1` is "This invite link does not work"; the text "Ask the organizer for a new one." shows; the button "Send my answers" and the step pills are not shown.
Traces: SC-7 (MTG-004 AC-7)
Check: render_url

**Scenario**: The invite lookup of an unknown code returns an empty list
**Given**: no meetup has the code `nope`
**When**: `GET /v1/meetups?code=nope` is sent with no session and no token
**Then**: `200` with `{"items":[]}` and no error.
Traces: SC-7 (MTG-004 AC-7), contract (GET /v1/meetups?code=)
Check: fetch_url

**Scenario**: A guest's name is stored once after two edits
**Given**: F1
**When**: `POST /v1/responses` creates "Khanh" (token `T_K` kept), then `PUT /v1/meetups/m-sat/answers/Khanh` with `X-Edit-Token: T_K` is sent twice with different `area` values
**Then**: Each `PUT` answers `200`; then `GET /v1/meetups?code=sat-4k7x` returns `people` containing "Khanh" exactly once and `people` holds 7 names (the six seed names and Khanh).
Traces: SC-8 (MTG-004 AC-8)
Check: fetch_url

**Scenario**: The 21st add request within an hour from one address is refused with 429
**Given**: F1; the backend restarted so the counter is zero; 20 `POST /v1/responses` requests sent from this address, each with a different new name ("Test01" to "Test20") and `201`
**When**: `PUT /v1/meetups/m-sat/answers/Test01` is sent with that name's token, then `POST /v1/responses` is sent with name "Test21"
**Then**: The `PUT` answers `200` and is not counted; the `POST` answers `429` `RATE_LIMITED` with a `Retry-After` header in seconds; nothing is stored for "Test21".
Traces: SC-9 (MTG-004 AC-9), contract (rate limits §2.7)
Check: fetch_url

**Scenario**: The page tells the guest to try again later when the add is rate limited
**Given**: F1; the backend restarted; 20 new-name `POST /v1/responses` requests sent from this address; a fresh device
**When**: the visitor types "Khanh" into "Your name", ticks the first time and presses "Send my answers"
**Then**: No confirmation shows; the page shows a message telling the guest to try again later (the text contains "later"); the typed name and the ticked time are kept.
Traces: SC-9 (MTG-004 AC-9)
Check: interact_page

**Scenario**: A survey write to a locked meetup is refused with 409
**Given**: F2
**When**: `POST /v1/responses` is sent with `name` "Khanh" and `free_slots` `["2026-12-26T10:00:00+07:00"]`
**Then**: `409` `CONFLICT`; `details` holds `{"code":"SURVEY_CLOSED"}`; nothing is stored.
Traces: SC-10 (MTG-004 AC-10), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: A survey submitted after the time is locked shows the locked panel
**Given**: F1; the visitor has opened `/join/sat-4k7x` and filled the form (name "Khanh", first time ticked); then `m-sat` is set to F2 by `set_db_state`
**When**: the visitor presses "Send my answers"
**Then**: The response is `409` and the page shows the locked panel with "It is on"; no confirmation "Thanks, Khanh" shows and no survey form shows.
Traces: SC-10 (MTG-004 AC-10)
Check: interact_page

**Scenario**: The step pills route to the drinks and pay pages
**Given**: F1; a fresh device on `/join/sat-4k7x`
**When**: the visitor presses "Drinks", then goes back and presses "Pay"
**Then**: After the first press the address is `/join/sat-4k7x/order`; after the second press the address is `/join/sat-4k7x/pay`.
Traces: SC-11 (MTG-004 AC-11)
Check: interact_page

**Scenario**: A failed save does not show the confirmation and keeps the form values
**Given**: F1; a fresh device; the next write to the backend is arranged to answer `500` `INTERNAL`
**When**: the visitor types "Khanh" into "Your name", ticks the first time, types "Cold brew" into "What do you usually drink?" and presses "Send my answers"
**Then**: The confirmation "Thanks, Khanh" does not show; the page shows a message that the answers were not saved; "Your name" still holds "Khanh", "What do you usually drink?" still holds "Cold brew" and the first time toggle is still ticked.
Traces: SC-12 (MTG-004 failure, upstream failure)
Check: interact_page

---

## Edit only your own answers (MTG-005)

**Scenario**: The device that answered changes its own answer with its token
**Given**: Khanh's answer created by `POST /v1/responses` (token `T_K`)
**When**: `PUT /v1/meetups/m-sat/answers/Khanh` is sent with `X-Edit-Token: T_K` and the answer fields
**Then**: `200` and the response shows the new values; the change is saved.
Traces: SC-13 (MTG-005 AC-1)
Check: fetch_url

**Scenario**: A refused change shows the form's values kept and a message on the page
**Given**: F1; Khanh's answer created on device 1 with `area` "District 1" (device 1 holds `T_K`); device 2 holds no token for Khanh; the next write is arranged to answer `403` `PERMISSION_DENIED`
**When**: device 2 opens `/join/sat-4k7x`, types "Khanh" into "Your name", ticks the first time and presses "Send my answers"
**Then**: No confirmation shows; the page shows a message that the answer could not be saved because this device cannot change it; the name field still holds "Khanh" and the first time toggle is still ticked.
Traces: SC-14 (MTG-005 AC-2)
Check: interact_page

**Scenario**: A change without the token or with a wrong token is refused with 403 and changes nothing
**Given**: Khanh's answer created with `area` "District 1" (token `T_K`)
**When**: `PUT /v1/meetups/m-sat/answers/Khanh` is sent first with no token and then with `X-Edit-Token` set to a different 43-character value, each with `area` "Anywhere"
**Then**: Both answer `403` `PERMISSION_DENIED` (never 401); a following `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_K` still shows `area` "District 1".
Traces: SC-14 (MTG-005 AC-2)
Check: fetch_url

**Scenario**: A new answer under a name taken from another device is refused with 409
**Given**: Khanh's answer created on device 1 (token `T_K`)
**When**: device 2 (no token) sends `POST /v1/responses` with name " khanh " and `free_slots` `["2026-12-26T10:00:00+07:00"]`
**Then**: `409` `CONFLICT`; `details` holds `{"code":"NAME_TAKEN"}`; nothing is stored.
Traces: SC-15 (MTG-005 AC-3), contract (POST /v1/responses)
Check: fetch_url

**Scenario**: The form tells the second device the name is taken
**Given**: Khanh's answer created on device 1 (token `T_K`); device 2 is a fresh browser context
**When**: device 2 opens `/join/sat-4k7x`, types " khanh " into "Your name", ticks the first time and presses "Send my answers"
**Then**: No confirmation shows; the page shows a message that someone with this name has already answered and that a different name should be used.
Traces: SC-15 (MTG-005 AC-3), SC-20 (MTG-005 conflict, the second device's view)
Check: interact_page

**Scenario**: A guest reading responses sees only their own answer
**Given**: F1 (Hạnh and Quân answered); Hạnh's device holds `T_HANH`
**When**: `GET /v1/responses?meetup=m-sat` is sent with `X-Edit-Token: T_HANH`
**Then**: `200`; `items` holds one response with `name` "Hạnh"; `total` is 1; Quân's response is not in the body.
Traces: SC-16 (MTG-005 AC-4)
Check: fetch_url

**Scenario**: A caller with no token and no session reads an empty list of responses
**Given**: F1 (two answers exist on a real meetup)
**When**: `GET /v1/responses?meetup=m-sat` is sent with no token and no session
**Then**: `200` with `items` empty and `total` 0.
Traces: SC-17 (MTG-005 AC-8)
Check: fetch_url

**Scenario**: The generic delete and generic update of a response are refused to a guest with 401
**Given**: F1; Hạnh's response id `r-sat-h`
**When**: `DELETE /v1/responses/r-sat-h` is sent with no token, then with `X-Edit-Token: T_HANH`; and `PUT /v1/responses/r-sat-h` is sent with `X-Edit-Token: T_HANH` and a changed `area`
**Then**: Each of the three requests answers `401` `UNAUTHENTICATED`; the response `r-sat-h` is unchanged and still returned by `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_HANH`.
Traces: SC-18 (MTG-005 AC-5, AC-7), contract (DATA-004 generic routes)
Check: fetch_url

**Scenario**: The guest answer path offers no delete
**Given**: F1
**When**: `DELETE /v1/meetups/m-sat/answers/Hạnh` is sent with `X-Edit-Token: T_HANH`
**Then**: The response is not `2xx`; a following `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_HANH` still returns Hạnh's answer, `total` 1.
Traces: SC-18 (MTG-005 AC-5)
Check: fetch_url

**Scenario**: A write carrying another name's token for `rsvp` is refused with 403
**Given**: F1; Quân's device holds `T_QUAN`; Hạnh's `rsvp` is `pending`
**When**: `PUT /v1/meetups/m-sat/rsvps/Hạnh` is sent with `X-Edit-Token: T_QUAN` and body `{"rsvp":"going"}`
**Then**: `403` `PERMISSION_DENIED`; Hạnh's `rsvp` stays `pending`.
Traces: SC-19 (MTG-005 AC-6)
Check: fetch_url

**Scenario**: Two devices claim the same free name: the first write wins and the second is refused
**Given**: F1 (the name "Khanh" is free)
**When**: device 1 sends `POST /v1/responses` with name "Khanh" and receives `201` with token `T_K1`; then device 2 sends `POST /v1/responses` with name "Khanh" and no token
**Then**: Device 2 receives `409` `CONFLICT` with `details` `{"code":"NAME_TAKEN"}`; `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_K1` shows Khanh's answer from device 1.
Traces: SC-20 (MTG-005 failure, conflict)
Check: fetch_url

**Scenario**: The guest who answers never sees another guest's dietary text in an answer read
**Given**: F1 (Hạnh's dietary is "no peanuts"); Khanh's answer created with `dietary` "shellfish" (token `T_K`)
**When**: `GET /v1/responses?meetup=m-sat` is sent with `X-Edit-Token: T_K`
**Then**: `200`; the body holds Khanh's response with its own `dietary` "shellfish"; the body does not contain "no peanuts" and holds no response named "Hạnh".
Traces: SC-21 (MTG-009 AC-3)
Check: fetch_url

**Scenario**: The confirmation shows only the viewer's own dietary text
**Given**: F1 (Hạnh's dietary is "no peanuts"); a fresh device
**When**: the visitor types "Khanh" into "Your name", ticks the first time, types "shellfish" into "Allergies or things you avoid" and presses "Send my answers"
**Then**: The confirmation "Thanks, Khanh" shows; the text "shellfish" is not shown on the confirmation, and the text "no peanuts" does not appear anywhere on the page.
Traces: SC-21 (MTG-009 AC-2)
Check: interact_page

**Scenario**: The locked page of a guest shows no other guest's dietary text
**Given**: F2; Khanh's device holds `T_K` (answered while polling)
**When**: the visitor opens `/join/sat-4k7x` on that device
**Then**: The locked panel shows and the text "no peanuts" does not appear anywhere on the page.
Traces: SC-21 (MTG-009 AC-2)
Check: interact_page

---

## Locked invite page and RSVP (MTG-006)

**Scenario**: The locked panel shows the time, venue, RSVP options and next-step buttons
**Given**: F2; Khanh's device holds `T_K`
**When**: the visitor opens `/join/sat-4k7x` (reloaded)
**Then**: The panel shows "It is on"; the time "15:00" large with "Sat" beneath; the venue "Hẻm 24" as a link to `/venues/hem-24` followed by its area "District 3, HCMC"; the question "Are you coming?" with the options "I am going" and "I cannot make it"; the buttons "Order my drinks" and "See my share"; and no survey form ("Send my answers") shows.
Traces: SC-22 (MTG-006 AC-1)
Check: interact_page

**Scenario**: Pressing "I am going" stores going and shows the option pressed
**Given**: F2; Khanh's device holds `T_K`
**When**: the visitor presses "I am going"
**Then**: The option "I am going" is shown pressed and "I cannot make it" is not; a following `GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_K` shows Khanh's `rsvp` as `going`.
Traces: SC-23 (MTG-006 AC-2)
Check: interact_page

**Scenario**: Pressing "I cannot make it" after going changes the RSVP to not-going
**Given**: F2; Khanh's device holds `T_K`; Khanh's `rsvp` is `going`
**When**: the visitor presses "I cannot make it"
**Then**: "I cannot make it" is shown pressed and "I am going" is not pressed; Khanh's `rsvp` is `not-going`; only one option is pressed at a time.
Traces: SC-24 (MTG-006 AC-3)
Check: interact_page

**Scenario**: A device the meetup does not know is asked who it is
**Given**: F2; a fresh device holding no token for `m-sat`
**When**: the visitor opens `/join/sat-4k7x`
**Then**: The page shows "Who are you?" and the selector "Choose your name"; the selector lists the people of `m-sat`: Linh, Minh, Hạnh, Quân, Trang, Đức.
Traces: SC-25 (MTG-006 AC-4)
Check: interact_page

**Scenario**: Choosing a name in the selector opens the locked panel for that name
**Given**: F2; a fresh device
**When**: the visitor opens the "Choose your name" selector and picks "Minh"
**Then**: "Who are you?" no longer shows; the locked panel shows "It is on", the time "15:00" and the two RSVP options.
Traces: SC-26 (MTG-006 AC-5)
Check: interact_page

**Scenario**: The order and share buttons route to the drinks and pay pages
**Given**: F2; Khanh's device holds `T_K`
**When**: the visitor presses "Order my drinks", goes back and presses "See my share"
**Then**: After the first press the address is `/join/sat-4k7x/order`; after the second press the address is `/join/sat-4k7x/pay`.
Traces: SC-27 (MTG-006 AC-7, AC-8)
Check: interact_page

**Scenario**: A second device pressing an RSVP for a name answered on the first is refused and told so
**Given**: F2; device 1 holds `T_HANH` for Hạnh; device 2 is a fresh device
**When**: device 2 picks "Hạnh" in the "Choose your name" selector and presses "I am going"
**Then**: The page says the name was answered on another device; the option "I am going" is not shown as pressed; Hạnh's `rsvp` stays `pending` (`GET /v1/responses?meetup=m-sat` with `X-Edit-Token: T_HANH` shows `pending`).
Traces: SC-28 (MTG-006 AC-9)
Check: interact_page

**Scenario**: An RSVP press for a name answered on another device is refused with 403
**Given**: F2; Hạnh's response has `rsvp` `pending`
**When**: `PUT /v1/meetups/m-sat/rsvps/Hạnh` is sent with no token and body `{"rsvp":"going"}`
**Then**: `403` `PERMISSION_DENIED`; Hạnh's `rsvp` stays `pending`.
Traces: SC-28 (MTG-006 AC-9), contract (PUT /v1/meetups/{id}/rsvps/{name})
Check: fetch_url

**Scenario**: A name with no answer gets a name-only response when it presses an RSVP option
**Given**: F1; Minh is on the people list with no response; the backend restarted so the counter is zero
**When**: `PUT /v1/meetups/m-sat/rsvps/Minh` is sent with no token and body `{"rsvp":"going"}`, and then `GET /v1/responses?meetup=m-sat` is sent with the token returned
**Then**: The `PUT` answers `201` with `name` "Minh", `rsvp` "going" and an `edit_token` string of 43 characters; the following read returns one response for Minh with `rsvp` "going", `free_slots` empty and `total` 1 for that token; the `PUT` counted as one add request.
Traces: SC-29 (MTG-006 AC-3, DATA-005 pt 2)
Check: fetch_url

**Scenario**: RSVP on a settled meetup is refused with 409 and the options are read-only
**Given**: F3; Hạnh's device holds `T_HANH`
**When**: `PUT /v1/meetups/m-sat/rsvps/Hạnh` is sent with `X-Edit-Token: T_HANH` and body `{"rsvp":"going"}`
**Then**: `409` `CONFLICT` with `details` `{"code":"MEETUP_SETTLED"}`; Hạnh's `rsvp` is unchanged.
Traces: SC-30 (MTG-006 failure, settled), contract (PUT /v1/meetups/{id}/rsvps/{name})
Check: fetch_url

**Scenario**: On a settled meetup the RSVP options are shown disabled
**Given**: F3; Hạnh's device holds `T_HANH`
**When**: the visitor opens `/join/sat-4k7x` on that device
**Then**: "I am going" and "I cannot make it" are both shown disabled; pressing either changes nothing.
Traces: SC-30 (MTG-006 failure, settled)
Check: interact_page

**Scenario**: A locked time is shown on the Vietnam clock as 15:00 on Saturday
**Given**: F2
**When**: the visitor opens `/join/sat-4k7x`
**Then**: The locked time reads "15:00" and the day name "Sat", for the instant `2026-12-26T15:00:00+07:00`, whatever the browser's zone.
Traces: SC-31 (MTG-006 AC-10)
Check: render_url

**Scenario**: The contract refuses an RSVP value outside the set
**Given**: F2; Minh has no response
**When**: `PUT /v1/meetups/m-sat/rsvps/Minh` is sent with body `{"rsvp":"pending"}`
**Then**: `422` `VALIDATION_FAILED`; `details` holds `{"field":"rsvp","code":"NOT_ALLOWED"}`; nothing is stored.
Traces: contract (PUT /v1/meetups/{id}/rsvps/{name})
Check: fetch_url

---

## Calendar buttons (MTG-007) and AFTER LAUNCH block (MTG-013 display)

**Scenario**: The locked panel shows both calendar buttons
**Given**: F2
**When**: the visitor opens `/join/sat-4k7x`
**Then**: The buttons "Download .ics" and "Google Calendar" are shown.
Traces: SC-32 (MTG-007 AC-1)
Check: render_url

**Scenario**: No calendar button shows while the meetup still collects answers
**Given**: F1
**When**: the visitor opens `/join/sat-4k7x`
**Then**: The text "Download .ics" and the text "Google Calendar" do not appear anywhere on the page.
Traces: SC-33 (MTG-007 AC-2)
Check: render_url

**Scenario**: "Download .ics" downloads an event with the meetup's title, venue and locked time
**Given**: F2
**When**: the visitor presses "Download .ics"
**Then**: A file named `sat-4k7x.ics` downloads; it contains `SUMMARY:Saturday catch-up`, `LOCATION:Hẻm 24`, and a start that denotes the instant 2026-12-26 15:00 +07:00 (`DTSTART:20261226T080000Z`, or `DTSTART;TZID=Asia/Ho_Chi_Minh:20261226T150000`).
Traces: SC-34 (MTG-007 AC-3)
Check: interact_page

**Scenario**: "Google Calendar" opens a new tab with the event prefilled
**Given**: F2
**When**: the visitor presses "Google Calendar"
**Then**: A new tab opens on a host `calendar.google.com` whose address carries the title "Saturday catch-up", the date 2026-12-26 with the 15:00 start, and the place "Hẻm 24"; no sign-in page opens.
Traces: SC-35 (MTG-007 AC-4, AC-5)
Check: interact_page

**Scenario**: Both calendar buttons work for a signed-out guest with no account
**Given**: F2; a fresh device with no token and no session
**When**: the visitor presses "Download .ics", then "Google Calendar"
**Then**: The download of `sat-4k7x.ics` starts and a Google Calendar tab opens; the page shows no sign-in prompt at any point.
Traces: SC-35 (MTG-007 AC-5)
Check: interact_page

**Scenario**: The Google Calendar event-and-invites block is drawn as "Coming soon" and does nothing
**Given**: F2; a fresh device
**When**: the visitor presses the block shown as "Coming soon" in the place where the design draws the Google Calendar event-and-invites option
**Then**: The block shows the label "Coming soon" and its control is disabled; pressing it sends no request to any Google host and the page does not change.
Traces: SC-36 (MTG-004 pt 3, AfterLaunch)
Check: interact_page

---

## Contract cases for the public add and the guest endpoints

**Scenario**: A field the contract does not define is refused with 400 on the survey write
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` "Khanh" and a `contact` field "khanh@example.com"
**Then**: `400` `MALFORMED_REQUEST`; `details` holds `{"field":"contact","code":"UNKNOWN_FIELD"}`; nothing is stored.
Traces: contract (POST /v1/responses, §2.5)
Check: fetch_url

**Scenario**: The server-set `rsvp` in a survey write is ignored
**Given**: F1
**When**: `POST /v1/responses` is sent with `name` "Khanh" and `rsvp` "going"
**Then**: `201`; the body's `rsvp` is "pending".
Traces: contract (POST /v1/responses, §2.5 exception)
Check: fetch_url

**Scenario**: A survey write for an unknown meetup is refused with 422
**Given**: F1
**When**: `POST /v1/responses` is sent with `meetup` "nope", `name` "Khanh"
**Then**: `422` `VALIDATION_FAILED`; `details` holds `{"field":"meetup","code":"UNKNOWN_REFERENCE"}`.
Traces: contract (POST /v1/responses)
Check: fetch_url

**Scenario**: A survey write with a non-JSON content type is refused with 400
**Given**: F1
**When**: `POST /v1/responses` is sent with `Content-Type: text/plain` and a JSON body for "Khanh"
**Then**: `400` `MALFORMED_REQUEST`; nothing is stored.
Traces: contract (§2.1 Content type)
Check: fetch_url

**Scenario**: Answer edit after the lock is refused with 409
**Given**: F2; Hạnh's device holds `T_HANH`
**When**: `PUT /v1/meetups/m-sat/answers/Hạnh` is sent with `X-Edit-Token: T_HANH` and the answer fields
**Then**: `409` `CONFLICT` with `details` `{"code":"SURVEY_CLOSED"}`; Hạnh's answer is unchanged.
Traces: contract (PUT /v1/meetups/{id}/answers/{name}), SC-10 (MTG-004 AC-10)
Check: fetch_url

**Scenario**: An unknown query parameter on the responses read is refused with 422
**Given**: F1
**When**: `GET /v1/responses?meetup=m-sat&sort=-created_at` is sent with `X-Edit-Token: T_HANH`
**Then**: `422` `VALIDATION_FAILED` with `details` `{"field":"sort","code":"UNKNOWN_PARAMETER"}`.
Traces: contract (§2.5 query parameters)
Check: fetch_url

---

## Not checked here

- SC-20 says the first write wins when two devices claim a name at the same instant. No instrument sends two requests at the same instant; the case above checks the sequential form (first write stored, second refused), which is the rule the database enforces.
- SC-31 mentions a device set to UTC. No listed instrument sets the browser's time zone; the case checks the Vietnam rendering, which must not depend on the browser's zone.
- Open question 4 (a guest who cleared browser data cannot change an old answer) is not an acceptance criterion; no case is written for it.
- Open question 3 (the optional contact is kept on the device only) is not an acceptance criterion; the contract case for `contact` covers the server side.
- The organizer's results, the organizer RSVP list and the admin view of responses belong to the story "Survey results by time slot and lock time and venue" and to `data`.
- The order and pay pages behind the pills belong to the orders and billing stories; here only the route is checked.

## Ambiguities found in the story

- The venue is named "Hem 24" in the SRS examples and "Hẻm 24" in the seed (`venues.json`). These cases use the seed name. The SRS should use the same name.
- SC-6 says "naming `free_slots`"; the contract names the element `free_slots[0]`. These cases accept either form that starts with `free_slots`.
- SC-9 and SC-15 say "a message to try later" and "a different name" without the exact copy. These cases check for the meaning, not the words.

## Coverage check

| Criterion | Cases |
|---|---|
| SC-1 | Signed-out visitor sees the invite header, steps and survey form |
| SC-2 | Survey on the page; survey write stores the answer |
| SC-3 | Change my answers shows the form filled; saving again replaces the answer |
| SC-4 | Empty name on the page; empty name refused with 422 |
| SC-5 | 31-character name; 30-character boundary; favourite and dietary over-long; contact maxlength; refused write keeps typed values |
| SC-6 | Time not in slots; unknown area and budget |
| SC-7 | Unknown invite code on the page; empty lookup |
| SC-8 | Name stored once after two edits |
| SC-9 | 21st add refused; page message after the limit |
| SC-10 | Survey write to a locked meetup; page after lock |
| SC-11 | Drinks and Pay pills |
| SC-12 | Failed save keeps the form values |
| SC-13 | Change with the token |
| SC-14 | Change without or with a wrong token |
| SC-15 | Name taken from another device (API and page) |
| SC-16 | Guest reads only own answer |
| SC-17 | No token, no session reads an empty list |
| SC-18 | Generic delete and update refused; guest path has no delete |
| SC-19 | Another name's token refused for RSVP |
| SC-20 | First write wins, second refused |
| SC-21 | Dietary private on the API, the confirmation and the locked page |
| SC-22 | Locked panel content |
| SC-23 | I am going |
| SC-24 | I cannot make it |
| SC-25 | Who are you? selector |
| SC-26 | Choosing a name |
| SC-27 | Order and share buttons |
| SC-28 | Second device refused (page and API) |
| SC-29 | Name-only response on RSVP press |
| SC-30 | RSVP on a settled meetup (API and page) |
| SC-31 | Vietnam clock rendering |
| SC-32 | Both calendar buttons on the locked page |
| SC-33 | No calendar button while collecting |
| SC-34 | Download .ics content |
| SC-35 | Google Calendar tab; no sign-in |
| SC-36 | AfterLaunch block is inert and calls nothing |

Every criterion SC-1 to SC-36 appears above at least once. Each case has `Check:` naming an instrument (`fetch_url`, `render_url` or `interact_page`); none is `manual`.
