# ERD extension — Survey results by time slot and lock time and venue (module `meetups`)

Story: `docs/meetups/stories/survey-results-by-time-slot-and-lock-time-and-venu.md` · Requirements: MTG-008, MTG-009, MTG-010, MTG-011, MTG-012 (channel only) · Engine: PostgreSQL 16

This file **extends** the project ERD. `meetups`, `meetup_slots`, `meetup_candidate_venues`, `meetup_people`, `responses`, `response_free_slots` and `venues` are already fully specified (columns, CHECKs, foreign keys with `ON DELETE`, indexes and the query each serves) in the merged ERD §4.3–4.11 and the earlier story files. They are **not restated**. This story adds **no table, no column, no index and no constraint**. It records how the lock and the channel change write the existing tables, what the page reads, the one concurrency rule, and the migration plan (there is nothing to migrate).

The mock (`src/lib/mock/survey-results-by-time-slot-and-lock-time-and-venu.ts`) was read and judged. It writes one whole `meetups` record through `saveRecord` with `status`, `final_slot`, `venue` (lock) or `reminder_channel` (channel). Every one of those fields already has a column, and the merged `ck_meetups_locked_has_time_venue` and the deferred FK `(id, final_slot) → meetup_slots(meetup_id, starts_at)` already state the invariants the mock checks by hand in the browser. Nothing in the schema changes to suit it.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| E1 | Two guest writes can race the lock: an answer committed one millisecond after the lock would be missing from the tally the organizer locked on, and a guest could still write after `scheduled` | **No new mechanism: the lock is the writer the `responses` design already waits for.** Every guest write opens with `SELECT status FROM meetups WHERE id = $1 FOR SHARE` (responses story E2). The lock's `UPDATE meetups …` takes the row's exclusive lock, so it waits for guest writes in flight and every later guest write sees `scheduled` and answers `409 SURVEY_CLOSED` | A second lock table or an advisory lock: another object to keep in step with E2 for no gain |
| E2 | Two simultaneous locks (SC-27): the first must win, the second must answer `409 ALREADY_LOCKED` | **The conditional `UPDATE … WHERE id = $1 AND status = 'polling'` is the arbiter**, as the merged contract says. The second statement waits for the first's row lock, re-evaluates `status = 'polling'` on the committed row, matches nothing and returns 0 rows → `409`. No pre-check `SELECT` decides it (it would be racy) | `SELECT … FOR UPDATE` then `UPDATE`: serialises the same way but costs a round trip and invites a state check made on stale data |
| E3 | `final_slot` must be one of the meetup's proposed times. The merged ERD enforces it with the deferred composite FK, but a violated FK is a `23503` with no field name | **The handler checks first and names the field** (`SELECT 1 FROM meetup_slots WHERE meetup_id = $1 AND starts_at = $2` → `422 NOT_IN_MEETUP` on `final_slot`); the FK stays as the second line. A `23503` that still reaches the handler (an admin removed the slot between check and commit) is mapped to the same `422` on `final_slot`, never `500` | Relying on the FK alone: the user would see a generic error instead of "that time was not proposed" |
| E4 | Must the locked venue be one of `meetup_candidate_venues`? The UI offers only the candidates (or every venue when there are none, SC-21), but the merged contract refuses only an **unknown** venue | **Any existing venue is accepted.** The candidate list is a suggestion made at creation, not a constraint: no column or CHECK ties `venues` to `meetup_candidate_venues`, and the organizer may legitimately change their mind to a venue the group did not vote on if the page is later given a free choice. The server's job is referential: an unknown id is `422 UNKNOWN_REFERENCE` on `venue` | Requiring membership: needs a second existence query and would make SC-21 (no candidates → any venue) a special case on the server too |
| E5 | The "answered" count and the per-slot denominator | **`answered` is the number of `responses` rows of the meetup**, including name-only rows made by pressing an RSVP or ordering first (responses story E4: an empty answer and a name-only answer are the same row). A person with no `responses` row is "waiting" and does not count as answered. No stored counter (create story E3) | A flag for "answered the survey": a second state for every reader, which nothing in the SRS shows |

## 2. How the writes touch the existing tables

Written by module `meetups` (the only writer of these rows, merged services §1.1). Each runs under the request context and the 5 s statement timeout; `now` is `bizclock.Now()` and `now()` appears in no SQL.

### 2.1 Lock — one statement

```sql
UPDATE meetups
   SET status = 'scheduled', final_slot = $2, venue_id = $3, updated_at = $4
 WHERE id = $1 AND status = 'polling'          -- organizer: AND account_id = $5
RETURNING id
```

| Column | Value |
|---|---|
| `status` | `'scheduled'` (the polling → scheduled move of the merged status machine; written together with the two columns below so `ck_meetups_locked_has_time_venue` holds at every instant) |
| `final_slot` | the matching `meetup_slots.starts_at` instant, exactly as stored |
| `venue_id` | the sent venue id (`REFERENCES venues(id)` `RESTRICT`: the venue can no longer be deleted, which is the existing 409 `REFERENCED`) |
| `updated_at` | `bizclock.Now()` |

