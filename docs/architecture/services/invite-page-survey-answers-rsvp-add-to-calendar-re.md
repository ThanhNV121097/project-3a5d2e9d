# Service contract extension — Invite page: survey answers, RSVP, add to calendar: responses (module `meetups`)

Story: `docs/meetups/stories/invite-page-survey-answers-rsvp-add-to-calendar-re.md` · Requirements: MTG-004, MTG-005, MTG-006, MTG-007, MTG-009 pt 2 · Tables: `docs/architecture/erd/invite-page-survey-answers-rsvp-add-to-calendar-re.md`

This file **extends** `docs/architecture/services.md` §3.5, which already fixes every guest route, field and status code (`POST /v1/responses`, `PUT /v1/meetups/{id}/answers/{name}`, `PUT /v1/meetups/{id}/rsvps/{name}`, `GET /v1/meetups/{id}/name-checks`). It adds **no route and renames none**. It does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5), credentials (§2.2) or the generic collection routes (`site-data-from-the-database.md`). It records: the judgement of the frontend's mock, the conflicts with the story text, the exact order of checks, every status and detail code of each guest route, the Go seams, the frontend changes and the test obligations. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| G1 | The story lists "create answer, change own answer (edit token), RSVP, the read of the guest's own answer, a public read of the meetup by code" as new backend | **All five already exist in the merged contract; no route is added.** Create = `POST /v1/responses` (public add of `data` §4.8, replaced here by this module's writer); change = `PUT /v1/meetups/{id}/answers/{name}`; RSVP = `PUT /v1/meetups/{id}/rsvps/{name}`; own answer = `GET /v1/responses?meetup={id}` with `X-Edit-Token` (`data` §3 rule); public meetup = `GET /v1/meetups?code={code}` (public projection). This story adds the guest-specific rules to the first three and tests the other two through the real stack | A second set of `/v1/join/...` routes: two paths to one write with two rule sets |
| G2 | **The mock reads every response of the meetup** (`useCollection("responses", {where:{meetup}}, pageSize 100)`) and `GuestSurvey` uses that list to say "this name is taken" before sending | A guest can never read another guest's answer (MTG-005 pt 3, SC-16): the real read returns only the caller's own. So the client-side "taken" test is **moved to the server**: the authoritative answer is `409 NAME_TAKEN` on the send, and the early warning the approved UI draws (message shown while typing, send disabled) is fed by `GET /v1/meetups/{id}/name-checks` (§3.6). `GuestSurvey` loses its `answers` prop | Letting guests read all answers and hiding `dietary`: breaks SC-16/SC-17 and leaks free times and areas of every guest |
| G3 | The mock writes through `saveRecord("responses", {…whole row, _source:"owner"})` (a generic `PUT`) and then **writes the meetup** (`saveRecord("meetups", {…people:[…]})`) to add the name | Both go. The generic `PUT`/`DELETE` of `responses` stay admin-only and answer a guest `401` (SC-18, `data` §4.4). The server adds the person to `people` inside the same transaction as the answer; **a guest client never writes `meetups`**. `_source` is never sent (a guest's value would be ignored anyway) | Keeping the second write: a guest would need write access to `meetups`, and a crash between the two writes leaves an answer whose author is not in `people` |
| G4 | The mock has no token. The story says the token is "kept in the browser's local storage per meetup" | The token is per **(meetup, name)** (one device may answer for two people on one meetup), so it is kept as a map `name_key → token` under `chot:token:{code}`; the existing `chot:guest:{code}` record `{name, contact}` is unchanged, so `OrderPanel`, `WhoAmI` and `JoinPay` (other stories) are untouched. A device that **picks a name** in "Who are you?" has no token for it, so its write is `403` — which is exactly SC-28 | One `token` field inside `chot:guest:{code}`: a second name on the same device overwrites the first token and locks the guest out of their own answer |
| G5 | SC-5 says an over-long **contact** returns 422 naming the field | **The contact never reaches the server** (SRS open question 3: it stays on the device; merged §3.5 "`contact` is never sent"). The 80-character bound is the `maxLength` of the input, which the approved UI already has; a request that does send `contact` is `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD`). The 422 half of SC-5 is tested for `name`, `favourite`, `dietary` | Accepting and discarding `contact`: silently ignoring a field, which §2.5 forbids, and a client that believes it was stored |
| G6 | "A press that creates a response counts as one add" (SC-29) — does it also count when the **person already exists** with no response (a guest who ordered first)? | **Yes: creating a `responses` row is the add, whoever the person row was made by.** An RSVP that only updates an existing response is not an add (merged §2.7). The limiter is checked **after** the credential and state checks (§2), so a `403`, `404` or `409` never uses allowance | Counting only new people: a guest with a token could create unlimited name-only responses — but there is one per person, so the real cost is nil; rejected for simplicity's sake because SC-29 and MTG-006 pt 3 say "the creation counts" |
| G7 | The merged text says `201 + edit_token` "when the name had no person yet" and also says the organizer's first guest write issues a token | **`edit_token` is in the body whenever this call issued a token** (a new person, or the organizer's own row that had none), never otherwise and never on a read. Status is `201` when a row was created (response and/or person), `200` otherwise | Returning the token on every write: the token would be in every response log and proxy cache |
| G8 | Order of the checks (the merged text fixes it only for orders) | Fixed per endpoint in §3. Principle: **no-database checks (400, 422) → resolve meetup (404 / `UNKNOWN_REFERENCE`) → credential (403) → state (409) → membership checks needing the database (422 `NOT_IN_MEETUP`) → limiter (429, only if this call would add) → write.** A request refused before the limiter does not use allowance (`data` S6). A refusal after it (a `NAME_TAKEN` race) has used one add | Limiter first: a mistyped form burns the guest's allowance |
| G9 | `GET /v1/responses?meetup=` for a **wrong or malformed** token | `200`, `items: []` (a list never answers 403/401; `data` §3). A header that is not 43 base64url characters is treated as no token, never `400` | Rejecting a stale token with 403: the "Who are you?" device would see an error on page load |
| G10 | People bound | A meetup has at most 60 people (ERD E5): a 61st new name → `422 TOO_MANY` on `name` | Unbounded rows from rotating addresses |
| G11 | The Google Calendar event-and-invites option and the calendar buttons | **No endpoint.** `.ics` and the Google link are built in the browser by `src/lib/calendar.ts` from the public meetup and the venue (MTG-007 pt 4); the AfterLaunch block calls nothing. Nothing in this story is allowed to call a Google host from the server (SC-36) | A server `.ics` route: a second implementation of the same file, and a route to keep alive for nothing |
| G12 | Lost token (cleared storage, new browser) | The guest cannot change the old answer (SRS "Lost token"); a retry of a `POST` whose `201` was lost on the wire is **also** `409 NAME_TAKEN` (the name is taken by an owner whose token never arrived). Accepted: the organizer sees the answer and the guest uses another name (SRS open question 4); no recovery endpoint is built | A recovery code: a second credential to design and leak |

