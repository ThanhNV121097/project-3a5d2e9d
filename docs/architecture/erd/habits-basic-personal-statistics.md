# ERD extension — Habits: basic personal statistics (module `habits`)

Story: `docs/habits/stories/habits-basic-personal-statistics.md` · Requirements: HAB-001 … HAB-006 (HAB-007 is its own later story) · Engine: PostgreSQL 16

This file **extends** the project ERD. Everything `habits` reads — `accounts`, `meetups`, `meetup_people`, `responses`, `response_free_slots`, `orders`, `menu_items`, `venues` — is already fully specified (columns, CHECKs, `ON DELETE`, indexes and the queries they serve) in the merged ERD §4 and in the billing extension (`meetup_people.share_amount`, `meetups.orders_locked_at`). They are **not restated**. `habits` is read-only (merged services §1.1: "owns nothing"), so this story adds **no table and no column**. It records how the statistics are read, the decisions the mock left open, the queries the endpoint runs and the one index it may have to create.

**The mock was read and judged.** PR #36 has one mock module, `src/lib/mock/habits-basic-personal-statistics.ts`: `useHabitsStats()` computes the answer of `GET /v1/habits` in the browser from the **whole** `meetups`, `orders`, `responses`, `menu_items` and `venues` collections through `useCollection`, using `habitsFor` in `src/lib/habits.ts`. The shape it returns is exactly merged services §3.8 (field for field), so the API keeps it; what the schema takes from its *logic*, and what it refuses, is in §1.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| H1 | **The mock reads every meetup, order and answer of the site** to compute one person's figures (and, for a signed-in organizer, the generic reads of `data` would hide most of it anyway: another organizer's orders and answers are not readable) | The server computes the figures from the database with **aggregate queries scoped to the person's own `meetup_people` rows** (§3). The browser receives only the result. The `useCollection` reads of this page are deleted | Letting the browser keep computing: needs every organizer's private rows readable (breaks SC-6 and SC-35) and ships 100–300 rows per collection on every load |
| H2 | **Debt amounts.** The mock guesses a share: `ceil(bill_total / people / 1000) × 1000` for everybody | The amount of a debt is **the stored `meetup_people.share_amount`** of the person who owes (billing B7: written by every bill save, every tick and by `billing.Refresh` at "Lock orders"). The equal-split guess is wrong for `orders` and `custom` splits and for a payer who takes the remainder. A person whose stored share is `0` has no row (a `0 ₫` line owes nothing; it also covers "joined after the last billing write", billing B7) | Re-computing shares live in `habits`: a second copy of the rounding rule (billing S3) that would drift from the one the organizer sees |
| H3 | **Who is the payer.** The mock compares `m.payer === person` as raw strings. `meetups.payer` is free text (an admin can edit it, `"lan "` vs `"Lan"`) | **Billing's rule B5, reused verbatim:** the payer is the `meetup_people` row whose `name_key = lower(btrim(meetups.payer))`; when none matches, the row at `position = 1`. The same fragment is used for "Times you paid", "You owe", "Owed to you", `still_owe_count`. A meetup with no resolvable payer (no row at position 1 either) yields no debts and does not count as paid-by-anyone | A second payer rule in `habits`: "Times you paid" would disagree with the organizer's own bill page |
| H4 | **Matching a person to their rows.** The mock does `people.includes(name)` (exact) for meetups and `r.name === person` for answers/orders | `meetup_people.name_key = lower(btrim($account_name))`, evaluated **by PostgreSQL** (the same expression that defines the generated column, so Go never re-implements case folding). One `me` row per meetup (the `UNIQUE (meetup_id, name_key)` guarantees at most one). Answers, free ticks and order lines are reached **through that row** (`responses.person_id`, `orders.person_id`), never by comparing names again | Comparing names in Go (`strings.ToLower` differs from `lower()` on some Unicode): `"lan "` could match in one place and not in another |
| H5 | **Same-named strangers.** Matching is by name, so an organizer called "Lan" also gets the rows of a guest "Lan" on somebody else's meetup (SRS open question 3: accepted for the first release) | **Accepted and recorded, not mitigated here.** What can leak is bounded by the response shape: the title, venue, people count, bill total and status of meetups the same name is on; names of co-participants and their unticked shares **only on debts of meetups with a saved bill**; never dietary text, bank fields, edit tokens or shares of anyone not in a listed debt (SC-35). The follow-up that closes it is linking a guest to an account (a new story) | Restricting to `meetups.account_id = caller`: hides every meetup the organizer attended as a guest, contradicting HAB-001 pt 2 ("the meetups whose people list holds their account name") |
| H6 | **Which meetups count where.** The SRS spreads the statuses over six requirements | Fixed once, in the queries of §3: **figures `meetups` / `times_paid`, `top_venues`, `history` and the locked-time ticks of the grid** use `status = 'settled'`; **debts** use `bill_total > 0 AND status IN ('orders-locked','settled')` (SRS open question 4); **free ticks** use every answer of the person on any meetup (a survey on a meetup still `polling` is exactly what the grid is for); **cups** use every order line of the person | Settled-only debts: nothing would ever be owed, because a meetup settles only when everybody has paid (billing BILL-003 pt 4) |
| H7 | **One snapshot.** Six statements read overlapping rows; between them a tick can land, so a figure could differ from the sum of its list | All statements run in **one `READ ONLY`, `REPEATABLE READ` transaction** (`pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}`): no lock is taken, no writer is blocked, and "You owe" always equals the sum of its list (HAB-005 pt 4) | Separate statements on the pool: a tick between two of them makes the card and the list disagree for one load |
| H8 | **Reading other modules' tables.** Merged services §1.1 says `habits` reads "through the owner's exported functions". Calling an exported function per meetup is an N+1 over 200 meetups | **`habits` runs its own read-only `SELECT`s** on the tables above (as `admin` does for its aggregates); it never writes, never locks and never selects a private column it does not return (§4). The payer rule (H3) is written once as a SQL fragment in `internal/habits` and a test asserts it agrees with billing's on a fixture. The account's name is the only `accounts` column read (never `password_hash` or a bank field) | An exported `meetups.PersonStats` per meetup: 200 round trips for one page against an 800 ms budget |
| H9 | **Part-of-day and weekday on the Vietnam clock** | Bucketed in SQL: `ts AT TIME ZONE $z` with `$z = bizclock.Name()` as a bound parameter (never the session `TimeZone`), `isodow` for the day (Monday = 1 → `day` 0) and `hour` for the part (`< 12` MORNING, `< 17` AFTERNOON, else EVENING). `11:59` is Morning, `12:00` Afternoon, `17:00` Evening, `23:30+07:00` stays Saturday even when the server runs in UTC (SC-13…15) | Bucketing in Go from the `+07:00` string like the mock's `whenOf`: correct only while the string carries the offset; the database holds instants |
| H10 | **Ties.** "ties by name" with the database's default collation can order differently from the browser's `localeCompare` | `ORDER BY count DESC, lower(name) COLLATE "C", name COLLATE "C"` (and the id last): a deterministic byte order, the same on every machine, so the 5th and 6th drink never swap between loads (SC-18) | Default collation: the order depends on how the database was initialised |

