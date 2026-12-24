# ERD extension — Organizer drink totals and Lock orders (module `orders`)

Story: `docs/orders/stories/organizer-drink-totals-and-lock-orders.md` · Requirements: ORD-005, ORD-006 (and the "every order write is refused after the lock" half of ORD-004) · Engine: PostgreSQL 16

This file **extends** the project ERD. `meetups` (§4.6), `meetup_people` (§4.9), `orders` (§4.12) and `menu_items` (§4.4) already hold every column the totals read and the lock writes (`meetups.status`, `orders.price/qty/size/sugar/ice`, `meetup_people.name/name_key/position`) with their types, `CHECK`s, `ON DELETE` behaviour and indexes. They are **not restated**. This story adds **no table, no index and one nullable column** — `meetups.orders_locked_at`, shared with billing and created by whichever migration runs first (§3). It records how the lock writes, how the totals read, the decisions the mock left open, the queries, and the migration.

**The mock was read and judged.** PR #39 adds no mock module. The page's "mock" is the design's generic data layer: it reads `useRecord("meetups", id)`, `useCollection("orders", {where: {meetup}, pageSize: 200})` and `useCollection("menu_items", {pageSize: 100})`, groups the lines in the browser (`totalsByPerson`, `totalsByItem`) and **locks by writing the whole meetup record** with `status: "orders-locked"` (`saveRecord("meetups", {...m, status})`). §1 says which of those survive; the frontend changes are in the services file §5.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| L1 | **The page reads every order line through the generic list.** The generic `GET /v1/orders?meetup=` is an offset page clamped to 100 (`pageSize: 200` is answered as 100), and a meetup may hold up to 60 people × 20 lines. Beyond 100 lines the cups, the total and the by-drink rows would silently be wrong, and `waiting` (people with no line) would list people who have ordered | The page reads **one aggregated endpoint**, the merged `GET /v1/meetups/{id}/order-totals` (merged §3.6), which the server computes from all lines in one read-only snapshot. The browser stops grouping and summing | Keeping the generic list and raising the page size: the clamp is a contract (data §2.4); walking pages makes N+1 reads and still computes the money in the browser, where `number` loses precision above 2⁵³ |
| L2 | **The mock locks by writing the whole meetup from the browser** (`saveRecord("meetups", {...m, status: "orders-locked"})`). The generic `PUT /v1/meetups/{id}` is admin-only (`401` for anyone else), so for an organizer it cannot work at all; and if it were opened it would let a browser set any status without the `scheduled` precondition | One server transition, `POST /v1/meetups/{id}/lock-orders`, which writes only `status`, `orders_locked_at` and `updated_at`, inside one transaction that first takes the meetup row `FOR UPDATE`. No generic write is opened. The page shows the status the server answers | Opening the generic `PUT` to organizers: would also open `final_slot`, `venue`, `payer` and the bill to a browser |
| L3 | **Lock vs. a concurrent guest order.** ORD-006 pt 3: after the lock "every write is 409". An order that passed its state check a millisecond before the lock must not commit after it | Both sides take the same row lock, in the same order as billing (billing B-§2 "Lock order"): `SELECT … FROM meetups WHERE id = $1 FOR UPDATE` first. An order write that holds it finishes before the lock reads the status; one that arrives after sees `orders-locked` and answers `409 ORDERS_LOCKED`. The totals the organizer reads after the lock therefore contain every committed order and no later one | `FOR SHARE` on the order side (the responses story's choice for survey answers): orders also replace a person's lines (delete + insert), and two replacements of one name must not interleave, so the orders story already holds `FOR UPDATE`; this story relies on it |
| L4 | **`meetups.orders_locked_at`** is written by this story but also needed by billing, whose migration (B6) already declares it with `ADD COLUMN IF NOT EXISTS` and promised that this story would declare it the same way | This story's migration declares the column with the **same** `ADD COLUMN IF NOT EXISTS` and the same backfill; whichever of the two merges first creates it and the other is a no-op. This story is the **only writer**: `lock-orders` sets it once and nothing clears it | Waiting for billing, or adding it unconditionally: the second migration to run would fail |
| L5 | **Billing's stored `share_amount` is "final once orders are locked"** (billing B7 / merged §9) and billing exports `Refresh(ctx, tx, meetupID, now)` for this story to call | The lock calls an **injected hook** (`Deps.AfterLock`) inside its own transaction; `server` wires `billing.Refresh` into it once billing is merged and leaves it `nil` before that. Billing's code is never imported by `orders` (billing already reads orders' table, so a direct import could close a cycle), and the lock works, and is tested, with the hook absent. `Refresh` writes nothing when `bill_total = 0` | A direct `billing.Refresh` call: an import cycle risk and a hard build-order dependency between two stories |
| L6 | **Idempotent lock on a row whose `orders_locked_at` is NULL** (an admin set `orders-locked` through the generic route, or the row predates the column) | On the idempotent path (`orders-locked` already), if `orders_locked_at IS NULL` it is set to now in the same transaction; no other column changes and `updated_at` is not touched. For `settled` nothing is written (the return state of billing's untick is then decided by billing's own rule). This keeps the one writer's promise that a locked meetup has a lock moment | Never writing on the repeat call: an admin-set `orders-locked` meetup would later un-settle back to `scheduled` and reopen ordering |
| L7 | **Sort of "by name".** The mock sorts with `localeCompare` in the browser; the server cannot rely on the database collation | Names are ordered by `chot_unaccent(name_key)`, then `name_key` (`chot_unaccent` is the `IMMUTABLE` helper of the data migration `20260102000000`): `Ân` sorts as `an`, deterministically, whatever the server's locale. The browser no longer re-sorts, so the two cannot disagree | `ORDER BY name`: depends on the cluster's collation, which is not fixed by any migration |

## 2. How the lock and the totals use the existing tables

All statements run under the request context and the 5 s statement timeout. `now` is `bizclock.Now()`; `now()` appears in no SQL. Identifiers are constants, values are `$n` arguments.

### 2.1 Lock — `POST /v1/meetups/{id}/lock-orders`

One transaction (the `inTx` helper of the orders package):

| Step | Statement / rule |
|---|---|
| 1 | `SELECT id, status, account_id, orders_locked_at FROM meetups WHERE id = $1 FOR UPDATE`. No row → `404`. The caller is an organizer and `account_id` is not theirs (or NULL, a sample) → `404`, nothing written. The admin is not filtered |
| 2 | `status = 'polling'` → `409 NOT_LOCKED_YET`, nothing written |
| 3 | `status = 'scheduled'` → `UPDATE meetups SET status = 'orders-locked', orders_locked_at = $2, updated_at = $2 WHERE id = $1 AND status = 'scheduled'`. The status predicate is in the `WHERE` so an admin edit between the read and the write (impossible while the row is locked, but cheap) cannot be overwritten. `ck_meetups_locked_has_time_venue` holds because a `scheduled` meetup already has `final_slot` and `venue_id` |
| 4 | `status = 'orders-locked'` → the repeat: only L6's backfill; `status = 'settled'` → nothing |
| 5 | If `Deps.AfterLock` is set and step 3 ran: `AfterLock(ctx, tx, id, now)`. An error rolls the whole lock back (`500`): a lock without the final shares would be a half-finished state |
| 6 | Commit; the answer is the **Meetup — full** serialisation of the row as it now stands, built by the exported serialiser of `internal/data` (read inside the same transaction after the write, so `status`, `updated_at` and `people` are what the next read will return) |

Nothing in `orders` is read or changed by the lock: no line is rewritten, so `price` stays what each line was sent at (SC-12).

### 2.2 Totals — `GET /v1/meetups/{id}/order-totals`

One **read-only transaction at `REPEATABLE READ`** so the figures, the by-person cards, the by-drink rows and `waiting_for` come from one snapshot (a guest's replacement deletes and inserts lines; without a snapshot a read could see the old lines of one person and the new ones of another). No row lock: a read must not block guests.

| Step | Statement / rule |
|---|---|
| 1 | `SELECT id, title, status, account_id FROM meetups WHERE id = $1` → `404` for missing, another organizer's, or no account (sample) |
| 2 | Lines (Q2 below), ordered so both groupings come out in their final order |
| 3 | People with no line (Q3 below) |
| 4 | Go: fold lines into `by_person` (consecutive rows of one person), `by_drink` (key = item, size, sugar, ice; notes excluded) and the two sums. Money is `int64`; the largest possible sum (60 people × 20 lines × 20 cups × 999 999 999 999 ₫) is 2.4 × 10¹⁶, inside `int64` |

## 3. Deltas to the merged tables

| Table | Change | Type | Null | Default | Why |
|---|---|---|---|---|---|
| `meetups` | **add** `orders_locked_at` (shared with billing, L4) | `timestamptz` | yes | none | The moment "Lock orders" fixed the orders; `NULL` = never locked. Absence is meaningful (it picks the return state of billing's untick), so no `''` or epoch sentinel. Set once by `lock-orders` (or its L6 backfill), never cleared; not part of any public API shape |

Nothing else changes: **no new `CHECK`** (the legal status moves are the application's `canMove`, merged §3.0), **no new index** (§4), **no new foreign key**.

## 4. Queries this story runs, and the index each uses

| # | Query | Serves | Index |
|---|---|---|---|
| Q1 | `SELECT id, title, status, account_id, orders_locked_at FROM meetups WHERE id = $1 [FOR UPDATE]` | Both routes' ownership and state | PK `meetups(id)` |
| Q2 | `SELECT p.name, o.menu_item_id, mi.name AS item_name, o.size, o.sugar, o.ice, o.note, o.qty, o.price FROM orders o JOIN meetup_people p ON p.id = o.person_id JOIN menu_items mi ON mi.id = o.menu_item_id WHERE o.meetup_id = $1 ORDER BY chot_unaccent(p.name_key), p.name_key, o.position, o.id` | By person, by drink, cups, total (≤ 1 200 rows) | `idx_orders_meetup_id` for the filter; PK of `meetup_people` and `menu_items` for the joins. The sort is on the filtered set, so **no expression index**: it would serve one organizer screen and be written on every order |
| Q3 | `SELECT p.name FROM meetup_people p WHERE p.meetup_id = $1 AND NOT EXISTS (SELECT 1 FROM orders o WHERE o.person_id = p.id) ORDER BY p.position` | "Waiting for" (≤ 60 rows) | `uq_meetup_people_meetup_id_position` (prefix `meetup_id`); `idx_orders_person_id` for the `NOT EXISTS` |
| Q4 | The lock's `UPDATE` of §2.1 step 3 | The transition | PK `meetups(id)` |

Each runs against one meetup (at most 60 people and 1 200 lines), so each is an index probe plus a small sort. The page's read target is 300 ms at p95 with 10 000 orders stored; Q2 touches only the meetup's own rows through `idx_orders_meetup_id`.

## 5. Privacy and integrity notes

- The totals are the organizer's and the admin's. A guest reads only their own lines (data §3); this endpoint never answers a guest token (`403` without a session, §services 3.1) and never puts `edit_token_hash`, `person_id`, `account_id`, `bill_total` or any bank field in its body.
- Every response of both routes carries `Cache-Control: no-store`, `Vary: Cookie` and `X-Request-Id`: the body names who ordered what.
- Not enforced by a `CHECK` (application, in the lock transaction): the move `scheduled → orders-locked` only; `polling` refused, a locked or settled meetup left alone.
- The lock never changes `final_slot`, `venue_id`, `people`, `orders`, a guest's token or a payment tick.

## 6. Migration plan

One file, applied on boot by `internal/db.Migrate`: `20260106000000_meetups_orders_locked_at_lock` (a distinct version from billing's `20260107000000_meetups_orders_locked_at`, so the two never collide on the version number; whichever merges first creates the column).

| Direction | Statements | Safe on a populated table? |
|---|---|---|
| **Forward** (`.up.sql`) | `ALTER TABLE meetups ADD COLUMN IF NOT EXISTS orders_locked_at timestamptz NULL;` then `UPDATE meetups SET orders_locked_at = updated_at WHERE orders_locked_at IS NULL AND status IN ('orders-locked','settled');` | **Yes.** A nullable column with no default is a catalogue-only change in PostgreSQL 16 (no rewrite, no long lock). The backfill touches only locked or settled meetups, writes only the new column (`updated_at` is read, not written) and runs in the migration's transaction. The statement is identical to billing's, so the second of the two migrations adds nothing and the `UPDATE` matches no `NULL` row. **Assumption stated:** a meetup already `settled` is taken to have had its orders locked (every screen reaches the bill after the lock); one an admin set by hand from `scheduled` gets the wrong return state once, which the admin can correct |
| **Backward** (`.down.sql`) | `SELECT 1;` (a deliberate no-op, with a comment in the file) | **Yes — and deliberately not a `DROP COLUMN`.** The column is shared: billing's migration declares it too and its code reads it. Dropping it here would break billing when only this story is rolled back. A leftover nullable column with no readers is harmless. Dropping it is billing's `.down.sql` (`DROP COLUMN IF EXISTS`), which runs when the **last** of the two code paths is gone. The lost fact on a full rollback is "was locked", which a later `up` rebuilds from `status` |

No data migration for the lock itself: no existing row changes status.

## 7. Requirement coverage

| Requirement | Where it lands |
|---|---|
| ORD-005 pt 1–5, AC-1…AC-8, empty state | §2.2, Q2/Q3, L1, L7 |
| ORD-005 pt 5 (stored price × cups), SC-12 | `orders.price` is never rewritten by the lock or the totals (§2.1 note) |
| ORD-005 AC-7 / not found | Q1 ownership, `404` for another organizer's and for a sample |
| ORD-006 pt 3 (every write refused after the lock) | L3: the order routes' `FOR UPDATE` + `gate(status)`; this story's tests prove it per route |
| ORD-006 pt 4 (own organizer, `409` while collecting, locking twice) | §2.1 steps 1–4 |
| ORD-006 upstream failure | any non-2xx or a failed `AfterLock` rolls back; the page shows no banner |