## 2. Shapes and cross-cutting rules for the guest routes

**Response (guest view)** — merged §3.0, restated because the guest page renders exactly this:

```json
{
  "id": "5b0d…",
  "meetup": "6f1c…",
  "name": "Khanh",
  "free_slots": ["2026-12-26T15:00:00+07:00"],
  "area": "District 1",
  "budget": "40-60",
  "favourite": "cà phê sữa",
  "dietary": "no peanuts",
  "rsvp": "pending",
  "updated_at": "2026-12-23T10:19:32+07:00"
}
```

- `free_slots` are returned in the **meetup's slot order** (`meetup_slots.position`), each with `+07:00`, whatever offset was sent or in what order. `name` is the trimmed text as first typed (case and inner spaces kept); comparison is by `name_key`.
- `dietary` is in a guest-reachable body **only for its author** (ERD §5). `source`, `_source`, `person` and `edit_token_hash` never appear. The key `edit_token` appears only in the bodies named below.
- Every response of the routes below carries `Cache-Control: no-store` and `X-Request-Id`.
- **Field rules** (trimmed, characters not bytes): `name` 1–30 (`REQUIRED` when blank, `TOO_LONG` at 31, `INVALID_FORMAT` when it holds a control character); `free_slots` ≤ 10 items, each a valid RFC 3339 moment (`INVALID_FORMAT`), pairwise distinct after truncation to whole seconds (`NOT_UNIQUE`), each one of the meetup's slots (`NOT_IN_MEETUP`); `area` one of the six values or `""` (`NOT_ALLOWED`; ≤ 60 is implied); `budget` one of `under-40`, `40-60`, `60-90`, `over-90` or `""` (`NOT_ALLOWED`); `favourite` ≤ 80 and `dietary` ≤ 120 (`TOO_LONG`). `details[].field` is the JSON name, `free_slots[i]` for an item. **All problems of one request are returned together.**
- **Strictness:** a field the route does not define → `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD`), including `contact`, `id`, `source`, `meetup` on the `PUT`s and a `name` in a `PUT` body (the name is in the path). **Exception (merged §2.5, `data` §4.8):** on `POST /v1/responses` only, `id`, `rsvp`, `source`, `_source`, `created_at`, `updated_at` are accepted and **ignored**.
- **Rate limit:** the one shared `Deps.Adds` limiter (`ratelimit.New(20, time.Hour)`, key `ratelimit.ClientIP(r)`), the **same instance** `data` and `orders` use (`data` S5). Never applied to the admin session. An organizer session is a visitor for limiting. 429 body is `apikit.Write(w, r, apikit.E(429, apikit.CodeRateLimited, "Too many requests. Try again later."))` plus `Retry-After` seconds, never `ratelimit.Refuse` (its body has no `request_id`; `data` S8).
- **Credential rule** — merged §3.5, applied by one function `authorizePerson(r, meetup, person) → ok | 403`: allowed when `sha256(X-Edit-Token)` equals the person's stored hash (constant-time compare), or the caller is the admin, or the caller is the meetup's organizer and the person is the organizer's own row **while it has no token yet** (ERD §2.2). Everything else is `403 PERMISSION_DENIED`, nothing written. A guest never gets `401`.
- **Logging:** never the token, a guest's name, `dietary`, or a request body (merged §9).

