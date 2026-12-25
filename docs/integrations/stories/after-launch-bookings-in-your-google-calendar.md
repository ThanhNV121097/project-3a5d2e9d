# Story — After launch: Bookings in your Google Calendar

Module: `integrations` · Plan item 13 · Priority P1 · Revises MTG-013 of `docs/meetups/SRS.md` (was "shown, not connected"; this story connects it) and the AFTER LAUNCH note in `docs/architecture/overview.md`.

## User story

As an **organizer** who has locked the time and venue of my meetup, I want to press "Create event and invite" and have the meetup put into my own Google Calendar with an email invite sent to the guests I name, so that the booking sits in my calendar and my group is invited without me retyping anything.

## Decisions taken (assumptions, written down)

1. **Flow**: OAuth 2.0 authorization-code flow with the organizer's own Google account, scope `https://www.googleapis.com/auth/calendar.events` only. The button starts the flow; Google sends the browser back to the callback; the callback exchanges the code, creates the event on the organizer's primary calendar with `sendUpdates=all`, and returns to `/meetups/:id`.
2. **No Google token is stored.** The access token is used once, inside the callback, and discarded (`access_type=online`, no refresh token). Each meetup needs one event, so nothing long-lived is worth keeping. Only the event id and its link are stored.
3. **Who is invited**: guests' contacts live on their own devices (MTG-004 open question 3), so the server has no guest emails. The organizer types the emails of the guests to invite in the block (optional, up to 20, comma or line separated). Google emails them. People without an email still use "Add to my calendar" (MTG-007).
4. **Event content**: title = meetup title; start = `final_slot`; end = start + 2 hours; time zone `Asia/Ho_Chi_Minh`; location = venue name and address; description = the meetup description plus the invite link `/join/<code>`. Google's default reminders apply. The organizer is the event owner.
5. **One event per meetup.** Once created, the block shows "Event created" and a link "Open in Google Calendar"; pressing create again is refused. Re-locking or editing the event afterwards is out of scope.
6. **Missing keys**: when `GOOGLE_CLIENT_ID` or `GOOGLE_CLIENT_SECRET` is empty the block stays visible, the button is disabled, and a line says "Not available yet. The site owner has not connected Google Calendar." No request to Google is ever made.
7. **Test/sandbox mode**: the owner's Google Cloud app may stay in "Testing" status; then only Google accounts listed as test users can allow it, and Google's own "unverified app" screen shows. Backend tests use a stub Google server (base URLs overridable by env, defaults are Google's).
8. **Redirect URI** is `${APP_PUBLIC_URL}/api/v1/integrations/google/callback` (`APP_PUBLIC_URL` is a plain, non-secret variable in `.env.example`; when empty it is derived from the request's forwarded host and scheme). The owner registers it with `request_setup` (already declared).

## In scope

- Remove the `<AfterLaunch>` wrapper around the "Create the Google Calendar event" block in `LockedCard.tsx`; the same block (title, text, button, same look) is now live. The block moves into a new component `CalendarEventBlock.tsx` so `LockedCard.tsx` stays under the 300-line cap; `LockedCard.tsx` imports it.
- New words for the new states are added under `pages.meetup.locked.*` in `content.json`.
- Go package `internal/integrations` with `Register(mux, deps)`: status read, start, callback.
- One migration: columns `meetups.google_event_id`, `meetups.google_event_url` (nullable) and table `google_calendar_requests` (pending OAuth state: hash of the state value, meetup id, account id, guest emails, expiry).
- Env: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `APP_PUBLIC_URL` in `code/backend/.env.example`.
- Frontend client `src/lib/after-launch-bookings-in-your-google-calendar.ts`.

## Out of scope (with reason)

- The reminder panel's "Send a test reminder" and sending reminders by email or Zalo: still AFTER LAUNCH, its `<AfterLaunch>` stays untouched (needs other accounts).
- Storing Google tokens, refreshing them, updating or cancelling the event when anything changes: not needed for one event per meetup.
- Reading the organizer's calendar, free/busy, or any other Google scope.
- Collecting guest emails on the invite page or storing them server-side: they stay on the guest's device.
- Any change to "Add to my calendar" (`calendar.ts`, `CalendarButtons`), the guest locked page, or any other screen: "nothing else on the site changes".
- Adding the owner's keys or Google Cloud setup: done by the owner through the console (`request_secret`, `request_setup`).

## UI scope

Screen: `/meetups/:id` in the **locked** state, inside `LockedCard` below the calendar buttons. Components: the existing bordered block (`rounded-sm border border-line p-4`), `btnPrimary btnSmall`, `Field` for guest emails (label above, 44px, per design system 2.2), `Icon name="date"`. States drawn: (a) ready; (b) not available yet (keys missing: button disabled, message in `ink-soft`); (c) redirecting/working (button disabled, label "Opening Google…"); (d) created (text "Event created", link "Open in Google Calendar", "n guests invited"); (e) error after return (message in `text-danger`, button available again). The block is not shown while the meetup collects answers. Only design tokens; no new tokens.

## Acceptance criteria

**Block and availability**

SC-1 [MTG-013 AC-1]: On a locked meetup the locked card shows the block "Create the Google Calendar event", its text "Puts the meetup in your Google Calendar and emails an invite to every guest." and the button "Create event and invite", with no "Coming soon" label and no greyed-out styling.
SC-2 [MTG-013 AC-3]: While the meetup is collecting answers the block is not shown.
SC-3 [MTG-013 AC-1]: Nothing else in the locked card or on the reminders panel changes; the "Send a test reminder" button is still inside `AfterLaunch`, labelled "Coming soon".
SC-4 [MTG-013 pt 2]: With `GOOGLE_CLIENT_ID` or `GOOGLE_CLIENT_SECRET` empty, the block shows the button disabled and the line "Not available yet. The site owner has not connected Google Calendar."; pressing it sends no request.
SC-5 [MTG-013 pt 2]: `GET /v1/meetups/{id}/calendar-event` answers `{available, created, event_url, invited}` to the meetup's organizer; `available` is false exactly when a key is empty.
SC-6 [MTG-013 pt 2]: The same read for a meetup owned by another organizer answers 404; with no session it answers 401.

**Guest emails and start**

SC-7 [MTG-013 pt 1]: The block has an optional field "Guest emails" with the hint "Separate with commas. People without an email can still use Add to my calendar."
SC-8 [MTG-013 pt 1]: Pressing the button sends the typed emails to `POST /v1/meetups/{id}/calendar-event` and the browser goes to Google's consent screen (`accounts.google.com`) with `client_id`, scope `calendar.events`, the redirect URI and a random `state`; the button reads "Opening Google…" and is disabled meanwhile.
SC-9 [MTG-013 pt 1]: An email that is not valid, a duplicate (case-insensitive, counted once), or more than 20 emails: 422 naming `emails`; nothing is stored and no redirect happens.
SC-10 [MTG-013 pt 1]: With the field empty the flow still starts and the event is created with no guests.
SC-11 [MTG-013 AC-3]: `POST` on a meetup that is not locked (status `polling`) answers 409 `NOT_LOCKED_YET`.
SC-12 [MTG-013 pt 1]: `POST` on another organizer's meetup answers 404; with no session 401; with keys missing 503 `NOT_CONFIGURED`.
SC-13 [MTG-013 pt 1]: `POST` is limited to 10 per hour per organizer account; the 11th answers 429.
SC-14 [MTG-013 pt 1]: The pending state is stored only as a hash, expires after 10 minutes, and is single-use.

**Callback and event**

SC-15 [MTG-013 pt 1]: On `GET /v1/integrations/google/callback?code&state` with a valid, unexpired state and the same signed-in organizer, the server exchanges the code with Google, creates one event on the primary calendar, stores `google_event_id` and `google_event_url` on the meetup, and redirects to `/meetups/{id}?calendar=created`.
SC-16 [MTG-013 pt 1]: The event's start is the meetup's `final_slot` and its end two hours later, both in `Asia/Ho_Chi_Minh`; its title is the meetup title; its location is the venue name and address; its description holds the meetup description and the `/join/<code>` link.
SC-17 [MTG-013 pt 1]: Each typed email is an attendee and Google is asked to send the invite (`sendUpdates=all`); the organizer is the event owner.
SC-18 [MTG-013 pt 1]: The Google access token is never stored, logged or sent to the browser; the client secret never leaves the server.
SC-19 [MTG-013 pt 1]: A `state` that is unknown, expired or already used redirects to `/meetups?calendar=failed`... and creates nothing. When the state is valid but the session belongs to another account, nothing is created either.
SC-20 [MTG-013 pt 1]: If the organizer presses "Cancel" or denies access on Google (`error=access_denied`), the redirect is `/meetups/{id}?calendar=denied`, nothing is created, and the pending state is deleted.
SC-21 [MTG-013 pt 1]: If Google refuses (Calendar API not enabled, bad client, timeout after 10 seconds, non-2xx), the redirect is `/meetups/{id}?calendar=failed`, nothing is stored, and the log holds the reason without the code or token.
SC-22 [MTG-013 pt 1]: Two callbacks racing for one meetup create one event only: the second finds `google_event_id` set (row locked `FOR UPDATE`) and redirects with `calendar=created` without calling Google again.

**After return**

SC-23 [MTG-013 pt 1]: With `?calendar=created` or after any later visit, the block shows "Event created", a link "Open in Google Calendar" (opens `event_url` in a new tab, `rel="noreferrer"`) and the count "{n} guests invited"; the button is gone.
SC-24 [MTG-013 pt 1]: `POST` on a meetup whose event already exists answers 409 `ALREADY_CREATED`; the page shows the created state instead.
SC-25 [MTG-013 pt 1]: With `?calendar=denied` the block shows "Google Calendar was not connected. Nothing was created." and the button is available again; with `?calendar=failed` it shows "We could not create the event. Try again in a moment." in the error style and the button is available again. The query parameter is removed from the address after it is read.

**Rules that must hold**

SC-26 [MTG-013 pt 1]: Times in the block and in the event follow the Vietnam clock whatever the device zone.
SC-27 [MTG-013 pt 2]: Nothing in the block pretends success: "Event created" shows only when `created` is true on the server.
SC-28 [MTG-013 pt 1]: Guest emails are kept only for the event (in the pending request row, deleted on use or expiry); they are not shown to anyone else and not added to `people`.
SC-29 [MTG-013 pt 1]: The block and its states use only design tokens, labels bound to inputs, the button has a visible focus ring, and the block works at 390 px width.

## Dependencies

- Merged: "Survey results by time slot and lock time and venue" (locked card, `final_slot`, owner reads), "Organizer sign-up and sign-in" (session), "Site data from the database" (meetups and venues tables).
- Keys (asked in the console): `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`. Setup steps (asked in the console): register redirect URI `/api/v1/integrations/google/callback`; enable Google Calendar API and add test users. Until the owner supplies them, SC-4 is what shows and SC-8 to SC-25 can only be verified against the stub Google server.
- `docs/meetups/SRS.md` MTG-013 and `docs/architecture/overview.md` (AFTER LAUNCH paragraph) are updated by TL/PM when this story's design lands.
