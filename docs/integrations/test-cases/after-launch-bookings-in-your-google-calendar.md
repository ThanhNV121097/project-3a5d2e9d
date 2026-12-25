# Test cases — After launch: Bookings in your Google Calendar

Module: `integrations` · Story: `docs/integrations/stories/after-launch-bookings-in-your-google-calendar.md` · Revises: MTG-013 of `docs/meetups/SRS.md`

Risk: **high** — the feature creates a real calendar event, sends invitations to people's email addresses, and runs an OAuth state check that guards a signed-in organizer's account. Permissions (404, 401), validation (422, 400), the state rules (expiry, single use, account match) and the "nothing pretends success" rule are each checked at the API and on the page.

## Conventions used below

- **Organizer** = the signed-in owner of the meetup (session cookie from the organizer sign-in story). **Other organizer** = a second signed-in organizer who owns a different meetup. **No session** = a visitor with no cookie.
- **Meetup M1** (polling): owned by Organizer, invite code `sat-4k7x`, title "Saturday catch-up", description "Quiet table, we talk.", proposed times A = `2026-12-26T15:00:00+07:00` and B = `2026-12-27T10:00:00+07:00`, status `polling`, no `final_slot`, no venue, no Google event. Set up with `set_db_state` or the create and answer endpoints; put back what was removed.
- **Meetup M2** (scheduled): as M1 but status `scheduled`, `final_slot` = B, venue `hem-24` (seeded venue "Hem 24"), five people, no Google event. M2 is what the block appears on.
- **Google stub**: the backend runs with `GOOGLE_CLIENT_ID=test-client-id` and `GOOGLE_CLIENT_SECRET=test-client-secret` (test values, not the owner's keys) and its Google base URLs pointed at the stub. The stub answers the token exchange with access token `test-access-token-7731` for code `ok-code`, and the Calendar insert with id `evt-1` and link `https://calendar.google.com/event?eid=evt-1`. The stub records every request it receives; the tester reads that record with `fetch_url` at the stub's own address. A case whose `Then` reads the record is UNVERIFIED with that reason if the stub does not expose it.
- **Keys missing** = the backend runs with `GOOGLE_CLIENT_ID` or `GOOGLE_CLIENT_SECRET` empty.
- **Block** = the "Create the Google Calendar event" block on `/meetups/:id`, rendered with the id `calendar-event` so that a selector can name it.
- Times in expected results are Vietnam time (`+07:00`). Error bodies follow the contract envelope (`error.code`, `error.details[].field`).
- Where a `Then` says "the redirect" it means the HTTP `302` `Location` header of the callback.

## Automated and checked cases

### Block and availability

**Scenario**: Locked meetup with keys set shows the block with its text and button, and no "Coming soon" label
**Given**: Organizer is signed in, owns M2 (locked), the backend runs with both keys set, no Google event exists on M2
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: The page shows, inside the block `#calendar-event`, the title "Create the Google Calendar event", the text "Puts the meetup in your Google Calendar and emails an invite to every guest.", and the button "Create event and invite". The text "Coming soon" does not appear inside the block.
Traces: SC-1 (MTG-013 AC-1)
Check: render_url

**Scenario**: The block's button is drawn at full strength, not greyed out
**Given**: The same state as the previous case
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: `#calendar-event button` has computed opacity `1`, and its computed background colour is the accent token (`rgb(255, 90, 42)`), not a grey or a faded colour.
Traces: SC-1 (MTG-013 AC-1)
Check: measure_styles

**Scenario**: The block is not shown while the meetup is collecting answers
**Given**: Organizer is signed in and owns M1 (status `polling`)
**When**: Organizer opens `/meetups/<M1 id>`
**Then**: The page contains no element `#calendar-event`, and the text "Create the Google Calendar event" and "Create event and invite" do not appear.
Traces: SC-2 (MTG-013 AC-3)
Check: render_url

**Scenario**: Nothing else on the locked card or the reminders panel changes
**Given**: Organizer is signed in and owns M2 (locked), keys set
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: The reminders panel still shows the "Send a test reminder" button inside a block labelled "Coming soon", the "Add to my calendar" buttons are still shown, and the page shows no other text or label that the block did not already have before this story. The "Send a test reminder" button is not pressable (its wrapper is `AfterLaunch`).
Traces: SC-3 (MTG-013 AC-1)
Check: render_url

**Scenario**: With the Google client ID empty the block shows the button disabled and the "Not available yet" line
**Given**: Keys missing (run once with `GOOGLE_CLIENT_ID` empty and once with `GOOGLE_CLIENT_SECRET` empty); Organizer owns M2 (locked)
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: The block shows the text "Not available yet. The site owner has not connected Google Calendar." and the button "Create event and invite" is shown.
Traces: SC-4 (MTG-013 pt 2)
Check: render_url

**Scenario**: With a key missing the block's button is disabled and pressing it sends no request to Google
**Given**: Keys missing (`GOOGLE_CLIENT_SECRET` empty); Organizer owns M2 (locked); the Google stub has an empty request record
**When**: Organizer presses "Create event and invite" in the block
**Then**: The button reads as disabled (its disabled state is true) before and after the press, the browser does not leave `/meetups/<M2 id>`, and the Google stub's request record stays empty.
Traces: SC-4 (MTG-013 pt 2)
Check: interact_page

**Scenario**: The availability read answers `available` true, `created` false and no event link before the event exists
**Given**: Keys set; Organizer owns M2 (locked), no Google event on it
**When**: Organizer sends `GET /v1/meetups/<M2 id>/calendar-event`
**Then**: `200`, body with `available` = `true`, `created` = `false`, `event_url` = `""` (an empty string, never `null`: services/after-launch-bookings-in-your-google-calendar.md §2).
Traces: SC-5 (MTG-013 pt 2)
Check: fetch_url

**Scenario**: The availability read answers `available` false exactly when a key is empty
**Given**: Keys missing (`GOOGLE_CLIENT_ID` empty); Organizer owns M2 (locked)
**When**: Organizer sends `GET /v1/meetups/<M2 id>/calendar-event`
**Then**: `200`, body with `available` = `false` and `created` = `false`. The same request with both keys set answers `available` = `true` (the previous case).
Traces: SC-5 (MTG-013 pt 2)
Check: fetch_url

**Scenario**: The availability read answers `created` true and the event link after the event exists
**Given**: Keys set; M2 has the Google event `evt-1` recorded (its `google_event_url` is `https://calendar.google.com/event?eid=evt-1`) and two guests invited
**When**: Organizer sends `GET /v1/meetups/<M2 id>/calendar-event`
**Then**: `200`, body with `created` = `true`, `event_url` = `https://calendar.google.com/event?eid=evt-1`, `invited` = `2`, `available` = `true`.
Traces: SC-5 (MTG-013 pt 2)
Check: fetch_url

**Scenario**: Another organizer cannot read the availability of M2
**Given**: Other organizer is signed in and owns M1; M2 belongs to Organizer
**When**: Other organizer sends `GET /v1/meetups/<M2 id>/calendar-event`
**Then**: `404` with `error.code` = `NOT_FOUND`, and the body contains no `created`, `event_url` or `invited` field.
Traces: SC-6 (MTG-013 pt 2)
Check: fetch_url

**Scenario**: A visitor with no session cannot read the availability of M2
**Given**: No session cookie; M2 exists
**When**: A visitor with no session sends `GET /v1/meetups/<M2 id>/calendar-event`
**Then**: `401` with `error.code` = `UNAUTHENTICATED`.
Traces: SC-6 (MTG-013 pt 2)
Check: fetch_url

### Guest emails and start

**Scenario**: The block has the optional "Guest emails" field with its hint
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: The block shows a field labelled "Guest emails" and, beneath it, the hint "Separate with commas. People without an email can still use Add to my calendar.". The field is empty.
Traces: SC-7 (MTG-013 pt 1)
Check: render_url

**Scenario**: The "Guest emails" label is bound to its field and the field takes focus from the label
**Given**: The state of the previous case
**When**: Organizer presses the "Guest emails" label
**Then**: The focused element is the input labelled "Guest emails" (the field's id is the label's target), and the field can be typed in.
Traces: SC-7 (MTG-013 pt 1), SC-29 (MTG-013 AC-1 layout rule)
Check: interact_page

**Scenario**: Pressing the button with guest emails typed starts the Google flow and shows "Opening Google…"
**Given**: Keys set; Organizer owns M2 (locked), no Google event; the Google stub is reachable
**When**: Organizer types `ann@example.com, ben@example.com` into "Guest emails" and presses "Create event and invite"
**Then**: The request sent to `POST /v1/meetups/<M2 id>/calendar-event` carries both emails as `emails`. The button reads "Opening Google…" and is disabled while the browser moves on. The browser's address then becomes the consent address with the query parameters `client_id` = `test-client-id`, `scope` = `https://www.googleapis.com/auth/calendar.events` (only this scope), `redirect_uri` = `<APP_PUBLIC_URL>/api/v1/integrations/google/callback`, and a `state` value that is not empty.
Traces: SC-8 (MTG-013 pt 1)
Check: interact_page

**Scenario**: Each press of the button issues a new random state value
**Given**: Keys set; Organizer owns M2 (locked), no Google event; the rate limit has room
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` twice with a valid body (`{"emails": []}`)
**Then**: Both `2xx` responses lead to a consent address whose `state` parameter is not empty, and the two `state` values differ.
Traces: SC-8 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: An email that is not valid is refused with 422 naming `emails` and no redirect happens
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": ["ann@example.com", "not-an-email"]}`
**Then**: `422`, `error.code` = `VALIDATION_FAILED`, `error.details[0].field` = `emails`; the response has no `Location` header and no consent address; the Google stub's request record stays empty.
Traces: SC-9 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A duplicate email in any letter case is refused with 422 naming `emails`
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": ["Ann@example.com", "ann@EXAMPLE.com"]}`
**Then**: `422`, `error.code` = `VALIDATION_FAILED`, `error.details[0].field` = `emails`; nothing is stored and there is no redirect. (SC-9 says a duplicate is refused; SC-9 also says it is "counted once" — see the ambiguity note below.)
Traces: SC-9 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: Twenty distinct emails are accepted and twenty-one are refused
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` once with 20 distinct valid emails, and once with 21 distinct valid emails
**Then**: The 20-email request answers `2xx` with a consent address. The 21-email request answers `422`, `error.code` = `VALIDATION_FAILED`, `error.details[0].field` = `emails`, with no redirect.
Traces: SC-9 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: Typing an invalid email in the page keeps the organizer on the meetup page and starts no Google flow
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer types `not-an-email` into "Guest emails" and presses "Create event and invite"
**Then**: The browser's address stays `/meetups/<M2 id>`, the address does not contain `accounts.google.com`, the button is enabled again, and an error message is shown in the block next to the "Guest emails" field.
Traces: SC-9 (MTG-013 pt 1)
Check: interact_page

**Scenario**: With the emails field empty the flow still starts
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}`
**Then**: `2xx` with a consent address whose `state` is not empty.
Traces: SC-10 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: With the emails field empty the event is created with no guests
**Given**: The flow of the previous case is started and the consent is granted with code `ok-code` (the stub returns to the callback with the state of that flow)
**When**: The callback `GET /v1/integrations/google/callback?code=ok-code&state=<that state>` is requested as Organizer
**Then**: The stub's record holds one Calendar insert on the primary calendar whose body has no `attendees` (or an empty list), and the redirect is `/meetups/<M2 id>?calendar=created`.
Traces: SC-10 (MTG-013 pt 1), SC-17 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A meetup that is not locked refuses the start with 409 NOT_LOCKED_YET
**Given**: Keys set; Organizer owns M1 (status `polling`)
**When**: Organizer sends `POST /v1/meetups/<M1 id>/calendar-event` with `{"emails": []}`
**Then**: `409`, `error.code` = `CONFLICT`, `error.details[0].code` = `NOT_LOCKED_YET`; no consent address, no Google request.
Traces: SC-11 (MTG-013 AC-3)
Check: fetch_url

**Scenario**: Another organizer's start is refused as not found
**Given**: Other organizer is signed in and owns M1; M2 belongs to Organizer
**When**: Other organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}`
**Then**: `404` with `error.code` = `NOT_FOUND`; no consent address.
Traces: SC-12 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A visitor with no session cannot start the flow
**Given**: No session cookie; M2 exists
**When**: A visitor with no session sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}`
**Then**: `401` with `error.code` = `UNAUTHENTICATED`; no consent address.
Traces: SC-12 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: With a key missing the start answers 503 NOT_CONFIGURED and makes no Google request
**Given**: Keys missing (`GOOGLE_CLIENT_SECRET` empty); Organizer owns M2 (locked)
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}`
**Then**: `503` with `error.code` = `UNAVAILABLE` and `error.details[0].code` = `NOT_CONFIGURED`; no consent address; the Google stub's request record stays empty.
Traces: SC-12 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: The eleventh start within an hour is limited with 429
**Given**: Keys set; Organizer owns M2 (locked), no Google event; the organizer has made ten valid starts in the last hour
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}` for the eleventh time
**Then**: `429` with `error.code` = `RATE_LIMITED` and a `Retry-After` header in seconds.
Traces: SC-13 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A pending state older than ten minutes is refused on the callback
**Given**: Keys set; Organizer owns M2 (locked); the business's clock reads `2026-12-26T10:05:01+07:00` when the callback arrives, and the state was issued at `2026-12-26T09:55:00+07:00` (ten minutes and one second earlier)
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<that state>` is requested as Organizer
**Then**: The redirect is `/meetups?calendar=failed`; the Google stub's record holds no Calendar insert; `GET /v1/meetups/<M2 id>/calendar-event` answers `created` = `false`.
Traces: SC-14 (MTG-013 pt 1), SC-19 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A pending state up to ten minutes old is accepted on the callback
**Given**: Keys set; Organizer owns M2 (locked); the business's clock reads `2026-12-26T10:04:00+07:00` when the callback arrives, and the state was issued at `2026-12-26T09:55:00+07:00` (nine minutes earlier)
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<that state>` is requested as Organizer
**Then**: The redirect is `/meetups/<M2 id>?calendar=created` and the Google stub's record holds one Calendar insert.
Traces: SC-14 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A state is single-use: replaying it after success creates nothing more
**Given**: Keys set; the flow for M2 was completed once with state S and the event `evt-1` exists; the stub's record holds one insert
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S>` is requested again as Organizer
**Then**: The redirect is `/meetups?calendar=failed`; the stub's record still holds exactly one Calendar insert and no second token exchange is recorded for S.
Traces: SC-14 (MTG-013 pt 1), SC-19 (MTG-013 pt 1)
Check: fetch_url

### Callback and event

**Scenario**: A valid callback creates one event on the primary calendar and redirects to the created state
**Given**: Keys set; Organizer owns M2 (locked), no Google event; a valid unexpired state S was issued to Organizer for M2 with guests `ann@example.com` and `ben@example.com`
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S>` is requested as Organizer
**Then**: The stub records one token exchange for `ok-code` (with the client ID and secret) and one Calendar insert on calendar `primary`; the redirect is `/meetups/<M2 id>?calendar=created`; a following `GET /v1/meetups/<M2 id>/calendar-event` answers `created` = `true` and `event_url` = `https://calendar.google.com/event?eid=evt-1`.
Traces: SC-15 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: The created event's title, start, end, time zone, location and description match the meetup
**Given**: The state and callback of the previous case, with M2 title "Saturday catch-up", description "Quiet table, we talk.", final slot B = `2026-12-27T10:00:00+07:00`, venue "Hem 24" with its stored address
**When**: The stub's recorded Calendar insert is read
**Then**: `summary` = "Saturday catch-up"; `start.dateTime` = `2026-12-27T10:00:00+07:00` and `end.dateTime` = `2026-12-27T12:00:00+07:00`; `start.timeZone` and `end.timeZone` = `Asia/Ho_Chi_Minh`; `location` contains the venue name "Hem 24" and the venue's stored address; `description` contains "Quiet table, we talk." and `/join/sat-4k7x`.
Traces: SC-16 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: The event starts at the locked slot, not at the first proposed slot
**Given**: M1 has proposed times A = `2026-12-26T15:00:00+07:00` and B = `2026-12-27T10:00:00+07:00`; the organizer locked B on M1 (so M1 is now locked with `final_slot` B); keys set; a valid state for M1
**When**: The callback for that state is requested as the organizer
**Then**: The stub's recorded insert has `start.dateTime` = `2026-12-27T10:00:00+07:00`, not `2026-12-26T15:00:00+07:00`.
Traces: SC-16 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: Each typed email is an attendee and Google is asked to send the invitation
**Given**: The state of the valid callback case, with emails `ann@example.com` and `ben@example.com`
**When**: The stub's recorded Calendar insert is read
**Then**: `attendees` contains exactly `ann@example.com` and `ben@example.com`; the insert request carries `sendUpdates=all`; the event is created on the organizer's primary calendar, so the organizer is its owner (the stub's record names the token's account as creator).
Traces: SC-17 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: No Google token or client secret reaches the browser
**Given**: The valid callback case has run; keys set
**When**: The callback response and the consent address of that flow are read
**Then**: The callback's `302` headers (including `Location`) and body contain neither `test-access-token-7731` nor `test-client-secret`; the consent address (from the start response) contains neither value.
Traces: SC-18 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: An unknown state is refused and creates nothing
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=never-issued` is requested as Organizer
**Then**: The redirect is `/meetups?calendar=failed`; the stub's record holds no Calendar insert; `created` = `false` on the calendar-event read.
Traces: SC-19 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A valid state used with another organizer's session creates nothing
**Given**: Keys set; a valid unexpired state S was issued to Organizer for M2; Other organizer is signed in
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S>` is requested as Other organizer
**Then**: The stub's record holds no Calendar insert; M2 still has no Google event (`created` = `false` when Organizer reads it); the redirect is not `/meetups/<M2 id>?calendar=created`.
Traces: SC-19 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: Denying access on Google redirects to "denied", creates nothing and deletes the pending state
**Given**: Keys set; a valid unexpired state S was issued to Organizer for M2; the stub returns `error=access_denied` for it
**When**: `GET /v1/integrations/google/callback?error=access_denied&state=<S>` is requested as Organizer, and then the same state S is requested again
**Then**: The first redirect is `/meetups/<M2 id>?calendar=denied`; the stub's record holds no token exchange and no Calendar insert; the second request's redirect is `/meetups?calendar=failed`, showing the pending state was deleted.
Traces: SC-20 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: Google refusing the Calendar insert redirects to "failed" and stores nothing
**Given**: Keys set; a valid state S for M2; the stub answers the Calendar insert with `403` (Calendar API not enabled)
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S>` is requested as Organizer
**Then**: The redirect is `/meetups/<M2 id>?calendar=failed`; `GET /v1/meetups/<M2 id>/calendar-event` answers `created` = `false` and `event_url` = `""` (an empty string, never `null`).
Traces: SC-21 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A rejected token exchange (bad client) redirects to "failed" and stores nothing
**Given**: Keys set; a valid state S for M2; the stub answers the token exchange with `400` `invalid_client`
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S>` is requested as Organizer
**Then**: The redirect is `/meetups/<M2 id>?calendar=failed`; no Calendar insert is recorded; `created` = `false` on the calendar-event read.
Traces: SC-21 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: Google taking longer than ten seconds redirects to "failed" and stores nothing
**Given**: Keys set; a valid state S for M2; the stub holds the Calendar insert for 11 seconds
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S>` is requested as Organizer
**Then**: The redirect is `/meetups/<M2 id>?calendar=failed`; `created` = `false` on the calendar-event read afterwards.
Traces: SC-21 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A second callback for the same meetup after the event exists creates nothing and redirects to "created"
**Given**: Keys set; Organizer owns M2 (locked), no Google event; two valid states S1 and S2 were issued to Organizer for M2 (both starts happened before any callback)
**When**: `GET /v1/integrations/google/callback?code=ok-code&state=<S1>` is requested, then `GET /v1/integrations/google/callback?code=ok-code&state=<S2>` is requested, both as Organizer
**Then**: The first redirect is `/meetups/<M2 id>?calendar=created`; the second redirect is `/meetups/<M2 id>?calendar=created`; the stub's record holds exactly one Calendar insert and the second callback makes no call to Google.
Traces: SC-22 (MTG-013 pt 1)
Check: fetch_url

### After return

**Scenario**: After the created redirect the block shows "Event created", the link and the guest count, and no button
**Given**: M2 has the Google event `evt-1` with two guests invited
**When**: Organizer opens `/meetups/<M2 id>?calendar=created`
**Then**: The block shows "Event created", a link "Open in Google Calendar", the text "2 guests invited", and the button "Create event and invite" is not shown.
Traces: SC-23 (MTG-013 pt 1)
Check: render_url

**Scenario**: The "Open in Google Calendar" link opens the event in a new tab without a referrer
**Given**: The state of the previous case
**When**: Organizer inspects the link "Open in Google Calendar" in the block
**Then**: Its `href` is `https://calendar.google.com/event?eid=evt-1`, its `target` is `_blank` and its `rel` contains `noreferrer`.
Traces: SC-23 (MTG-013 pt 1)
Check: interact_page