## 3. Endpoints

Universal: `500 INTERNAL`, `503 UNAVAILABLE`; `400 MALFORMED_REQUEST` on every route with a body (not JSON, wrong `Content-Type`, over 64 KiB, a field of the wrong JSON type, an undefined field with `UNKNOWN_FIELD`). Not repeated per route.

### 3.1 `POST /v1/responses` — a guest sends the first answer under a name

**Purpose** — create the answer and, in the same transaction, the person (and their token). **Traces to** — MTG-004 pt 3, 5, 6, 7; MTG-005 pt 1, 4; DATA-005. **Auth** — none (an admin session is accepted: no token, no limit; the organizer's own session may answer under the organizer's name, ERD §2.2).

Request body (JSON):

| Field | Type | Required | Rule |
|---|---|---|---|
| `meetup` | string | yes | a meetup id; unknown → `UNKNOWN_REFERENCE` |
| `name` | string | yes | §2 |
| `free_slots` | list of moments | no (default `[]`) | §2 |
| `area` | string | no (`""`) | §2 |
| `budget` | string | no (`""`) | §2 |
| `favourite` | string | no (`""`) | §2 |
| `dietary` | string | no (`""`) | §2 |

Optional header `X-Edit-Token`: the token of a person who already exists under that name **without a response** (a guest who ordered first). Then no new token is issued.

