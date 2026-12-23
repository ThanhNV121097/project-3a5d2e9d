# ERD extension — Site data from the database (module `data`)

Story: `docs/data/stories/site-data-from-the-database.md` · Requirements: DATA-001 … DATA-006 · Engine: PostgreSQL 16

This file **extends** the project ERD. The ten tables this story creates (`venues`, `menu_items`, `drinks`, `meetups`, `meetup_slots`, `meetup_candidate_venues`, `meetup_people`, `responses`, `response_free_slots`, `orders`) are already fully specified in the merged ERD (§4.3–4.12: columns, CHECKs, foreign keys, `ON DELETE`). They are **not restated here**. This file records only what the story adds or changes: the conflicts it found, the deltas, the field-to-column mapping the generic API needs, the seed rules and the migration plan.

There is no mock module (the story has no UI pull request). The frontend's contract is the old `src/data/index.ts` plus `schema.json` and the six JSON files; they were read and judged below.

## 1. Conflicts found and how they are resolved

| # | The story / task text says | The merged design says | Decision | Cost of the rejected option |
|---|---|---|---|---|
| C1 | "one column per schema field", `list` = `text[]` for every collection | `meetups.slots`, `candidate_venues`, `people`, `paid` and `responses.free_slots` are child tables (`meetup_slots`, `meetup_candidate_venues`, `meetup_people`, `response_free_slots`); only `venues.good_for` is `text[]` | **Merged ERD wins.** The API still returns every list as a JSON list under the JSON's field name. The `meetups`, `orders` and `billing` stories are designed against `meetup_people` (edit token, paid tick, share) and the FK that forces a ticked time to be one of the meetup's slots; `text[]` would lose both | Redoing three stories' schema; no referential integrity on times and names |
| C2 | `meetups` stores "the creating account" as "an extra internal column" in the data story | `account_id` is added by the `auth` story's migration #5 | **The `data` migration creates `meetups.account_id uuid NULL` now, without a foreign key.** The visibility rule (DATA-003 pt 4) and SC-26 (an organizer lists only their own meetups) are SQL predicates on this column and this story merges first. The `auth` migration #5 becomes `ADD CONSTRAINT fk_meetups_account_id FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE RESTRICT NOT VALID` followed by `VALIDATE CONSTRAINT` (all values are NULL when it runs; no table rewrite, no long lock). Migration #6 (the `(account_id, status)` index) is unchanged. The `auth` story's design must not add the column again | Without the column SC-26 and SC-21 cannot be tested here and the read rule would be written twice |
| C3 | an index on `(updated_at DESC, id)` on every table | "no index on tiny tables" for `venues`, `drinks`, `menu_items` | **Story wins; the index is added on all six collection tables** (§3). It serves the management area's default list (`sort=-updated_at`, `defaultSort()` in `admin/fields.tsx`). It is cheap and the deployment asks for it | None worth naming; the merged text was a default, not a requirement |
| C4 | `position` = "the record's place in its JSON file (0, 1, 2 …)" | `position integer`, new = `MAX+1`, "owner-only writes, so no sequence" | **Seed positions are 0-based per collection; a new record takes `COALESCE(MAX(position), -1) + 1`.** The "owner-only writes" premise no longer holds: visitors now add `responses` and `orders`. Two concurrent adds may read the same `MAX` and share a position; that is harmless because `position` is not unique and every list breaks ties by `id`. No sequence is added | A sequence per table: more objects for a number nothing relies on being gap-free or unique |
| C5 | each public collection POST "wrapped in its own `ratelimit.New(20, time.Hour)`" | services §2.7: one 20/hour allowance for `POST /v1/responses`, `POST /v1/orders` and the RSVP-that-creates | **One shared limiter instance** for all add requests (SRS DATA-005 pt 2 counts "add requests"; AC-7/AC-8 say "another POST" after the 20th is refused). Exported so the `meetups` story's RSVP add uses the same instance | Two limiters give 40 adds an hour from one address |
| C6 | the store of orders/responses names (`orders.person`, `responses.name`) as plain text columns | `person_id` → `meetup_people`, composite FK `(person_id, meetup_id)` | Merged ERD wins; the generic layer maps the name through `meetup_people` (§2) | A name stored twice drifts (rename, token ownership) |

## 2. Field-to-column mapping (what the generic API reads and writes)