No other column of `meetups` is touched; no row of `meetup_slots`, `meetup_candidate_venues`, `meetup_people`, `responses` or `response_free_slots` is written. After the `UPDATE` the handler re-reads the meetup with the exported `data` loader and serialiser (so `final_slot` and `venue` appear, `data` S4).

### 2.2 Reminder channel — one statement

```sql
UPDATE meetups SET reminder_channel = $2, updated_at = $3 WHERE id = $1   -- organizer: AND account_id = $4
```

`ck_meetups_reminder_channel` (`IN ('email','zalo')`) is the second line behind the handler's closed-set check. Allowed in every status (the panel is drawn in all three states). Setting the value it already has is a normal success (idempotent). Nothing is stored for sending: no reminder row, no job, no Zalo or email address (merged ERD: reminders are AFTER LAUNCH).

### 2.3 What the page reads (no write)

| Need | Source | Visibility rule |
|---|---|---|
| The meetup with its lists (`slots`, `candidate_venues`, `people`, `paid`) and the organizer fields | the batched loader of `data` | `meetups.account_id = caller`; another account's or a missing id is `404` |
| Raw answers with `dietary` | the generic list `GET /v1/responses?meetup=<id>` (`data` §3: the meetup's organizer sees `dietary`; nobody else does) | unchanged |
| Venue names | `GET /v1/venues` | public |

The tallies (per slot, areas, budgets, favourites, dietary, going / not going / waiting) are **not** computed in SQL: see the services file §1 S1. The merged ERD's indexes cover every read: PK on `meetups`, `idx_responses_meetup_id` for the answers, the batched child loaders.

## 3. Deltas to the merged tables

None. No column added, removed or retyped; no constraint loosened; no index added.

## 4. Queries this story runs, and the index each uses

| # | Query | Serves | Index / plan |
|---|---|---|---|
| Q1 | `SELECT … FROM meetups WHERE id = $1 AND account_id = $2` (admin: no `account_id`) | ownership and the page read; the `404` | PK |
| Q2 | child lists of that one meetup: slots, candidate venues, people, paid names (one query each, `meetup_id = $1`) | the Meetup — full shape | PKs / `uq_meetup_people_meetup_id_name_key` |
| Q3 | `SELECT 1 FROM meetup_slots WHERE meetup_id = $1 AND starts_at = $2` | `NOT_IN_MEETUP` | PK `(meetup_id, starts_at)` |
| Q4 | `SELECT 1 FROM venues WHERE id = $1` | `UNKNOWN_REFERENCE` | PK |
| Q5 | the conditional `UPDATE` of §2.1 | the lock; `409` when it matches nothing | PK |
| Q6 | the `UPDATE` of §2.2 | the channel | PK |
| Q7 | the generic `responses` list `WHERE meetup_id = $1` with its batched `response_free_slots` read | the answers behind the tallies | `idx_responses_meetup_id`, PK of the ticks |

Statement count is fixed (the lock is Q1–Q5 plus the re-read), whatever the number of answers. At most 60 people per meetup (responses story E5) keeps the answers to one page of the generic list (`limit` 100).

## 5. Migration plan

**No migration file.** The story has no DDL.

| Direction | What | Safe on a populated table? |
|---|---|---|
| Forward | none — the endpoints are code only and write columns that exist since `20260102000100_collections` | n/a |
| Backward | none — reverting the code leaves every locked meetup exactly as it is: `status = 'scheduled'`, `final_slot`, `venue_id` are ordinary columns the generic reads, the guest invite page and the admin already understand | n/a |

**Rollout order.** The frontend pull request (mock) merges first; this story's backend removes the mock. Between the two the page keeps working on the mock, and after the swap a meetup locked through the real endpoint is the same row the guest page (`GET /v1/meetups?code=`) reads, which is SC-29. A meetup locked by the admin through the generic `PUT /v1/meetups/{id}` is indistinguishable from one locked here.

**Irreversibility.** A lock cannot be undone from the screens (merged contract). That is a product rule, not a schema one: the admin's generic `PUT` can still set `status` back, bound only by `ck_meetups_locked_has_time_venue`.

## 6. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-1…15, SC-33, SC-34 (page, tallies, summary, who is coming) | §2.3, E5; tallies computed by the client from raw answers |
| SC-16…18 (dietary visible to the organizer only) | §2.3 (`data` §3 rule) |
| SC-19…23, SC-25, SC-26 (lock and its checks) | §2.1, E3, E4 |
| SC-24, SC-27 (other organizer, two locks) | Q1 (`404`), E2 (`409`) |
| SC-29 (guest invite page shows the locked plan) | §5 rollout order; the `data` public projection |
| SC-36, SC-37 (reminder moments) | no storage: derived in the browser from `final_slot` |
| SC-38, SC-40 (channel) | §2.2 |
