# Service contract extension — Admin sign-in and overview figures dashboard (module `admin`)

Story: `docs/admin/stories/admin-sign-in-and-overview-figures-dashboard.md` · Requirements: ADM-001, ADM-002, ADM-003 · Tables: `docs/architecture/erd/admin-sign-in-and-overview-figures-dashboard.md` (none added)

This file **extends** `docs/architecture/services.md` §3.4 (admin), which already fixes four routes, the overview body and the 401/403/422 answers. It does not redefine the error envelope (§2.3), the pagination scheme (none here: no list), the validation boundary (§2.5), the rate limits (§2.7) or the credential order (§2.2). It records what the merged text leaves open: the judgement of the mock, the exact meaning of every figure, how the admin session and the failure counter are shared with `auth`, the Go seams, and the frontend changes. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. The mock, read and judged

`src/lib/mock/admin-sign-in-and-overview-figures-dashboard.ts` (PR #21) is unreviewed input. Result:

| Mock | Verdict |
|---|---|
| Header comment names `POST /v1/admin/sign-in` | **Wrong path.** The merged contract is `POST /v1/admin/sessions`; the comment is stale and the file is deleted |
| `adminSignIn(email, password): Promise<SignInResult>`, `SignInResult = "ok" \| "refused" \| "limited" \| "unreachable"` | **Kept** as the vocabulary the form draws (`admin.signIn.refused` / `limited` / `unreachable`). **Departs in one place:** the success value also has to carry the account the server answered (`name`), so the form can record the real session. The return type becomes `SignInOutcome` (F2) |
| Organizer addresses refused, empty password refused | Mock behaviour only. The server refuses on `role <> 'admin'` or a wrong password, with one status, code and message (D5) |
| Mock lock-out after 10 refusals per address | Replaced by the server's shared counter (D5) |
| `AdminOverview` (camelCase, flat; `byMonth: [string, number][]`, …) | **Kept as the client type the components render.** The wire shape is the merged snake_case body of §3.3 and `src/lib/…` maps one to the other (F3). Components do not change. Departures in *meaning*, each with its frontend effect, are D1–D4 below |
| `outstanding` counts settled meetups only, recomputing the split in the browser | **Departs.** The server sums the stored `share_amount` of unpaid non-payers on every meetup with a saved bill (D3). Note text changes (F7) |
| `organizers` = distinct organizer **names** | **Departs.** Distinct `account_id` (D1). The mock had no accounts to count |
| `perWeek` buckets by `created_at`, last 8 weeks | **Departs.** Bucketed by the meetup's own instant, last 12 weeks (D2). Label changes (F7) |
| `byMonth` ranked by count, all months | **Departs.** Chronological, the latest 12 months that have a meetup (D4). The component keeps the order it is given |
| `byKind`, `byVenue` ranked by count, ties by name, no cap | Kept in meaning; the server caps at 10 (D4) |
| `useAdminOverview(): { overview: AdminOverview \| null; loading: boolean }`, `null` for unreadable | **Kept exactly.** `AdminOverviewView` takes the same props |
| `going / notGoing / noAnswer` over the loaded responses | Kept in meaning, now over **all** responses: `going`, `not-going`, `pending` (D6) |
| Figures taken from the first 500 / 200 / 100 records of each list | **Departs by design.** The server counts every row (SC-20); no page size is involved |

## 2. Decisions

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| D1 | "Organizers: the number of distinct organizers who created a meetup" (ADM-003 pt 1) | `count(DISTINCT meetups.account_id)`; a meetup with no account (the sample meetups, and any an admin adds by hand) adds none. SC-19 "two organizers have created meetups → 2" holds on a database that also holds the sample meetups | Counting distinct `organizer` display names: two organizers who type the same name count once, one organizer who edits a name counts twice, and the sample organizers would be counted as people who use the product |
| D2 | Which date puts a meetup in a **week**? The page says "created per week", SC-25 / ADM-003 AC-10 say a slot of `2026-12-31T23:30+07:00` counts "in the week of Monday 2026-12-28" | The **same instant as the month**: `final_slot`, else the first proposed slot (position 1), on the Vietnam calendar; week = Monday 00:00 → Sunday 23:59 local; `week_start` is the Monday date. The heading reads "Meetups per week" (F7) because "created" would be false for this figure | Bucketing by `created_at`: AC-10 cannot be met (a creation date is not a slot) and the figure would say when a meetup was typed in, not when people meet. **Flag for PM:** SC-28 and SRS ADM-003 pt 3 say "created"; this design keeps the testable criterion (AC-10) and corrects the word |
| D3 | "Outstanding": ADM-003 says "over meetups with a saved split", the mock only counted settled ones | The merged contract stands: `sum(share_amount)` of people who are not the payer and not ticked paid, on every meetup with `bill_total > 0` (a saved bill), whatever its status. Money is a JSON integer of VND | Settled-only (the mock): a settled meetup normally owes nothing (settling needs every tick, BILL-003 pt 4), so the figure would read `0 ₫` in normal use |
| D4 | Window and size of the charts | `meetups_by_month`: the latest 12 months **that have a meetup**, ascending. `meetups_per_week`: the latest 12 such weeks, ascending (a week with no meetup is absent, not `0`). `cups_by_kind`, `meetups_by_venue`: top 10 by count descending, ties by name then id. `meetups_by_status`: always the four, in lifecycle order. An empty chart is `[]` (all-zero statuses and RSVP also read "Nothing yet": the component hides a list whose numbers are all 0) | A fixed 12-calendar-month axis with zero-fill: pads the chart with empty rows for a product whose first meetup was last week |
| D5 | Sign-in vs `auth` | Same work, same order, same answers as `POST /v1/sessions` (`auth` design §2.3 steps 1–8, A4, A5, A7), with three differences: the account must have `role = 'admin'` (any other row is treated as absent); the cookie is `chot_admin_session` and the session `kind` is `admin`; the 200 body carries `role: "admin"`. **One** `ratelimit.Failures` instance (10 failures / 15 min per normalised email) is created by `server` and given to both modules, so failing at `/sign-in` and at `/admin/sign-in` for the same email draw on one allowance (merged §2.7). A dummy bcrypt hash of the same cost is computed once at start by this module (`password.Hash("…")`, ~0.25 s) and checked for an unknown email or a non-admin row, so timing does not tell the cases apart | Two counters: ten guesses at each door. Importing `auth`'s dummy hash: a dependency between the two modules for one string |
| D6 | What do "going / not going / no answer" count? | Rows of `responses` by `rsvp`: `going`, `not-going`, `pending` (wire `going`, `not_going`, `pending`). `answers_collected` is the number of `responses` rows, so `going + not_going + pending = answers_collected`. A person on a meetup who has no response row is in none of them | Counting `meetup_people`: the organizer's own row is on every meetup and would inflate "no answer" |
| D7 | What is an "order" in "across {n} orders"? | One row of `orders` (an order line), the unit the management list "Drink orders" shows. `cups.total` is `sum(qty)` | Grouping lines into one order per person per meetup: the admin list would then disagree with the card |
| D8 | Consistency of the page | The ten aggregates run in one `REPEATABLE READ, READ ONLY` transaction under the request context (5 s statement timeout, merged §2.8), so "Meetups 7 / 4 in progress" and the status chart never describe two instants | Ten independent statements: a meetup created between two of them makes the cards and the charts disagree |
| D9 | Sessions of kind `admin` | The same rules as `auth` S1–S5 and S8, for the admin cookie only: 32 random bytes, base64url, sha256 stored; `HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000`, `Secure` behind HTTPS; sliding 30 days, bump at most once a minute; a present-but-dead cookie is expired in the response; sign-in revokes **the admin cookie's** old session in the same transaction; sign-out deletes that row. The two cookies never interact: sign-in and sign-out here never read or touch `chot_session` (SC-8). Idle admin rows are purged inside each admin sign-in transaction (ERD §3 query 6) because `auth.StartPurge` deletes organizer rows only | A second hourly ticker for one or two rows |
| D10 | 401 vs 403 and who answers it | Judged admin-first (merged §2.2): a valid admin cookie passes, whatever else is present. Otherwise a valid organizer session → `403 PERMISSION_DENIED`, nothing → `401 UNAUTHENTICATED`. `admin` answers its own routes through `Guard`; `data` answers the generic writes through its own `Credentials` seam (it must not import `admin`, `data` design S2) and `admin.Sessions` is what implements the admin half of that seam. The two implementations apply the same rule and are tested against the same fakes in `server_test` (SC-15) | One `Guard` imported by `data`: breaks `data`'s "never import admin/auth" seam |
| D11 | Rotation of `ADMIN_EMAIL` / `ADMIN_PASSWORD` | The ERD §2.1 rules: the pair is the only admin; a new password takes effect at the next boot; an old admin address is removed | See ERD E2 |

## 3. Go seams (package `internal/admin`)

```go
func Register(mux *http.ServeMux, d Deps)          // mounts the four routes of §4
type Deps struct {
    Pool      *pgxpool.Pool
    Failures  *ratelimit.Failures                  // the one instance shared with auth (§2.4 of the auth design)
    Organizer OrganizerLookup                      // auth.Sessions; nil until auth is wired = "no organizer session"
}
type OrganizerLookup interface {
    Account(r *http.Request) (accountID string, ok bool, err error) // the same method as data.Credentials
}
func Seed(ctx context.Context, pool *pgxpool.Pool) error            // ERD §2.1; returns nil when it skips
type Sessions struct{ Pool *pgxpool.Pool }
func (s Sessions) IsAdmin(r *http.Request) (bool, error)             // data.Credentials' admin half: cookie chot_admin_session, kind 'admin', 30 days idle; bumps last_used_at, never writes headers
type Guard struct{ Sessions Sessions; Organizer OrganizerLookup }
func (g Guard) Require(w http.ResponseWriter, r *http.Request) bool  // true = admin; false = 401/403 already written (D10)
```

`ratelimit.Failures` is specified in the `auth` design (§2.4: `NewFailures(limit, per)`, `Begin(key) (ok, wait)`, `Succeeded(key)`, in `internal/ratelimit/failures.go`). Whichever of the two backend stories merges first adds that file exactly as specified there; the second uses it unchanged. `server.Handler` creates the instance once, passes it to `auth.Register` and `admin.Register`, calls `admin.Seed` after `db.Migrate`, and wires `data.Deps.Creds` to a struct whose `IsAdmin` is `admin.Sessions.IsAdmin` and whose `Account` is `auth.Sessions.Account` (`NoCredentials` for the half whose module is not merged yet — a safe 401). `Organizer` is the same `auth.Sessions` value.

The sliding cookie is re-issued by the routes that hold a `ResponseWriter` (`GET /v1/admin/sessions/current`, the overview). A `data` write carries the admin through `IsAdmin` only, which bumps the row but cannot set a header; the page's probe on load and on focus (F5) re-issues the cookie, so an admin who is active in the lists does not lose the cookie at day 30.

**Logging.** No body, cookie, header, email or hash is logged. Events carry `request_id` and the event name only: `admin_sign_in`, `admin_sign_in_refused`, `admin_sign_in_blocked`, `admin_sign_out`, `admin_overview_refused` (with 401/403), `admin_seed_invalid`, `admin_seed_email_is_organizer`. Query failures log the wrapped error against `request_id`; the client gets the envelope only.

Every response of the four routes carries `Cache-Control: no-store`.

## 4. Endpoints

Universal: `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint; `400 MALFORMED_REQUEST` on the one endpoint that takes a body (unknown field → `UNKNOWN_FIELD`, wrong or missing `Content-Type: application/json`, body over 64 KiB); `X-Request-Id` echoed; `Cache-Control: no-store`. The four routes are those of merged §3.4; the tables add every status and detail code.

### 4.1 `POST /v1/admin/sessions` — admin sign-in

**Auth** none · **Traces to** ADM-001, SC-2…5, SC-8, SC-10 · body `{"email","password"}` (strings; any other field → `400`).

**Work, in order** (the `auth` design §2.3 with D5's differences): (1) `Content-Type` → `400`; (2) strict decode → `400`; (3) `email` empty after trimming, or `password` empty → `422`, nothing counted; (4) normalise the email (trim, lower-case); malformed or over 120 characters → `401 INVALID_CREDENTIALS`, **not counted** (no limiter key is made from junk); (5) `Failures.Begin(email)` → over the limit → `429` with `Retry-After`, **before any password work**, so the right password is refused for the rest of the window; (6) load the account by email, a row with another role counts as absent; (7) `password.Check`, or the dummy check for an absent row — a password of any length is simply compared and fails (never `422`: the answer must not teach a password policy); (8) wrong → keep the counted attempt, `401`; right → `Failures.Succeeded(email)` and **one transaction** that purges idle admin sessions (ERD §3 query 6), revokes the session of the request's `chot_admin_session` if any, and inserts the new one.

**Success** — `200`, `Set-Cookie: chot_admin_session=<43 chars>; HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000` (+ `Secure` over HTTPS), body:

```json
{ "account": { "email": "owner@example.com", "name": "Admin", "role": "admin" } }
```

The stored email and name; never the hash, the session id or the token.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `VALIDATION_FAILED` | 422 | `email` / `password` `REQUIRED` | either empty (the email after trimming) |
| `UNAUTHENTICATED` | 401 | `INVALID_CREDENTIALS` (no field) | unknown email, wrong password, an **organizer** account, a malformed or over-length email: one status, one code, one message, the same work and so the same timing (SC-3, SC-4) |
| `RATE_LIMITED` | 429 | — | 10 attempts that did not succeed for this email within 15 minutes, counting failures at `/v1/sessions` too (D5); refused even with the right password (SC-5); `Retry-After` in seconds |

An organizer cookie sent with this request is ignored and left as it is (SC-8). Not idempotent in effect (each success makes a new session); a retry after a lost response signs in again, which is harmless.

### 4.2 `GET /v1/admin/sessions/current` and `DELETE /v1/admin/sessions/current`

`GET` — **Auth** none (it answers who the caller is). `200` `{"account":{"email","name","role":"admin"}}` for a valid admin cookie, else `{"account":null}` — never 401, so the page can probe on load. An organizer cookie alone reads `null`. Applies the sliding rule: the row is bumped and the response re-sends `Set-Cookie` with a fresh `Max-Age` when `last_used_at` is more than a minute old; a present-but-unknown or expired cookie is answered with `Max-Age=0`. A valid cookie whose account row was deleted (ERD E2) reads `null`. Errors: none beyond the universal ones.

`DELETE` — `204`, idempotent, always with an expiring `Set-Cookie`; deletes the row of the cookie's hash if it is a `kind = 'admin'` session. No body is read. After it the same cookie is `401` on a guarded route because its row is gone (SC-9). It never touches `chot_session`.

### 4.3 `GET /v1/admin/overview` — every figure of the dashboard

**Auth** admin (`Guard.Require`, D10). **Traces to** ADM-002, ADM-003, SC-11…13, SC-16…25, SC-28…32. No query parameters. The guard answers **before** the parameters are looked at, so a non-admin never learns the parameter rules.

**Success** — `200` (merged §3.4's body, unchanged in shape; the definitions below are the contract):

```json
{
  "meetups": { "total": 7, "in_progress": 4 },
  "organizers": 2,
  "cups": { "total": 30, "orders": 12 },
  "bills_fully_paid": { "count": 2, "of_settled": 3 },
  "meetups_by_month": [ { "month": "2026-12", "count": 5 } ],
  "cups_by_kind": [ { "kind": "coffee", "cups": 4 } ],
  "meetups_by_venue": [ { "venue": "hem-24", "name": "Hem 24", "count": 3 } ],
  "meetups_by_status": [ { "status": "polling", "count": 1 } ],
  "answers_collected": 9,
  "rsvp": { "going": 4, "not_going": 1, "pending": 4 },
  "outstanding_vnd": 95000,
  "meetups_per_week": [ { "week_start": "2026-12-28", "count": 2 } ]
}
```

| Field | Definition |
|---|---|
| `meetups.total` | every row of `meetups`, sample meetups included, not capped by any page size (SC-20). `in_progress` = `total − settled` |
| `organizers` | D1 |
| `cups.total`, `cups.orders` | `sum(orders.qty)` and the number of `orders` rows (D7); `0` and `0` when there are none |
| `bills_fully_paid` | `of_settled` = meetups with `status = 'settled'`; `count` = those on which every person other than the payer has `has_paid` (the payer is the person whose `name_key` equals `lower(btrim(meetups.payer))`). A settled meetup set by hand without the ticks is in `of_settled` and not in `count` (SC-18) |
| `meetups_by_month` | `{month: "YYYY-MM"}` of the D2 instant on the Vietnam calendar, `count` meetups; D4 window and order |
| `cups_by_kind` | `sum(qty)` per `menu_items.kind`, kind `''` left out; top 10, cups descending, ties by kind |
| `meetups_by_venue` | `{venue: venue id, name: venue name, count}` per locked venue; meetups without one are not counted; top 10, count descending, ties by name then id |
| `meetups_by_status` | the four statuses in the order `polling`, `scheduled`, `orders-locked`, `settled`, `count` 0 included |
| `answers_collected`, `rsvp` | D6 |
| `outstanding_vnd` | D3; whole VND, `0` when nothing is owed |
| `meetups_per_week` | `{week_start: "YYYY-MM-DD" (Monday on the Vietnam calendar), count}` of the D2 instant; D4 window and order |

The 31 December 23:30 (+07:00) slot is December and the week starting `2026-12-28`, never January (SC-25): the instant is converted to the Vietnam local time **before** it is truncated. With no meetups at all the numbers are `0`, `meetups_by_status` still lists four zeros, every other list is `[]` (SC-29). No name, dietary text, bank detail, email or token is in the body (SC-32); the venue name is the only text taken from a row.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no valid admin session and no valid organizer session (SC-11); a dead admin cookie is expired in the response |
| `PERMISSION_DENIED` | 403 | — | a valid organizer session and no admin session (SC-12) |
| `VALIDATION_FAILED` | 422 | `UNKNOWN_PARAMETER` (the parameter's name) | any query parameter |

Target p95 800 ms over 10,000 meetups and 100,000 orders (ERD §3: no new index needed; if it is missed, a materialised view, not more indexes).

### 4.4 The guard for the management lists' writes (ADM-002 pt 1)

No endpoint is added. The generic `POST`, `PUT`, `DELETE` of `/v1/{collection}` and `POST /v1/uploads` already answer `401 UNAUTHENTICATED` without a session and `403 PERMISSION_DENIED` with an organizer session (merged §3.1–3.2). This story supplies the working admin half of `data.Credentials` (`admin.Sessions.IsAdmin`) so that "admin" stops being the safe `NoCredentials` answer. SC-15 is therefore tested end to end in `server_test` with a real admin session, a real organizer session and none, against one generic write and the overview. A request that carries both cookies is judged as admin.

## 5. What changes in the frontend

The swap is meant to be small. Components keep their names, props and content keys; every difference from the approved UI is listed and nothing else moves. `src/App.tsx`, `theme.css`, `index.css` are not touched.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/admin-sign-in-and-overview-figures-dashboard.ts` (the story's own, the mock's basename) exports `adminSignIn`, `useAdminOverview`, `AdminOverview`, `SignInResult`, `SignInOutcome`. `src/lib/mock/admin-sign-in-and-overview-figures-dashboard.ts` is **deleted**. Three import lines change: `AdminHome.tsx`, `AdminOverviewView.tsx` (type) and `AdminSignInForm.tsx` | The mock's names were chosen to make this one file |
| F2 | `adminSignIn(email, password): Promise<SignInOutcome>` with `SignInOutcome = { result: "ok"; account: { email: string; name: string; role: string } } \| { result: Exclude<SignInResult, "ok"> }`. `POST ${VITE_API_URL ?? "/api"}/v1/admin/sessions`, `credentials: "include"`, `Content-Type: application/json`. Mapping: `200` → `ok`; `401` and `422` → `refused`; `429` → `limited`; **every other outcome** (rejected `fetch`, `5xx`, unreadable body) → `unreachable` (SC-10). The `navigator.onLine` shortcut of the mock goes: a rejected fetch says the same. `AdminSignInForm` changes in one place: on `ok` it calls `signIn(outcome.account.email, outcome.account.name, "admin")` (the server's answer, not the typed email) and navigates to `/admin`; on anything else it sets `problem = outcome.result` | The form already draws the three messages; the only new fact is the stored name |
| F3 | `useAdminOverview()` does one `GET /v1/admin/overview` on mount (`credentials: "include"`, aborted on unmount) and keeps its return type. `200` → `{overview, loading:false}` through the mapping below; `401` or `403` → `sessionLost()` and `overview: null` (the gate redirects); anything else, a rejected fetch or an unreadable body → `overview: null, loading: false`, which is the "figures cannot be read" state the view already draws (SC-30). No polling: "reload shows it" (SC-23). The hook is still only mounted inside `AdminGate`, so a visitor's browser never sends the request | One shape across the swap |
| F3a | The mapping, in the client only: `meetups ← meetups.total`, `inProgress ← meetups.in_progress`, `settled ← bills_fully_paid.of_settled`, `fullyPaid ← bills_fully_paid.count`, `organizers`, `orders ← cups.orders`, `cups ← cups.total`, `answers ← answers_collected`, `going`, `notGoing ← rsvp.not_going`, `noAnswer ← rsvp.pending`, `outstanding ← outstanding_vnd`, `byMonth ← [month, count]`, `byKind ← [kind, cups]`, `byVenue ← [name, count]` (the venue's name is the label), `byStatus ← [status, count]`, `perWeek ← [week_start, count]`. A value that is not a number makes the whole response unreadable (null), never a zero | Components keep rendering `AdminOverview` |
| F4 | `AdminGate` renders **nothing** while `!useSessionReady()` (no content, no redirect), then redirects to `/admin/sign-in` unless `allowed(session, ["admin"])`; the six lists use the same gate, so no list content shows first (SC-14). Demo/Studio mode keeps working through the `auth` design's F4 | A `null` session while the probe is in flight would redirect every reload |
| F5 | **Delta to `auth` design F3 (`src/lib/session.ts`), the one shared file this story touches:** the probe is chosen by area. On a path that starts with `/admin` the store asks `GET /v1/admin/sessions/current` **only**; elsewhere the order stays organizer first, then admin. The focus re-probe (at most once a minute) uses the same rule | A person with both an organizer and an admin cookie would otherwise read as the organizer on `/admin`, be sent to the door on every reload and could never stay in the management area |
| F6 | `signOut()` (the layout's existing "Sign out" button, unchanged) sends `DELETE /v1/admin/sessions/current` when the cleared session's role was `admin`, as `auth` F3 already says; the gate then redirects (SC-9). A rejected sign-out call is not reported, as for organizers | One button, two kinds of session |
| F7 | `content.json`: `admin.extras.week` becomes "Meetups per week" (D2); `admin.extras.outstandingNote` becomes "unpaid shares on saved bills" (D3). Nothing else is reworded | The two figures now mean what these two words say |

**Order of work.** This story's backend lands after `auth`'s, because F4–F6 call `useSessionReady()` and `sessionLost()` that `auth` F3 adds to `session.ts`. If the admin pull request is cut before that, the Dev rebases on it rather than adding a second session store.

## 6. Requirement and acceptance coverage

| Story criteria | Where it is decided |
|---|---|
| SC-1, SC-7, SC-27, SC-31 (page texts, layout, money format) | already built in the UI; unchanged. Money is sent as integers and drawn by `formatPrice`; weeks start Monday (D2, §4.3) |
| SC-2, SC-4, SC-8 | §4.1 success and 401; D9 (two cookies never interact); F2 |
| SC-3 | §4.1 (role check; the same 401). The admin-at-`/sign-in` half is `auth` A7 |
| SC-5 | §4.1 step 5, D5 (shared counter, refused before the password is looked at); F2 `limited` |
| SC-6, SC-14 | F4, F5; the server refuses the data too (§4.4) |
| SC-9 | §4.2 `DELETE`, F6 |
| SC-10 | F2 `unreachable` |
| SC-11, SC-12, SC-13 | §4.3 table, D10 |
| SC-15 | §4.4 |
| SC-16, SC-17, SC-18, SC-19 | §4.3 definitions (`meetups`, `cups`, `bills_fully_paid`, `organizers`), D1, D7 |
| SC-20 | §4.3 `meetups.total` counts every row |
| SC-21, SC-22 | `cups_by_kind` ranking, `meetups_by_venue` empty list → "Nothing yet" (D4) |
| SC-23 | no cache (`no-store`), no polling (F3), D8 |
| SC-24 | D3, §4.3 `outstanding_vnd` |
| SC-25 | D2, §4.3 closing paragraph |
| SC-26 | card links already built; unchanged |
| SC-28 | status, answers, RSVP, week figures in §4.3; the "per week" wording is D2/F7 |
| SC-29 | §4.3 empty-database paragraph and D4 |
| SC-30 | F3 (`overview: null`) |
| SC-32 | §4.3 privacy sentence; width at 320 px is the UI's, unchanged |

## 7. Open points left to the owner of the next step

| Point | Default in this design | Blocking |
|---|---|---|
| "Meetups created per week" (SC-28, ADM-003 pt 3) versus the slot-based week of AC-10 (D2) | Slot-based; heading reworded to "Meetups per week". PM may restore "created" only by dropping AC-10 | no |
| The sample meetups are counted in every figure, including "Meetups" (D1 shows how organizers differ) | Counted, as the SRS and the merged ERD say; an environment with sample data shows them in the totals | no |
| An admin typing a password at `/admin/sign-in` is limited per email only (merged §2.7); a script rotating emails costs the server one bcrypt comparison each | Accepted, as in the `auth` design; a per-address counter would be a new story | no |
| Several operators | Not supported: the environment pair is the only admin (ERD E2). A second operator is a deployment change | no |