**Scenario**: Starting again after the event exists answers 409 ALREADY_CREATED
**Given**: Keys set; M2 has the Google event `evt-1`
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}`
**Then**: `409`, `error.code` = `CONFLICT`, `error.details[0].code` = `ALREADY_CREATED`; no consent address; the Google stub's record holds no new request.
Traces: SC-24 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: A page still showing the button switches to the created state when the press is refused as already created
**Given**: Keys set; Organizer has M2 open with the button "Create event and invite" showing; the event `evt-1` was recorded on M2 after the page loaded (set with `set_db_state`)
**When**: Organizer presses "Create event and invite"
**Then**: The server answers 409 `ALREADY_CREATED`, and the block then shows "Event created" and the link "Open in Google Calendar"; the button is gone.
Traces: SC-24 (MTG-013 pt 1)
Check: interact_page

**Scenario**: After a denied return the block explains nothing was created and the button is available again
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer opens `/meetups/<M2 id>?calendar=denied`
**Then**: The block shows "Google Calendar was not connected. Nothing was created." and the button "Create event and invite" is enabled.
Traces: SC-25 (MTG-013 pt 1)
Check: render_url

**Scenario**: After a failed return the block shows the error in the error style and the button is available again
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer opens `/meetups/<M2 id>?calendar=failed`
**Then**: The block shows "We could not create the event. Try again in a moment." in the error style: its computed text colour is the `text-danger` token's value; the button "Create event and invite" is enabled.
Traces: SC-25 (MTG-013 pt 1)
Check: measure_styles

**Scenario**: The calendar query parameter is removed from the address once it is read
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer opens `/meetups/<M2 id>?calendar=denied`
**Then**: The message "Google Calendar was not connected. Nothing was created." is shown, and the browser's address no longer contains `calendar=`; it reads `/meetups/<M2 id>`.
Traces: SC-25 (MTG-013 pt 1)
Check: interact_page

**Scenario**: The event time is the Vietnam clock even when the backend host runs on UTC
**Given**: The backend runs with its host zone set to UTC; keys set; a valid state for M2 with final slot B `2026-12-27T10:00:00+07:00`
**When**: The callback for that state is requested as Organizer
**Then**: The stub's recorded insert has `start.dateTime` = `2026-12-27T10:00:00+07:00` and `timeZone` = `Asia/Ho_Chi_Minh`; the start is not written as `2026-12-27T03:00:00Z` or any other offset.
Traces: SC-26 (MTG-013 pt 1)
Check: fetch_url

**Scenario**: The block never shows "Event created" when the server says the event does not exist
**Given**: Keys set; Organizer owns M2 (locked); M2 has no Google event (`created` = `false` on the server); the page is opened with the redirect parameter that claims success
**When**: Organizer opens `/meetups/<M2 id>?calendar=created`
**Then**: The block does not show "Event created" or the link "Open in Google Calendar"; the block shows the button "Create event and invite" enabled. (Note the ambiguity below: SC-23 says the created state shows with `?calendar=created`; this case follows SC-27, which requires the server's `created` to decide.)
Traces: SC-27 (MTG-013 pt 2)
Check: render_url

**Scenario**: Guest emails are not shown to anyone and not added to the meetup's people
**Given**: The valid callback case has run with emails `ann@example.com` and `ben@example.com` on M2
**When**: Organizer reads `GET /v1/my-meetups/<M2 id>` and `GET /v1/responses?meetup=<M2 id>`, and an anonymous visitor reads the public meetup with `GET /v1/meetups/<M2 id>` using the invite code
**Then**: None of the three bodies contains `ann@example.com` or `ben@example.com`; the `people` list of M2 holds the same names as before the flow (no email added as a name).
Traces: SC-28 (MTG-013 pt 1)
Check: fetch_url

### Layout, keyboard and tokens

**Scenario**: The block's button shows a visible focus ring when reached by Tab
**Given**: Keys set; Organizer owns M2 (locked), no Google event; the page is freshly loaded
**When**: Organizer presses Tab until "Create event and invite" has focus
**Then**: The focused element is the button, and its computed outline or box-shadow is not `none` (a visible focus ring).
Traces: SC-29 (MTG-013 pt 1)
Check: interact_page

**Scenario**: The block fits a 390 px wide screen without horizontal scrolling
**Given**: Keys set; the screen is 390 px wide; Organizer owns M2 (locked)
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: The document's scroll width is at most 390 px, and `#calendar-event` is inside the screen (its right edge is at most 390 px).
Traces: SC-29 (MTG-013 pt 1)
Check: measure_styles

