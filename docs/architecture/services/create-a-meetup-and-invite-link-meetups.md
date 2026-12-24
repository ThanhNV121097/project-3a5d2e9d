# Service contract extension — Create a meetup and invite link: meetups (module `meetups`)

Story: `docs/meetups/stories/create-a-meetup-and-invite-link-meetups.md` · Requirements: MTG-001, MTG-002, MTG-003 · Tables: `docs/architecture/erd/create-a-meetup-and-invite-link-meetups.md`

This file **extends** `docs/architecture/services.md` §3.5 (`POST /v1/my-meetups`, `GET /v1/my-meetups`), which already fixes both routes, their fields and their status codes. It does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5), credentials (§2.2) or the generic collection routes (`site-data-from-the-database.md`). It records the judgement of the mock, the conflicts with the story text, every detail code and case of the two routes, the Go seams, and the frontend changes. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| D1 | The story text says `POST /v1/meetups` creates and "organizer-scoped `GET /v1/meetups`" lists. The merged contract gives the **admin** `POST /v1/meetups` (generic, answers an organizer 403) and the organizer `POST`/`GET /v1/my-meetups` | **The merged contract wins; no route is added or renamed.** Create is `POST /v1/my-meetups`, the organizer's list is `GET /v1/my-meetups?state=`. `POST /v1/meetups` stays the admin's and answers an organizer session `403` (SC-10 asks for 401 *without* a session, which both routes give) | Letting an organizer use `POST /v1/meetups`: two create paths with different rules, and the generic one cannot be made to follow MTG-001 (it takes `organizer`, `status`, `payer` from the caller) |
| D2 | SC-23 / AC-12 say `GET /v1/meetups` "returns only A's meetups". The `data` design (§3 visibility rule) makes the generic list return the caller's own **plus the sample meetups** (`source = 'assumed'`), and nobody else's | **Both are kept and mean different things.** `GET /v1/my-meetups` returns strictly A's own meetups and is what `/meetups` calls (SC-23's "only A's"). `GET /v1/meetups` for A returns A's own and the samples and **never B's**, which is what AC-12 states ("the list holds A's meetup and no meetup of B's"); a test creates one meetup each for A and B and asserts B's id is absent from A's generic list and A's list has exactly one non-sample row | Hiding the samples from the generic list: breaks the home page's and the guest's reads of the samples (DATA-003 pt 4) |
| D3 | `GET /v1/meetups/:id` "404 for another organizer's meetup unless the request carries the invite code" (SC-35, SC-36) | **Already delivered by the generic read** (`data` §4.2/§3): 404 for no session, for another organizer and for a wrong code; 200 with the **public** projection with `?code=<B's code>`; 200 full for the owner. This story adds no route for it and re-asserts it in one test through the real stack | A second by-id route under `meetups`: two visibility implementations that drift |
| D4 | The mock's `createMeetup` takes `organizer` from the session and checks everything in the browser | **The server decides organizer, payer, people, status, split mode, reminder channel, code and `source`; none is accepted from the body** (`400 UNKNOWN_FIELD`). All validation is the server's (§2); the browser keeps only the native `required`/`maxLength` attributes and `MAX_SLOTS`/`MAX_VENUES` for the controls. The mock's `check()` is deleted, so there is one source of truth for the rules and for their messages | Keeping `check()` beside the server's rules: two implementations that disagree at the edges (past = "before now" in one, `IN_THE_PAST` in the other) |
| D5 | The mock's `useMyMeetups` reads the generic `meetups`, `venues` and **all `responses`** (`pageSize: 300`) and filters on the display name `m.organizer === session.name` | **Replaced by two calls to `GET /v1/my-meetups` (`state=open`, `state=settled`) plus the venue names already read from `/v1/venues`.** Filtering by display name is wrong (two accounts may share a name; the server filters by `account_id`), and fetching every response to count them is replaced by `answered_count` on each item | Keeping the generic reads: leaks the counting to the browser, caps at 300 responses, and mis-scopes meetups of a same-named organizer |
| D6 | SC-22 "an edit that sends `code` leaves the stored code unchanged" | Three layers, all leaving the code as it was: `POST /v1/my-meetups` with `code` → `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD`); the admin's `PUT /v1/meetups/{id}` with `code` → `422 NOT_ALLOWED` (`data` §4.3, readonly); an organizer's `PUT` → `403`. The database trigger `trg_meetups_code_immutable` (ERD §3) is the last line. No endpoint in this story edits a meetup | Silently ignoring a sent `code`: a client typo would be accepted unnoticed (§2.5 forbids it) |
| D7 | The mock returns `{ id, code }` and the page reads only those | **The real `201` body is the full Meetup (merged §3.5)**; the client returns `{ id, code }` from it so `NewMeetup` is unchanged | Returning only `{id, code}`: a second shape for one resource, and the next story's "Open the meetup" would refetch what the create already knew |
| D8 | "Past" for a slot | A slot is in the past when its instant, **truncated to whole seconds, is not after `bizclock.Now()`** (equal to now is refused). The mock accepted a slot equal to the current minute | Minute precision: the same instant would be valid in the browser and refused by the server |
| D9 | No per-account cap on the number of meetups (PM assumption) | **Confirmed.** `POST /v1/my-meetups` has no rate limit beyond needing a session; it is not one of the "adds" of §2.7 and does not touch `Deps.Adds` | A cap: not asked for; an organizer's own session is the only abuse boundary the SRS draws |
| D10 | `POST /v1/my-meetups` is not idempotent (§2.6) | The form already disables the button while the call is in flight; the client **does not retry** it and a lost response shows the "could not be created" message with the form kept. The user finds a created duplicate in `/meetups` | An `Idempotency-Key`: no such header exists in this project (§2.6) |

