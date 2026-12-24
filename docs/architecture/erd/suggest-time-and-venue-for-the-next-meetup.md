# ERD extension — Suggest time and venue for the next meetup (module `habits`)

Story: `docs/habits/stories/suggest-time-and-venue-for-the-next-meetup.md` · Requirement: HAB-007 · Engine: PostgreSQL 16

This file **extends** the project ERD. The suggestion is computed from `meetup_people`, `meetups`, `responses`, `response_free_slots`, `venues` and `menu_items`, all already specified (columns, CHECKs, `ON DELETE`, indexes) in the merged ERD §4 and in the habits statistics extension (`docs/architecture/erd/habits-basic-personal-statistics.md`: H3 payer rule, H4 name matching, H7 one snapshot, H9 Vietnam-clock bucketing). They are **not restated**. The story is read-only ("Any new table or write path" is out of scope), so it adds **no table, no column, no constraint and no index**.

## 1. Decisions the story and the mock left open

The UI PR (#38) has one mock, `src/lib/mock/suggest-time-and-venue-for-the-next-meetup.ts`. It is unreviewed input; what the schema takes from it and what it refuses:

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| G1 | **What "the organizer's own settled meetups" means.** | The set `mine` = meetups with `status = 'settled'` that carry a `meetup_people` row whose `name_key = lower(btrim($account_name))` (habits H4: matched by PostgreSQL, so `"lan "` counts, SC-21). Not `meetups.account_id`, so a meetup the organizer attended as a guest counts, exactly as in the Habits figures | `meetups.account_id = caller`: "Meetups" on the page and the panel's gate would disagree about how many settled meetups the person has |
| G2 | **What an "answer" is and what "free in a cell" means.** The reason says "Free in 6 of 9 answers", so the numerator can never exceed the denominator. HAB-003 counts *ticks*, which can | `answers_total` = the number of `responses` rows on `mine` (every person's answer, including those with no tick and no budget). A cell's `answers_free` = the number of **distinct** `responses` that ticked at least one `response_free_slots.starts_at` falling in the cell. Two Saturday-afternoon ticks of one answer count once. The locked times of the meetups do **not** add to it (HAB-003 adds them; HAB-007 pt 2 says "survey answers" only) | Reusing the grid's tick count: "Free in 14 of 9 answers" |
| G3 | **Tie order of cells.** | `answers_free DESC, day ASC (Monday first), part ASC (MORNING < AFTERNOON < EVENING)` in one `ORDER BY ... LIMIT 1` (SC-2, SC-3). Day and part are bucketed in SQL on `bizclock.Name()` as a bound parameter, never the session `TimeZone` (habits H9; SC-4, SC-5) | Tie-breaking in Go from rows: a second ordering rule beside the one the SQL needs for `LIMIT 1` |
| G4 | **Budget.** `responses.budget` is `''` or one of four keys (`ck_responses_budget`). | The band applied is the most frequent **non-empty** `budget` on `mine`'s answers; a tie goes to the lower band (`under-40 < 40-60 < 60-90 < over-90`). Upper limits in VND, held as one Go constant map: `under-40` 40000, `40-60` 60000, `60-90` 90000, `over-90` none. No non-empty answer: no band, the test is skipped (SC-10) | Reading the limit from the database: the four keys are a CHECK-guarded constant, a table would be a second place to keep them in step with `src/lib/survey.ts` |
| G5 | **"Cheapest size-M drink".** Size M is `menu_items.price` (`size_up` is the extra for L). | A venue's cheapest drink is `min(price)` over its `menu_items` with `price > 0`. A venue with no such row (no menu, or only `0` placeholders) is **not excluded** by the budget test (story assumption). A venue passes when it has no limit applied, or has no priced item, or `min(price) <= limit` (SC-8, SC-9) | Counting `price = 0` rows: a placeholder would make every venue "cheap" |
| G6 | **Venue ties.** | `visits DESC, venues.position ASC` (the owner's order, `NOT NULL`, so the story's "venue name" fallback is never reached), then `lower(name) COLLATE "C"`, `name COLLATE "C"`, `id` so the result is deterministic (SC-11) | Ordering by name first: contradicts "earlier in the owner's order" |
| G7 | **Visits.** | `visits` = the number of `mine` meetups locked at that venue. `meetups.venue_id` is never null on a settled meetup (`ck_meetups_locked_has_time_venue`), so no `NULL` venue group exists | — |
| G8 | **Same-named strangers and small groups.** The answers counted are other people's (the whole group of each of the caller's meetups), and two people sharing a name merge (habits H5, SRS open question 3) | **Accepted and bounded by the response shape**: only four counts, a band key, a venue id/name and a day/part leave the server. No answer text, name, dietary text, area, favourite, bank field or share is selected by any statement here. With a group of two a band can be inferred to be one person's choice; that is the same exposure as the survey summary the organizer already reads on their own meetup, and a guest-only attendee learns a band, not who chose it | Restricting to meetups the caller owns: contradicts G1 |
| G9 | **One snapshot, read-only.** | The five statements below run in the one `READ ONLY`, `REPEATABLE READ` transaction of habits H7 (`pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}`): the venue never disagrees with the gate, and nothing is written, locked or counted (SC-14) | Separate statements on the pool: a tick landing between the count and the cell could show a suggestion built from a changed set |

### 1.1 The mock, read and judged

| Mock | Verdict |
|---|---|
| `Suggestion` interface: `day`, `part`, `time_reason`, `venue`, `venue_name`, `venue_reason`, `answers_free`, `answers_total`, `visits`, `budget` | Same names and types as merged services §3.8, with the nullability decided in the services file §1 (S-S3). Money never enters the wire, so the schema has nothing to add |
| `day: number \| null`, `part: ... \| null`, `venue`/`venue_name: null`, `budget: null` | Kept: `null` is the honest value for "no free-time answers" (all of `day`, `part` together), "no venue passes" (`venue`, `venue_name` together) and "no budget answer" (`budget`). No `null` appears in a column; they are computed absences |
| `time_reason`, `venue_reason` carried as strings on the object | **Departs from merged §3.8**: the server does not send them (services file S-S2). The page keeps `Suggestion` unchanged because the client file fills the two fields from the counts |
| `budget: "40-60"` is a key, labelled client-side by `budgetLabel` | Matches `ck_responses_budget`; the label stays in the browser (money is formatted by the site's one formatter) |

## 2. Deltas to the merged tables

None. No table, column, constraint or index is added, changed or dropped. Every index the statements use already exists:

| Index | Table | Statement it serves |
|---|---|---|
| `idx_meetup_people_name_key` (habits story §2; created by it or by an earlier migration) | `meetup_people` | R1: the caller's rows across all meetups. **Prerequisite**: the habits statistics story is merged first (story Dependencies) |
| PK `meetups(id)` | `meetups` | R1, R4: status and `venue_id` of each of the caller's meetups |
| `idx_responses_meetup_id (meetup_id)` | `responses` | R2: answers and budgets of each `mine` meetup |
| `idx_response_free_slots_meetup_id_starts_at (meetup_id, starts_at)` | `response_free_slots` | R3: the denormalised `meetup_id` pins ticks to `mine` without joining `responses`; the index also delivers `starts_at` for the bucketing |
| PK `venues(id)` | `venues` | R4: name and `position` |
| `idx_menu_items_venue_id_position (venue_id, position)` | `menu_items` | R4: `min(price)` per venue by prefix `venue_id` (a menu is tens of rows) |

## 3. Queries this story runs

`$1` = the account's `name` as stored; `$2` = `bizclock.Name()`. All run inside the one transaction (G9), each under the request context and the 5 s statement timeout of merged §2.8. `mine` is written once and used by R2–R4:

```sql
mine AS (SELECT p.meetup_id
         FROM meetup_people p JOIN meetups m ON m.id = p.meetup_id
         WHERE p.name_key = lower(btrim($1)) AND m.status = 'settled')
```

| # | Statement (shape) | Serves | Plan |
|---|---|---|---|
| R0 | `SELECT name FROM accounts WHERE id = $1`, plus `SELECT lower(btrim($1)) = lower(btrim($2))` when `person` was sent | the name for `mine`; the `?person=` check (403 when different) | PK `accounts(id)` |
| R1 | `SELECT count(*) FROM mine` | the gate: fewer than 2 → `404 NOT_FOUND`, and R2–R4 are not run (SC-15, SC-16, SC-17: a `polling` / `scheduled` / `orders-locked` meetup is not `settled`) | `idx_meetup_people_name_key` then PK `meetups` |
| R2 | `WITH mine AS (…) SELECT budget, count(*)::int FROM responses WHERE meetup_id IN (SELECT meetup_id FROM mine) GROUP BY budget` | `answers_total` = the sum of every group (the `''` group included); the band (G4) = the largest non-empty group, lower band on a tie | `idx_responses_meetup_id` |
| R3 | `WITH mine AS (…) SELECT (extract(isodow FROM l) - 1)::int AS day, CASE WHEN extract(hour FROM l) < 12 THEN 0 WHEN extract(hour FROM l) < 17 THEN 1 ELSE 2 END AS part, count(DISTINCT response_id)::int AS answers FROM (SELECT f.response_id, f.starts_at AT TIME ZONE $2 AS l FROM response_free_slots f WHERE f.meetup_id IN (SELECT meetup_id FROM mine)) t GROUP BY 1, 2 ORDER BY answers DESC, day, part LIMIT 1` | `day`, `part` (`0/1/2` → `MORNING/AFTERNOON/EVENING` in Go), `answers_free` (G2, G3). No row → no free-time answer on any `mine` meetup → time part null | `idx_response_free_slots_meetup_id_starts_at` |
| R4 | `WITH mine AS (…), c AS (SELECT v.id, v.name, v.position, count(*)::int AS visits, (SELECT min(mi.price) FROM menu_items mi WHERE mi.venue_id = v.id AND mi.price > 0) AS cheapest FROM mine JOIN meetups m ON m.id = mine.meetup_id JOIN venues v ON v.id = m.venue_id GROUP BY v.id, v.name, v.position) SELECT id, name, visits FROM c WHERE $3::bigint IS NULL OR cheapest IS NULL OR cheapest <= $3 ORDER BY visits DESC, position, lower(name) COLLATE "C", name COLLATE "C", id LIMIT 1` with `$3` = the band's limit in VND, or `NULL` when no band or the band is `over-90` | `venue`, `venue_name`, `visits` (G4–G7). No row → no venue passes → venue part null (SC-23) | PK `meetups`, PK `venues`, `idx_menu_items_venue_id_position` by prefix |

Five round trips whatever the history; no per-meetup query. Rows touched for the target person (200 meetups on 10 000, ~6 answers and ~3 ticks each): ≈ 200 `meetup_people` / `meetups` probes, ≈ 1 200 answers, ≈ 3 600 ticks, ≤ 200 venue groups. Every statement is driven by `mine` and reads by a `meetup_id` / PK index, which is what keeps the endpoint inside the 800 ms p95 (SC-25). If it is missed when measured, the follow-up is folding R2 and R3 into one statement over `mine`; no index would help more.

## 4. Privacy and integrity notes

- **Selected columns are explicit**: `responses.budget`, `response_free_slots.starts_at`/`response_id` (counted, never returned), `venues.id/name/position`, `menu_items.price`, `meetup_people.meetup_id`. `dietary`, `area`, `favourite`, `rsvp`, `edit_token_hash`, `custom_share`, `share_amount`, bank fields and `password_hash` are in no statement of this feature (SC-18).
- **Nothing in a request chooses the rows.** `$1` comes from the session's account; the only query parameter, `person`, is compared in R0 and then ignored (habits S2).
- Read-only: the transaction is `READ ONLY` and the code path contains no `INSERT`, `UPDATE` or `DELETE` (SC-14); a test greps for them.
- No personal value (name, venue, count) appears in a log line; the log holds `request_id`, the account id and the failing statement number.

## 5. Data volume and growth

Nothing new is stored. The response is a fixed ~250-byte object; the rows read are bounded by the person's own settled meetups (G1).

## 6. Migration plan

**No migration is required.**

| Direction | What | Safe on a populated table? |
|---|---|---|
| Forward | none | n/a |
| Backward | none (the story ships no schema; reverting is removing the route) | n/a |

The one prerequisite is data, not schema: `idx_meetup_people_name_key` must exist, which the habits statistics story guarantees (it checks `main` and creates it with `CREATE INDEX IF NOT EXISTS` only if absent). If the index were missing R1 is a sequential scan of `meetup_people`: slower, still correct.

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-1 … SC-3 | G2, G3; R3 |
| SC-4, SC-5 | G3 (`$2`, habits H9); R3 |
| SC-6, SC-20, SC-21 | G1; `mine` |
| SC-7 … SC-11 | G4 – G7; R2, R4 |
| SC-12, SC-13 | the counts `answers_free`, `answers_total`, `visits`, `budget` (R2–R4); the sentences are the client's (services file S-S2) |
| SC-14 | G9, §4 |
| SC-15 … SC-17 | R1 |
| SC-18 | §4; services file §2 |
| SC-23, SC-24 | R4 / R3 returning no row (services file S-S3) |
| SC-25 | §3 |
| SC-19, SC-22, SC-26 | frontend and services file |