**Scenario**: The block's button uses the design's accent token, not a value the design never chose
**Given**: Keys set; Organizer owns M2 (locked), no Google event
**When**: Organizer opens `/meetups/<M2 id>`
**Then**: `#calendar-event button` has computed background colour `rgb(255, 90, 42)` (the accent token) and computed text colour equal to the `accent-ink` token's value. Colours are not read from a raw hex in the component (the scaffold's lint gate covers the source; this case covers what is painted).
Traces: SC-29 (MTG-013 pt 1)
Check: measure_styles

### Contract rules

**Scenario**: A request body field the contract does not define is refused with 400
**Given**: Keys set; Organizer owns M2 (locked)
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": [], "attendees": ["ann@example.com"]}`
**Then**: `400`, `error.code` = `MALFORMED_REQUEST`, `error.details[0].code` = `UNKNOWN_FIELD`; no consent address; no Google request. The field is not ignored and does not produce a `2xx`.
Traces: contract (§2.5 UNKNOWN_FIELD)
Check: fetch_url

**Scenario**: A wrongly typed `emails` field is refused with 400
**Given**: Keys set; Organizer owns M2 (locked)
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": "ann@example.com"}`
**Then**: `400`, `error.code` = `MALFORMED_REQUEST`; no consent address.
Traces: contract (§2.5 wrong type)
Check: fetch_url