## 2. Endpoints

Universal: `500 INTERNAL`, `503 UNAVAILABLE` on both; `400 MALFORMED_REQUEST` on the `POST` (not JSON, wrong `Content-Type`, a body over 64 KiB, a field of the wrong JSON type, **any field this table does not define** with `details[].code = UNKNOWN_FIELD` — including `id`, `code`, `status`, `organizer`, `payer`, `people`, `account_id`, `split_mode`, `reminder_channel`, `final_slot`, `venue`). Responses carry `Cache-Control: no-store` and `X-Request-Id`. A request carrying only an **admin** cookie is `401` (an organizer route; auth S6) and an admin gains no meetup by calling it.

### 2.1 `POST /v1/my-meetups` — open a meetup

**Purpose** — create a meetup in `polling` and return its invite code. **Traces to** — MTG-001 (SC-1…13), MTG-002 (SC-14…16, 22). **Auth** — organizer session (`chot_session`), resolved by `auth.Sessions.Account`; the account id comes from the session only.

Request body (JSON):

| Field | Type | Required | Rule (trimmed, characters not bytes) | Failure `details[]` |
|---|---|---|---|---|
| `title` | string | yes | 1–80 | `title` `REQUIRED` (empty or blank), `TOO_LONG` (81+) |
| `description` | string | no (default `""`) | ≤ 300 | `description` `TOO_LONG` |
| `slots` | list of strings, RFC 3339 moments, **any offset, the client sends `+07:00`** | yes | 1–10 items; each valid; pairwise distinct as instants after truncation to seconds; each after `bizclock.Now()` (D8) | `slots` `REQUIRED` (absent or `[]`); `slots` `TOO_MANY` (11+); `slots[i]` `INVALID_FORMAT`; `slots[i]` `NOT_UNIQUE` (the later of two equal ones, `i` = its index); `slots[i]` `IN_THE_PAST` |
| `candidate_venues` | list of venue ids | yes, `[]` allowed | ≤ 3; pairwise distinct; each an existing venue | `candidate_venues` `REQUIRED` (key absent or `null`); `candidate_venues` `TOO_MANY` (4+, no per-item errors then); `candidate_venues[i]` `NOT_UNIQUE`; `candidate_venues[i]` `UNKNOWN_REFERENCE` |

Order of work: (1) credential → `401`; (2) `Content-Type` and strict decode → `400`; (3) no-database checks: every rule above except existence, **all problems collected**; (4) one `SELECT … WHERE id = ANY($1)` for the venues' existence, its problems added to the same list; (5) any problem → `422 VALIDATION_FAILED` with every `details[]` entry, nothing written; (6) the write (ERD §2), up to five attempts on a code collision.

**Success** — `201`, `Location: /v1/meetups/{id}`, body = **Meetup — full** (merged §3.0), serialised by the one meetup serialiser that `data` exports (the keys `final_slot` and `venue` are **omitted** while empty, `data` S4):