## 2. Deltas to the merged tables

None. No table, column, constraint or index is added, changed or dropped, **with one conditional exception**:

| Index | Table | Columns | Query it serves |
|---|---|---|---|
| `idx_meetup_people_name_key` | `meetup_people` | `name_key` btree | Q1: the person's rows across all meetups (every other query is driven by Q1's result). Declared by the merged ERD §4.9 since the project design; **the backend story first checks the migrations on `main`** (`grep idx_meetup_people_name_key code/backend/migrations`) and, only if absent, creates it with `CREATE INDEX IF NOT EXISTS` in the migration of §6, so whichever migration runs first creates it and the other is a no-op (same pattern as billing B6) |

Every other index the queries use already exists (§3).

## 3. Queries this story runs, and the index each uses

`$1` is the account's `name` as stored; `$2` is `bizclock.Name()` (`Asia/Ho_Chi_Minh`). All run inside the one read-only transaction of H7, each under the request context and the 5 s statement timeout. `me` is Q1's rows (the person's `meetup_people` rows); the statements below name it as a CTE for reading — the implementation may select Q1 into a temporary result or repeat the CTE.

```sql
-- me: the person on each meetup, with the columns the debts need
me AS (SELECT p.id, p.meetup_id, p.name, p.has_paid, p.share_amount
       FROM meetup_people p WHERE p.name_key = lower(btrim($1)))

-- payer: billing B5 (name match, else position 1), one row per meetup of `me`
payer AS (SELECT m.id AS meetup_id,
                 COALESCE((SELECT x.id FROM meetup_people x WHERE x.meetup_id = m.id AND x.name_key = lower(btrim(m.payer))),
                          (SELECT x.id FROM meetup_people x WHERE x.meetup_id = m.id AND x.position = 1)) AS person_id
          FROM meetups m WHERE m.id IN (SELECT meetup_id FROM me))
```

| # | Statement (shape) | Serves | Index / plan |
|---|---|---|---|
| Q0 | `SELECT name FROM accounts WHERE id = $1` | the person (`person` in the answer) and the `?person=` comparison, which is done in SQL as `SELECT lower(btrim($1)) = lower(btrim($2))` | PK `accounts(id)` |
| Q1 | `me` as above | the person's rows on every meetup | `idx_meetup_people_name_key` (§2) |
| Q2 | `SELECT count(*) FILTER (WHERE m.status = 'settled'), count(*) FILTER (WHERE m.status = 'settled' AND payer.person_id = me.id) FROM me JOIN meetups m ON m.id = me.meetup_id JOIN payer USING (meetup_id)` | `figures.meetups`, `figures.times_paid` | PK `meetups`; the `payer` subselects use `uq_meetup_people_meetup_id_name_key` and `uq_meetup_people_meetup_id_position` |
| Q3 | `you_owe` rows: `me JOIN meetups m JOIN payer JOIN meetup_people pp ON pp.id = payer.person_id WHERE m.bill_total > 0 AND m.status IN ('orders-locked','settled') AND me.id <> payer.person_id AND NOT me.has_paid AND me.share_amount > 0 ORDER BY m.final_slot DESC, m.id LIMIT 200` → `meetup = m.id`, `title`, `payer = pp.name`, `amount = me.share_amount` | `you_owe[]` | as Q2 |
| Q4 | `owed_to_you` rows: `me JOIN meetups m JOIN payer ON payer.person_id = me.id JOIN meetup_people q ON q.meetup_id = m.id AND q.id <> me.id WHERE m.bill_total > 0 AND m.status IN ('orders-locked','settled') AND NOT q.has_paid AND q.share_amount > 0 ORDER BY m.final_slot DESC, m.id, q.position LIMIT 200` → `person = q.name`, `amount = q.share_amount` | `owed_to_you[]` | `uq_meetup_people_meetup_id_name_key` prefix `meetup_id` |
| Q5 | `SELECT coalesce(sum(…),0)` of Q3 and of Q4 **without the `LIMIT`** (same `WHERE`) | `figures.you_owe`, `figures.owed_to_you`: the true sums, equal to the sum of the list unless more than 200 rows exist (the cap then hides rows, never the total) | as Q3/Q4 |
| Q6 | Grid: `SELECT (extract(isodow FROM l) - 1)::int AS day, CASE WHEN extract(hour FROM l) < 12 THEN 0 WHEN extract(hour FROM l) < 17 THEN 1 ELSE 2 END AS part, count(*) FROM (SELECT f.starts_at AT TIME ZONE $2 AS l FROM me JOIN responses r ON r.person_id = me.id JOIN response_free_slots f ON f.response_id = r.id UNION ALL SELECT m.final_slot AT TIME ZONE $2 FROM me JOIN meetups m ON m.id = me.meetup_id WHERE m.status = 'settled') t GROUP BY 1, 2` | `free_grid` (Go fills the 21 cells, zero where no row) | `uq_responses_person_id`; PK `(response_id, starts_at)` of `response_free_slots` |
| Q7 | Drinks: `SELECT mi.name, sum(o.qty)::int AS cups FROM me JOIN orders o ON o.person_id = me.id JOIN menu_items mi ON mi.id = o.menu_item_id GROUP BY mi.name ORDER BY cups DESC, lower(mi.name) COLLATE "C", mi.name COLLATE "C" LIMIT 5` | `top_drinks` (sizes of one drink add up because the group is the name, SC-19) | `idx_orders_person_id`; PK `menu_items` |
| Q8 | Venues: `SELECT v.id, v.name, count(*) AS visits FROM me JOIN meetups m ON m.id = me.meetup_id JOIN venues v ON v.id = m.venue_id WHERE m.status = 'settled' GROUP BY v.id, v.name ORDER BY visits DESC, lower(v.name) COLLATE "C", v.name COLLATE "C", v.id LIMIT 10` | `top_venues` | PK `meetups`, PK `venues` (`venue_id` is never null on a settled meetup: `ck_meetups_locked_has_time_venue`) |
| Q9 | History: `SELECT m.id, m.final_slot, m.title, v.id, v.name, m.bill_total, (SELECT count(*) FROM meetup_people x WHERE x.meetup_id = m.id) AS people_count, (SELECT count(*) FROM meetup_people x WHERE x.meetup_id = m.id AND NOT x.has_paid AND x.id IS DISTINCT FROM payer.person_id) AS still_owe_count FROM me JOIN meetups m ON m.id = me.meetup_id JOIN venues v ON v.id = m.venue_id JOIN payer USING (meetup_id) WHERE m.status = 'settled' ORDER BY m.final_slot DESC, m.id LIMIT 500` | `history[]` (`final_slot` is never null on a settled meetup) | as Q2; the two counts read `uq_meetup_people_meetup_id_name_key` by prefix |

The number of statements is fixed (Q0–Q9: ten round trips, one transaction) whatever the amount of history; no per-meetup query exists. Every statement is driven by Q1's rows (≤ a few hundred for one person) and probes a primary key, a unique index or a `person_id`/`meetup_id` index per row, which is what keeps the endpoint inside 800 ms p95 for a person with 200 meetups on 10 000 meetups (NFR Performance). If it is missed when measured, the follow-up is to read Q2/Q9 in one grouped statement; no index would help more.

## 4. Privacy and integrity notes

- **Selected columns are explicit.** The statements above select only the columns they return or filter on. `dietary`, `area`, `budget`, `favourite`, `edit_token_hash`, `custom_share`, the bank fields and `password_hash` are in no `SELECT` of this module (SC-35). A test marshals a fixture answer and asserts that none of those names, and no other person's `share_amount` outside a listed debt, appears in the body.
- **A listed debt names a second person only** on a meetup the caller is on and only with that person's title-level data: name, meetup title, amount. Nothing else of theirs.
- **Scope by name, not by ownership** (H5): the one rule that decides what a response may hold is `me`. No statement takes an id from the request, so another person's rows cannot be reached by changing a parameter: the only parameter, `person`, is compared and then ignored (`services` file §2).
- Read-only: the transaction is `READ ONLY`; the module contains no `INSERT`, `UPDATE` or `DELETE`, and a test greps for them.
- No personal value (name, title, amount) appears in a log line; the log holds the `request_id`, the account id and the statement that failed.

## 5. Data volume and growth

Nothing new is stored. The rows read per request are bounded by the person: ≤ the meetups carrying their name (target 200), ≤ 60 people each for Q4, caps of 200 / 200 / 500 / 5 / 10 on the returned lists, and a fixed 21-cell grid. A response for the target person is about 40–80 KB at most (the 500-row history dominates).

## 6. Migration plan

**No migration is required by this story**, with the conditional exception of §2.

| Direction | What | Safe on a populated table? |
|---|---|---|
| Forward (`.up.sql`, **only if** `idx_meetup_people_name_key` is not already created by an earlier migration) | `CREATE INDEX IF NOT EXISTS idx_meetup_people_name_key ON meetup_people (name_key);` in a file `20260108000000_habits_name_key_index` (the file name is the tie-break; nothing depends on its position) | Yes. `meetup_people` holds at most ~600 000 rows in the first year (≈ 6 people × 100 000 meetups at the outer bound; ~50 at launch); the build takes a `SHARE` lock that blocks writes to that one table for the length of the build (well under a second at launch volumes). `CONCURRENTLY` is not used: `db.Migrate` runs each file in a transaction, where it is refused. Re-running is a no-op |
| Backward (`.down.sql`) | `DROP INDEX IF EXISTS idx_meetup_people_name_key;` | Yes. Catalogue-only. The only effect is that Q1 becomes a sequential scan of `meetup_people` (slower, still correct). **If the data story's migration created the index, this story's down file must not drop it** — so when the `IF NOT EXISTS` found it already present the story adds no migration at all |

Prerequisites, in the order they must be merged: `auth` (sessions, `accounts.name`), `data` (tables, seed with the sample meetups), `meetups`, `orders`, `billing` (`share_amount`, `has_paid`, `orders_locked_at`). If billing has not merged, Q3–Q5 read `share_amount = 0` everywhere and the debts lists are empty (never wrong, only empty); nothing else depends on billing.

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-1, SC-2 | `person` from Q0 (services file §2); the selector is the frontend's single option |
| SC-3, SC-4 | services file §2 (checks 1 and 3); no SQL |
| SC-5, SC-6 | H4, H5: `me` is `name_key`-matched, and nothing else enters a statement |
| SC-7, SC-11 | Q2 with `status = 'settled'` (H6) |
| SC-8, SC-9, SC-23 … SC-28 | H2, H3, H6; Q3, Q4, Q5 |
| SC-10, SC-17, SC-21, SC-22, SC-26, SC-31 | empty results become `0`, 21 zero cells, `[]` (services file §2.3) |
| SC-12 … SC-16 | H9; Q6 |
| SC-18, SC-19 | H10; Q7 |
| SC-20 | Q8 |
| SC-29 … SC-34 | Q9 (`still_owe_count` from H3) |
| SC-35 | §4 |
