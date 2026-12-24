# Test cases — Admin sign-in and overview figures dashboard

Module: `admin` · Requirements: ADM-001, ADM-002, ADM-003 (`docs/admin/SRS.md`) · Story: `docs/admin/stories/admin-sign-in-and-overview-figures-dashboard.md` · Contract: `docs/architecture/services.md` §3.4 (`POST /v1/admin/sessions`, `GET`/`DELETE /v1/admin/sessions/current`, `GET /v1/admin/overview`) and §2.3/§2.7.

**Risk level: high.** This function guards the management area and reads every record of the product; a wrong status code or a leaked figure is an authorization or privacy defect. Every role the SRS names is covered, allowed and denied: admin, organizer (denied), guest (denied).

## Conventions for every case

- **Admin account** is the one upserted at boot from `ADMIN_EMAIL` / `ADMIN_PASSWORD`. Organizer account is the one upserted from `ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD`. The tester supplies the values through `{{secret:ADMIN_PASSWORD}}` and `{{secret:ORGANIZER_PASSWORD}}`; no value is written here.
- **Generic refusal text** is the one the organizer sign-up SRS fixes (`docs/auth/SRS.md`): "Email or password is not right." The admin sign-in form uses the same text.
- **Rate-limit cases** (SC-4, SC-5) count failures per lower-cased email in an in-memory limiter. Each such case starts after the backend is restarted, so the counter is zero, and the admin email is not used by any other case in the same round before it.
- **Records** named in a `Given` are the ones the tester creates with `set_db_state` (or through the owning story's endpoint once that story has merged). Put back whatever was removed.
- **Clock**: cases about a date or a week name the business clock in their `Given`.
- **Cookies**: `chot_session` is the organizer cookie; `chot_admin_session` is the admin cookie. An organizer cookie never reaches an admin route.

---

## Admin sign-in (ADM-001)

**Scenario**: The admin sign-in page shows every element the design draws
**Given**: The backend is running and no session cookie is held by the browser
**When**: The visitor opens `/admin/sign-in`
**Then**: The page shows the logo; an image whose alt text is exactly "A laptop and a mug of black coffee on a wooden desk"; the title "Admin sign in" as the page's `h1`; the text "For the people who run Chốt. Organizers and guests do not sign in here."; the three points "Meetups and who answered", "Drink orders and bills", "Venues and their menus"; a form with a labelled email field, a labelled password field and a submit button; and a link "Back to the site".
Traces: SC-1 (ADM-001 AC-1)
Check: interact_page

**Scenario**: Admin credentials at the admin door land the admin on the overview
**Given**: The admin account from `ADMIN_EMAIL` / `ADMIN_PASSWORD` exists; no admin session cookie is held
**When**: The visitor types the admin email into the email field, the admin password into the password field, and presses the submit button of `/admin/sign-in`
**Then**: The route becomes `/admin`; the page title reads "Overview" inside the "Chốt admin" page title; the sidebar shows the group "Meetups".
Traces: SC-2 (ADM-001 AC-2)
Check: interact_page

**Scenario**: The admin sign-in endpoint answers the contract's success shape and sets the admin cookie
**Given**: The admin account exists
**When**: `POST /v1/admin/sessions` is sent with `Content-Type: application/json` and the body `{"email":"<ADMIN_EMAIL>","password":"<ADMIN_PASSWORD>"}`
**Then**: The response is `200` with the body `{"account":{"email":"<ADMIN_EMAIL>","name":<string>,"role":"admin"}}`; the response carries `Set-Cookie: chot_admin_session=…` with `HttpOnly` and `SameSite=Lax` and `Path=/`; no `chot_session` cookie is set; the body holds no password and no password hash.
Traces: SC-2 (contract POST /v1/admin/sessions)
Check: fetch_url

**Scenario**: Organizer credentials typed at the admin door are refused and the visitor stays on the page
**Given**: The organizer account from `ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD` exists and is not signed in
**When**: The visitor types the organizer email and the organizer password into `/admin/sign-in` and presses the submit button
**Then**: The message "Email or password is not right." shows above the submit button; the route is still `/admin/sign-in`; no admin session cookie is set (the next `GET /v1/admin/sessions/current` answers `{"account": null}`); the page does not show the overview.
Traces: SC-3 (ADM-001 AC-3)
Check: interact_page

**Scenario**: Admin credentials typed at the organizer door are refused likewise
**Given**: The admin account exists and is not signed in
**When**: The visitor types the admin email and the admin password into `/sign-in` (the organizer sign-in page) and presses its submit button
**Then**: The message "Email or password is not right." shows; the route is still `/sign-in`; the visitor is not sent to `/admin` or `/meetups`; no organizer session cookie is set.
Traces: SC-3 (ADM-001 AC-3; AUTH-002)
Check: interact_page

**Scenario**: The admin endpoint refuses organizer credentials exactly like a wrong password
**Given**: The organizer account exists
**When**: `POST /v1/admin/sessions` is sent with the organizer's email and password
**Then**: The response is `401` with `error.code` `UNAUTHENTICATED` and `error.details[0].code` `INVALID_CREDENTIALS`; no `Set-Cookie` header is sent; the response body is the same shape as for a wrong password.
Traces: SC-3 (contract POST /v1/admin/sessions)
Check: fetch_url

**Scenario**: A wrong password for the admin email shows the same message as an unknown email
**Given**: The backend was restarted (limiter counter is zero). The admin account exists.
**When**: The visitor submits the admin email with the password "not-the-password-1" on `/admin/sign-in`, reads the message; then submits the email "nobody-1@example.com" with any password of 8 characters, reads the message again
**Then**: Both times the message above the submit button is exactly "Email or password is not right."; the two texts are identical; neither says which of the two was wrong; the route stays `/admin/sign-in` both times.
Traces: SC-4 (ADM-001 AC-4)
Check: interact_page

**Scenario**: A wrong password for the admin email and an unknown email get the same 401 on the API
**Given**: The backend was restarted (limiter counter is zero). The admin account exists.
**When**: `POST /v1/admin/sessions` is sent once with the admin email and a wrong password, and once with "nobody-2@example.com" and a password of 8 characters
**Then**: Both responses are `401` with `error.code` `UNAUTHENTICATED`, `error.details[0].code` `INVALID_CREDENTIALS`, and the same `error.message`; the two bodies differ only in `error.request_id`.
Traces: SC-4 (ADM-001 AC-4; contract POST /v1/admin/sessions)
Check: fetch_url

**Scenario**: The eleventh failed attempt for an email in 15 minutes is refused with 429 even with the right password
**Given**: The backend was restarted (limiter counter is zero). The admin account exists. Ten `POST /v1/admin/sessions` requests with the admin email and a wrong password have each answered `401`.
**When**: `POST /v1/admin/sessions` is sent with the admin email and the correct admin password
**Then**: The response is `429` with `error.code` `RATE_LIMITED` and a `Retry-After` header holding a positive number of seconds; no `Set-Cookie` header is sent; the admin is not signed in (`GET /v1/admin/sessions/current` answers `{"account": null}`).
Traces: SC-5 (ADM-001 AC-5; contract POST /v1/admin/sessions)
Check: fetch_url

**Scenario**: After the limit the form tells the admin to try later
**Given**: The backend was restarted (limiter counter is zero). Ten wrong-password attempts for the admin email have been submitted on `/admin/sign-in`.
**When**: The visitor types the admin email and the correct admin password and presses the submit button
**Then**: A message above the submit button contains the words "try again later" (any wording that tells the visitor to come back later); the route stays `/admin/sign-in`; the form is still shown with its email and password fields.
Traces: SC-5 (ADM-001 AC-5)
Check: interact_page

**Scenario**: An organizer signed in to the site who opens `/admin` is sent to the admin sign-in
**Given**: A browser holds an organizer session (signed in at `/sign-in` with the organizer account)
**When**: The visitor opens `/admin` in the same browser
**Then**: The route becomes `/admin/sign-in`; no figure card, chart or list heading of the overview is shown on the page.
Traces: SC-6 (ADM-001 AC-6)
Check: interact_page

**Scenario**: "Back to the site" on the admin sign-in page leads to the home page
**Given**: The visitor is on `/admin/sign-in` and holds no session
**When**: The visitor clicks the link "Back to the site"
**Then**: The route becomes `/`; the home page's own header is shown (the page does not stay on the management palette).
Traces: SC-7 (ADM-001 AC-7)
Check: interact_page

**Scenario**: Signing in as admin does not sign the browser in as an organizer
**Given**: The browser holds no session; the admin and organizer accounts exist
**When**: The visitor signs in at `/admin/sign-in` with the admin credentials, then opens `/` in the same browser
**Then**: The site header shows the signed-out account link (the one a visitor without a session sees), not an organizer's name; opening `/meetups` (an organizer-only page) is sent to `/sign-in`.
Traces: SC-8 (ADM-001 pt 5)
Check: interact_page

**Scenario**: Signing out of the management layout ends the admin session
**Given**: The admin is signed in and the page `/admin` is shown
**When**: The visitor activates the sign-out control of the management layout, then opens `/admin`
**Then**: The route becomes `/admin/sign-in` after the second action; no figure card of the overview is shown.
Traces: SC-9 (ADM-001 pt 6)
Check: interact_page

**Scenario**: Ending the admin session answers 204 and the overview then refuses the old cookie
**Given**: An admin session cookie `chot_admin_session` from a valid sign-in
**When**: `DELETE /v1/admin/sessions/current` is sent with that cookie; then `GET /v1/admin/overview` is sent with the same cookie; then `DELETE /v1/admin/sessions/current` is sent again
**Then**: The first DELETE answers `204` with no body; the GET answers `401` with `error.code` `UNAUTHENTICATED`; the second DELETE answers `204` (idempotent).
Traces: SC-9 (ADM-001 pt 6; contract DELETE /v1/admin/sessions/current)
Check: fetch_url

**Scenario**: The sign-in form says sign-in could not be completed when the server cannot be reached
**Given**: The admin sign-in page `/admin/sign-in` is loaded; the backend is stopped so the gateway cannot reach it
**When**: The visitor types the admin email and password and presses the submit button
**Then**: A message above the submit button says that sign-in could not be completed; the route stays `/admin/sign-in`; the typed email remains in the email field.
Traces: SC-10 (ADM-001 failure: upstream failure)
Check: interact_page

---

## Admin routes refuse everyone else (ADM-002)

**Scenario**: The overview answers 401 to a request with no session
**Given**: No session cookie is sent
**When**: `GET /v1/admin/overview` is sent
**Then**: The response is `401` with `error.code` `UNAUTHENTICATED`; the body holds no figure field (`meetups`, `cups`, `organizers` are absent).
Traces: SC-11 (ADM-002 AC-1; contract GET /v1/admin/overview)
Check: fetch_url

**Scenario**: The overview answers 403 to an organizer session
**Given**: A valid organizer session cookie `chot_session` for the organizer account; no admin cookie
**When**: `GET /v1/admin/overview` is sent with the organizer cookie only
**Then**: The response is `403` with `error.code` `PERMISSION_DENIED`; the body holds no figure field.
Traces: SC-12 (ADM-002 AC-2; contract GET /v1/admin/overview)
Check: fetch_url

**Scenario**: The overview answers 200 with the contract's figures to an admin session
**Given**: A valid admin session cookie `chot_admin_session`; the database holds at least one meetup
**When**: `GET /v1/admin/overview` is sent with the admin cookie
**Then**: The response is `200` with a JSON body that holds exactly the top-level keys `meetups` (`total`, `in_progress`), `organizers`, `cups` (`total`, `orders`), `bills_fully_paid` (`count`, `of_settled`), `meetups_by_month`, `cups_by_kind`, `meetups_by_venue`, `meetups_by_status` (four entries: polling, scheduled, orders-locked, settled), `answers_collected`, `rsvp` (`going`, `not_going`, `pending`), `outstanding_vnd`, `meetups_per_week`; no name, dietary text or bank field appears anywhere in it.
Traces: SC-13 (ADM-002 AC-3; contract GET /v1/admin/overview)
Check: fetch_url

**Scenario**: Opening an admin list with no session lands on the sign-in with no list content first
**Given**: No session cookie is held by the browser
**When**: The visitor opens `/admin/orders`
**Then**: The route becomes `/admin/sign-in`; the page shows the title "Admin sign in"; no table row, list heading or count of orders appears on the page at any point.
Traces: SC-14 (ADM-002 AC-4)
Check: render_url

**Scenario**: The admin guard refuses the management lists' write endpoints to anyone but an admin
**Given**: The generic collection route `POST /v1/venues` exists (data module); a body `{"name":"Guard test venue"}` is prepared; no session cookie, then an organizer session cookie only
**When**: `POST /v1/venues` is sent once with no cookie and once with the organizer cookie only
**Then**: The first answers `401` with `error.code` `UNAUTHENTICATED`; the second answers `403` with `error.code` `PERMISSION_DENIED`; no venue row is created (`GET /v1/venues?limit=1` total is unchanged).
Traces: SC-15 (ADM-002 pt 1)
Check: fetch_url

**Scenario**: The overview refuses an undefined query parameter with 422
**Given**: An admin session cookie
**When**: `GET /v1/admin/overview?from=2026-12-01` is sent with the admin cookie
**Then**: The response is `422` with `error.code` `VALIDATION_FAILED` and `error.details[0].code` `UNKNOWN_PARAMETER` naming `from`; no figure is returned.
Traces: contract (GET /v1/admin/overview)
Check: fetch_url

---

## Overview figures and charts (ADM-003)

**Scenario**: The Meetups card shows the total and the number in progress
**Given**: The database holds 7 meetups, 3 of them with status `settled` and 4 not settled (set with `set_db_state`); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Meetups" card shows the number 7 and the note "4 in progress"; the card links to `/admin/meetups`.
Traces: SC-16 (ADM-003 AC-1)
Check: render_url

**Scenario**: The Cups ordered card sums cups over all orders
**Given**: The database holds 12 orders whose quantities total 30 cups; the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Cups ordered" card shows the number 30 and the note "across 12 orders".
Traces: SC-17 (ADM-003 AC-2)
Check: render_url

**Scenario**: Bills fully paid counts settled meetups where every other person is ticked paid
**Given**: The database holds 3 meetups with status `settled`; two of them have every non-payer share marked paid, and the third was set to settled in the admin list without the ticks; the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Bills fully paid" card shows the number 2 and the note "of 3 settled".
Traces: SC-18 (ADM-003 AC-3)
Check: render_url

**Scenario**: The Organizers card counts distinct organizers who created a meetup
**Given**: Two organizer accounts have each created at least one meetup, and one organizer has created two meetups (three meetups in all); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Organizers" card shows the number 2.
Traces: SC-19 (ADM-003 AC-4)
Check: render_url

**Scenario**: The Meetups card is not capped at a page size
**Given**: The database holds 250 meetups (set with `set_db_state`); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Meetups" card shows the number 250, not 12, 50 or 100.
Traces: SC-20 (ADM-003 AC-5)
Check: render_url

**Scenario**: Cups by kind of drink ranks coffee above tea
**Given**: Orders of 4 coffee cups and 2 tea cups exist (the menu items' kinds are `coffee` and `tea`); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Cups by kind of drink" panel lists "coffee" with 4 before "tea" with 2 in the rendered order.
Traces: SC-21 (ADM-003 AC-6)
Check: render_url

**Scenario**: Meetups by venue reads "Nothing yet" when no meetup has a locked venue
**Given**: The database holds meetups but none has a `venue` set (`final_slot` and venue both null); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Meetups by venue" panel reads "Nothing yet" and lists no venue name.
Traces: SC-22 (ADM-003 AC-7)
Check: render_url

**Scenario**: The Meetups card rises by one after a meetup is created
**Given**: The admin is signed in and `/admin` is open; the "Meetups" card shows N
**When**: One new meetup is inserted with `set_db_state` (or created by the organizer through `POST /v1/my-meetups` once the meetups story has merged), and the admin reloads the page
**Then**: After the reload the "Meetups" card shows N+1.
Traces: SC-23 (ADM-003 AC-8)
Check: interact_page

**Scenario**: Outstanding shows the unpaid shares of saved splits in VND
**Given**: Two meetups have a saved split; on one an unpaid non-payer share of 40.000 ₫ exists, on the other an unpaid non-payer share of 55.000 ₫; every other share is paid or belongs to the payer; the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Outstanding" card shows `95.000 ₫`.
Traces: SC-24 (ADM-003 AC-9)
Check: render_url

**Scenario**: A meeting on 31 December 23:30 Vietnam time counts in December and in the week of 28 December
**Given**: The business's clock reads 2027-01-02T09:00:00+07:00; one meetup has no locked slot and its first proposed slot is `2026-12-31T23:30:00+07:00`; no other meetup falls in December 2026 or in the week of 2026-12-28
**When**: `GET /v1/admin/overview` is sent with the admin cookie
**Then**: `meetups_by_month` contains `{"month":"2026-12","count":1}` and no `2027-01` entry holding this meetup; `meetups_per_week` contains `{"week_start":"2026-12-28","count":1}`; no entry has `week_start` `2026-12-21` for this meetup.
Traces: SC-25 (ADM-003 AC-10)
Check: fetch_url

**Scenario**: The Cups ordered and Meetups cards link to their lists
**Given**: The admin is signed in and `/admin` is shown
**When**: The admin clicks the "Cups ordered" card, then goes back to `/admin` and clicks the "Meetups" card
**Then**: After the first click the route becomes `/admin/orders`; after the second click the route becomes `/admin/meetups`.
Traces: SC-26 (ADM-003 AC-11)
Check: interact_page

**Scenario**: The overview shows the management sidebar, the Overview item and "Back to the site"
**Given**: The admin is signed in
**When**: The admin opens `/admin`
**Then**: The page shows the logo; the sidebar group "Meetups" with the items "Meetups", "Survey answers", "Drink orders"; the group "Catalogue" with the items "Venues", "Menu items", "Featured drinks"; the item "Overview"; and the link "Back to the site".
Traces: SC-27 (ADM-003 AC-12, pt 6)
Check: render_url

**Scenario**: The extra figures appear under the four cards
**Given**: The database holds meetups in at least two statuses, at least one survey response, at least one going and one not-going RSVP; the admin is signed in
**When**: The admin opens `/admin`
**Then**: Below the four cards the page shows a panel with the status names "Collecting answers", "Time and venue locked", "Orders locked", "Settled"; a figure for answers collected; figures for going, not going and no answer; and a chart for meetups created per week.
Traces: SC-28 (ADM-003 pt 3)
Check: render_url

**Scenario**: With no meetups at all the cards show 0 and every chart reads "Nothing yet"
**Given**: The database holds no meetup, no order and no response (cleared with `set_db_state`); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Meetups" card shows 0; "Cups ordered" shows 0; the "Organizers" card shows 0; each of the three charts "Meetups by month", "Cups by kind of drink" and "Meetups by venue" reads "Nothing yet".
Traces: SC-29 (ADM-003 empty)
Check: render_url

**Scenario**: The overview answers 503 when the database refuses connections
**Given**: An admin session cookie from a valid sign-in; the database is taken away with `set_db_available` while the backend keeps running
**When**: `GET /v1/admin/overview` is sent with the admin cookie
**Then**: The response is `503` with `error.code` `UNAVAILABLE`; no figure field is in the body; no `500` is returned.
Traces: SC-30 (contract GET /v1/admin/overview; §2.3 dependency refused)
Check: fetch_url

**Scenario**: When the figures cannot be read the page shows "Nothing yet" and no zero
**Given**: The admin is signed in and `/admin` loaded; the database is then taken away with `set_db_available` (restored after the case)
**When**: The admin reloads `/admin`
**Then**: The cards and charts show the "Nothing yet" wording, and no card shows the number 0 or a made-up figure; the page does not show a stack trace or SQL text.
Traces: SC-30 (ADM-003 failure: upstream failure)
Check: render_url

**Scenario**: Money on the overview is shown in VND with dot thousands separators
**Given**: Unpaid non-payer shares on saved splits total 1250000 VND (for example 750.000 ₫ and 500.000 ₫); the admin is signed in
**When**: The admin opens `/admin`
**Then**: The "Outstanding" card shows `1.250.000 ₫` (a dot as the thousands separator, a space and the ₫ sign, no decimals).
Traces: SC-31 (ADM-003 pt 5)
Check: render_url

**Scenario**: Weeks start on Monday on the Vietnam calendar
**Given**: Two meetups: one whose first slot is `2026-12-27T20:00:00+07:00` (a Sunday) and one whose first slot is `2026-12-28T00:30:00+07:00` (a Monday); no other meetup exists
**When**: `GET /v1/admin/overview` is sent with the admin cookie
**Then**: `meetups_per_week` holds `{"week_start":"2026-12-21","count":1}` and `{"week_start":"2026-12-28","count":1}`; the Sunday meeting is in the week of 21 December, not 28 December.
Traces: SC-31 (ADM-003 pt 5)
Check: fetch_url

**Scenario**: The overview body carries aggregates only
**Given**: A guest named "Linh Test" with dietary text "peanut allergy" is on a meetup; an organizer account has a bank account number "0123456789" saved; the admin is signed in
**When**: `GET /v1/admin/overview` is sent with the admin cookie and the body is read in full
**Then**: The body contains none of the strings "Linh Test", "peanut allergy", "0123456789" and no e-mail address of any account or guest; it holds only the numbers, lists of counts and ranked names of venues and kinds.
Traces: SC-32 (ADM-003 NFR privacy)
Check: fetch_url

**Scenario**: The overview page fits a 320-pixel screen with no horizontal scroll
**Given**: The database holds at least the seeded meetups; the admin is signed in
**When**: The admin opens `/admin` at a viewport 320 pixels wide
**Then**: The document's scroll width is 320 pixels or less (no horizontal scroll); the "Meetups" card is fully inside the viewport.
Traces: SC-32 (ADM-003 NFR accessibility)
Check: measure_styles

---

## Automated coverage summary

| Check | Count |
|---|---|
| `interact_page` | 13 |
| `render_url` | 14 |
| `fetch_url` | 14 |
| `measure_styles` | 1 |
| `manual` | 0 |

Total: 42 cases covering SC-1 to SC-32, each at least once.

## Not checked here

- **Admin credentials never in the browser bundle** (SRS §6 Security) — no acceptance criterion of this story; reading the built bundle is not an instrument of this pipeline's cases.
- **`/admin` figures answer within 800 ms at p95 over 10,000 meetups and 100,000 orders** (SRS §6 Performance) — no instrument measures latency at that data volume; not an acceptance criterion of this story.
- **The other five admin list pages' redirect (`/admin/meetups`, `/admin/responses`, `/admin/venues`, `/admin/menu-items`, `/admin/drinks`)** — the same guard as SC-14 applies; the lists' own content belongs to the `data` story (DATA-004).
- **Organizer sign-in success and its session** — the `auth` story (AUTH-002); this file only uses an organizer account as a credential that must be refused, and as a session in SC-6, SC-8 and SC-12.
- **Admin account created on boot** — a deployment step outside the site; the cases assume it exists.

## Ambiguities reported against the SRS

1. SC-5 names the wording "try later" but no copy is drawn; the case accepts any wording that tells the visitor to come back later. Stakeholder to confirm the copy (SRS open question 1).
2. SC-30 has no drawn failure state (SRS open question 3); the case follows the story's decision ("Nothing yet", no zeros).
3. SC-9 names a sign-out control of the management layout but no label is written in the SRS or story; the case refers to the control by its role.

Sources: docs/admin/SRS.md, docs/admin/stories/admin-sign-in-and-overview-figures-dashboard.md, docs/architecture/services.md §3.4, §2.3, §2.5, §2.7, docs/auth/SRS.md