Order of work: (1) `Content-Type`, strict decode → `400`; (2) the no-database rules of §2 (`name`, `area`, `budget`, `favourite`, `dietary`, `free_slots` format/count/distinctness), all collected → `422`; (3) **limiter** (skipped for admin) → `429`; (4) the transaction of ERD §2.1: meetup → `422 UNKNOWN_REFERENCE`; `NOT_IN_MEETUP` → `422`; status → `409 SURVEY_CLOSED`; person insert/lookup → `409 NAME_TAKEN` or continue; people cap → `422 TOO_MANY`; response and ticks.

> Where this differs from G8's principle: on this route the limiter sits **before** the transaction, as `data` S6 fixes for every public add, so that an attacker cannot probe names and meetup ids without cost. The cost is that a `NAME_TAKEN`, `SURVEY_CLOSED` or `UNKNOWN_REFERENCE` has used one add. The page's own warning (§3.6) is the free way to learn a name is taken.

**Success** — `201`, `Location: /v1/responses/{id}`, body = the Response record **plus `edit_token`** when this call issued a token (G7):

```json
{ "id": "5b0d…", "meetup": "6f1c…", "name": "Khanh", "free_slots": ["2026-12-26T15:00:00+07:00"],
  "area": "", "budget": "", "favourite": "", "dietary": "", "rsvp": "pending",
  "updated_at": "2026-12-23T10:19:32+07:00",
  "edit_token": "q1w2…43 characters…" }
```

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `VALIDATION_FAILED` | 422 | `name` `REQUIRED` / `TOO_LONG` / `INVALID_FORMAT`; `area`, `budget` `NOT_ALLOWED`; `favourite`, `dietary` `TOO_LONG`; `free_slots` `TOO_MANY`; `free_slots[i]` `INVALID_FORMAT` / `NOT_UNIQUE` / `NOT_IN_MEETUP`; `meetup` `REQUIRED` / `UNKNOWN_REFERENCE`; `name` `TOO_MANY` (60 people) | the rules of §2; nothing stored |
| `RATE_LIMITED` | 429 | — | the 21st add request in an hour from the address; `Retry-After` |
| `CONFLICT` | 409 | `SURVEY_CLOSED` | the meetup's status is not `polling` |
| `CONFLICT` | 409 | `NAME_TAKEN` | the name is on the meetup and the token does not own it, or it already has a response (use the `PUT`); two devices claiming one free name at once: the second |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` | an undefined field, incl. `contact` |

Nothing is stored on any non-2xx. Not idempotent (a retry is `NAME_TAKEN`, G12). Baseline of `data` (S1) is replaced by this writer for `responses`; admin create/replace/delete keep the baseline behaviour.

### 3.2 `PUT /v1/meetups/{id}/answers/{name}` — a guest changes their own answer

**Purpose** — replace the answer fields of one's own response. **Traces to** — MTG-004 pt 3; MTG-005 pt 2, 6. **Auth** — the credential rule (§2). **Not an add**: no limiter.

`{id}` a meetup id; `{name}` the person's name, URL-encoded, ≤ 30, matched by `name_key` (a name holding `/` arrives as `%2F`; `ServeMux` decodes the wildcard, the handler never splits the raw path).

Request body — **all five required** (the whole answer is replaced; `""` / `[]` for empty): `free_slots`, `area`, `budget`, `favourite`, `dietary`. A missing key is `422 REQUIRED` naming it.

Order of work: `400` → no-database `422` of §2 → meetup → `404` → person → `404` (no such name, or no response yet) → credential → `403` → status → `409 SURVEY_CLOSED` → `NOT_IN_MEETUP` → `422` → write.

**Success** — `200`, the Response record (with `dietary`, being the author's), `updated_at` = now. No `edit_token`.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | unknown meetup; the name is not on it; the person has no response (the client then uses the `POST`) |
| `PERMISSION_DENIED` | 403 | no token, wrong token, or an organizer session on a guest's name (never 401); the stored answer is unchanged (SC-14) |
| `CONFLICT` | 409 | `SURVEY_CLOSED` — the time is locked (SC-10) |
| `VALIDATION_FAILED` | 422 | as §3.1 (without `meetup`, `name` is the path's: over 30 → `TOO_LONG` on `name`) |

Idempotent (same body, same result; `updated_at` moves). **No delete route exists for guests** (SC-18).

### 3.3 `PUT /v1/meetups/{id}/rsvps/{name}` — going or not going

**Purpose** — set one's own RSVP once the time is locked. **Traces to** — MTG-006 pt 3, 4. **Auth** — the credential rule, except that a **name that is not on the meetup** needs no credential: it is a new person (ERD §2.4). A guest's chosen name that is on the meetup and not theirs is `403`.

Request `{"rsvp": "going" | "not-going"}`. `pending` cannot be set (`422 NOT_ALLOWED`); a missing `rsvp` is `422 REQUIRED`.

Order of work: `400` → `422` (`rsvp`, `name` over 30) → meetup → `404` → status gate → `409 NOT_LOCKED_YET` (polling) / `409 MEETUP_SETTLED` (settled) → person → credential → `403` → **if this call would create a response row: limiter → `429`** → write. (The decision "would create" is read inside the transaction; the limiter is consulted just before the first `INSERT` is executed, by the same code path the `POST` uses, and the transaction is rolled back, with no row written, when it refuses.)

**Success**
- `200` `{"name": "Khanh", "rsvp": "going"}` — an existing response was updated; idempotent.
- `201` `{"name": "Khanh", "rsvp": "going", "edit_token": "…"}` — a name-only response was created (**one add**). `edit_token` is present when this call also issued a token (a new person, or the organizer's own row, G7); a guest who ordered first and already holds the token gets `201` without it.

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | the name is on the meetup and the token is missing or wrong, **including a person who has no token and no response** (nothing proves the caller is them); the organizer pressing for a guest's name (SC-28) |
| `NOT_FOUND` | 404 | unknown meetup |
| `VALIDATION_FAILED` | 422 | `rsvp` missing / `pending` / outside the set; `name` over 30 or blank; a new person past 60 (`TOO_MANY`) |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` (status `polling`); `MEETUP_SETTLED` (read-only, SC-30) |
| `RATE_LIMITED` | 429 | the creating press only; the 21st add in an hour |

