# ERD extension — Invite page: survey answers, RSVP, add to calendar: responses (module `meetups`)

Story: `docs/meetups/stories/invite-page-survey-answers-rsvp-add-to-calendar-re.md` · Requirements: MTG-004, MTG-005, MTG-006, MTG-007, MTG-009 pt 2 · Engine: PostgreSQL 16

This file **extends** the project ERD. `meetup_people`, `responses`, `response_free_slots`, `meetup_slots` and `meetups` are already fully specified (columns, CHECKs, foreign keys with `ON DELETE`, indexes and the queries they serve) in the merged ERD §4.6–4.11 and in `site-data-from-the-database.md`. They are **not restated**. This story adds **no table and no column**. It adds **one index**, fixes how the guest endpoints write the existing tables (rows, order of locks, concurrency), and records the queries it runs.

There is no mock module of server data. The frontend's "mock" for this story is the in-memory store behind `saveRecord`/`useCollection` plus `src/lib/mock/guest.ts` (a per-invite `localStorage` record `{name, contact}`). Both were read and judged; what the schema takes from them, and what it refuses, is in §1.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| E1 | Every guest read and write resolves the caller's token by `WHERE edit_token_hash = sha256($1)` (`data` `Caller.PersonIDs`, merged services §2.2). The merged ERD indexes `meetup_people` by `(meetup_id, name_key)`, `(meetup_id, position)` and `name_key`, and **none by `edit_token_hash`**: the lookup is a sequential scan of the table that grows with every guest of every meetup, on the busiest read of the product | **Add a partial unique index** `uq_meetup_people_edit_token_hash ON meetup_people (edit_token_hash) WHERE edit_token_hash IS NOT NULL` (§3). Unique because a token is 32 random bytes issued to exactly one person: the index also states the invariant `Caller.PersonIDs` relies on ("zero or one") and makes a bug that issued one token twice fail loudly instead of giving one device two identities | A plain index: same speed, no invariant. No index: seq scan per guest request, and `GET /v1/responses?meetup=` is called on every `/join/:code` load |
| E2 | A guest write must not slip in after the organizer locks the time (`SURVEY_CLOSED`) and an RSVP must not slip in after the meetup is settled (`MEETUP_SETTLED`). The status lives on `meetups`; the guest row is elsewhere | **Each guest write opens a transaction whose first statement is `SELECT status … FROM meetups WHERE id = $1 FOR SHARE`.** Many guests answer at once (shared locks do not block each other); the lock endpoint's `UPDATE meetups` (and billing's `SetStatus`) wait for in-flight guest writes and later guest writes see the new status. This is the same idea as the orders story's `FOR UPDATE`, one notch weaker on purpose: two answers never need to wait for each other | `FOR UPDATE`: serialises every answer of a popular meetup behind one another for no gain. No lock: an answer committed one millisecond after the lock leaves a row the organizer's tally never saw |
| E3 | "Two devices claiming the same free name at once: the first write wins, the second gets 409" (SC-20) | **The unique index is the arbiter, not a pre-check.** The person row is inserted with `INSERT … ON CONFLICT (meetup_id, name_key) DO NOTHING RETURNING id`. No row returned = someone else holds the name; the transaction then reads that person and decides `NAME_TAKEN` (token does not own it) or "continue as the owner" (token owns it, §2.2). The response row is protected a second time by `uq_responses_person_id` (a `23505` there is also `NAME_TAKEN`) | Select-then-insert: two simultaneous requests both see "free" and one fails with a raw `23505` after the check passed |
| E4 | A guest who presses an RSVP option before ever answering (SC-29), and a guest who ordered first, need a `responses` row with no survey content | **Legal and already representable:** `area ''`, `budget ''`, `favourite ''`, `dietary ''`, `rsvp` the pressed value, no `response_free_slots` rows. `source = 'app'`. No column becomes nullable and no "draft" flag is added: an empty answer and a name-only answer are the same row, and the organizer's tally already counts a response with no ticks as "answered" (merged services `results`) | A nullable `answered_at` to tell "answered the survey" from "only pressed RSVP": a second state for every reader, and nothing in the SRS shows the two differently |
| E5 | Nothing bounds the number of people on a meetup. A real meetup id plus its code is public, and each new name is a `meetup_people` row (the limiter is per address, so many addresses add many rows) | **At most 60 people per meetup**, the same bound the contract already puts on custom shares (merged services §2.8). A new name past it is `422 TOO_MANY` on `name`. Counted inside the E2 transaction; two concurrent last-slot inserts may reach 61, which no reader breaks on (60 is a size guard, not a data invariant), so **no CHECK and no trigger** | A trigger counting rows on every insert: a cross-row lock for a soft bound |
| E6 | The guest edit token must exist on the device, not only on the server, and the server never stores it raw | Unchanged from the merged ERD (§4.9, §9): 32 bytes from `crypto/rand`, sent as 43-character unpadded base64url, **only `sha256` (32 bytes, `bytea`) stored**. Comparison in Go with `subtle.ConstantTimeCompare` on the two digests. A header that is not 43 base64url characters is treated as no token (never a `400`) | Storing the token: a database leak would hand out every guest's identity |

