# Service contract extension — Habits: basic personal statistics (module `habits`)

Story: `docs/habits/stories/habits-basic-personal-statistics.md` · Requirements: HAB-001 … HAB-006 · Tables: `docs/architecture/erd/habits-basic-personal-statistics.md`

This file **extends** `docs/architecture/services.md` §3.8, which already fixes `GET /v1/habits`, its body and its error codes. It **adds no route and changes no field**. It records what the merged text leaves open: the judgement of the mock, the order in which checks are made, how each field is worked out, the Go seams, and the frontend changes of the swap. It does not redefine the error envelope (§2.3), pagination (§2.4, no list here is paged), the validation boundary (§2.5) or credentials (§2.2). Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. The mock, read and judged, and the decisions

`src/lib/mock/habits-basic-personal-statistics.ts` (PR #36) is unreviewed input. Result:

| Mock | Verdict |
|---|---|
| `HabitsStats` interface: `person`, `figures{meetups,times_paid,you_owe,owed_to_you}`, `free_grid[{day,part,count}]`, `top_drinks[{name,cups}]`, `top_venues[{venue,name,visits}]`, `you_owe[{meetup,title,payer,amount}]`, `owed_to_you[{meetup,title,person,amount}]`, `history[{meetup,date,title,venue,venue_name,people_count,bill_total,still_owe_count}]` | **Matches merged §3.8 field for field** (the design's author read it). The API keeps it unchanged; the interface moves to the real client as the type of the answer |
| `useHabitsStats(): HabitsStats` is **synchronous** (reads collections already in memory) | **Departs, forced by the network.** The real hook returns `HabitsStats \| null` (null while the request is pending); `pages/Habits.tsx` draws `HabitsView` only once it has the data (§4, F2). The design draws no loading state, so none is added |
| Computes debts as an equal split `ceil(bill/people/1000)×1000` and the payer by raw string equality | **Wrong for `orders`/`custom` splits and for a renamed payer.** The server uses the stored `share_amount` and billing's payer rule (ERD H2, H3). No shape changes; only the numbers become the organizer's real ones |
| `free_grid` ordered part-by-part (the mock's flatMap) | Not part of the contract: the server sends the 21 cells ordered by `day` then part (`MORNING`, `AFTERNOON`, `EVENING`); `HabitsView.gridOf` finds a cell by `day`+`part`, so order does not matter to the page |
| `top_venues` unbounded, tie by venue **id** | The contract caps at 10 and breaks ties by **name** (ERD H10). `BarList` draws whatever it is given; a person with more than 10 venues sees the 10 most visited |
| `person: asked` (the session's name) | Kept: the server sends `accounts.name` as stored; it is the one option of the "Showing" selector |
| History row `still_owe_count = owing(m).length` | Same meaning: unticked non-payers of that meetup, by the payer rule (ERD H3) |

### 1.1 Decisions

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | **Which credential.** Merged §3.8 says "organizer"; merged §2.2 says an admin may call every organizer route | **Only the organizer session `chot_session` opens `/v1/habits`.** A request carrying only the admin cookie is anonymous here → `401` (auth S6: organizer routes read only `chot_session`). The admin has no personal pattern to show, and the overall figures are `GET /v1/admin/overview`. A request with a well-formed `X-Edit-Token` and **no** organizer session is `403 PERMISSION_DENIED` (merged §2.2: a guest token on an organizer route; guests have no Habits page, HAB open question 1) | Letting the admin through to read a named person: contradicts "computes statistics for the signed-in account only" and SC-3 |
| S2 | **What `?person=` is.** The page's selector offers one name | `person` is **optional and only ever confirms the caller**: absent → the caller; present → it must equal the caller's account name by `name_key` (`lower(btrim(·))`, compared by PostgreSQL, ERD Q0), otherwise `403`. It never selects whose data is read: the statements take no value from the request (ERD §4). The frontend omits it | Honouring the parameter for the admin or for "people on my meetups": an enumeration oracle over every name in the system |
| S3 | **Order of checks** (the merged text lists the errors, not which wins) | (1) credential: no organizer session → `401`, or `403` when a guest token is present; (2) query: an undefined parameter → `422 UNKNOWN_PARAMETER`, `person` given twice → `422 INVALID_FORMAT`, `person` over 60 characters after trimming → `422 TOO_LONG`; (3) `person` present and not the caller (an empty `person=` included) → `403`; (4) read. A stranger therefore learns nothing about whether a name has history, and 422 is never used to probe names (the 60-character test is on length only) | Checking `person` before the credential: an anonymous request would learn whether a name matches a session |
| S4 | **Empty is not absent** | Every list is `[]` when empty (never `null`); `free_grid` always has 21 entries with `count` `0` where nothing was counted; `figures` are `0`. A person with no history gets `200` with zeros — never `404` (SC-10, SC-17, SC-21, SC-22, SC-26, SC-31 are rendering of this body). The frontend decides the empty texts, not the server | `404` for "no history": the page would need a second code path for the first day of every account |
| S5 | **Which numbers are exact and which are capped** | The four `figures` are exact (SQL sums and counts, ERD Q2/Q5). Lists are capped (`you_owe` 200, `owed_to_you` 200, `top_drinks` 5, `top_venues` 10, `history` 500). A cap never changes a figure | Deriving the figures from the capped lists: wrong exactly when the person has the most history |
| S6 | **Caching.** The body holds money and other people's names | `Cache-Control: no-store`, `Vary: Cookie`, `X-Request-Id` on every response of the route, 2xx and error alike (as billing S10) | Default caching: a shared cache could replay one person's page to another |
| S7 | **Rate limit** | None. The route is read-only, authenticated, and bounded by one transaction of ten statements; merged §2.7 limits only adds and sign-in | A new limiter for a read: a state to maintain for no stated abuse |
| S8 | **`/v1/habits/suggestion`** (HAB-007) | Not built here. It stays reserved: with no handler registered, `GET /v1/habits/suggestion` matches the generic `GET /v1/{collection}/{id}` of `data`, whose collection `habits` is unknown → `404 NOT_FOUND`, which is what merged §3.8 promises. The literal `GET /v1/habits` is more specific than `GET /v1/{collection}`, so `ServeMux` selects it and there is no pattern conflict | Registering a stub that answers 404: code to delete when the real one lands |
| S9 | **Money and moments on the wire** | Money is a JSON integer of whole VND. `history[].date` is `final_slot` as RFC 3339 **with `+07:00`**, formatted by the same moment formatter every other module uses (`bizclock`; never `now()`, never `Z`). The page formats it on the Vietnam clock (`formatDate`), so a device in UTC still shows 26 December for `2026-12-26T23:30:00+07:00` (SC-32) | Sending a UTC `Z` string: contradicts merged §2.1 |

## 2. Endpoint

### `GET /v1/habits`

**Purpose** — the signed-in organizer's own statistics. **Traces to** — HAB-001 … HAB-006, SC-1 … SC-35. **Auth** — the organizer session (`chot_session`), resolved by `auth.Sessions.Account`; the account id comes from the session only (S1, S2).

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `person` | query | string | no | trimmed, at most 60 characters, given once; must equal the caller's account name by `name_key`, else `403` (S2). The only query parameter that exists |

No body. A request with a body or `Content-Type` is not rejected (a `GET`'s body is ignored; merged §2.1's rule applies to writes). Other methods on this path answer the mux's `405` with an `Allow` header; that is not part of the contract.

**Success** — `200`, `application/json; charset=utf-8`

```json
{
  "person": "Lan",
  "figures": { "meetups": 5, "times_paid": 2, "you_owe": 75000, "owed_to_you": 55000 },
  "free_grid": [
    { "day": 0, "part": "MORNING", "count": 0 },
    { "day": 5, "part": "AFTERNOON", "count": 3 }
  ],
  "top_drinks": [ { "name": "Cà phê sữa", "cups": 4 } ],
  "top_venues": [ { "venue": "hem-24", "name": "Hem 24", "visits": 3 } ],
  "you_owe": [ { "meetup": "m-fri", "title": "Friday drinks", "payer": "Mai", "amount": 40000 } ],
  "owed_to_you": [ { "meetup": "m-fri", "title": "Friday drinks", "person": "Khanh", "amount": 35000 } ],
  "history": [ { "meetup": "m-fri", "date": "2026-12-26T15:00:00+07:00", "title": "Friday drinks", "venue": "hem-24", "venue_name": "Hem 24", "people_count": 4, "bill_total": 850000, "still_owe_count": 0 } ]
}
```

(`free_grid` is shown shortened; the real list always holds 21 entries.) Field rules, all of them the merged §3.8 text made exact:

| Field | Rule |
|---|---|
| `person` | `accounts.name` as stored (trimmed, ≤ 60). Not the spelling on any meetup |
| `figures.meetups` | settled meetups the person is on (ERD Q2). A meetup still collecting answers, scheduled or orders-locked is not counted (SC-11) |
| `figures.times_paid` | those settled meetups whose payer (ERD H3) is the person |
| `figures.you_owe` / `owed_to_you` | the exact VND sums of the two lists before the cap (S5) |
| `free_grid[]` | 21 entries ordered by `day` (0 Monday … 6 Sunday), then `MORNING` < `AFTERNOON` < `EVENING`; `count` = the person's free ticks in the cell (every answer of theirs on any meetup) + one per settled meetup of theirs whose `final_slot` falls in it. Vietnam clock; boundaries `< 12:00`, `< 17:00` (ERD H9) |
| `top_drinks[]` | ≤ 5, cups (`sum(qty)`) of the person's order lines per menu-item **name**, all sizes and venues of that name together; ties by name (ERD H10) |
| `top_venues[]` | ≤ 10, settled meetups per venue (`venue` is the venue id, `name` its name); ties by name |
| `you_owe[]` | ≤ 200; meetups with a saved bill (`bill_total > 0`) in `orders-locked` or `settled` where the person is **not** the payer, not ticked paid and has `share_amount > 0`; `payer` is the payer's name as stored on that meetup; `amount` is the person's stored share. Newest meetup first. The payer never appears as owing (SC-28) |
| `owed_to_you[]` | ≤ 200; the same meetups where the person **is** the payer: one row per other person not ticked paid with `share_amount > 0`; `person` is that person's name as stored. Newest meetup first, then the meetup's own people order |
| `history[]` | ≤ 500 settled meetups the person is on, newest `final_slot` first; `date` is `final_slot`; `venue`/`venue_name` the locked venue; `people_count` all people on the meetup; `bill_total` the saved bill (the field the `/meetups` table shows, not `to_pay`); `still_owe_count` the non-payers not ticked paid (`0` → the page writes "All paid") |

A body never contains another person's `dietary`, `area`, `budget`, `favourite`, bank detail, edit token or `share_amount` outside a listed debt row (SC-35, ERD §4).

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | none | no organizer session: no cookie, an unknown, expired or signed-out one, or only the admin cookie (S1). The dead cookie is expired by `auth.Sessions.Account` (auth S3) |
| `PERMISSION_DENIED` | 403 | none | `person` is not the caller's name (SC-3), including `person=` empty; or a well-formed `X-Edit-Token` with no organizer session (S1) |
| `VALIDATION_FAILED` | 422 | `person` `TOO_LONG` | `person` over 60 characters after trimming |
| `VALIDATION_FAILED` | 422 | `person` `INVALID_FORMAT` | `person` given more than once |
| `VALIDATION_FAILED` | 422 | `<name>` `UNKNOWN_PARAMETER` | any query parameter other than `person` |

Universal: `500 INTERNAL` (any failed statement; the detail is logged against `request_id`, never sent), `503 UNAVAILABLE` (refused connection or shutdown). Nothing else is returned; there is no `404` (a person with no history is `200`, S4) and no `409`.

**Behaviour in a sequence** — (1) `auth.Sessions.Account(r)`; (2) validate the query; (3) open the `READ ONLY` `REPEATABLE READ` transaction (ERD H7); (4) Q0: read `accounts.name`, and when `person` is present compare it in SQL, `403` when different; (5) Q1–Q9; (6) commit; (7) assemble the body in Go: fill the 21 cells, sort nothing the SQL already ordered, format moments, turn every nil slice into `[]`. **Idempotent and side-effect free** (no write, no lock, no counter).

**Target** p95 800 ms for a person with 200 meetups on 10 000 (merged NFR); the queries of the ERD §3 are indexed for it.

## 3. Package seams (`internal/habits`)

```go
// Register mounts GET /v1/habits. The literal path is more specific than GET /v1/{collection}
// of data, so ServeMux selects it; there is no pattern conflict.
func Register(mux *http.ServeMux, d Deps)

type Deps struct {
    Pool     *pgxpool.Pool
    Sessions interface{ Account(r *http.Request) (accountID string, ok bool, err error) } // auth.Sessions
}
```

- **Files** (this story adds only these): `habits.go` (`Register`, handler, query validation), `read.go` (the statements Q0–Q9 and the one transaction), `body.go` (the response structs and the 21-cell fill), and their tests. `server.Handler` gains one line, `habits.Register(mux, habits.Deps{Pool: pool, Sessions: sessions})`, next to the other modules, with the `auth.Sessions` value it already builds.
- **Response structs** use `json` tags in the exact snake_case names above and **no `omitempty`** on any field, so `0` and `[]` are always on the wire. Money fields are `int64`; `cups`, `visits`, `count`, `people_count`, `still_owe_count`, `day` are `int`.
- **Errors** only through `apikit.Write` / `apikit.Fail` (envelope with `request_id`); a `pgx.ErrNoRows` on Q0 (the session's account row was deleted meanwhile) is `401 UNAUTHENTICATED`, not 500.
- **Clock and zone:** `bizclock.Name()` is passed as `$2`; `now()` appears in no statement; moments are formatted with `bizclock`.
- **Payer rule (ERD H3)** is one string constant in `read.go` used by Q2, Q3, Q4, Q9. A test builds the fixture of billing's B5 cases (name match, `"lan "` with spaces and capitals, an unknown payer text, an empty payer) and asserts both modules pick the same person.
- **Statement timeout:** every statement runs under the request context with the 5 s timeout of merged §2.8; the transaction is rolled back on any error and always ended (`defer tx.Rollback`).
- **Logging:** `request_id`, account id, the failing statement's number. Never the name, a title, an amount or a cookie.
- **Tests the story must hold** (against a real Postgres, as the other modules'): the fixtures of SC-5 (`"lan "` counts), SC-6 (two organizers), SC-7/SC-8/SC-9 (the sums), SC-11 (a polling meetup is not counted), SC-12…SC-16 (grid and the `11:59`/`12:00`/`17:00`/`23:30+07:00` boundaries, run once with the connection `TimeZone` set to `UTC`), SC-18…SC-22 (five bars, ties, sizes added, venues), SC-23…SC-28 (debts, a tick removes a row, a meetup with no bill adds none, the payer never owes), SC-29…SC-34 (history order, status counts), SC-35 (a fixture with `dietary`, a bank number and a third person's share, asserting none of them appears in the body), the HTTP rows of §2 (401 without a session, 401 with only the admin cookie, 403 for `person=Khanh`, 403 with a guest token, 422s), and the empty person.

## 4. What changes in the frontend

The swap is meant to be small: the page, its components and the content keys keep their names. Every difference from the approved UI is listed; nothing else moves.

| # | Change | Why |
|---|---|---|
| F1 | New client **`src/lib/habits-basic-personal-statistics.ts`** (the story's own, same basename as the mock) exports the type `HabitsStats` (the interface of the mock, unchanged) and the hook `useHabitsStats(): HabitsStats \| null`. `src/lib/mock/habits-basic-personal-statistics.ts` is **deleted**. `HabitsView.tsx` and `HabitsHistory.tsx` change **one import line each** (`import type { HabitsStats } from "../lib/habits-basic-personal-statistics"`) | the mock's names were chosen to make this one file |
| F2 | `useHabitsStats` sends `GET ${VITE_API_URL ?? "/api"}/v1/habits` with `credentials: "include"` and **no `person` parameter**, once per signed-in identity: it depends on `useSession()?.email`, aborts the request on unmount or when the identity changes and ignores any answer that is not the newest request, so two accounts signed in one after the other in the same tab never show each other's figures. It returns `null` until `200` arrives. `pages/Habits.tsx` becomes `const stats = useHabitsStats(); return stats ? <HabitsView stats={stats} /> : null;` (the page shell, header and footer stay). No loading or failure state is drawn: the design has none | one source of truth; no flash of a "No orders yet." that is not true |
| F3 | **Errors.** `401` → call the `sessionLost()` the auth story exports (the same call the meetups client makes, meetups F3), so `RequireSignIn` redirects to `/sign-in?next=/habits` (SC-4). Any other status, a rejected `fetch`, an unreadable body → the hook stays `null`, logs one `console.error`, and does not retry. A signed-in person who sees an empty page after a server error is a known gap, raised to PM as a finding (the design drew no error state); it is not worked around with an empty-looking success | an empty-looking page would claim "no history" falsely |
| F4 | **`src/lib/habits.ts`** keeps `PARTS` and `whenOf` (used by `lib/when.ts` and `HabitsView`) and **loses** `habitsFor`, `Debt`, `Habits`, `ranked` and `share`; **`src/test/habits.test.ts`** keeps its `whenOf` cases and drops the `habitsFor` cases (their rules move to the backend tests of §3). The `owing` helper of `lib/meetups.ts` stays if another page still imports it (`grep` first; delete only if the mock was its last user) | the logic now lives on the server; keeping both copies would let them drift |
| F5 | No other file changes. `HabitsView` keeps `onChange={() => undefined}` on the one-option `Select` (SC-2); the history table keeps formatting `date` with `formatDate(r.date, "medium")` on the Vietnam clock (SC-32); `App.tsx` already mounts the route behind `RequireSignIn` | the story owns its page and components only |
| F6 | A frontend test (Vitest, `fetch` stubbed) for the client: renders the answer as given, sends no `person`, sends credentials, maps `401` to `sessionLost`, ignores a stale answer after an identity change | the swap's only logic |

## 5. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-1, SC-2 | `person` of the body; the selector keeps its one option (F5) |
| SC-3 | S2, S3, the `403` row of §2 |
| SC-4 | S1, the `401` row, F3 |
| SC-5, SC-6 | ERD H4, H5 |
| SC-7 … SC-11 | `figures` rules, ERD Q2, Q3–Q5 |
| SC-12 … SC-17 | `free_grid` rule, ERD H9, Q6, S4 |
| SC-18 … SC-22 | `top_drinks`, `top_venues` rules, ERD H10, Q7, Q8 |
| SC-23 … SC-28 | `you_owe`, `owed_to_you` rules, ERD H2, H3, H6 |
| SC-29 … SC-34 | `history` rule, ERD Q9, S9 |
| SC-35 | the sentence under the field table; ERD §4 |
