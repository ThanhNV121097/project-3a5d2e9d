# ERD extension — Create a meetup and invite link: meetups (module `meetups`)

Story: `docs/meetups/stories/create-a-meetup-and-invite-link-meetups.md` · Requirements: MTG-001, MTG-002, MTG-003 · Engine: PostgreSQL 16

This file **extends** the project ERD. `meetups`, `meetup_slots`, `meetup_candidate_venues`, `meetup_people` and `responses` are already fully specified (columns, CHECKs, foreign keys with `ON DELETE`, indexes and the query each serves) in the merged ERD §4.6–4.10 and in `site-data-from-the-database.md` (the `data` migration creates `meetups.account_id`; `auth` migration #5/#6 adds its FK and `idx_meetups_account_id_status`). They are **not restated**. This story adds **no table and no column**. It records the one constraint it adds, how the create writes the existing tables, the queries the organizer list runs, and the migration plan.

The mock (`src/lib/mock/create-a-meetup-and-invite-link-meetups.ts`) was read and judged. It stores a meetup as one JSON record (`slots`, `candidate_venues`, `people` lists, `organizer`, `payer`, `reminder_channel: "email"`). Every field of it maps to the merged tables (merged ERD §1 mapping), so nothing in the schema changes to suit it. What the mock got wrong or left out is in the `services` file §1.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| E1 | The code must be "immutable after creation" (MTG-002 AC-7, SC-22). The merged ERD makes it `readonly` only in the API layer; any other writer of `meetups` (a later story's SQL, a hand-run statement) could still change a code that people already hold as a link | **A `BEFORE UPDATE OF code` trigger refuses any change of `code`** with SQLSTATE `23514`, which `apikit.Classify` already maps to `422` (§3). The API layer still never writes the column; the trigger is the second line, like every other CHECK in the schema | Application-only: the invariant would hold only while every future writer remembers it. A column-level `REVOKE UPDATE (code)`: the app connects as one role that owns the table, so it protects nothing |
| E2 | The mock tests "a colliding code is retried" with an in-memory `Set`. Real collisions are found by the database | **The unique index `uq_meetups_code` is the only collision check.** The create runs the whole write in one transaction, and on `23505` naming `uq_meetups_code` rolls back and tries again with a new random suffix (at most 5 attempts). A pre-check `SELECT` would be racy and would cost a query on every create | Check-then-insert: two simultaneous creates of "Friday drinks" can pick the same suffix and one fails after the check passed |
| E3 | The organizer's list needs `answered_count` and `people_count` per card. The merged ERD has `idx_responses_meetup_id`, but no stored counter | **No counter column.** Counts are computed for the page's meetups in one batched `GROUP BY` (§4). A stored counter would be a second copy to keep in step with every guest write by three other stories | A `meetups.answered_count` column: written by `responses` and by admin edits, read by one screen |

## 2. How the create writes the existing tables

One transaction per attempt, written by module `meetups` (the owner of these rows, merged services §1.1).

| Table | Rows written | Values |
|---|---|---|
| `meetups` | 1 | `id` `gen_random_uuid()::text`; `code` (§5); `account_id` = the session's account; `title`, `description` trimmed; `organizer` = `payer` = the account's `name`; `status` `'polling'`; `final_slot`, `venue_id` NULL; `bill_total`, `ship`, `discount`, `tip` `0`; `split_mode` `'orders'`; `reminder_channel` = the account's `reminder_channel`; `source` `'app'`; `position` = `COALESCE(MAX(position), -1) + 1` computed in the INSERT (data design C4); `created_at` = `updated_at` = `bizclock.Now()` |
| `meetup_slots` | 1–10 | `starts_at` = the sent instant **truncated to whole seconds**; `position` 1..n in the order sent |
| `meetup_candidate_venues` | 0–3 | `venue_id`; `position` 1..n in the order sent |
| `meetup_people` | 1 | `name` = the account's `name` (1–60, the same bound), `position` 1, `edit_token_hash` NULL, `has_paid` false, `custom_share` 0, `share_amount` 0 |

- The deferred FK `(id, final_slot) → meetup_slots` does not engage: `final_slot` is NULL (MATCH SIMPLE).
- The organizer's person row has **no edit token** (merged guest rule): the organizer acts through the session, and the first write under that name as a guest issues one (`meetups` guest story).
- `reminder_channel` is read from `accounts` once, inside the same transaction, so a profile change racing the create is either fully before or fully after it.
- A venue deleted between the existence check and the insert fails the FK with `23503` → `422 UNKNOWN_REFERENCE` (data's mapping), never a 500.

## 3. The one constraint added

| Object | Definition | Why |
|---|---|---|
| function `chot_meetups_code_immutable()` | `RETURNS trigger`, plpgsql: `IF NEW.code IS DISTINCT FROM OLD.code THEN RAISE EXCEPTION 'meetups.code is immutable' USING ERRCODE = '23514', CONSTRAINT = 'trg_meetups_code_immutable'; END IF; RETURN NEW;` | A changed code breaks every link already sent |
| trigger `trg_meetups_code_immutable` | `BEFORE UPDATE OF code ON meetups FOR EACH ROW EXECUTE FUNCTION chot_meetups_code_immutable()` | Fires only when a statement lists `code` in its SET clause, so every other update (status, bill, `updated_at`) pays nothing |

An `UPDATE` that sets `code` to its current value is allowed (`IS DISTINCT FROM`); `INSERT` and the seed are untouched. Deleting the meetup is unaffected.

## 4. Queries this story runs, and the index each uses

| # | Query | Serves | Index / plan |
|---|---|---|---|
| Q1 | `INSERT INTO meetups …` | create | `uq_meetups_code` checked on insert (the collision answer, E2) |
| Q2 | `SELECT id FROM venues WHERE id = ANY($1)` | existence of the ≤ 3 candidate venues in one round | PK |
| Q3 | `SELECT name, reminder_channel FROM accounts WHERE id = $1` | organizer name and channel | PK |
| Q4 | the page: `SELECT m.*, COALESCE(m.final_slot, fs.starts_at) AS sort_at FROM meetups m LEFT JOIN LATERAL (SELECT starts_at FROM meetup_slots WHERE meetup_id = m.id ORDER BY position LIMIT 1) fs ON true WHERE m.account_id = $1 AND m.status <> 'settled' ORDER BY sort_at, m.id LIMIT $2 OFFSET $3` (the `settled` list uses `m.status = 'settled'` and `ORDER BY sort_at DESC, m.id`) | `GET /v1/my-meetups` | `idx_meetups_account_id_status` narrows to the organizer's rows; the lateral read uses `uq_meetup_slots_meetup_id_position`. The sort is on a computed instant and is done on the narrowed set (one organizer's meetups: tens, at most a few hundred), so **no index on the expression**: it would serve one screen and be written on every lock |
| Q5 | `SELECT count(*) …` with the Q4 `WHERE` | `total` | same index |
| Q6 | `SELECT meetup_id, count(*) FROM responses WHERE meetup_id = ANY($1) GROUP BY meetup_id` | `answered_count` for the page (≤ 100 ids) | `idx_responses_meetup_id` |
| Q7 | child lists of the page: slots, candidate venues, people (names), paid names, one query each with `meetup_id = ANY($1)` | the Meetup — full shape | PKs / `uq_meetup_people_meetup_id_name_key` — the same batched loader the generic list uses |

`people_count` is `len(people)` from Q7, so it costs no query. Statement count per list call is fixed (Q4, Q5, Q6, Q7×4 = 7), not per row.

`idx_meetups_account_id_status` ships in `auth` migration #6 (`CREATE INDEX CONCURRENTLY`). Until it is applied the same queries run as a sequential scan of `meetups`, which is correct and, at the project's scale (tens of meetups), faster than the index; nothing in this story needs to wait for it.

## 5. Invite code (the rule the database enforces and the app makes)

- **Database:** `code text NOT NULL UNIQUE` with `ck_meetups_code_format` (`^[a-z0-9-]{1,20}$`) — unchanged.
- **App (one function, in package `data`, shared with the admin's generic POST — `data` design: "the same function the `meetups` story calls"; this story calls it and does not write a second):** fold the trimmed title to lower case; decompose accents and drop the combining marks; map `đ`/`Đ` to `d`; replace every run of characters outside `a-z0-9` with one `-`; trim `-` from both ends; cut to 12 characters; trim a trailing `-` again; if nothing is left use `meetup`; append `-` and four characters from `[a-z0-9]` read from `crypto/rand`. Result matches `^[a-z0-9-]{1,12}-[a-z0-9]{4}$`, at most 17 characters, inside the 20 of the CHECK. `Hạnh's birthday!!` → `hanh-s-birth-…`; `☕☕` → `meetup-….`
- Immutable thereafter (E1).

## 6. Migration plan

One new file; no table is created or altered, no data is touched.

| # | File | Forward | Backward (`.down.sql`) | Safe on a populated table? |
|---|---|---|---|---|
| 7 | `20260104000100_meetups_code_immutable` | `CREATE FUNCTION chot_meetups_code_immutable() …; CREATE TRIGGER trg_meetups_code_immutable BEFORE UPDATE OF code ON meetups …` (§3) | `DROP TRIGGER IF EXISTS trg_meetups_code_immutable ON meetups; DROP FUNCTION IF EXISTS chot_meetups_code_immutable();` | Yes. No row is read or rewritten; `CREATE TRIGGER` takes a brief `SHARE ROW EXCLUSIVE` lock on `meetups` (blocks writers for milliseconds, not readers) and the table is small. Existing rows are not checked: only future updates of `code` are refused. The seed and every merged sample code are unaffected (inserts only). The backward step removes the guard and loses nothing |

Numbering: after the `auth` files #4–#6 (`20260103…`) so it applies after the `meetups` table exists; it depends only on #2 (`20260102000100_collections`). The migration is independent of `auth` #5/#6, so either order of those two stories merging is safe.

**Backward safety summary.** Rolling back #7 alone is safe at any time and reversible by running it forward again. Nothing else in this story has DDL.

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-7, SC-13 (status, organizer, people, `+07:00` slots, channel, split mode) | §2 |
| SC-14, SC-16 (code shape, symbols-only title) | §5 |
| SC-15 (collision retried, no duplicates) | E2, `uq_meetups_code` |
| SC-22 (an edit that sends `code` changes nothing) | E1 and `services` §1 D6 |
| SC-23, SC-25–SC-33, SC-36–SC-38 (organizer scoping, order, counts) | §4 Q4–Q7 and the visibility rule of `site-data-from-the-database.md` |