## 2. How the guest endpoints write the existing tables

Written by module `meetups`, the only writer of these rows (merged services §1.1). Every statement below runs in one transaction under the request context and the 5 s statement timeout. `now` is `bizclock.Now()`; `now()` appears in no SQL.

### 2.1 First answer — `POST /v1/responses`

| Step | Statement / rule |
|---|---|
| 1 | `SELECT status FROM meetups WHERE id = $1 FOR SHARE` (E2). No row → `422 UNKNOWN_REFERENCE` on `meetup` |
| 2 | `free_slots`: `SELECT starts_at FROM meetup_slots WHERE meetup_id = $1 AND starts_at = ANY($2)`; a requested instant that is missing → `422 NOT_IN_MEETUP` on `free_slots[i]` (the composite FK of `response_free_slots` would refuse it too; the explicit check names the field) |
| 3 | `status <> 'polling'` → `409 SURVEY_CLOSED` |
| 4 | Person: `INSERT INTO meetup_people (meetup_id, name, position, edit_token_hash, created_at) VALUES ($1, $2, (SELECT COALESCE(MAX(position), 0) + 1 FROM meetup_people WHERE meetup_id = $1), $3, $4) ON CONFLICT (meetup_id, name_key) DO NOTHING RETURNING id` — `name` = the trimmed text as typed (inner spaces and case kept for display), `edit_token_hash` = sha256 of a freshly made token. Count of people ≥ 60 before the insert → `422 TOO_MANY` (E5) |
| 5 | Nothing returned (the name exists): `SELECT id, edit_token_hash FROM meetup_people WHERE meetup_id = $1 AND name_key = lower(btrim($2))`. The caller **owns** it when the request's token hashes to `edit_token_hash`, or when the caller is the meetup's organizer and the person is the organizer's own row (`position = 1` of a meetup whose `account_id` is the session's) and `edit_token_hash IS NULL`. Owner and **no response yet** → continue to step 6 (a token is issued only in the organizer case, §2.2). Not owner, or already has a response → `409 NAME_TAKEN` |
| 6 | `INSERT INTO responses (id, meetup_id, person_id, area, budget, favourite, dietary, rsvp, source, position, created_at, updated_at)` with `rsvp 'pending'`, `source 'app'`, `position = COALESCE(MAX(position), -1) + 1` (data C4); `23505` on `uq_responses_person_id` → `409 NAME_TAKEN` |
| 7 | `INSERT INTO response_free_slots (response_id, meetup_id, starts_at)` for each distinct requested instant |
| 8 | Commit. A `23505` on `uq_meetup_people_edit_token_hash` (a 2⁻²⁵⁶ event) is a `500 INTERNAL` |

