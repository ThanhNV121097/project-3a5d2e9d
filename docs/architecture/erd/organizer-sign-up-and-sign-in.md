# ERD extension — Organizer sign-up and sign-in (module `auth`)

Story: `docs/auth/stories/organizer-sign-up-and-sign-in.md` · Requirements: AUTH-001 … AUTH-004 · Engine: PostgreSQL 16

This file **extends** the project ERD. `accounts` and `sessions` are already fully specified in the merged ERD (§4.1, §4.2: columns, types, nullability, defaults, FKs with `ON DELETE`, indexes and the query each serves). They are **not restated**. This file records the deltas the story adds, the one conflict found, and the migration plan. Nothing in the merged tables is restructured, retyped or loosened.

The mock (`src/lib/mock/organizer-sign-up-and-sign-in.ts` + `mock/profile.ts`) was read and judged: its stored fields (`email`, `name`, secret) and the profile fields (`bank`, `account`, `holder`, `channel`, `dayBefore`, `hourBefore`) map one to one onto the merged `accounts` columns, so **no column is added or renamed**.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| E1 | The merged migration #5 (`ADD COLUMN account_id … REFERENCES accounts`) is superseded by the `data` story's design C2: the `data` migration already creates `meetups.account_id uuid NULL` (no FK) | **This story does not add the column.** Migration #5 only adds the foreign key, `NOT VALID` then `VALIDATE`, as the `data` design already records | Adding the column again fails the migration (`column already exists`) on every boot |
| E2 | Does the "Save bank account" panel's holder belong to the bank/number pair rule? The mock's `half` check covers only bank and number | **No.** Keep the merged `ck_accounts_bank_pair` exactly: it ties `bank_code` and `bank_account_number` only; `bank_account_holder` is independent, so a holder can be stored with no bank (and a bank cleared while the holder stays) | Tying the holder into the pair: a holder typed before a bank is chosen would be refused with a message nobody drew |
| E3 | An existing mock rule says a name may be empty and is derived; the ERD says `name` is 1–60 and NOT NULL | Unchanged: the **application** derives the name (never the database), so the column never holds `''` | A default or trigger in SQL: a second implementation of the derivation to keep in step |

## 2. Deltas to the merged tables

All additive CHECKs on `accounts`/`sessions`, created in the same file as the (empty) tables, so plain DDL and no table rewrite. The merged ERD describes each rule in words; this table fixes the **names** so a violated CHECK is reported by name and `apikit.Classify` (23514 → 422) is testable.

| Table | Constraint (name) | Rule | Why it is a CHECK and not only code |
|---|---|---|---|
| `accounts` | `ck_accounts_email_normal` | `email = lower(btrim(email)) AND char_length(email) BETWEEN 3 AND 120` | Second line behind the app's normalisation: two spellings of one address cannot coexist even if a writer forgets to normalise (AUTH-001 pt 5) |
| `accounts` | `ck_accounts_name_len` | `char_length(btrim(name)) BETWEEN 1 AND 60` | A blank name is never stored (E3) |
| `accounts` | `ck_accounts_role` | `role IN ('organizer','admin')` | As merged |
| `accounts` | `ck_accounts_bank_code_len` | `char_length(bank_code) <= 20` | As merged; the allowed list of codes is app-side (changes with a deploy) |
| `accounts` | `ck_accounts_bank_number` | `bank_account_number ~ '^[0-9]{0,20}$'` | As merged (AUTH-004) |
| `accounts` | `ck_accounts_holder_len` | `char_length(bank_account_holder) <= 60` | As merged |
| `accounts` | `ck_accounts_reminder_channel` | `reminder_channel IN ('email','zalo')` | As merged |
| `accounts` | `ck_accounts_bank_pair` | `(bank_code = '') = (bank_account_number = '')` | As merged |
| `accounts` | `uq_accounts_email`, `uq_accounts_id_role` | `UNIQUE (email)`, `UNIQUE (id, role)` | As merged. The auth code recognises a sign-up race by `pgconn.PgError.ConstraintName = 'uq_accounts_email'` and answers 409 `EMAIL_TAKEN`; any other 23505 is a 500 |
| `sessions` | `fk_sessions_account_role` | `FOREIGN KEY (account_id, kind) REFERENCES accounts (id, role) ON DELETE CASCADE` | As merged: `kind` can never differ from the account's role |
| `sessions` | `ck_sessions_kind`, `ck_sessions_token_hash_len` | `kind IN ('organizer','admin')`; `octet_length(token_hash) = 32` | As merged |

