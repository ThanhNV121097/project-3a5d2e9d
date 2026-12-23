# Story — Admin sign-in and overview figures dashboard

Module: `admin` · Requirements: ADM-001, ADM-002, ADM-003 (`docs/admin/SRS.md`)

## User story

As an admin (Quản trị viên), I want to sign in at my own door and see the product's figures at a glance, so that I know how Chốt is used across every organizer's meetups and nobody else can open the management area.

## In scope

- `/admin/sign-in` form, admin session (separate cookie and session kind from organizers), sign-out.
- Admin account created on boot from `ADMIN_EMAIL` / `ADMIN_PASSWORD` (already supplied via `request_secret`; added to `code/backend/.env.example` as key names only).
- Failed-attempt limit: 10 failures per email in 15 minutes, then 429.
- Admin guard (401 no session, 403 organizer session) on `GET /v1/admin/overview` and exported for the `data` module's generic writes.
- Frontend route guard: `/admin` and the six list pages redirect to `/admin/sign-in` for anyone but an admin, before any figure shows.
- `/admin` overview: four cards, three bar-list charts, and the extra figures (status, answers, going/not going/no answer, Outstanding VND, meetups per week), all computed by the server over all records.
- Management layout (sidebar, "Back to the site").

## Out of scope

- The six admin lists and their add/edit/delete behaviour (`data`, DATA-004); this story only supplies the guard they use.
- Organizer sign-up/sign-in (`auth`); admin sign-up (deliberately not built); exports, per-organizer drill-down, extra charts.
- Google Calendar and reminder sending (AFTER LAUNCH).

## UI scope

Screens: Admin sign-in (default plus inline error, 429 and unreachable-server messages) and Admin overview (default; "Nothing yet" chart state; figures-unreadable state). Uses the `[data-dashboard]` palette and existing card / BarList pieces, tokens only.

## Decisions (assumptions)

- Sign-in error text is an inline message above the submit button in the error colour (SRS open question 1).
- Extra figures sit under the four drawn cards using the same pieces (open question 2).
- If the figures cannot be read, cards and charts show "Nothing yet" rather than made-up zeros (open question 3).
- "Bills fully paid" counts settled meetups where every non-payer share is marked paid.

## Acceptance criteria

SC-1 [ADM-001 AC-1]: `/admin/sign-in` shows the logo, the photograph with alt "A laptop and a mug of black coffee on a wooden desk", the title "Admin sign in", the explanatory text, the three points, the email/password form and the "Back to the site" link.
SC-2 [ADM-001 AC-2]: Submitting the correct admin email and password lands the admin on `/admin`.
SC-3 [ADM-001 AC-3]: Organizer credentials submitted at `/admin/sign-in` show the generic refusal and the visitor stays on the page; admin credentials at `/sign-in` are refused likewise.
SC-4 [ADM-001 AC-4]: A wrong password for the admin email shows the same message as an unknown email, and the API answers 401 in both cases.
SC-5 [ADM-001 AC-5]: After 10 failed attempts for an email within 15 minutes, an 11th attempt with the right password gets 429 and the form shows a message that says to try later.
SC-6 [ADM-001 AC-6]: A browser signed in as an organizer that opens `/admin` is sent to `/admin/sign-in`.
SC-7 [ADM-001 AC-7]: Clicking "Back to the site" changes the route to `/`.
SC-8 [ADM-001 pt 5]: Signing in as admin does not sign the browser in as an organizer, and the organizer account area stays signed-out.
SC-9 [ADM-001 pt 6]: Signing out ends the admin session; `/admin` then redirects to `/admin/sign-in`.
SC-10 [ADM-001 failure]: When the server cannot be reached, the form shows a message that sign-in could not be completed.
SC-11 [ADM-002 AC-1]: `GET /v1/admin/overview` with no session answers 401.
SC-12 [ADM-002 AC-2]: The same request with an organizer session answers 403.
SC-13 [ADM-002 AC-3]: The same request with an admin session answers 200 with figures.
SC-14 [ADM-002 AC-4]: Opening `/admin/orders` with no session lands on `/admin/sign-in`, and no list content is shown first.
SC-15 [ADM-002 pt 1]: The admin guard answers 401 without a session and 403 with an organizer session when applied to the management lists' write endpoints.
SC-16 [ADM-003 AC-1]: With 7 meetups of which 3 are settled, the "Meetups" card shows 7 and "4 in progress".
SC-17 [ADM-003 AC-2]: With 12 orders totalling 30 cups, "Cups ordered" shows 30 and "across 12 orders".
SC-18 [ADM-003 AC-3]: With 3 settled meetups, 2 of them with every share paid, "Bills fully paid" shows 2 and "of 3 settled".
SC-19 [ADM-003 AC-4]: When two organizers have created meetups, "Organizers" shows 2.
SC-20 [ADM-003 AC-5]: With 250 meetups, the "Meetups" card shows 250.
SC-21 [ADM-003 AC-6]: With orders of 4 coffee cups and 2 tea cups, "Cups by kind of drink" ranks coffee 4 above tea 2.
SC-22 [ADM-003 AC-7]: With no locked venue on any meetup, "Meetups by venue" reads "Nothing yet".
SC-23 [ADM-003 AC-8]: After a meetup is created, reloading `/admin` shows "Meetups" up by one.
SC-24 [ADM-003 AC-9]: Unpaid shares of 40.000 ₫ and 55.000 ₫ on a saved split show "Outstanding" as `95.000 ₫`.
SC-25 [ADM-003 AC-10]: A slot `2026-12-31T23:30:00+07:00` counts in December and in the week of Monday 2026-12-28, not in January.
SC-26 [ADM-003 AC-11]: Clicking the "Cups ordered" card changes the route to `/admin/orders`; the "Meetups" card goes to `/admin/meetups`.
SC-27 [ADM-003 AC-12]: `/admin` shows the sidebar groups "Meetups" (Meetups, Survey answers, Drink orders) and "Catalogue" (Venues, Menu items, Featured drinks), "Overview", the logo and "Back to the site".
SC-28 [ADM-003 pt 3]: Under the cards, the page shows meetups by status (Collecting answers, Time and venue locked, Orders locked, Settled), answers collected, going / not going / no answer counts, and meetups created per week.
SC-29 [ADM-003 empty]: With no meetups at all, the cards show 0 and every chart reads "Nothing yet".
SC-30 [ADM-003 failure]: If the figures cannot be read, cards and charts show "Nothing yet" wording, not zeros.
SC-31 [ADM-003 pt 5]: Money on the page is formatted like `1.250.000 ₫`, and weeks start on Monday on the Vietnam calendar.
SC-32 [ADM-003 NFR]: The overview response contains aggregates only: no guest name, dietary text or bank detail; at 320 px width the page has no horizontal scroll.

## Dependencies

- `data` story (tables for meetups, responses, orders, venues, menu items; owner session) and `auth` story (organizer sessions, so SC-3, SC-6, SC-8, SC-12 can be exercised).
- `meetups`, `orders`, `billing` fields are read; until they land, their counts come from the `data` tables.
- Admin credentials come from `ADMIN_EMAIL` / `ADMIN_PASSWORD` (supplied; no other key or account needed).
