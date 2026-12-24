# Service contract extension — Suggest time and venue for the next meetup (module `habits`)

Story: `docs/habits/stories/suggest-time-and-venue-for-the-next-meetup.md` · Requirement: HAB-007 · Tables and statements: `docs/architecture/erd/suggest-time-and-venue-for-the-next-meetup.md`

This file **extends** `docs/architecture/services.md` §3.8, which reserved `GET /v1/habits/suggestion`, and `docs/architecture/services/habits-basic-personal-statistics.md` (the credential rule S1, the `person` rule S2, the order of checks S3, caching S6 and the `Register`/`Deps` seams). Those are **reused, not restated**. It does not redefine the error envelope (§2.3), pagination (no list here), the validation boundary (§2.5) or credentials (§2.2). Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` does this already).

## 1. The mock, read and judged, and the decisions

`src/lib/mock/suggest-time-and-venue-for-the-next-meetup.ts` (PR #38) is unreviewed input. `fetchSuggestion(person)` resolves a canned `Suggestion` after 400 ms, or `null` for "no panel". `SuggestionPanel` renders `day`/`part`, `time_reason`, `venue_name`, `venue_reason`, shows its own fixed sentences when the time or the venue is `null`, hides itself on `null`, and shows a one-line error when the promise rejects.

| Mock | Verdict |
|---|---|
| `Suggestion` field names and types (`day`, `part`, `venue`, `venue_name`, `answers_free`, `answers_total`, `visits`, `budget`) | **Matches merged §3.8.** The API keeps them. `day` 0 = Monday … 6 = Sunday; `part` `MORNING` / `AFTERNOON` / `EVENING`; `venue` is the venue id |
| `day`, `part`, `venue`, `venue_name`, `budget` nullable | Kept and made exact in S-S3 (merged §3.8 left nullability open) |
| `time_reason`, `venue_reason` as strings built in the mock (the venue one with the frontend's `budgetLabel`) | **Departs from merged §3.8** (S-S2): the server does not send them; the client builds them from the counts |
| `fetchSuggestion(person)` takes a name | **Departs**: the request carries no name (S-S4). The client's function takes no argument |
| `null` for the no-panel case | Kept: it is the `404` of §2, translated by the client |

### 1.1 Decisions

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S-S1 | **Credential, `person`, order of checks, caching, rate limit** | Exactly habits S1, S2, S3, S6, S7. Only the organizer session `chot_session` opens the route (admin cookie alone → `401`; a guest `X-Edit-Token` without a session → `403`); `person` is optional, only ever confirms the caller (else `403`), is validated before it is compared; `Cache-Control: no-store`, `Vary: Cookie`, `X-Request-Id` on every response; no limiter. The gate (fewer than two settled meetups) is checked **after** the credential and the `person` check, so a stranger learns nothing about a name | A second set of rules for this route: two routes of one page with different `person` behaviour |
| S-S2 | **Reasons.** Merged §3.8 lists `time_reason` and `venue_reason` as strings and says "the reasons are display text; the counts are the contract". The venue reason contains the budget band written as money (`40.000 ₫ – 60.000 ₫`), and the site writes money with `Intl.NumberFormat` through `formatPrice` / `budgetLabel`, whose output depends on the locale (and may use a non-breaking space) | **The server sends the counts and the band key only; `time_reason` and `venue_reason` are removed from the contract.** The client file builds both lines (§4), with `budgetLabel(budget)`, so the money is written by the one formatter SC-22 and the design rely on. The route has no other consumer and was never built, so removing two reserved fields breaks nothing. Merged §3.8 is amended by this file | Keeping the strings on the server: a Go copy of `budgetLabel` that must match the browser's formatting byte for byte, with nothing to fail when they drift |
| S-S3 | **Nullability and the empty variants** | `200` always has every key. Time part: `day` and `part` are both `null` and `answers_free` is `0` when no answer on the organizer's settled meetups ticked any free time (SC-24); `answers_total` is still the number of answers. Venue part: `venue` and `venue_name` are both `null` and `visits` is `0` when no venue passes the budget test (SC-23). `budget` is `null` when no answer holds a budget (SC-10), otherwise the band key applied, **also** when it is `over-90` (no limit) and **also** when no venue passed. Both parts can be `null` at once (two settled meetups, no answers, no venue passing), still `200` | A `404` for the variants: the panel would not show the half that exists (SC-23, SC-24) |
| S-S4 | **No `person` on the wire.** The mock took the name | The client sends no `person` (habits S2: it only confirms the caller). The `person` prop of `SuggestionPanel` stays as the identity that remounts the panel (`key={me}`), so two accounts signed in one after the other in one tab never show each other's suggestion | Sending the name: a parameter that can only ever produce a `403` |
| S-S5 | **The "no panel" rule** | `404 NOT_FOUND` with no `details` when the caller has fewer than two settled meetups (merged §3.8). This is the one deliberate contrast with `GET /v1/habits` (habits S4: "empty is not absent"): there the page always has a body to draw; here the whole panel is absent, and a `200` with nulls would draw a panel the story says must not exist (SC-15, SC-16). The `404` is the same body as the generic unknown-route `404`, so it says nothing about why | `200` with an `eligible: false` flag: a field every reader must remember to test before drawing |
| S-S6 | **Reserved route becomes real** | `GET /v1/habits/suggestion` is registered in `habits.Register` next to `GET /v1/habits`. The literal path is more specific than `GET /v1/{collection}/{id}` of `data`, so `ServeMux` selects it with no pattern conflict | A stub left in `data`: code to delete |
| S-S7 | **Money and time** | No money and no moment is on the wire. The day and part are computed on `bizclock.Name()` in SQL (ERD G3); the client writes them with the design's names (`Saturday afternoon`) from `day` and `part` alone, so the device zone is never involved (SC-5, SC-22) | Sending an instant for the client to bucket: the device zone could move the day |

## 2. Endpoint

### `GET /v1/habits/suggestion`

**Purpose** — one suggested day-and-part and one venue for the signed-in organizer's next meetup, with the counts they rest on. **Traces to** — HAB-007, SC-1 … SC-26. **Auth** — the organizer session (`chot_session`) through `auth.Sessions.Account`; the account id comes from the session only.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `person` | query | string | no | as `GET /v1/habits` (habits §2): trimmed, ≤ 60 characters, given once, must equal the caller's account name by `name_key`, else `403`. The client never sends it. The only query parameter that exists |

No body. Other methods answer the mux's `405` with `Allow` (not part of the contract).

**Success** — `200`, `application/json; charset=utf-8`

```json
{
  "day": 5,
  "part": "AFTERNOON",
  "answers_free": 6,
  "answers_total": 9,
  "venue": "hem-24",
  "venue_name": "Hem 24",
  "visits": 3,
  "budget": "40-60"
}
```

| Field | Type | Rule |
|---|---|---|
| `day` | integer \| `null` | 0 Monday … 6 Sunday, Vietnam clock. `null` with `part` when no answer ticked a free time |
| `part` | `"MORNING"` \| `"AFTERNOON"` \| `"EVENING"` \| `null` | before 12:00 \| 12:00–16:59 \| from 17:00, Vietnam clock. The cell with the most answers free; ties to the earlier day, then the earlier part (ERD G3) |
| `answers_free` | integer | the number of **distinct answers** that ticked a free time in that cell (ERD G2); `0` when `day` is `null`; never greater than `answers_total` |
| `answers_total` | integer | every answer on the caller's settled meetups, with or without ticks and budget |
| `venue` | string \| `null` | the venue id; `null` with `venue_name` when none passes the budget test |
| `venue_name` | string \| `null` | the venue's name |
| `visits` | integer | how many of the caller's settled meetups were at that venue; `0` when `venue` is `null` |
| `budget` | `"under-40"` \| `"40-60"` \| `"60-90"` \| `"over-90"` \| `null` | the most chosen band (ties to the lower), `null` when no answer holds a budget (ERD G4) |

The body holds **no name, no answer text, no dietary text, no bank detail and no share** (SC-18); a test marshals a fixture holding all of them and asserts none appears.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | none | no organizer session (none, unknown, expired, signed out, or only the admin cookie) |
| `PERMISSION_DENIED` | 403 | none | `person` is not the caller's name (SC-18), including `person=` empty; or a well-formed `X-Edit-Token` with no organizer session |
| `NOT_FOUND` | 404 | none | the caller has fewer than two settled meetups (S-S5) |
| `VALIDATION_FAILED` | 422 | `person` `TOO_LONG` | `person` over 60 characters after trimming |
| `VALIDATION_FAILED` | 422 | `person` `INVALID_FORMAT` | `person` given more than once |
| `VALIDATION_FAILED` | 422 | `<name>` `UNKNOWN_PARAMETER` | any query parameter other than `person` |

Universal: `500 INTERNAL` (any failed statement; the detail is logged against `request_id`, never sent), `503 UNAVAILABLE` (refused connection or shutdown). No `409`, no `429`.

**Behaviour in a sequence** — (1) `auth.Sessions.Account(r)`; (2) validate the query (habits S3 step 2); (3) open the `READ ONLY` `REPEATABLE READ` transaction; (4) R0: the account's name, and the `person` comparison → `403`; (5) R1: fewer than two settled meetups → `404`, rolled back; (6) R2 (answers and band), R3 (time cell), R4 (venue, with the band's limit); (7) commit; (8) assemble the body in Go: map `0/1/2` to `MORNING/AFTERNOON/EVENING`, turn the band into its limit (`under-40` 40000, `40-60` 60000, `60-90` 90000, `over-90` none), fill the nulls of S-S3. **Idempotent and side-effect free**: no write, no lock, no counter (SC-14).

**Target** p95 800 ms for a person with 200 meetups on 10 000 (merged NFR, SC-25): five statements, all indexed (ERD §3).

## 3. Package seams (`internal/habits`)

```go
// Register (habits story) gains one line:
mux.HandleFunc("GET /v1/habits/suggestion", d.suggestion)
```

- **Files** (this story adds only these): `suggestion.go` (the handler, using the same `Deps` and the same query validator as `GET /v1/habits`; the pure functions below), `suggestion_read.go` (statements R0–R4 and the one transaction), and their tests. `server.Handler` changes **not at all** (`habits.Register` is already called).
- **Pure, unit-tested without a database**: `bandLimit(key string) (limit int64, ok bool)` (the four keys of ERD G4), `chooseBand(counts map[string]int) (key string, ok bool)` (most chosen non-empty, lower band on a tie, `ok` false when none), `partName(i int) string`.
- **Response struct** uses `json` tags in the exact names above and **no `omitempty`**; nullable fields are pointers (`*int`, `*string`) so `null` is on the wire; counts are `int`.
- **Errors** only through `apikit.Write` / `apikit.Fail`; a `pgx.ErrNoRows` on R0 (the account was deleted meanwhile) is `401`, not `500`; the gate's `404` is `apikit.Fail` with `NOT_FOUND` and no detail.
- **Clock and zone**: `bizclock.Name()` is `$2`; `now()` appears in no statement.
- **Statement timeout**: the request context with the 5 s timeout of merged §2.8; `defer tx.Rollback`.
- **Logging**: `request_id`, account id, the failing statement's number. Never a name, a venue or a count.
- **Tests the story must hold** (real Postgres, as the other modules'): SC-1 (Saturday afternoon wins), SC-2 (tie, earlier day), SC-3 (same day, earlier part), SC-4 (`11:59`/`12:00`/`17:00`, run once with the connection `TimeZone` set to `UTC`), SC-5 (`23:30+07:00` stays Saturday evening), SC-6 and SC-20 (answers of a meetup the caller is not on, and a second organizer's history, change nothing), SC-7 … SC-11 (visits, band skip, highest band, no budget, owner's order), SC-12 / SC-13 (the counts; two ticks of one answer in one cell count once), SC-14 (the transaction is read-only; a grep finds no `INSERT`/`UPDATE`/`DELETE` in the files), SC-15 … SC-17 (`404` for one settled, none, and a `polling` meetup among them), SC-18 (`403` for `person=Khanh`; the body-privacy fixture), SC-21 (`"lan "`), SC-23 / SC-24 (the null variants), the HTTP rows of §2 (401 without a session, 401 with only the admin cookie, 403 with a guest token, the 422s), and a measured run for SC-25.

## 4. What changes in the frontend

The swap is one file and one line; the component's rendering, copy and states do not move.

| # | Change | Why |
|---|---|---|
| F1 | New client **`src/lib/suggest-time-and-venue-for-the-next-meetup.ts`** (the story's own, same basename as the mock) exports `interface Suggestion` (the mock's, **unchanged**, `time_reason` and `venue_reason` kept) and `fetchSuggestion(): Promise<Suggestion \| null>`. `src/lib/mock/suggest-time-and-venue-for-the-next-meetup.ts` is **deleted**. The comment of the mock naming `src/lib/suggestion.ts` is gone with it; the path above is the real one | the mock's names were chosen to make this one file |
| F2 | `fetchSuggestion` sends `GET ${VITE_API_URL ?? "/api"}/v1/habits/suggestion` with `credentials: "include"` and no query. `200` → the body mapped to `Suggestion` with the two lines built **here** (S-S2): `time_reason` = `Free in {answers_free} of {answers_total} answer(s)` (`answer` when `answers_total` is 1, else `answers`; `""` when `day` is `null`); `venue_reason` = `Visited {visits} time(s)` (`time` when 1) followed by ` · fits your usual budget of {budgetLabel(budget)}` when `budget` is not `null`, else ` · no budget applied` (`""` when `venue` is `null`). `404` → resolves `null` (the panel hides; **not** an error and no `console.error`). `401` → the `sessionLost()` the auth story exports (the same call the habits client makes, habits F3), then resolves `null`. Any other status, a rejected `fetch` or an unreadable body → the promise **rejects**, so the panel shows its one-line error (SC-26): unlike the statistics page this component drew an error state | one place writes money; the page already handles all three outcomes |
| F3 | `components/SuggestionPanel.tsx`: its import changes to the new module and the call `fetchSuggestion(person)` becomes `fetchSuggestion()`. `person` stays in the props and in the effect's dependencies as the identity that resets the panel (S-S4). Nothing else in the component changes | the one signature difference |
| F4 | `pages/Habits.tsx` keeps its mount line. Its gate (`past.length >= 2` in the mock-era page, whatever the statistics swap turned it into) is only a hint: the `404` hides the panel when the server disagrees. **If the gate reads `history.length`, it must read `figures.meetups` instead**, because `history` is capped at 500 (habits S5) and a count must be exact | the gate and the server must agree about "two settled meetups" |
| F5 | A frontend test (Vitest, `fetch` stubbed): `200` maps to the reason lines (singular and plural, band and no band, the null variants), no `person` is sent, credentials are sent, `404` resolves `null`, `401` calls `sessionLost`, `500` and a network failure reject | the swap's only logic |

## 5. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-1 … SC-11 | the fields `day`, `part`, `venue`, `visits`, `budget`; ERD G2 – G7 |
| SC-12, SC-13 | `answers_free`, `answers_total`, `visits`, `budget`; F2 builds the sentences |
| SC-14 | the sequence in §2 (read-only); ERD G9 |
| SC-15 … SC-17 | S-S5, the `404` row |
| SC-18 | the `403` row, the privacy sentence under the field table |
| SC-19 | the page's `RequireSignIn` (already mounted) and `401` in F2; no request is made before sign-in |
| SC-20, SC-21 | ERD G1; the session-only account id |
| SC-22 | S-S7, F2 |
| SC-23, SC-24 | S-S3 |
| SC-25 | §2 Target; ERD §3 |
| SC-26 | F2 (rejects → the panel's error line); the panel's layout is the UI's |