Indexes: exactly the three of the merged §4.2 (`uq_sessions_token_hash`, `idx_sessions_account_id_kind`, `idx_sessions_last_used_at`) and `idx_meetups_account_id_status` (migration #6). **No index is added to `accounts`**: it is read by `email` (unique index) or `id` (PK) only. The sign-in failure counter and the sign-up limiter live in memory (merged ERD §1) and have no table.

**Access patterns this story runs** (each one hits an index of the merged ERD):

| Query | Index |
|---|---|
| Sign-in: `SELECT … FROM accounts WHERE email = $1` | `uq_accounts_email` |
| Every guarded request: session + account by `token_hash`, `kind = 'organizer'`, `last_used_at > $cutoff` | `uq_sessions_token_hash` (one row) joined to `accounts` PK |
| Sliding bump: `UPDATE sessions SET last_used_at = $now WHERE token_hash = $1 AND last_used_at < $now - 1 minute` | `uq_sessions_token_hash` |
| Sign-out: `DELETE FROM sessions WHERE token_hash = $1` | `uq_sessions_token_hash` |
| Idle purge: `DELETE FROM sessions WHERE kind = 'organizer' AND last_used_at < $cutoff` | `idx_sessions_last_used_at` |
| Account page: `SELECT … FROM accounts WHERE id = $1`; `UPDATE … WHERE id = $1` | PK |

**Time.** `last_used_at`, `created_at`, `updated_at` are written from `bizclock.Now()`; the SQL `DEFAULT now()` is a fallback only, and no query uses `now()` in its logic (the cutoff is passed in).

**Privacy and secrets (this story's rows).** `password_hash` and `token_hash` are never selected into a response struct, never logged. `bank_account_number` is returned only by `GET/PATCH /v1/accounts/me` to its owner and read by `billing` through `auth`'s exported function; it never appears in a list, a log line or a guest response.

## 3. Migration plan

Files in `code/backend/migrations/`, applied once each on boot by `db.Migrate` (recorded in `schema_migrations`). Merged ERD §9 numbers them #4–#6; this is the same plan with E1 applied. An applied file is never edited.

| # | File | Forward | Backward (`.down.sql`) | Safe on a populated table? |
|---|---|---|---|---|
| 4 | `20260103000000_accounts` | `CREATE TABLE accounts` then `CREATE TABLE sessions` with every column, constraint and index of merged §4.1/4.2 and §2 above | `DROP TABLE sessions; DROP TABLE accounts;` (runs only after #5's down, by reverse order) | n/a: new, empty tables. **Down destroys every account and session**: by hand only, after a backup |
| 5 | `20260103000100_meetups_account` | `ALTER TABLE meetups ADD CONSTRAINT fk_meetups_account_id FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE RESTRICT NOT VALID; ALTER TABLE meetups VALIDATE CONSTRAINT fk_meetups_account_id;` | `ALTER TABLE meetups DROP CONSTRAINT fk_meetups_account_id;` (the column belongs to the `data` migration and stays) | Safe: `NOT VALID` takes no scan; `VALIDATE` holds only `SHARE UPDATE EXCLUSIVE`, which blocks neither reads nor writes. Every existing `account_id` is NULL, so validation cannot fail. Reversible without data loss |
| 6 | `20260103000200_meetups_account_idx` | `CREATE INDEX CONCURRENTLY idx_meetups_account_id_status ON meetups (account_id, status);` — **alone in its file** (`db.Migrate` runs a file containing `INDEX CONCURRENTLY` outside a transaction) | `DROP INDEX CONCURRENTLY IF EXISTS idx_meetups_account_id_status;` | Safe: no write lock. Serves `WHERE account_id = $1 AND status …` (own-list, `habits`) |

Dependency rule: #4–#6 carry timestamps later than the `data` migrations (`20260102…`), so `data` merges before `auth`. #4's `down` must not run while `meetups.account_id` rows reference accounts: #5's down comes first by reverse order, and `RESTRICT` makes the drop of `accounts` fail loudly rather than lose history if someone runs them out of order.

**Boot-time rows (not a migration).** `auth.Seed` upserts the optional starting organizer from `ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD` (services §2.2). It is application code, runs after `db.Migrate`, never in a `.sql` file: a password hash must not be committed to the repository.

**Rollback of the story as a whole.** Revert the code, then run #6, #5, #4 downs in that order (a data-loss step for #4). No other story's table is altered.