The merged ERD §1 already lists the list-field mapping. This table adds, per field, what the generic routes need: the column, whether the caller may read it, and whether a write may set it. "Private" = returned only under the rule of DATA-003 pt 4 (see `services` file §2). "Admin-only filter" = a filter, range, sort or `q` on the field is answered `422 NOT_ALLOWED` for every caller but the admin (otherwise a visitor could read a private value by probing `?bill_total=0`).

| Collection.field (API name) | Stored as | Read | Written by a caller |
|---|---|---|---|
| any `id` | `id` | all | never (server-made on POST; the path on PUT/DELETE) |
| any `updated_at` (readonly) | `updated_at timestamptz`, output RFC 3339 with `+07:00`, seconds precision | all | never; set from `bizclock.Now()` on every write |
| `_source` (not a schema field) | `source` | **admin only** (services §3.0) | admin only, optional, ≤ 60; a visitor's value is ignored and `app` stored |
| `venues._picture`, `drinks._picture` | `picture_status` | admin only | admin |
| `venues.drinks_from` (computed, not in `schema.json`) | `COALESCE((SELECT MIN(price) FROM menu_items WHERE venue_id = venues.id), 0)` | all | never (422 `NOT_ALLOWED` if sent); not filterable or sortable (422 `UNKNOWN_PARAMETER`) |
| `venues.good_for` | `text[]` | all | admin; list of strings, each ≤ 40, ≤ 10 items; not filterable/sortable (422 `NOT_ALLOWED`) |
| `menu_items.venue`, `meetups.venue` | `venue_id` | all | ref → must exist, else 422 `UNKNOWN_REFERENCE` |
| `meetups.code` (readonly) | `code`, unique | public field | never; made by the server on POST: lower-case title slug cut to 12 + `-` + 4 random `[a-z0-9]`, `meetup` when nothing usable, retried on collision (the same function the `meetups` story calls) |
| `meetups.slots` | `meetup_slots(starts_at)` by `position` (1-based) | public | admin; 1–10 moments, distinct. On PUT the set is **diffed** by instant (kept rows keep their ticks), never delete-and-reinsert |
| `meetups.candidate_venues` | `meetup_candidate_venues(venue_id)` by `position` | public | admin; ≤ 3, distinct, existing venues |
| `meetups.people` | `meetup_people(name)` by `position` (1-based) | public | admin; on PUT **diffed by `name_key`**: kept names keep their id, edit token, paid tick and share; new names are inserted; a name that disappears is deleted and, by cascade, so are that person's responses and orders (blast radius stated in the `services` file) |
| `meetups.paid` | names of `meetup_people` with `has_paid` | **private** | admin; every name must be in `people` (422 `NOT_IN_MEETUP`) |
| `meetups.final_slot` | `final_slot timestamptz NULL` | public; **key omitted when NULL** | admin; must be one of `slots` (422 `NOT_IN_MEETUP`) |
| `meetups.venue` | `venue_id NULL` | public; **key omitted when NULL** | admin; `status <> 'polling'` requires both `final_slot` and `venue` (422 `REQUIRED`, naming the missing one) so `ck_meetups_locked_has_time_venue` is never the first line of defence |
| `meetups.bill_total`, `ship`, `discount`, `tip`, `split_mode`, `reminder_channel` | same-name columns | **private** (admin-only filter) | admin; money 0..999999999999 |
| `meetups.organizer`, `payer`, `title`, `description`, `status` | same-name columns | public | admin; lengths from `schema.json` |
| `meetups.account_id` | `account_id uuid NULL` | **never on the wire** | never through the generic routes; `auth`/`meetups` set it |
| `responses.meetup` | `meetup_id` | by rule | ref → existing meetup |
| `responses.name` | `meetup_people.name` through `person_id` | by rule | 1–30; POST finds the person by `(meetup_id, name_key)` or inserts one (position = max + 1); admin PUT with another name **renames** the person row, 409 `NAME_TAKEN` on a clash |
| `responses.free_slots` | `response_free_slots(starts_at)` | by rule | each must be one of the meetup's slots (422 `NOT_IN_MEETUP`), distinct, ≤ 10; replaced whole |
| `responses.dietary` | `dietary` | **private** (author via edit token, the meetup's organizer, admin; absent for everyone else, sample responses included) | ≤ 120; admin-only filter/sort/search |
| `responses.rsvp` | `rsvp` | by rule | admin; a visitor's value is ignored and `pending` stored |
| `orders.meetup` | `meetup_id` | by rule | ref → existing meetup |
| `orders.person` | `meetup_people.name` through `person_id` | by rule | same as `responses.name` |
| `orders.item` | `menu_item_id` | by rule | ref → existing menu item |
| `orders.price` (readonly) | `price bigint` | by rule | never; on insert = item `price` + (`size_up` when `size = 'L'`); an admin PUT that changes `item` or `size` re-prices from the menu at that moment, otherwise the stored price is kept (menu changes never re-price stored lines, ORD-002) |
| `orders.size`, `sugar`, `ice`, `qty`, `note` | same-name columns | by rule | closed sets from the ERD CHECKs; `size = 'L'` needs `size_up > 0` (422 `NOT_ALLOWED`) |

**Absent vs empty.** Optional text is `''`, optional numbers `0`, optional lists `[]` (ERD §3). The only absent keys are `meetups.final_slot` and `meetups.venue` while NULL. This **departs from services §3.0** (`final_slot (moment | null)`) on purpose: the JSON the frontend was drawn against omits both keys on `m-sat`, `lib/types.ts` types them `?: string`, and `HistoryTable` passes `m.final_slot` straight to `formatDate`, where `null` would read as 1970. The meetup serialiser is written once in the `data` package and exported, so the `meetups` module's endpoints omit them too.

**Visibility columns used by the rule** (no new table): `source` (`assumed` = sample), `meetups.account_id`, `meetups.code`, `meetup_people.edit_token_hash`. The rule itself is in the `services` file §2.

## 3. Deltas to the merged tables

| Table | Change | Query it serves |
|---|---|---|
| `meetups` | add `account_id uuid NULL`, no FK (C2) | `WHERE account_id = $1` for the organizer's list and by-id read. No index here: `idx_meetups_account_id_status` ships in `auth` migration #6 |
| all six collection tables | `idx_<table>_updated_at_id ON <table> (updated_at DESC, id)` | `ORDER BY updated_at DESC, id LIMIT n` — the management area's default list and `sort=-updated_at` (SC-15) |
| `meetups`, `responses`, `orders` | `idx_<table>_position_id ON <table> (position, id)` | the default order `ORDER BY position, id LIMIT n OFFSET m` on tables that grow (orders to 100,000) and the `MAX(position)` of an insert (C4). `venues`, `menu_items`, `drinks` stay tens of rows: sequential scan |

No column is removed or retyped; no existing constraint is loosened. Everything else in the ten tables is exactly the merged ERD.

Because these indexes are created in the same file as their (empty) tables, plain `CREATE INDEX` is used, not `CONCURRENTLY`.

## 4. Seed rules (DATA-001)

The seed is one data migration (`20260102000200_seed_collections`) generated from `src/data/*.json` **as they are on main when the story starts** and committed as SQL literals. Nothing is read from a file at run time, so deleting the JSON files cannot break a later boot.

**Order** (inside one transaction; the deferred FK on `meetups.final_slot` lets meetups and slots go in together): `venues` → `menu_items` → `drinks` → `meetups` → `meetup_slots` → `meetup_candidate_venues` → `meetup_people` → `responses` → `response_free_slots` → `orders`.

| JSON | Becomes | Rule |
|---|---|---|
| `id` | `id` | unchanged (`hem-24`, `m-sat`, `r-sat-3`, `o-f1`) |
| `_source` | `source` | `assumed` on every row of every file |
| `_picture` | `picture_status` | `stand-in` where present, else `''` |
| `updated_at` | `updated_at` | the record's own value (every JSON record has one); `created_at` = the same value |
| row index in its file | `position` | 0-based per collection, file order |
| `slots[i]` | `meetup_slots(starts_at, position = i + 1)` | |
| `candidate_venues[i]` | `meetup_candidate_venues(position = i + 1)` | |
| `people[i]` | `meetup_people(name, position = i + 1)` | `edit_token_hash` NULL; `has_paid` = name in `paid`; `custom_share` 0 |
| `responses.name`, `orders.person` | the `meetup_people` row of that meetup with that `name_key` | |
| `responses.free_slots` | `response_free_slots` | |
| absent `final_slot` / `venue` | NULL | `m-sat` only |
| `meetups.account_id` | NULL | samples belong to no account |

**Checked against the merged ERD's open question (seed must satisfy every constraint)** — all 5 venues, 30 menu items, 9 drinks, 9 meetups, 19 responses and 25 orders in the files satisfy it without edits: every `final_slot` is one of its `slots`; every non-polling meetup has `final_slot` and `venue`; every response and order name is in its meetup's `people`; every `free_slots` value is one of the meetup's `slots`; every order's `item` exists; `kind`, `size`, `sugar`, `ice`, `qty`, lengths and money ranges are inside the CHECKs. No row is changed. Two facts the files hold that no constraint forbids and the seed keeps as they are: settled meetups `m-s1` (Đức) and `m-s2` (Vy) have a non-payer not in `paid` (the app's own settle rule would not have settled them), and the orders of a settled meetup do not add up to its `bill_total`.

**`share_amount`** of the seeded meetups with `bill_total > 0` (`m-s1`…`m-s6`) is written as a literal, computed with the BILL-002 pt 5 rule (non-payers rounded up to the next 1.000 ₫, the payer takes the rest; `split_mode` as in the file; the amount to pay is `bill_total + ship + tip − discount`, which is `bill_total` here). A backend test asserts, per seeded meetup with a bill, that the shares sum to exactly the amount to pay and none is negative. Meetups with no bill keep `0`.

**Hidden dependency to keep:** the sample meetups' invite codes (`sat-4k7x`, `fri-9m2p`, `reunion-2q8w`, and `birthday-5t6c`, `retro-8d1n`, `sunset-3w9v`, `study-2h5j`, `mixer-7r4s`, `crawl-1b8m`) satisfy `ck_meetups_code_format` (`^[a-z0-9-]{1,20}$`).

## 5. Migration plan

Files in `code/backend/migrations/`, applied once each on boot by `db.Migrate` (recorded in `schema_migrations`), in this order. They are the merged plan's #1–#3 with the deltas above; an applied file is never edited.

| # | File | Forward | Backward (`.down.sql`) | Safe on a populated table? |
|---|---|---|---|---|
| 1 | `20260102000000_text_search` | `CREATE EXTENSION IF NOT EXISTS unaccent`; `CREATE FUNCTION chot_unaccent(text) … IMMUTABLE` | drop the function; the extension stays (other databases objects may use it) | n/a, no data |
| 2 | `20260102000100_collections` | the ten tables with every constraint of the merged ERD §4.3–4.12, **plus** `meetups.account_id uuid NULL` (C2) and the indexes of §3 | drop the tables in reverse FK order: `response_free_slots`, `orders`, `responses`, `meetup_people`, `meetup_candidate_venues`, `meetup_slots`, `meetups`, `menu_items`, `drinks`, `venues` | n/a, new tables. **Down destroys all data in them**, including what visitors and the owner have added since; that is the reason it is only ever run by hand |
| 3 | `20260102000200_seed_collections` | inserts of §4 | `DELETE FROM … WHERE source = 'assumed'` from the leaf tables up (cascade removes dependants) | Insert-only, runs once, no duplicate possible. Down also deletes any sample row the owner has edited since but did not re-source; it never touches `source = 'app'` rows. Irreversible only in that sense |
| 4 | `auth` story: `20260103000000_accounts` | unchanged | unchanged | n/a |
| 5 | `auth` story: `20260103000100_meetups_account` | **changed by C2:** `ALTER TABLE meetups ADD CONSTRAINT fk_meetups_account_id FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE RESTRICT NOT VALID; ALTER TABLE meetups VALIDATE CONSTRAINT fk_meetups_account_id;` | `DROP CONSTRAINT fk_meetups_account_id` (the column stays: it belongs to #2) | Safe: the constraint is added without scanning, then validated under a `SHARE UPDATE EXCLUSIVE` lock that does not block reads or writes |
| 6 | `auth` story: `20260103000200_meetups_account_idx` | unchanged (`CREATE INDEX CONCURRENTLY`, alone in its file) | unchanged | Safe |

Numbering rule kept: #4–#6 carry later timestamps than #1–#3, so the `data` story merges before `auth`.

**Backward safety summary.** Nothing in this story alters a table another story has already shipped, because no other story has shipped these tables: the `data` story is the first to create them. Rolling back #3 alone is safe at any time; rolling back #2 is a data-loss step and needs a backup first.
