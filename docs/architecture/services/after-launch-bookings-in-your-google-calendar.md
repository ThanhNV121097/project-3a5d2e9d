# Service contract extension — After launch: Bookings in your Google Calendar (module `integrations`)

Story: `docs/integrations/stories/after-launch-bookings-in-your-google-calendar.md` · Requirement: MTG-013 · Tables: `docs/architecture/erd/after-launch-bookings-in-your-google-calendar.md`

This file **extends** `docs/architecture/services.md`. It adds one package (`internal/integrations`), three routes, one error code, one `CONFLICT` detail code, three environment variables for Google and three for tests. It does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5) or credentials (§2.2). Paths are written as the backend mounts them, **without `/api`**; a browser reaches them as `/api/v1/...`. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | **The merged text says there is no third-party call** (§3.9, §4 note, §5 "There is no third-party call", §8 "none now") | **Superseded for MTG-013 only.** The table below lists every sentence of the merged text this story changes. Reminders (MTG-012 sending), email, Zalo and payment gateways stay AFTER LAUNCH and untouched | Leaving the merged text: two documents that disagree about whether a Google call exists |
| S2 | **Mock vs. contract** (the mock's shapes were "assumed from the story") | `GET` answers exactly the mock's `{available, created, event_url, invited}` (types below). `POST` answers `200 {"url": "<Google consent address>"}` where the mock returned `{ok, url}`; the client maps the status to the mock's `{ok:true,url}` / `{ok:false,reason}` (§5, F2). Nothing in the component's markup changes | A bare `302` from `POST`: `fetch` follows it cross-origin to `accounts.google.com`, which has no CORS, so the browser must be sent by the page (`window.location.assign`, as the component already does) |
| S3 | **No Google token is kept** (story decision 2, SC-18) | The access token is a local variable of the callback. No refresh token (`access_type=online`). One call to the token endpoint and one to the events endpoint per meetup | Keeping a refresh token: a long-lived secret for the day the event might need an edit, which is out of scope |
| S4 | **Credentials.** Organizer routes elsewhere also accept the admin session | These three routes accept the **organizer session only**. The admin cookie alone is `401`, and an admin cannot start a flow (ERD E6). Meetups with no account (samples) and other organizers' meetups answer `404` | Admin allowed: the event would land in whichever Google calendar the admin chose |
| S5 | **A new error code for "the owner has not connected Google"** (the story says `503 NOT_CONFIGURED`; the catalog has `UNAVAILABLE`, defined as only a refused connection and retryable) | Add **`NOT_CONFIGURED`**, HTTP `503`, **not retryable**, to the catalog (a constant in `apikit`, §2.3). A client must not retry it: only the owner's keys change it | `UNAVAILABLE` + a detail: clients retry `UNAVAILABLE` after a wait, and here a retry can never succeed |
| S6 | **A new `CONFLICT` detail**: `ALREADY_CREATED` (SC-24), added to the closed set in §2.3. `NOT_LOCKED_YET` already exists and is reused (SC-11) | As stated | Reusing `ALREADY_LOCKED`: it means the time-and-venue lock and the page branches on it |
| S7 | **Where the browser lands after Google** | The callback is a browser navigation, not an API call: it never answers JSON. It answers `303 See Other` with a **relative** `Location` (`/meetups/{id}?calendar=created`, `…=denied`, `…=failed`, or `/meetups?calendar=failed`) so it works behind any host. The outcome is a query value the page reads once and removes (already built) | An absolute redirect from `APP_PUBLIC_URL`: wrong whenever the variable is empty or misspelled, and the page is same-origin anyway |
| S8 | **`redirect_uri`** (story decision 8) | `${APP_PUBLIC_URL}/api/v1/integrations/google/callback`. When `APP_PUBLIC_URL` is empty it is derived the same way **in both steps** from `X-Forwarded-Proto` and `X-Forwarded-Host` (else `Host`), because Google refuses an exchange whose `redirect_uri` differs from the one sent at the start. The value is trimmed of a trailing `/`. The same base builds the `/join/<code>` link in the event description | Storing the redirect_uri in the pending row: not needed when both steps compute it identically, and a stored value would pin a host the deployment may have changed |
| S9 | **Event content** (story decision 4) | `venues` has **no address column** (name, `area`, …), so the location is **`{venue name}, {area}`** (just the name when `area` is empty), not "name and address" | Adding an address column: out of scope for this story and the site shows only `area` today |
| S10 | **`Asia/Ho_Chi_Minh`, two hours** | `start.dateTime` = `final_slot` rendered in the business zone as RFC 3339 (`2026-12-26T15:00:00+07:00`), `start.timeZone` = `Asia/Ho_Chi_Minh`; `end` = start + 2 h, same zone. Built with `bizclock`'s location, never the process's | Sending UTC: Google would show the right instant but the event's own zone would be wrong for a guest abroad |
| S11 | **Idempotent insert** | The event is inserted with a **client-chosen `id`** = `"chot"` + lowercase hex of `sha256("chot:" + meetup id)` (68 chars, characters `0-9a-f`, valid base32hex as Google requires). A retry after a crash between Google's answer and our `UPDATE` therefore gets `409` from Google, and the callback then `GET`s that event and stores its `htmlLink`. A `cancelled` event read back this way is a failure (the organizer deleted it) | No client id: a crash in that window would leave an event in the calendar and the page offering to make a second one |

### 1.1 What this story changes in the merged text

| Merged text | After this story |
|---|---|
| §3.9 row "MTG-012 sending reminders, MTG-013 Google Calendar event and email invites — AFTER LAUNCH, no endpoint…" | MTG-012 **sending** stays AFTER LAUNCH. **MTG-013 has three endpoints**, §3 below |
| §4 "No queue, no worker … the Google Calendar event are AFTER LAUNCH" | The Google event is built in the request, not by a job. Still no queue and no worker |
| §5 "There is no third-party call" and the credentials list | **One third party: Google** (§4 below). Variables added: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `APP_PUBLIC_URL`; test-only `GOOGLE_AUTH_URL`, `GOOGLE_TOKEN_URL`, `GOOGLE_CALENDAR_API_URL` |
| §8 "Reminders, Google Calendar event, online payment — additive when built — new endpoints and new `request_secret`s then" | This is that addition (the Google event only) |
| §2.3 catalog / `CONFLICT` detail codes | `NOT_CONFIGURED` (503) and `ALREADY_CREATED` added |
| §2.7 rate limits | One row added: 10 / hour / organizer account on `POST /v1/meetups/{id}/calendar-event` |
| `docs/architecture/overview.md` "AFTER LAUNCH" paragraph | Updated in this PR: the Google event is built; reminders, Zalo and payment stay |

## 2. Shapes

**Calendar-event status** (the body of `GET`):

```json
{ "available": true, "created": true, "event_url": "https://www.google.com/calendar/event?eid=…", "invited": 3 }
```

| Field | Type | Meaning |
|---|---|---|
| `available` | boolean | `true` exactly when both `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` are non-empty (SC-5). Independent of `created` |
| `created` | boolean | `true` exactly when `meetups.google_event_id` is set (SC-27). The only source of "Event created" |
| `event_url` | string | The event's link when `created`, **`""` when not** (never `null`; the mock always sent a url). The page reads it only when `created` |
| `invited` | integer | `meetups.google_invited`; `0` when not created |

**Start request** (`POST` body): `{"emails": ["a@example.com", "b@example.com"]}`. `emails` is **optional** (absent, `null` or `[]` mean no guests, SC-10), an array of strings. No other field (`UNKNOWN_FIELD` → 400). The client splits the typed text on commas, semicolons and newlines and trims; the server trims again and does not split.

**Start answer**: `{"url": "https://accounts.google.com/o/oauth2/v2/auth?client_id=…&redirect_uri=…&response_type=code&scope=https%3A%2F%2Fwww.googleapis.com%2Fauth%2Fcalendar.events&access_type=online&state=…"}`. The query holds exactly these six parameters. `url` is the only key.

## 3. Endpoints

Universal: `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint, and `400 MALFORMED_REQUEST` on the one with a body. Not repeated per route. Every response of the three routes carries `Cache-Control: no-store` and `X-Request-Id`.

### 3.1 `GET /v1/meetups/{id}/calendar-event` — what the block draws

**Purpose** — whether the block can start, and whether an event exists. **Traces to** — MTG-013 pt 2 (SC-4, SC-5, SC-6, SC-23, SC-27). **Auth** — organizer of `{id}` (S4). No body; no query parameter is defined (any → `422 UNKNOWN_PARAMETER`). Allowed for a meetup in **any** status (the page shows the block only after the lock, SC-2, but the read is harmless).

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `id` | path | string | yes | a meetup id |

**Success** — `200`, the body of §2. Reads no external system and calls no Google host.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no, unknown or ended organizer session (the admin cookie alone counts as none) |
| `NOT_FOUND` | 404 | — | unknown id; another organizer's meetup; a meetup with no account (SC-6) |
| `VALIDATION_FAILED` | 422 | `UNKNOWN_PARAMETER` | an undefined query parameter |
| `INTERNAL` | 500 | — | a query failed |

### 3.2 `POST /v1/meetups/{id}/calendar-event` — "Create event and invite"

**Purpose** — store the guest emails for ten minutes and answer the Google consent address. **Traces to** — MTG-013 pt 1 (SC-8…SC-14, SC-24, SC-28). **Auth** — organizer of `{id}` (S4). **Request** — §2. Creates **no event**: only the callback does (§3.3).

**Order of checks** (first that fails wins; the earliest ones need no database): session `401` → keys missing `503 NOT_CONFIGURED` → `Content-Type` and strict body `400` → emails `422` → meetup by id and ownership `404` → state (`NOT_LOCKED_YET`, `ALREADY_CREATED`) `409` → the organizer's allowance `429` → work. The allowance (10 per hour per account, in memory, key = the account id) is consumed **only by a request that reaches the work**, so a refused request does not burn it (the project's rule for the adds limiter).

**Work**, in one transaction: sweep expired pending rows (ERD Q2); make `state` = 32 bytes from `crypto/rand`, base64url, 43 characters; upsert the pending row with `sha256(state)`, the organizer's account, the cleaned emails and `expires_at = now + 10 min` (Q3); commit; answer `200 {"url"}`. Repeating the request replaces the pending row, and the earlier `state` stops working (ERD E5).

**Emails** — cleaned before anything is stored: each trimmed; must be a bare address (`net/mail.ParseAddress` with no display name and `Address` equal to the trimmed input), at most 254 characters, with a dot in the domain; compared **case-insensitively** and stored lower-cased; a repeat counts once for the *duplicate* rule, which is an error, not a merge (SC-9: "a duplicate … 422"). More than 20 → error. Every problem is reported once, together:

| `details[].code` | `field` | Trigger |
|---|---|---|
| `INVALID_FORMAT` | `emails` | at least one entry is not a valid address (the message names the first) |
| `NOT_UNIQUE` | `emails` | the same address twice, in any case |
| `TOO_MANY` | `emails` | more than 20 entries |

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no organizer session |
| `NOT_CONFIGURED` | 503 | — | `GOOGLE_CLIENT_ID` or `GOOGLE_CLIENT_SECRET` empty (SC-12). Nothing stored, no Google request |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` where applicable | not JSON, wrong `Content-Type`, an `emails` that is not an array of strings, any other field, body over 64 KiB |
| `VALIDATION_FAILED` | 422 | `INVALID_FORMAT`, `NOT_UNIQUE`, `TOO_MANY` on `emails`; `UNKNOWN_PARAMETER` for an undefined query parameter | SC-9. Nothing stored, no redirect address |
| `NOT_FOUND` | 404 | — | unknown id; another organizer's meetup (SC-12) |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` | the status is `polling` (SC-11) |
| `CONFLICT` | 409 | `ALREADY_CREATED` | `google_event_id` is set (SC-24) |
| `RATE_LIMITED` | 429 | — | the 11th request in an hour from one account; `Retry-After` in seconds (SC-13) |
| `INTERNAL` | 500 | — | a query failed |

### 3.3 `GET /v1/integrations/google/callback` — Google's return, creates the event

**Purpose** — finish the flow Google just sent the browser back from, and send the browser to the meetup. **Traces to** — MTG-013 pt 1 (SC-15…SC-22, SC-28). **Auth** — the organizer's session cookie, which the browser sends because this is a top-level navigation and the cookie is `SameSite=Lax`; plus the single-use `state`. No JSON body is ever written: **every outcome is a `303` with a relative `Location`** (S7).

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `state` | query | string | yes | the value from the start |
| `code` | query | string | one of `code`, `error` | Google's authorization code. Never logged |
| `error` | query | string | one of `code`, `error` | `access_denied` when the organizer pressed Cancel or denied |

Other query parameters (`scope`, `authuser`, `prompt`, `hd`, …) are **ignored**: Google adds them and they are not ours to refuse. This is the one route of the service that does not answer `422 UNKNOWN_PARAMETER`.

**Order of work** — the first that fails wins, and the pending row is consumed at step 2 whatever happens after it (single-use, SC-14):

| Step | Rule | Outcome of a failure |
|---|---|---|
| 1 | no `state`, or an organizer session absent | `/meetups?calendar=failed`; nothing consumed, nothing created |
| 2 | consume the pending row: `DELETE … WHERE state_hash = sha256(state) RETURNING …` (ERD Q4) | no row (unknown, used, replaced by a later press) → `/meetups?calendar=failed` |
| 3 | `expires_at` not past (`bizclock.Now()`) | `/meetups?calendar=failed` |
| 4 | the session's account equals the row's `account_id` (SC-19) | `/meetups?calendar=failed`; **nothing is created** |
| 5 | `error` present | `access_denied` → `/meetups/{id}?calendar=denied` (SC-20); any other value → `/meetups/{id}?calendar=failed` |
| 6 | `code` present | else `/meetups/{id}?calendar=failed` |
| 7 | take the meetup's advisory lock (ERD §5); read the meetup (Q5); it must still be the account's and not `polling` | else `…=failed` |
| 8 | `google_event_id` already set | `/meetups/{id}?calendar=created`, **no call to Google** (SC-22) |
| 9 | exchange the code (§4.1), insert the event (§4.2), validate the returned link | any failure → `/meetups/{id}?calendar=failed`; nothing stored; the log says why without the code or token (SC-21) |
| 10 | store id, link, count (Q6); commit | `/meetups/{id}?calendar=created` (SC-15) |

Responses carry `Cache-Control: no-store` and `Referrer-Policy: no-referrer`. The route does not echo any query value into the `Location`.

| Outcome | HTTP | `Location` |
|---|---|---|
| created, or already created | 303 | `/meetups/{id}?calendar=created` |
| organizer denied | 303 | `/meetups/{id}?calendar=denied` |
| Google refused, timed out, state replayed on the right meetup but the event cannot be made | 303 | `/meetups/{id}?calendar=failed` |
| `state` unknown, expired or used; no session; another account's session | 303 | `/meetups?calendar=failed` |
| a database failure | 303 | `/meetups/{id}?calendar=failed` when the meetup is known, else `/meetups?calendar=failed`; the cause is logged with the request id (the browser must never be left on a JSON error page) |

`/meetups` (the list) ignores `?calendar=`; the stray parameter stays in that address. Accepted: it is harmless and SC-19 fixes the address.

## 4. Google, the one external system

| Aspect | Decision |
|---|---|
| Flow | OAuth 2.0 authorization code, **server-side**, one organizer account at a time. Scope **`https://www.googleapis.com/auth/calendar.events`** only. `access_type=online`; no `prompt`, no `login_hint` |
| Endpoints | Consent `https://accounts.google.com/o/oauth2/v2/auth`; token `https://oauth2.googleapis.com/token`; events `https://www.googleapis.com/calendar/v3`. Each is overridable by `GOOGLE_AUTH_URL`, `GOOGLE_TOKEN_URL`, `GOOGLE_CALENDAR_API_URL` **only when `APP_ENV` is not `production`** (the same inertness rule as `BUSINESS_NOW`); the backend tests point them at an `httptest` stub |
| Timeout | **10 s for the whole Google part** (token + insert + a possible read-back), one context deadline; the HTTP client follows no redirects and reads at most 1 MiB of any answer |
| Retry | **None** inside a request. A failure is reported to the organizer, who presses again; S11 makes that safe |
| Secrets | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` (declared in the console; `.env.example` lists the names without values). The secret goes only in the body of the token request to Google; it is never in a URL, a log line or an answer |
| On failure | `Location …calendar=failed`; log line = request id, meetup id, step (`token`, `insert`, `read-back`), HTTP status and Google's `error`/`reason` word (for example `accessNotConfigured`, `invalid_grant`). Never the code, the token, the state, an email or the response body |
| Owner's side | Redirect URI registered at Google (`request_setup`), Calendar API enabled, test users added while the app is in "Testing" status (declared in the console) |

### 4.1 Token exchange

`POST {token url}` with `Content-Type: application/x-www-form-urlencoded`: `code`, `client_id`, `client_secret`, `redirect_uri` (S8), `grant_type=authorization_code`. Success is a `2xx` with a non-empty `access_token`; anything else is a failure. The token is used for 4.2 and dropped.

### 4.2 Event insert

`POST {api url}/calendars/primary/events?sendUpdates=all` with `Authorization: Bearer <access token>` and a JSON body:

| Field | Value |
|---|---|
| `id` | S11 |
| `summary` | `meetups.title` |
| `description` | `meetups.description`, a blank line, then `{base}/join/{code}` (just the link when the description is empty) |
| `location` | S9 |
| `start`, `end` | S10 |
| `attendees` | one `{"email": …}` per pending address; omitted when none |
| `reminders` | `{"useDefault": true}` |

The organizer is the event's owner because it is created on their primary calendar. `sendUpdates=all` makes Google email every attendee (SC-17). The answer's `htmlLink` is the stored `event_url`; it must be an `https` address (`http` only when the base URLs are overridden outside production), otherwise the event counts as failed rather than storing a link the page would render as `href`. `409` from Google → S11's read-back.

## 5. Package seams (`internal/integrations`)

```go
// Config is read once at start from the environment. Empty ClientID or ClientSecret
// makes Available false: status says so and start answers NOT_CONFIGURED.
type Config struct {
    ClientID, ClientSecret, PublicURL string
    AuthURL, TokenURL, APIURL         string // Google's, unless overridden outside production
}

func ConfigFromEnv() Config

type Deps struct {
    Pool     *pgxpool.Pool
    Sessions Sessions        // Account(r) (accountID string, ok bool, err error): organizers only
    Config   Config
    Starts   *ratelimit.Limiter // nil makes ratelimit.New(10, time.Hour)
    Timeout  time.Duration      // Google's budget; 0 means 10 s (a test shrinks it to prove the timeout)
}

func Register(mux *http.ServeMux, d Deps)
//   GET  /v1/meetups/{id}/calendar-event
//   POST /v1/meetups/{id}/calendar-event
//   GET  /v1/integrations/google/callback
// The first two have a literal tail after /v1/meetups/{id}/, as lock and lock-orders do, so ServeMux
// selects them over data's /v1/{collection}/{id}. Nothing is mounted under /api.
```

- **Files:** `integrations.go` (Register, Deps, Config, helpers), `status.go`, `start.go`, `emails.go` (cleaning and the three detail codes), `callback.go`, `google.go` (the two Google calls and the stub-friendly URLs), and tests. `server.Handler` adds `integrations.Register(mux, integrations.Deps{Pool: pool, Sessions: organizers, Config: integrations.ConfigFromEnv()})`; `Sessions` is the **organizer** half only (`auth.Sessions`), which is how S4 holds.
- **Clock and randomness:** `bizclock.Now()`; `crypto/rand` for the state. No `now()` in SQL.
- **Errors:** `apikit.E`/`apikit.Fail`. Add `CodeNotConfigured = "NOT_CONFIGURED"` to `apikit`'s constants and the `ALREADY_CREATED` detail string to the module; no other change to `apikit`.
- **Logging:** the request id, the meetup id, the step and the outcome. Never a code, a token, a state, a secret, an email or a name.
- **Environment** (`code/backend/.env.example`, no values for secrets): `GOOGLE_CLIENT_ID=`, `GOOGLE_CLIENT_SECRET=`, `APP_PUBLIC_URL=` (plain, non-secret; empty = derived from the request, S8) and, commented as test-only, `GOOGLE_AUTH_URL`, `GOOGLE_TOKEN_URL`, `GOOGLE_CALENDAR_API_URL`.

## 6. What changes in the frontend

One new client file, and the component's import line plus a small mapping. Routes, markup, tokens and the `content.json` words from PR #53 are unchanged. Every difference from the approved UI is listed.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/after-launch-bookings-in-your-google-calendar.ts` (the story's own). It exports `readCalendarEvent(id)`, `startCalendarEvent(id, emails)`, `splitEmails(raw)` (moved here from the mock, as the UI review asked) and the type `CalendarEventStatus`. `GET`/`POST` go to `{VITE_API_URL ?? "/api"}/v1/meetups/{id}/calendar-event` with `credentials: "include"`; the `POST` has `Content-Type: application/json` and body `{emails}` (omitted when none is typed), **no retry**. The mock module is **deleted**; `CalendarEventBlock.tsx` changes its import only | The story's single swap point (S2) |
| F2 | `startCalendarEvent` returns the mock's `StartResult`: `200` → `{ok:true, url}`; `422` → `{ok:false, reason:"emails"}`; `409 ALREADY_CREATED` → `{ok:false, reason:"created"}`; `503 NOT_CONFIGURED` → `{ok:false, reason:"unavailable"}`; `409 NOT_LOCKED_YET`, `429` and anything else → `{ok:false, reason:"failed"}`; `401` calls `sessionLost()` (as the sibling clients do) and rejects | Stable states the block already draws |
| F3 | **Two reasons are new** (`created`, `unavailable`). In `CalendarEventBlock.start()`, when `res.reason` is one of them, **re-read the status** (`readCalendarEvent`) instead of setting a notice: the block then shows "Event created" or "Not available yet…", which are the server's facts (SC-24, SC-27). `reason: "emails"` and `"failed"` behave as built | Without it a second tab's `409` would show the failure line while an event exists |
| F4 | `readCalendarEvent` rejects on any non-`2xx`; `401` calls `sessionLost()`. The block's existing `catch` shows the "could not create" line, which is the only error word the design has for a failed read. No content key is added | Nothing new to word |
| F5 | The mock's `available: true` is gone: the "Not available yet" state (SC-4) is now driven by the server's `available`, as the PR already assumed | S2 |
| F6 | The block's client-side email check of the mock (`EMAIL` regex, duplicate and 20 limit) is **not** kept: the server's `422` is the only rule (one source). The client only splits and trims. `gcalEmailsInvalid` is shown for every `422` (the review's nit about naming the rule is declined: the three rules are listed in the message already) | Two validators would disagree |
| F7 | Demo/Studio (`useDemo()` true, never on the deployed site): `readCalendarEvent` answers `{available:true, created:false, event_url:"", invited:0}` and `startCalendarEvent` answers `{ok:false, reason:"failed"}` without a request, as the sibling clients do | The Studio draws the block without a session |
| F8 | Tests: `src/test/after-launch-bookings-in-your-google-calendar.test.ts` with `fetch` stubbed — the status mapping, `splitEmails`, each status code of F2, `emails` omitted when empty, no retry, `401` calling `sessionLost`. The return-notice reading (`?calendar=`) is already tested with the component | The rules moved to the server |

## 7. Test obligations (backend)

Real Postgres (`TEST_DATABASE_URL`) through the real `server.Handler`; an `httptest.Server` stands in for Google (consent is never fetched, only its address is checked; the token and events endpoints answer scripted bodies) and is wired through `Config`. A locked-state fixture sets `status = 'scheduled'` on a meetup with `final_slot` and a venue. One organizer session per test; a second organizer for ownership.

1. Status: `available` true/false for each of the two keys empty (SC-5); `created` after a stored event; the other organizer `404`, no session `401`, the admin cookie alone `401`, `?x=1` `422`.
2. Start: the returned address has the six parameters, `scope` exactly `…/calendar.events`, `redirect_uri` per S8 (set and derived), `state` 43 characters, and only `sha256(state)` is in the table (SC-8, SC-14); a second press replaces the first and the first `state` is then refused (E5); expiry at 10 minutes with a fake clock.
3. Start errors: `422` for an invalid address, a case-different duplicate and 21 addresses, all together and nothing stored (SC-9); `{}` and no body start with no guests (SC-10); `409 NOT_LOCKED_YET` on `polling`; `404`; `401`; `503 NOT_CONFIGURED` with the stub receiving **no request** (SC-12); `409 ALREADY_CREATED`; the 11th request in an hour `429` with `Retry-After` (SC-13).
4. Callback, success: the stub sees the token request (`code`, `client_id`, `client_secret`, `redirect_uri`, `grant_type`), then the insert with `Authorization: Bearer`, `sendUpdates=all`, the client id of S11, and a body whose `summary`, `location`, `description` (with `/join/<code>`), `start`/`end` (`+07:00`, `Asia/Ho_Chi_Minh`, two hours apart, whatever the process zone) and `attendees` match (SC-15…SC-17, SC-26); `meetups` holds the id, link and count; the `Location` is `…?calendar=created`; the pending row is gone.
5. Callback, refusals (each with **zero stub calls** unless stated, and nothing stored): unknown, expired, used and replaced `state` → `/meetups?calendar=failed`; another account's session; `error=access_denied` → `denied` and the row deleted (SC-20); `error=server_error` → `failed`; no `code`.
6. Callback, Google failures: token `400 invalid_grant`, events `403 accessNotConfigured`, events `500`, a stub that hangs past `Timeout` (shortened), a link that is not `https`: each ends `…?calendar=failed`, stores nothing, and the captured log contains the reason word and **not** the code, token, secret, state or an email (SC-18, SC-21). Events `409` then a read-back returns the stored link (S11); a read-back `cancelled` is a failure.
7. Race: two callbacks with two different states for one meetup, released together, produce **one** insert at the stub and both end `…?calendar=created` (SC-22).
8. Privacy: the emails are in the pending row only, and after the callback `google_invited` is the count; `meetup_people` is unchanged (SC-28); a source-grep test that no log call in the package receives the code, token or secret variables.
9. Migration: up then down then up on a database with meetups in each status; the `CHECK` refuses an id without a link and a count without an id.

## 8. Contract evolution

| Change | Additive or breaking | Migration path |
|---|---|---|
| Three routes, `NOT_CONFIGURED`, `ALREADY_CREATED` | additive | A client that switches on the closed `CONFLICT` set must treat an unknown detail as display-only (§3.0 already says so) |
| Updating or cancelling the event when the meetup changes, a second event per meetup | additive when built | Needs a stored refresh token (a new table) or a fresh consent each time; both are decisions for that story |