### 2.2 When a token is issued

| Case | Token |
|---|---|
| New person created by the guest (steps 4) | **Issued**: the raw token is in the response body, once |
| Person exists, the caller's token owns it | Not issued (the device already has it) |
| Person is the organizer's own row, `edit_token_hash IS NULL`, caller has the organizer session | **Issued** and stored on that row: from then on the organizer answers and orders as a guest on the same footing (merged §3.5 credential rule) |
| Admin writes | Never issued, never limited; the person is created with `edit_token_hash NULL` |

### 2.3 Change one's own answer — `PUT /v1/meetups/{id}/answers/{name}`

E2 lock, then: resolve the person by `(meetup_id, lower(btrim($name)))` (none, or no response → `404`); check ownership (token hash, or admin; the organizer session has **no** power over a guest's name → `403`); `status <> 'polling'` → `409 SURVEY_CLOSED`; `UPDATE responses SET area, budget, favourite, dietary, updated_at WHERE id = $1`; `DELETE FROM response_free_slots WHERE response_id = $1` then insert the new set (ticks are replaced wholesale, merged ERD §4.11). `rsvp`, the person's `name`, `position` and `edit_token_hash` are never touched. **The person row is not renamed** and no row is inserted into `meetup_people`, so `people` holds the name once however many times the answer is edited (SC-8).

### 2.4 RSVP — `PUT /v1/meetups/{id}/rsvps/{name}`

E2 lock; person by `name_key`. Four outcomes:

| Person | Response | Caller | Result |
|---|---|---|---|
| exists | exists | owns it | `UPDATE responses SET rsvp = $1, updated_at = now`; 200 |
| exists | none | owns it | `INSERT INTO responses` (name-only, E4) with the pressed `rsvp`; 201; **one add** |
| none | — | anyone (no token) | `INSERT INTO meetup_people` (E5 cap, token issued) then the name-only response; 201 with `edit_token`; **one add** |
| exists | any | does not own it | 403, nothing written |

Status gate before any write: `polling` → `409 NOT_LOCKED_YET`; `settled` → `409 MEETUP_SETTLED`; `scheduled` and `orders-locked` accept.

## 3. Deltas to the merged tables

| Table | Change | Query it serves |
|---|---|---|
| `meetup_people` | `CREATE UNIQUE INDEX uq_meetup_people_edit_token_hash ON meetup_people (edit_token_hash) WHERE edit_token_hash IS NOT NULL` | `Caller.PersonIDs`: `SELECT id FROM meetup_people WHERE edit_token_hash = $1` on every request that carries `X-Edit-Token` (guest reads of `responses`/`orders`, every guest write) — one index probe instead of a scan. The partial predicate keeps the index to guest rows only: the organizer's, seeded and admin-added people have `NULL` and are not in it |

No column is added, removed or retyped; no constraint is loosened.

## 4. Queries this story runs, and the index each uses

| # | Query | Serves | Index / plan |
|---|---|---|---|
| Q1 | `SELECT id FROM meetup_people WHERE edit_token_hash = $1` | token → person on every guest request | `uq_meetup_people_edit_token_hash` (new) |
| Q2 | `SELECT status FROM meetups WHERE id = $1 FOR SHARE` | E2 gate | PK |
| Q3 | `SELECT id, name, edit_token_hash FROM meetup_people WHERE meetup_id = $1 AND name_key = lower(btrim($2))` | resolve a name | `uq_meetup_people_meetup_id_name_key` |
| Q4 | `SELECT count(*) FROM meetup_people WHERE meetup_id = $1` | E5 cap, only when a new person would be inserted | same unique index (index-only on `meetup_id` prefix) |
| Q5 | `SELECT starts_at FROM meetup_slots WHERE meetup_id = $1 AND starts_at = ANY($2)` | `NOT_IN_MEETUP` | PK `(meetup_id, starts_at)` |
| Q6 | `SELECT id FROM responses WHERE person_id = $1` | has this person answered | `uq_responses_person_id` |
| Q7 | `DELETE FROM response_free_slots WHERE response_id = $1`, then one multi-row `INSERT` | replace ticks | PK `(response_id, starts_at)` |
| Q8 | Guest read of own answer: the generic list of `data` (`responses` where `meetup_id = $1 AND person_id = ANY($2)`) with its batched `response_free_slots` read | `GET /v1/responses?meetup=` on page load and after each write | `idx_responses_meetup_id`, `uq_responses_person_id`, PK of the ticks |
| Q9 | Public meetup by code: the generic list of `data` (`WHERE code = ANY($1)`) and its four batched child reads | `GET /v1/meetups?code=` | `uq_meetups_code`; children by PK / `meetup_id` |

Statements per guest write are fixed (Q1–Q7, at most nine round trips), independent of the number of people or ticks. There is no per-row query anywhere.

## 5. Privacy of `dietary` at the data layer (MTG-009 pt 2)

`responses.dietary` is read by exactly three callers: the author (Q1 gives `person_id`), the meetup's organizer and the admin. The rule is one predicate in `internal/data` (merged `data` §3) and this story adds **no second reader**: the endpoints below return the `Response` record through the same serialiser, which omits the key unless the caller is one of the three. A guest's own `PUT` answers with their own `dietary`; no guest-reachable response ever carries another person's. The value never appears in a log line or an error `message`.

## 6. Migration plan

One new file; one index; no table touched.

| # | File | Forward | Backward (`.down.sql`) | Safe on a populated table? |
|---|---|---|---|---|
| 8 | `20260105000000_meetup_people_edit_token_idx` | `CREATE UNIQUE INDEX IF NOT EXISTS uq_meetup_people_edit_token_hash ON meetup_people (edit_token_hash) WHERE edit_token_hash IS NOT NULL;` | `DROP INDEX IF EXISTS uq_meetup_people_edit_token_hash;` | Yes. Plain (not `CONCURRENTLY`) on purpose: the table holds at most tens of thousands of rows (≤ 60 people per meetup), the build takes milliseconds and blocks writers only for that time, and a plain build inside the migration transaction cannot leave an `INVALID` index behind after a failure. Existing rows cannot violate uniqueness: a token is 32 random bytes, so two stored hashes are never equal, and `NULL`s (the organizer's, seeded and admin-added people) are outside the partial predicate. The backward step drops only the index; nothing else depends on it, and queries fall back to a scan |

Numbering: after #7 (`20260104000100_meetups_code_immutable`); it depends only on #2 (`20260102000100_collections`), where `meetup_people` is created, so it is independent of the order in which `auth`, `orders` and `billing` merge. If a later story's migration reuses the `20260105…` prefix, the file name is the tie-break and nothing here depends on its place among them.

**Backward safety summary.** Rolling back #8 is safe at any time and loses nothing; running it forward again rebuilds the index from the stored hashes.

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-2, SC-3, SC-8 (answer stored, replaced, person once) | §2.1, §2.3 |
| SC-6 (`free_slots` not a slot) | §2.1 step 2 |
| SC-10 (locked → 409) | E2, §2.1 step 3, §2.3 |
| SC-13, SC-14, SC-19 (own token only) | E6, §2.3, §2.4 table row 4 |
| SC-15, SC-20 (name taken, first write wins) | E3, §2.1 steps 4–6 |
| SC-16, SC-17, SC-21 (own answer only, `dietary` private) | Q1, Q8, §5 |
| SC-23, SC-24, SC-29, SC-30 (RSVP, name-only response, settled) | E4, §2.4 |
| SC-9 (limit), SC-5 (lengths) | services file §3 |
