# ERD extension — Admin sign-in and overview figures dashboard (module `admin`)

Story: `docs/admin/stories/admin-sign-in-and-overview-figures-dashboard.md` · Requirements: ADM-001, ADM-002, ADM-003 · Engine: PostgreSQL 16

This file **extends** the project ERD. The story reads and writes only tables that already exist (`accounts`, `sessions` from the `auth` migration #4; `meetups`, `meetup_slots`, `meetup_people`, `responses`, `orders`, `menu_items`, `venues` from the `data` migration #2). They are fully specified in the merged ERD and are **not restated**.

The mock (`src/lib/mock/admin-sign-in-and-overview-figures-dashboard.ts`, PR #21) was read and judged. It holds no stored fields: its sign-in keeps nothing and its figures are worked out in the browser from the design's records, so it maps onto no column. **This story adds no table, no column, no constraint and no index, and ships no migration file.** What it adds is rows (the admin account at boot), a reading rule for the figures, and the proof that the existing indexes serve them.

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| E1 | Is a new table for the figures (a counters table, a materialised view) needed? | **No.** Every figure is an aggregate over the live tables, computed per request in one read-only snapshot (see §3). The merged ERD (access pattern 11) already says: if 800 ms is missed, add a materialised view, not more indexes | A counters table or view now: a second copy of the truth that drifts when the management lists edit rows by hand (an admin can set a meetup to `settled` without ticks), and a refresh to schedule, for a table of ≤ 10,000 meetups |
| E2 | How many admin accounts exist? | The pair `ADMIN_EMAIL` / `ADMIN_PASSWORD` is the **only** source of admin accounts. At boot the `accounts` rows with `role = 'admin'` become exactly that one (see §2). The `accounts.role` CHECK already allows `admin`; sign-up never creates one (it always writes `organizer`) | Leaving older admin rows in place when `ADMIN_EMAIL` changes: the old address and its old password keep opening the management area, and nothing in the product shows that it exists |
| E3 | Does an admin account own anything that `RESTRICT` could trip over when it is removed (E2)? | No. `meetups.account_id` is `RESTRICT`, but an admin session is refused by every organizer route, so no meetup is ever created with an admin's id; meetups an admin adds by hand have `account_id` NULL. `sessions` rows go with the account by the merged `ON DELETE CASCADE` | Soft-deleting or demoting the old row: a role change would break the composite FK `(account_id, kind) → accounts(id, role)` for its sessions, and a "disabled" flag is a column nothing else needs |
| E4 | Where is the admin sign-in failure counter kept? | In memory, in the shared `ratelimit.Failures` of the `auth` design (10 failures / 15 min per lower-cased email, **one instance for both sign-ins**); no table (merged ERD §1) | A table of attempts: a write on every failed guess, a purge job, and a per-replica limiter that restarts empty anyway |
| E5 | Which instant puts a meetup in a month and a week? | **One** instant for both: `COALESCE(meetups.final_slot, the meetup_slots row with position = 1)`, taken on the Vietnam calendar (SRS ADM-003 pt 2 and AC-10). A meetup with neither (no slot rows, only possible through hand edits) is left out of the two charts and still counted everywhere else | `created_at` for the week (what the mock does): AC-10 says a slot of `2026-12-31T23:30+07:00` lands in the week of Monday 2026-12-28, which `created_at` cannot reproduce. The label changes with it (services file D2 and F7) |

## 2. Rows written by this story

Only `accounts` (admin row, at boot) and `sessions` (kind `admin`, at sign-in). Both tables are specified in the merged ERD §4.1/§4.2; nothing about them changes.

### 2.1 Boot-time admin row (application code, never a `.sql` file)

`admin.Seed(ctx, pool)` runs after `db.Migrate` and before the listener opens. A password hash must not be committed to the repository, so this is code, like `auth.Seed`.

| Step | Rule |
|---|---|
| 0 | `ADMIN_EMAIL` or `ADMIN_PASSWORD` empty → skip everything, **including the removal in step 4** (an unset variable must never delete the admin) |
| 1 | Email trimmed and lower-cased; it must satisfy the same rule as `ck_accounts_email_normal` (3–120 characters, `net/mail` address equal to the input). Password: 1–72 **bytes** (bcrypt's limit; the 8–60 sign-up rule is for visitors and does not apply to an operator-chosen secret). Either fails → log `admin_seed_invalid` (no value) and skip; the site still starts |
| 2 | No row with that email → `INSERT (email, name = 'Admin', password_hash = password.Hash(pw), role = 'admin') ON CONFLICT (email) DO NOTHING` |
| 3 | A row exists with `role = 'admin'`: `password.Check(hash, pw)`; if it fails, `UPDATE password_hash, updated_at = bizclock.Now()` (a rotated secret takes effect on the next boot; every existing admin session stays valid, as sessions do not hold the password). A row exists with `role = 'organizer'`: log `admin_seed_email_is_organizer` and change nothing — a role is never changed by a seed (the composite FK would forbid it for rows with sessions) |
| 4 | `DELETE FROM accounts WHERE role = 'admin' AND email <> $1` — the stale admins of E2; their sessions cascade. Runs only after step 2 or 3 succeeded |

`name` is the constant `Admin` (`ck_accounts_name_len` holds), so this module does not depend on `auth`'s name-derivation function. The password is never logged; the log line carries only the event name.

## 3. Access patterns this story runs

Time zone: every day, week and month is `ts AT TIME ZONE $z` where `$z` is the business zone name from `bizclock` (`Asia/Ho_Chi_Minh`) passed as a bound parameter, never the session's `TimeZone` setting. `date_trunc('week', local_timestamp)` starts on Monday, which is the Vietnam week of the SRS. `now()` is used in no query; the session cutoff is passed in from `bizclock.Now()`.

| # | Query | Index / cost |
|---|---|---|
| 1 | Sign-in: `SELECT id, password_hash, role FROM accounts WHERE email = $1` | `uq_accounts_email` |
| 2 | Session create: `INSERT INTO sessions (account_id, kind, token_hash, last_used_at, created_at)` with `kind = 'admin'` | PK; composite FK checked through `uq_accounts_id_role` |
| 3 | Every guarded request: session by `token_hash`, `kind = 'admin'`, `last_used_at > $cutoff`, joined to `accounts` for `email`, `name` | `uq_sessions_token_hash` (one row) |
| 4 | Sliding bump: `UPDATE sessions SET last_used_at = $now WHERE token_hash = $1 AND last_used_at < $now - interval '1 minute'` | `uq_sessions_token_hash` |
| 5 | Sign-out: `DELETE FROM sessions WHERE token_hash = $1 AND kind = 'admin'` | `uq_sessions_token_hash` |
| 6 | Idle purge, run inside each admin sign-in's transaction: `DELETE FROM sessions WHERE kind = 'admin' AND last_used_at < $cutoff` (30 days). `auth.StartPurge` deletes `kind = 'organizer'` only, so without this the admin rows would never be reclaimed; at one or two admins a ticker is not worth a goroutine | `idx_sessions_last_used_at` |
| 7 | Overview, run in **one** `REPEATABLE READ, READ ONLY` transaction so the cards, the status chart and the RSVP chart describe the same instant: the 10 aggregates of the services file §4.3 | See below |

Overview aggregates and what each reads (10,000 meetups, 100,000 orders, ~60,000 people, ~30,000 responses; every one is a scan or a hash join of at most one big table, so the 800 ms target holds without a new index; the merged ERD pattern 11 says the same):

| Figure | Reads | Notes |
|---|---|---|
| meetups total / settled / distinct organizers | `meetups` | `count(*)`, `count(*) FILTER (WHERE status = 'settled')`, `count(DISTINCT account_id)` (NULL is not counted: sample and hand-added meetups have no organizer account — services file D1) |
| by status | `meetups` | `GROUP BY status`; the four statuses are filled in code, a missing one is 0 |
| by month, per week | `meetups` + `meetup_slots` | the E5 instant: `COALESCE(m.final_slot, (SELECT s.starts_at FROM meetup_slots s WHERE s.meetup_id = m.id AND s.position = 1))` — the correlated lookup uses the `UNIQUE (meetup_id, position)` of `meetup_slots` |
| cups and orders | `orders` | `COALESCE(sum(qty), 0)`, `count(*)` (an "order" is one order row, as the management list counts them) |
| cups by kind | `orders` ⨝ `menu_items` | `WHERE menu_items.kind <> ''`; joined on the PK of `menu_items` |
| by venue | `meetups` ⨝ `venues` | `idx_meetups_venue_id`; a meetup with no locked venue is not counted |
| answers and RSVP | `responses` | `count(*)` and three `FILTER` counts |
| bills fully paid | `meetups` + `meetup_people` | `NOT EXISTS (SELECT 1 FROM meetup_people p WHERE p.meetup_id = m.id AND NOT p.has_paid AND p.name_key <> lower(btrim(m.payer)))`, served by `uq_meetup_people_meetup_id_name_key` |
| outstanding VND | `meetup_people` ⨝ `meetups` | `sum(p.share_amount)` where `m.bill_total > 0 AND NOT p.has_paid AND p.name_key <> lower(btrim(m.payer))` |

The payer is the person whose `name_key` equals `lower(btrim(meetups.payer))`; an empty `payer` matches nobody, so every person then counts as a non-payer.

**Privacy.** The aggregates select no `name`, `dietary`, bank column, token hash or email of anyone but the signed-in admin (the sign-in answer). The venue's public name is the only text from a row in the overview.

## 4. Migration plan

| Item | Forward | Backward | Safe on a populated table? |
|---|---|---|---|
| Schema | **None.** No `.up.sql` / `.down.sql` is added by this story | none | n/a: nothing is altered, so nothing can lock or rewrite a table |
| Boot rows (§2.1) | `Seed` runs each boot; it is idempotent (step 2 `ON CONFLICT DO NOTHING`; step 3 writes only on a changed secret; step 4 deletes only admin rows other than the configured one) | Remove the admin row by hand (`DELETE FROM accounts WHERE role = 'admin'`); sessions cascade; the next boot recreates it from the variables | Yes. The only destructive step is the removal of stale **admin** rows, which own no meetups (E3) and whose sessions are disposable |
| Rollback of the story | Revert the code. The admin row and any `kind = 'admin'` sessions stay in place and are harmless (no route reads them) | — | Yes |

Dependency rule: this story needs the `accounts` / `sessions` tables of `auth` migration #4 and the six collection tables of `data` migration #2; both have earlier timestamps (`20260102…`, `20260103…`) than any file this story could add, and it adds none.