### 3.4 `GET /v1/responses?meetup={id}` — the guest's own answer (existing, `data` §4.1)

No new behaviour; this story **depends on and tests** it: with `X-Edit-Token` it returns the rows whose `person_id` the token owns (`total` 1 when two guests answered, SC-16); with no token and no session on a real meetup `200` `{"items":[],"total":0,"page":1,"limit":12}` (SC-17); with a wrong token the same (G9); `dietary` is present only in the author's row (SC-21). `GET /v1/responses/{id}` follows the same predicate (`404` for anyone else). Query-parameter rules are `data`'s. The sample responses (`source = 'assumed'`) stay public with `dietary` removed.

### 3.5 `GET /v1/meetups?code={code}` — the public meetup (existing, `data` §4.1)

The guest page's first call: `200` with one item (public projection: `id`, `code`, `title`, `description`, `organizer`, `payer`, `status`, `slots`, `final_slot` and `venue` **omitted while empty**, `candidate_venues`, `people`, `updated_at`) or `items: []` — the "This invite link does not work" state (SC-7; the page never reads `404` here). `people` is the list the "Who are you?" selector shows; it carries names only, never tokens or answers. The venue (`name`, `area`) for the locked panel comes from `GET /v1/venues` (public).

### 3.6 `GET /v1/meetups/{id}/name-checks` — the early "taken" warning (existing, merged §3.5)

`?name=<typed name>&code=<invite code>` and the token for **this name** in `X-Edit-Token` if the device has one. `200` `{"name":"Khanh","name_state":"FREE"|"TAKEN"|"YOURS"}`. The page calls it (debounced 400 ms, only when the typed name differs from the name already saved on this device and is non-blank) and shows `pages.join.form.taken` and disables send on `TAKEN`. It is a **hint**, not a gate: the `409 NAME_TAKEN` on the send is the authority, so a lost race still ends in the same message. Not an add (not limited by `Deps.Adds`; a separate in-memory 60 requests/minute per address guards name probing — `429` handled as "no hint"). Errors are the merged ones (`404` unknown meetup or wrong code, `422`).