```json
{
  "id": "6f1c…", "code": "saturday-ca-4k7x", "title": "Saturday catch-up", "description": "",
  "organizer": "Linh", "payer": "Linh", "status": "polling",
  "slots": ["2026-12-26T15:00:00+07:00", "2026-12-27T10:00:00+07:00"],
  "candidate_venues": ["hem-24"], "people": ["Linh"],
  "bill_total": 0, "ship": 0, "discount": 0, "tip": 0,
  "split_mode": "orders", "paid": [], "reminder_channel": "email",
  "updated_at": "2026-12-23T10:19:32+07:00"
}
```

`code` = the rule in ERD §5. `slots` are returned in the order sent, each with `+07:00`, whatever offset was sent.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no, unknown, expired or signed-out organizer session; only an admin cookie |
| `PERMISSION_DENIED` | 403 | — | not produced: a guest edit token is never read on this route, so it is the same as no session (`401`) |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` where applicable | above |
| `VALIDATION_FAILED` | 422 | the table above; `field` is the JSON name or `slots[i]` / `candidate_venues[i]` | one or more rules broken; nothing stored |
| `INTERNAL` | 500 | — | a query failed, or five consecutive attempts all hit `uq_meetups_code` (logged with the request id; practically unreachable: 36⁴ suffixes per prefix) |

The `403` row is listed only to close the question: **this route never answers 403**.

Concurrency and safety: the meetup, its slots, candidates and the organizer's person row are written in one transaction per attempt (all or nothing); a failed attempt leaves no row. Two simultaneous creates cannot share a code (`uq_meetups_code`). The statement timeout is 5 s; a client that disconnects cancels the context and the transaction rolls back.

### 2.2 `GET /v1/my-meetups` — my meetups and history

**Purpose** — the organizer's own meetups with the numbers the cards need; the history list is the same call with `state=settled`. **Traces to** — MTG-003 (SC-23…33, 37, 38). **Auth** — organizer session.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `state` | query | string | yes | `open` (status ≠ `settled`; soonest first) or `settled` (newest first). Order key = `COALESCE(final_slot, the first proposed slot)` ascending / descending, then `id` (ERD §4 Q4) |
| `page` | query | int | no | ≥ 1, default 1 |
| `limit` | query | int | no | ≥ 1, default 12, **clamped to 100 and echoed** (§2.4) |

Any other query parameter → `422 UNKNOWN_PARAMETER` naming it; a repeated `state`, `page` or `limit` → `422 INVALID_FORMAT`.

**Success** — `200`:

```json
{ "items": [ { "…Meetup — full…": "…", "answered_count": 3, "people_count": 5 } ],
  "total": 2, "page": 1, "limit": 12 }
```

Each item is the **Meetup — full** shape of §2.1 plus `answered_count` (the meetup's `responses` rows) and `people_count` (the length of `people`; the card's `n / total`, SC-27: 3 of 5 → 60%). `total` counts every meetup of the organizer in that state. A page past the end is `200` with `items: []` and `total` unchanged; an organizer with no meetup gets `{"items":[],"total":0,"page":1,"limit":12}` (SC-30, SC-32, SC-38).

Only the caller's own meetups, selected by `account_id` (never by the display name); sample meetups, other organizers' meetups and meetups with no account never appear (D2). Moments carry `+07:00` (SC-29).

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no organizer session (SC-10, SC-37) |
| `VALIDATION_FAILED` | 422 | `state` missing or not `open`/`settled` (`state` `REQUIRED` / `NOT_ALLOWED`); `page`/`limit` not a positive integer (`INVALID_FORMAT`); an unknown parameter (`UNKNOWN_PARAMETER`) |

Cost: the fixed seven statements of ERD §4, whatever the page size.

### 2.3 Unchanged routes this story relies on

| Route | Used for | Source |
|---|---|---|
| `GET /v1/venues?limit=…` | the venue chips and names on the cards | `data` §4.1 |
| `GET /v1/meetups/{id}` (with optional `?code=`) | `/meetups/:id` and the not-found state of SC-35/36/37 | `data` §4.2 (D3) |
| `GET /v1/sessions/current`, redirect guard `/sign-in?next=` | SC-10, SC-37 | `auth` §3.3, F5 |

## 3. Package seams (`internal/meetups`)

```go
// Register mounts POST and GET /v1/my-meetups. The literal path is more specific than /v1/{collection},
// so ServeMux selects it; there is no pattern conflict.
func Register(mux *http.ServeMux, d Deps)