**Scenario**: A failed query on the store answers 500 INTERNAL
**Given**: Keys set; Organizer owns M2 (locked); the table `google_calendar_requests` is renamed for the duration of this case with `set_db_state` (restored afterwards)
**When**: Organizer sends `POST /v1/meetups/<M2 id>/calendar-event` with `{"emails": []}`
**Then**: `500`, `error.code` = `INTERNAL`; the body holds no SQL text, table name or stack trace; no consent address. The table is restored afterwards.
Traces: contract (§2.3 INTERNAL)
Check: fetch_url

**Scenario**: A database that refuses connections answers the availability read with 503 UNAVAILABLE
**Given**: Keys set; Organizer owns M2 (locked); the database is made unavailable with `set_db_available` while the backend keeps running; restored afterwards
**When**: Organizer sends `GET /v1/meetups/<M2 id>/calendar-event`
**Then**: `503`, `error.code` = `UNAVAILABLE`; the body holds no connection detail.
Traces: contract (§2.3 UNAVAILABLE)
Check: fetch_url

## Not checked here

Each line says what the criterion needs and why no instrument can show it.

- **SC-14 (only a hash is stored)**: the pending row's state column is not readable by any instrument this task lists; a case would need a SQL read.
- **SC-22 (two callbacks at the same instant, `FOR UPDATE`)**: no instrument can send two requests at the same instant. The sequential case above covers the observable result (one insert, second answers `created`); the lock itself is not checked.
- **SC-18 (token never logged) and SC-21 (log holds the reason without code or token)**: no instrument reads the backend's log.
- **SC-28 (guest emails deleted from the pending row on use or expiry)**: the row is not readable; the API answers show the emails are never returned, which is checked above.
- **SC-21 (timeout is 10 seconds)**: the instrument returns the redirect, not the elapsed time; the case checks the `failed` outcome after an 11-second hold, not the exact 10-second bound.
- **SC-26 (the block shown on a device in another zone)**: a browser's zone cannot be set by any instrument; the block shows no time, and the event's zone is checked on the server side above.
- **Google's real consent screen and the owner's keys**: AFTER LAUNCH setup by the owner (`request_setup`, `request_secret`). The cases use the stub and test values; nothing here checks Google's own pages.

## Ambiguities raised for TL and PM

1. **SC-9 duplicates**: the criterion says a duplicate is refused with 422 and also that it is "counted once". The cases follow the 422 reading. If "counted once" is the intended rule, the duplicate case flips to a 200 with one guest and must be rewritten.
2. **SC-19 account mismatch**: the criterion says nothing is created but does not name the redirect. The case asserts only that nothing is created and the meetup keeps no event; the redirect target must be fixed in the design.
3. **SC-23 against SC-27**: SC-23 says `?calendar=created` shows "Event created"; SC-27 says "Event created" shows only when the server's `created` is true. The cases follow SC-27 for the case where the server says no event exists. TL must decide which one the block obeys.
4. **The start response shape**: the story does not say how `POST /v1/meetups/{id}/calendar-event` returns the consent address (body or `Location`). The cases accept either; the design must fix it.
5. **Element id**: the cases name the block `#calendar-event`. The build must carry that id, or the measure_styles and interact_page cases cannot name it.