### 3.7 Routes that must refuse a guest (tests only)

`PUT /v1/responses/{id}` and `DELETE /v1/responses/{id}` with or without a token → `401 UNAUTHENTICATED` (SC-18, `data` §4.4–4.5: the credential is judged before the id is looked up). `POST /v1/meetups` and `PUT /v1/meetups/{id}` from a guest → `401`.

## 4. Package seams (`internal/meetups`)

```go
// Deps gains what the guest routes need; the create/list story's fields are kept.
type Deps struct {
    Pool     *pgxpool.Pool
    Sessions interface{ Account(r *http.Request) (accountID string, ok bool, err error) } // auth.Sessions
    Admin    interface{ IsAdmin(r *http.Request) (bool, error) }                          // data.Credentials
    Adds     *ratelimit.Limiter                                                          // the shared 20/hour allowance (data S5)
}

// Register mounts PUT /v1/meetups/{id}/answers/{name}, PUT /v1/meetups/{id}/rsvps/{name}
// and GET /v1/meetups/{id}/name-checks beside the create/list routes.
// They have more path segments than data's /v1/{collection}/{id}, so ServeMux selects them; no pattern conflict.
func Register(mux *http.ServeMux, d Deps)

// ResponseWriter is registered by server as data.Deps.Writers["responses"]: the public add of §3.1.
// Admin create/replace/delete are delegated to the baseline writer it wraps.
func ResponseWriter(d Deps, baseline data.Writer) data.Writer
```

- **One serialiser** for the Response record: the exported one of `internal/data` (the key rules for `dietary` and `free_slots` order exist once).
- **Token helpers** (`newToken() (raw string, hash []byte)`, `hashToken(raw string) []byte`, `sameHash(a, b []byte) bool`) live in `internal/meetups` and are the **only** place that touches `crypto/rand` for tokens; `orders` calls them for its own first write through the exported `meetups.IssueToken`, so two stories never write two generators.
- **Limiter use:** `d.Adds.Allow(ratelimit.ClientIP(r))` called exactly where §3.1 / §3.3 put it. A request refused earlier never calls it.
- **Clock:** `bizclock.Now()` for `created_at`/`updated_at`; no `now()` in SQL.

## 5. What changes in the frontend