type Deps struct {
    Pool     *pgxpool.Pool
    Sessions interface{ Account(r *http.Request) (accountID string, ok bool, err error) } // auth.Sessions
}
```

- **Account read:** the organizer's `name` and `reminder_channel` come from `accounts` through `auth`'s exported read (merged §1.1: `meetups` reads `accounts` only through the owner's function) — **one** query, inside the create's transaction.
- **Serialiser and batched child loader:** the exported ones of `internal/data` (the same code the generic list uses, `data` S4). `my-meetups` never builds a meetup's JSON by hand, so the omitted-key rule and the `+07:00` output exist once.
- **Code maker:** the `data` function (ERD §5). Random bytes from `crypto/rand`, never `math/rand`.
- **Clock:** `bizclock.Now()` for "in the past", `created_at` and `updated_at`; `now()` appears in no SQL.
- **Unknown query/field handling:** `apikit.Decode` (strict) for the body; a small allow-list for the query.
- `meetups.SetStatus` and the later guest endpoints are other stories' code in this package; this story adds only `create.go`, `list.go` and their tests.

## 4. What changes in the frontend

The swap is meant to be one file. Pages keep their names, props and content keys. Every difference from the approved UI is listed; nothing else moves.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/create-a-meetup-and-invite-link-meetups.ts` (the story's own, **same basename as the mock**; the story text names `src/lib/meetups.ts`, which is the shared helper file of other stories and is not the client) exports the mock's names: `createMeetup`, `useMyMeetups`, `MeetupFieldError`, `MAX_SLOTS`, `MAX_VENUES`, `NewMeetupInput`. `NewMeetupForm`, `SlotFields`, `Meetups` and the test change **one import line each**; `src/lib/mock/create-a-meetup-and-invite-link-meetups.ts` is deleted | the mock's names were chosen to make this one file |
| F2 | `NewMeetupInput` **drops `organizer`**; `NewMeetupForm` stops passing it and drops its `useSession` import (D4). `createMeetup` sends `POST {VITE_API_URL ?? "/api"}/v1/my-meetups` with `Content-Type: application/json`, same-origin cookies and the body `{ title, description, slots, candidate_venues }`: `slots` are the `toSlot(day, time)` strings already used (`…+07:00`), `candidate_venues` is the picked ids in the order picked. It returns `{ id, code }` from the `201` body (D7). **No retry** (D10) | one source of truth for the rules and for who the organizer is |
| F3 | Error mapping, to the keys the form already draws. `422`: take the first `details[]`, field name = `field` with `[i]` removed, then `title` (any code) → `errors.title`; `description` → `errors.description`; `slots` `TOO_MANY` / `REQUIRED` → `errors.tooManySlots`, `IN_THE_PAST` → `errors.past`, `NOT_UNIQUE` → `errors.repeat`; `candidate_venues` `TOO_MANY` → `errors.tooManyVenues`, `UNKNOWN_REFERENCE` → `errors.unknownVenue`. Everything else (`INVALID_FORMAT`, `NOT_UNIQUE` venues, other `400`, `429`, `5xx`, a rejected `fetch`, an unreadable body) → `errors.failed` with the form kept (SC-12). A `401` calls `sessionLost()` and also shows `errors.failed`; `RequireSignIn` then redirects to `/sign-in?next=/meetups/new` and the typed values are lost, accepted (a signed-out organizer must sign in) | the form already shows a refusal "under the part of the form it names"; no new wording |
| F4 | `useMyMeetups()` keeps its return shape `{ open, past, loading, error, retry, venueName }` and **loses `answered(id)`**. `open` and `past` items are `Meetup & { answered_count: number; people_count: number }` (new exported type `MyMeetup`). It calls `GET /v1/my-meetups?state=open&limit=100` and `?state=settled&limit=100` in parallel and, while `items.length < total`, the next page (at most 5 pages per state); no module-level cache, so a meetup created a second ago shows when `/meetups` mounts. In-flight calls are aborted on unmount. `loading` is true until both and the venues have answered; `error` is set when either call fails; `retry` repeats both; a `401` calls `sessionLost()` | SC-23, 25, 31; loading/error panels as drawn; `Cache-Control: no-store` |
| F5 | `Meetups.tsx` passes `answered={m.answered_count}`; `MeetupSummary` keeps its props. `venueName` still comes from `useCollection("venues")`. The page no longer reads the `responses` collection | D5, SC-27 |
| F6 | Demo/Studio: when `useDemo()` is true (the flag is never set on the deployed site) `useMyMeetups` returns the sample meetups from the generic `meetups` collection exactly as the mock does, with `answered_count` taken from the sample responses; the same path `auth` F4 keeps. Dead on the deployed site | the Studio and the walk draw the page without a session |
| F7 | `slugCode` is deleted from `src/lib/meetups.ts` together with its two cases in `src/test/meetups.test.ts` (`addDays` and its tests stay): the server makes the code, and the function would be dead code. The dev greps for other importers first; the mock was the only one | no dead code |
| F8 | `src/test/create-meetup.test.ts` is rewritten against the client with `fetch` stubbed: the `201` mapping, the F3 table, "no retry", "slots sent with `+07:00`". The rules themselves (lengths, past, repeats, counts) are tested on the backend (§5) | the rules moved |
| F9 | Nothing changes in `NewMeetup`, `CopyLink`, `SlotFields` (beyond the import), `InvitePreview`, `MeetupSummary`, `HistoryTable`, `content.json`, `Meetup.tsx` (not-found state belongs to the "Survey results" story and rides on the generic `404`) | SC-17…21, 24, 26, 28, 29, 34, 35 |

## 5. Test obligations (backend)

Run against a real Postgres (`TEST_DATABASE_URL`), not a fake pool:

1. `POST /v1/my-meetups` happy path: row values of ERD §2, slot positions, `+07:00` in the response whatever offset was sent, the person row, `reminder_channel` from the account (default `email`, and `zalo` when the account saved it) (SC-7, 13).
2. Validation: 80/81 title, 300/301 description, empty `slots`, 10/11 slots, repeated, past (and exactly "now"), 3/4 venues, unknown venue, repeated venue; **all problems of one request come back together**; nothing is stored on any 422 (SC-8, 9, 11).
3. `401` with no cookie, with only an admin cookie, with an expired session; `400 UNKNOWN_FIELD` for `code`, `status`, `organizer` (SC-10, 22).
4. Code: `Saturday catch-up` matches `^[a-z0-9-]{1,12}-[a-z0-9]{4}$` and is ≤ 20; `☕☕` starts `meetup-`; a title with accents and `đ`; a forced collision (pre-insert a meetup whose code the generator is made to produce, through an injected random source) is retried and ends with two distinct codes; the trigger refuses `UPDATE meetups SET code = …` with `422` through `apikit.Fail` (SC-14…16, 22).
5. `GET /v1/my-meetups`: A (2 open, 1 settled), B (1 open): A's open list has exactly A's two, ordered by `COALESCE(final_slot, first slot)`, settled list newest first; samples and B's never appear; `answered_count` 3 with `people_count` 5; a meetup with a locked time sorts by it; `state` missing/invalid → 422; `limit=1000` → 100 echoed; the statement count does not grow with the page size (SC-23, 25, 27, 31, 36–38).
6. By id through the generic route: B's id with A's session → 404; with `?code=<B's code>` → 200 and no `bill_total` key; unknown id → the same 404 (SC-36, 37).

## 6. Requirement and acceptance coverage

| Story criteria | Where decided |
|---|---|
| SC-1…6, SC-17…21, SC-24, SC-26, SC-28, SC-29, SC-34 (texts, controls, copy, navigation) | already in the approved UI; unchanged (F9) |
| SC-7, SC-13 | §2.1 success, ERD §2 |
| SC-8, SC-9, SC-11, SC-12 | §2.1 validation, F3 |
| SC-10, SC-37 (signed out) | §2.1/§2.2 `401`, `auth` F5 |
| SC-14…16, SC-22 | ERD §5, ERD §3, D6 |
| SC-23, SC-25, SC-27, SC-30…33, SC-38 | §2.2, F4, F5, D2 |
| SC-35, SC-36 | D3 |

## 7. Migration and rollout

The only database change is migration #7 of the ERD file (a trigger, no data change, backward step provided). The two routes are additive. Order of merge for the backend PR: after `data` (tables, serialiser, code maker) and `auth` (`Sessions.Account`); the frontend swap (F1–F8) ships in the same PR, because the mock is deleted there. Reverting the PR restores the mock and leaves the trigger harmlessly in place.