The swap is meant to be one new file plus small edits. Pages keep their names and content keys; every difference from the approved UI is listed.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/invite-page-survey-answers-rsvp-add-to-calendar-re.ts` (the story's own; same basename as the story slug). It exports `sendAnswer(meetup, name, answer)`, `useMyAnswer(meetup, name)`, `setRsvp(meetup, name, rsvp)`, `checkName(meetup, name)` and the device-token helpers `tokenFor(code, name)` / `rememberToken(code, name, token)`. Every request goes to `${VITE_API_URL ?? "/api"}/v1/…` with `credentials: "include"`, `Content-Type: application/json`, and `X-Edit-Token` when the device has one for that name | the story's single swap point |
| F2 | **Device store.** `src/lib/mock/guest.ts` and `kv.ts` **stay where they are** (they hold device-only data — the name and the optional contact, MTG open question 3 — not server data; `OrderPanel`, `WhoAmI`, `JoinPay` import them in other stories, so moving them now would collide). The token map `chot:token:{code}` = `{ [name_key]: token }` is written by `rememberToken` through `kvSet`. Relocating the two files out of `mock/` is a separate clean-up after every story has merged | G4 |
| F3 | `GuestSurvey.submit`: replaces both `saveRecord` calls with `sendAnswer`. When the device has a token for the name **and** `mine` exists it calls the `PUT`; otherwise the `POST`; a `PUT` that answers `404` falls back to the `POST` once. On `201` with `edit_token` it calls `rememberToken` **before** `saveGuest`/`setActiveCode`, then `onDone()`. **`answers` prop is removed** (G2) and so is `Join`'s pass-through | G2, G3 |
| F4 | `GuestSurvey` error mapping, from the form's own message keys: `409 NAME_TAKEN` or `403` → `pages.join.form.taken`; `429` → new `pages.join.form.limited`; `422` → new `pages.join.form.invalid` plus `aria-invalid` on the named field (`details[0].field` with `[i]` removed), values kept; `409 SURVEY_CLOSED` → no message: the page refetches the meetup and `Join` renders `GuestLocked` (SC-10); any other outcome (rejected `fetch`, `5xx`, unreadable body) → `pages.join.form.failed`, form kept (SC-12). The device's name is saved only after a success (as PR #29 already does) | SC-5, 9, 10, 12, 15 |
| F5 | The "taken" warning: `GuestSurvey` computes `taken` from `checkName` (§3.6, debounced) instead of `answers.some(...)`; `aria-describedby`, the message and the disabled send are unchanged | G2 |
| F6 | `useJoin(code)`: `answers` is **removed** from its return value (only `GuestSurvey` and `Join` read it) and `mine` comes from `useMyAnswer(meetup, guest.name)` — `GET /v1/responses?meetup={id}` with the token of that name — instead of the `responses` collection. `meetup`, `venue`, `guest`, `loading` keep their names, so `JoinOrder` and `JoinPay` are untouched. The hook re-reads `mine` and `meetup` after every successful write so "Thanks, {name}" and `people` are current | the mock's list read cannot work for a guest |
| F7 | `GuestLocked.set(value)`: replaces `saveRecord("responses", …)` with `setRsvp`. On `200`/`201` it stores a returned `edit_token`, then re-reads `mine`. The pressed option is drawn from `mine.rsvp` as before. Error mapping: `403` → new `pages.join.locked.elsewhere` ("This name was answered on another device, so you cannot change it from here." — SC-28), `409 MEETUP_SETTLED` → refetch the meetup (the options turn read-only via PR #29's `settled`), `429` → `pages.join.form.limited`, anything else → new `pages.join.locked.failed`. The name-only response the mock invented inline (`{id:"", free_slots:[], area:"", …}`) is deleted: the server makes it | SC-23, 24, 28–30 |
| F8 | `WhoAmI`: unchanged (it lists `meetup.people` and calls `saveGuest`). It never receives a token, so what it grants is only "show the locked panel for that name" | SC-25, 26 |
| F9 | New strings in `content.json`, English, under `pages.join`: `form.limited` "Too many answers from this connection for now. Try again in a little while.", `form.invalid` "One of your answers is not valid. Check it and try again.", `locked.elsewhere`, `locked.failed` "Your choice was not saved. Check your connection and try again." Nothing else is added | SC-9, 28 |
| F10 | `CalendarButtons`, `src/lib/calendar.ts`, the `AfterLaunch` block and the step pills are **not touched**; they already satisfy SC-11, 31–36 and call no server | G11 |
| F11 | The in-memory mock behaviour of `saveRecord("responses"/"meetups")` for guests disappears with the data story's real `saveRecord`; nothing in this story's pages calls `saveRecord` afterwards (grep before deleting any import) | G3 |
| F12 | The frontend tests for the survey and RSVP are rewritten against the client with `fetch` stubbed (`201` mapping, the F4/F7 tables, token stored, no `saveRecord`). The rules themselves (lengths, closed sets, slots) are tested on the backend (§6) | the rules moved |

## 6. Test obligations (backend)

Run against a real Postgres (`TEST_DATABASE_URL`), not a fake pool. Each item names the story criteria it proves.

1. **Create** (SC-2, 8): `201`, body has `edit_token` (43 chars), `rsvp pending`; `people` holds the name once; the stored hash is `sha256(token)` and the raw token is nowhere in the table; `free_slots` returned in slot order with `+07:00`. Edit twice through the `PUT`, read `people`: still once.
2. **Validation** (SC-4–6): empty/blank name; 30 and 31 characters; `favourite` 80/81; `dietary` 120/121; unknown area; unknown budget; a time that is not a slot; a repeated time; 11 times; every problem of one request in one `422`; nothing stored; `contact` sent → `400 UNKNOWN_FIELD`; `id`/`rsvp`/`source` on the `POST` ignored (stored `pending`, `app`).
3. **Token and ownership** (SC-13–15, 19): `PUT` with the token → `200`; no token, wrong token, malformed token → `403` and the stored answer is byte-identical; `POST` with `" khanh "` and another token → `409 NAME_TAKEN`; an RSVP for another name's response with this token → `403`; the organizer session on a guest's name → `403`.
4. **Concurrency** (SC-20): two goroutines `POST` the same free name; exactly one `201`, one `409 NAME_TAKEN`; one `meetup_people` row.
5. **Reads** (SC-16, 17, 21): two guests answered; guest 1's token → `total` 1; no token → `items: []`; wrong token → `items: []`; Linh's `dietary` is absent from guest 2's `GET` and from every body they can reach, present in Linh's own and in the organizer's.
6. **State** (SC-10, 30): `POST` and `PUT` answers on `scheduled`, `orders-locked`, `settled` → `409 SURVEY_CLOSED`; RSVP on `polling` → `409 NOT_LOCKED_YET`, on `settled` → `409 MEETUP_SETTLED`, stored value unchanged. A lock committed while answers are in flight: after it commits, no later answer commits (E2, with two real transactions).
7. **RSVP** (SC-23, 24, 28, 29): `going` then `not-going` → one response, `200`; a name with no person → `201` + `edit_token`, a person row, a name-only response; a person who ordered first (token held) → `201` without `edit_token`; a person with no token and no response, caller without token → `403`; the organizer's own row → issues a token; `pending` → `422 NOT_ALLOWED`.
8. **Limit** (SC-9, 29): 20 `POST`s from one address succeed, the 21st is `429` with `Retry-After`; edits with the token, a `403`, a `409 SURVEY_CLOSED` found **before** the limiter (the `PUT`s and the RSVP gates) and a `422` do not use allowance; an RSVP that creates a response counts as one; the admin session is never limited; the limiter is the **same instance** `POST /v1/orders` uses (one add through each shares the 20).
9. **Refusals** (SC-18): `PUT` and `DELETE /v1/responses/{id}` with and without a token → `401`; no route deletes a guest answer.
10. **Public read** (SC-7): `GET /v1/meetups?code=nope` → `200`, `items: []`; a real code → public projection with no `bill_total`, `paid`, `reminder_channel`; `final_slot` and `venue` absent while polling.
11. **Paths**: a name with `/`, `%`, a space and a Vietnamese diacritic round-trips through the `PUT` paths; a 31-character path name → `422`.
12. **Cap** (E5): the 61st new name → `422 TOO_MANY`.
13. **Name check**: `FREE`, `TAKEN`, `YOURS`; wrong code → `404`.
14. **No server call to Google** (SC-36, G11): no route or package of this story imports an HTTP client for Google; asserted by a build-level grep in the test suite.

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-1, 7, 11, 22, 25–27, 31–36 (page content, calendar, links, AfterLaunch) | frontend only (F8, F10) over §3.5, §3.4 |
| SC-2, 3, 8, 12, 13 | §3.1, §3.2, F3, F4 |
| SC-4, 5, 6 | §2 field rules, §3.1 table, G5 |
| SC-9 | §2 rate limit, §3.1 order of work, test 8 |
| SC-10 | §3.1, §3.2 `SURVEY_CLOSED`, F4 |
| SC-14, 19, 28 | credential rule §2, §3.2, §3.3 `403` |
| SC-15, 20 | §3.1 `NAME_TAKEN`, ERD E3, §3.6 |
| SC-16, 17, 21 | §3.4, G9, ERD §5 |
| SC-18 | §3.7 |
| SC-23, 24, 29, 30 | §3.3, G6 |
| SC-36 | G11, test 14 |
