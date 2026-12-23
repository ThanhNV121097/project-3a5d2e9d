# ERD extension — Split the bill, QR transfer and mark paid (module `billing`)

Story: `docs/billing/stories/split-the-bill-qr-transfer-and-mark-paid.md` · Requirements: BILL-001 … BILL-005 (BILL-006 is client-side and stores nothing) · Engine: PostgreSQL 16

This file **extends** the project ERD. `meetups` (§4.6), `meetup_people` (§4.9) and `orders` (§4.12) already hold every column billing writes — `bill_total`, `ship`, `discount`, `tip`, `split_mode`, `has_paid`, `custom_share`, `share_amount`, `status` — with their types, `CHECK`s, `ON DELETE` behaviour and indexes. They are **not restated**. This story adds **no table, no index and one nullable column** (`meetups.orders_locked_at`, §3). It records how billing writes the existing tables, the decisions the mock left open, the queries it runs and the migration.

**The mock was read and judged.** PR #37 adds no mock module of server data. Its "mock" is: (1) the generic `meetups` record read and written through `useRecord` / `saveRecord` (`paid`, `bill_total`, `ship`, `discount`, `tip`, `split_mode`, `status`); (2) `src/lib/mock/profile.ts` (the organizer's bank and account, in `localStorage`) and `src/lib/vietqr.ts` used by the page to build the QR; (3) `computeSplit` in `src/lib/split.ts`, run in the browser, and `src/lib/useShare.ts`, which makes a guest's share from every order of the meetup. What the schema takes from each, and what it refuses, is in §1; the frontend changes that follow are in the services file §5.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| B1 | **The mock writes the whole meetup** (`saveRecord("meetups", {...m, paid, status})`) from the browser, including `status: "settled"` decided by the page | Billing writes only its own columns (`bill_total`, `ship`, `discount`, `tip`, `split_mode` on `meetups`; `has_paid`, `custom_share`, `share_amount` on `meetup_people`) and the one status move to/from `settled`, **in one transaction, on the server**. The page no longer decides "everyone paid" (the code PR #37 added to `MeetupSplit.togglePaid` is deleted); it shows the `status` the server answers | Keeping the generic write: an organizer's browser (or a guest's, if a route were opened) could set `settled` without the ticks, and the stored `share_amount` would never be refreshed |
| B2 | **The mock computes shares in the browser** (`computeSplit`, `useShare`) and a guest's page needs *every* order of the meetup to do it | A guest can never read another person's lines (data §3). Shares are computed **on the server** from `meetup_people`, `orders` and the meetup's money fields; `GET …/shares/{name}` returns only that person's amount and lines. `src/lib/useShare.ts` is deleted. The browser keeps `computeSplit` only as an instant preview while the organizer types and for the stand-alone `/split` (BILL-006); the server's answer replaces the preview | Letting a guest read every order to keep the mock: leaks who ordered what and breaks BILL-004 pt 6 |
| B3 | **Money columns are capped at 999.999.999.999 but `to_pay` is not.** `to_pay = bill_total + ship − discount + tip` can reach 2.999.999.999.997 while `ck_meetup_people_money_range` bounds `share_amount` and `custom_share` to 999.999.999.999: a one-person meetup with bill and delivery both at the cap would violate the `CHECK` and answer a confusing 500/422 on a stored column | **`to_pay` itself is bounded: a `PUT …/split` whose `to_pay` is above 999.999.999.999 is `422 OUT_OF_RANGE` on `bill_total`** ("What is to pay must not be more than 999.999.999.999 ₫"), nothing saved. Every share is then ≤ `to_pay` ≤ the column cap in `orders` and `equal` mode, so SC-19 holds for the whole allowed range. In `custom` mode each typed amount is its own `OUT_OF_RANGE` (SC-23). No schema change | Widening `ck_meetup_people_money_range` to 3.000.000.000.000: a `CHECK` rewrite on a populated table and a second money bound in the conventions (`0..999999999999` everywhere else) for a bill nobody splits |
| B4 | **Custom per-person amounts have no field in the stored meetup** (SRS open question 2) | Already decided by the merged ERD: `meetup_people.custom_share bigint NOT NULL DEFAULT 0` holds what the organizer typed, kept in every mode so switching mode does not lose typing (SC-6, SC-17). **No new column.** The seed and meetup creation already write `0` | A JSON blob on `meetups`: a second, unchecked copy of per-person money that the paid and share columns would have to agree with |
| B5 | **Who is the payer?** The plan says "choose who paid"; the story and SRS fix it to the organizer; `meetups.payer` is free text (an admin can edit it) | The payer of a meetup is **the person whose `name_key` equals `lower(btrim(meetups.payer))`**; if none matches (an admin renamed it to a stranger, or it is `''`), **the person at `position = 1` (the organizer's own row, ERD §4.9)**. No new column and no payer selector. The browser's `computeSplit` fallback (the *last* person) was a guess; the server's rule wins, and the page passes the person the server flags `is_payer` | A `payer_person_id` FK: a column nothing in this story lets anyone choose, with a backfill to design |
| B6 | **`meetups.orders_locked_at`.** Merged services §3.0 needs it so that "a tick removed on a settled meetup returns to `orders-locked` if orders were locked, else `scheduled`" is decidable (SC-29); the orders story left it to the lock story (its decision O8); that story's design has not merged | **Billing's migration adds the column itself with `ADD COLUMN IF NOT EXISTS`** and backfills it for meetups already `orders-locked` or `settled`. Billing only **reads** it. The lock story keeps **writing** it (set once by `lock-orders`, never cleared) and must declare it with the same `IF NOT EXISTS` statement, so whichever migration runs first creates the column and the other is a no-op — no collision, no ordering dependency between the two merges | Waiting for the lock story: SC-29 would have no way to tell the two return states apart, and the "scheduled" fallback of the merged text would silently put an order-locked meetup back to a state where guests can order again. Adding it unconditionally: the second migration to run fails |
| B7 | **Stored `share_amount` vs. live shares.** The SRS says shares are saved on every change; orders can still change after a bill is saved (until "Lock orders") | Settled in merged §9 and kept: the two reads (`GET …/split`, `GET …/shares/{name}`) **compute shares live** from the current orders; the stored `share_amount` is refreshed by `PUT …/split`, `PUT …/payments/{name}` and — through the exported `billing.Refresh` (services §6) — by `lock-orders`; it is what `habits` and the admin `outstanding_vnd` read and is final once orders are locked. A person who joins after the last billing write has `share_amount 0` until the next one | Recomputing on every order write: couples `orders` to billing's rounding rule for a number no screen of this story reads |
| B8 | **A one-person meetup settles as soon as a bill is saved** (every non-payer — none — is ticked, `to_pay > 0`, `gap = 0`) | Accepted: BILL-003 pt 4 is satisfied vacuously and the payer owes nothing to anyone. A settled meetup closes guest RSVPs (`MEETUP_SETTLED`), which is moot for a meetup of one. Stated so a test author does not read it as a bug | Requiring at least one non-payer: departs from the SRS wording for a degenerate case |
| B9 | **An admin can set `settled` by hand** with no bill and no ticks (generic route, DATA-004) | Not blocked. The first billing write on that meetup (a tick, a bill save) re-evaluates and moves it back to `orders-locked` / `scheduled` if the condition does not hold. The admin figures already count such a meetup in `of_settled` and not in `count` (admin SC-18) | A `CHECK` tying `settled` to `bill_total > 0`: breaks the admin's by-hand edit and the seeded data |

## 2. How billing writes the existing tables

Written by module `billing`, the only writer of the columns listed in merged services §1.1. Every statement runs in **one transaction** under the request context and the 5 s statement timeout. `now` is `bizclock.Now()`; `now()` appears in no SQL. Identifiers are constants; values are `$n` arguments.

**Lock order.** Every billing write takes the meetup row first: `SELECT id, status, payer, bill_total, ship, discount, tip, split_mode, orders_locked_at, account_id FROM meetups WHERE id = $1 FOR UPDATE`, then touches `meetup_people`. This is the same order as the orders story (its O4) and the lock story, so no two writers can deadlock, and a billing write waits for an order or answer in flight and sees the status they left. Reads (`GET`) take no lock.

### 2.1 Save the bill — `PUT /v1/meetups/{id}/split`

| Step | Statement / rule |
|---|---|
| 1 | The meetup row `FOR UPDATE` (above). Not found, or `account_id` is not the caller's and the caller is not the admin → `404`. |
| 2 | State gate: `status = 'polling'` → `409 NOT_LOCKED_YET`. `scheduled`, `orders-locked`, `settled` continue. |
| 3 | People: `SELECT id, name, name_key, position, has_paid FROM meetup_people WHERE meetup_id = $1 ORDER BY position` (≤ 60 rows). Every `custom_shares[i].name` is matched by `name_key` against this list (`NOT_IN_MEETUP`, `NOT_UNIQUE`). |
| 4 | Ordered amounts: `SELECT person_id, SUM(price * qty) FROM orders WHERE meetup_id = $1 GROUP BY person_id`. The sum is read as `numeric` and converted to `big.Int` (a person's lines can total more than a `bigint` can hold only with admin-written prices, which the cap forbids, but the arithmetic below needs `big` anyway). |
| 5 | Compute with the share rule (services §3.7): `to_pay`, one share per person, `gap`, `collected`, the settle decision. `to_pay > 999999999999` → `422 OUT_OF_RANGE` on `bill_total` (B3), nothing written. |
| 6 | `UPDATE meetups SET bill_total=$2, ship=$3, discount=$4, tip=$5, split_mode=$6, updated_at=$7 WHERE id=$1`. |
| 7 | One statement for all people: `UPDATE meetup_people p SET custom_share = v.custom, share_amount = v.share FROM unnest($2::uuid[], $3::bigint[], $4::bigint[]) AS v(id, custom, share) WHERE p.id = v.id AND p.meetup_id = $1`. `custom_share` is the typed amount (`0` when the person was not listed); `share_amount` is the computed share, **or `0` for everyone when `bill_total = 0`** (no bill saved: nothing is stored, merged §3.7). |
| 8 | Status: when the settle decision is true and `status IN ('scheduled','orders-locked')`: `UPDATE meetups SET status='settled', updated_at=$2 WHERE id=$1 AND status IN ('scheduled','orders-locked')`; when false and `status = 'settled'`: `UPDATE meetups SET status = CASE WHEN orders_locked_at IS NOT NULL THEN 'orders-locked' ELSE 'scheduled' END, updated_at=$2 WHERE id=$1 AND status = 'settled'`. Both keep `ck_meetups_locked_has_time_venue` true because the meetup is already past `polling`. |
| 9 | Commit; the answer is the same body as `GET` (rebuilt from the values in memory, not re-read). |

`has_paid` is never written by this statement: saving the bill does not clear anyone's tick (a tick says "this transfer arrived", whatever the bill later becomes). If the bill changes so that a paid person's share changes, the tick stays and `collected` follows the new share.

### 2.2 Tick or untick — `PUT /v1/meetups/{id}/payments/{name}`

Steps 1–2 as above (organizer of the meetup or admin; `polling` → `409`). Then `UPDATE meetup_people SET has_paid = $3 WHERE meetup_id = $1 AND name_key = lower(btrim($2))` — **0 rows → `422 NOT_IN_MEETUP` on `paid`** (served by `uq_meetup_people_meetup_id_name_key`). Then steps 3–5 and 7–9 (shares are re-stored because orders may have changed since the last write — B7). The payer's own `has_paid` may be stored and changes nothing (BILL-003 pt 2): the evaluation treats the payer as paid whatever the column says.

### 2.3 Reads

`GET …/split` and `GET …/shares/{name}` run steps 3–5 without a lock and without writing; they read the organizer's bank through `auth.Profile` / `auth.BankByCode` (merged auth contract) and build the VietQR payload in memory. `has_paid` and `custom_share` come from `meetup_people`; every other figure is computed. Nothing is cached; every response carries `Cache-Control: no-store`.

### 2.4 The exported seam for the lock story

`func Refresh(ctx context.Context, tx pgx.Tx, meetupID string, now time.Time) error` — recomputes and stores `share_amount` of one meetup **only when `bill_total > 0`**, inside the caller's transaction, changing no status and no tick. `lock-orders` calls it after it sets `orders-locked` (merged §9: "final once orders are locked"). If the lock story does not call it, the live reads stay correct and only the stored copy read by `habits` and the admin overview may lag until the organizer's next billing write.

## 3. Deltas to the merged tables

| Table | Change | Type | Null | Default | Why |
|---|---|---|---|---|---|
| `meetups` | **add** `orders_locked_at` | `timestamptz` | yes | none | The moment "Chốt order" locked the orders; `NULL` = never locked. Absent is meaningful (it picks the `scheduled` return state of SC-29), so no `''`/epoch sentinel. Set once by `lock-orders`, never cleared; billing only reads it (B6) |

Nothing else changes: **no new `CHECK`** (the settle rules are cross-row; B9), **no new index** (§4), **no new foreign key**. `meetups.orders_locked_at` is not part of any API shape of this story.

## 4. Queries this story runs, and the index each uses

| # | Query | Serves | Index |
|---|---|---|---|
| Q1 | `SELECT … FROM meetups WHERE id = $1 [FOR UPDATE]` | Every billing request | PK `meetups(id)` |
| Q2 | `SELECT … FROM meetup_people WHERE meetup_id = $1 ORDER BY position` | People, ticks, custom amounts, the payer (B5) | `uq_meetup_people_meetup_id_position` / `uq_meetup_people_meetup_id_name_key` (prefix `meetup_id`) |
| Q3 | `SELECT person_id, SUM(price * qty) FROM orders WHERE meetup_id = $1 GROUP BY person_id` | "By orders" weights, `order_sum`, a guest's estimate | `idx_orders_meetup_id` |
| Q4 | `SELECT o.menu_item_id, m.name, o.size, o.sugar, o.ice, o.note, o.qty, o.price FROM orders o JOIN menu_items m ON m.id = o.menu_item_id WHERE o.person_id = $1 ORDER BY o.position, o.id` | "Your drinks" of one guest (≤ 20 rows) | `idx_orders_person_id`; PK of `menu_items` |
| Q5 | Credential: `SELECT 1 FROM meetup_people WHERE id = $1 AND edit_token_hash = $2` (constant-time compare in Go on the stored hash) | Token of `{name}` on the guest share read | PK of `meetup_people` after resolving `{name}` by Q6 |
| Q6 | `SELECT id, … FROM meetup_people WHERE meetup_id = $1 AND name_key = lower(btrim($2))` | `{name}` in a path | `uq_meetup_people_meetup_id_name_key` |
| Q7 | `UPDATE meetup_people SET has_paid = $3 WHERE meetup_id = $1 AND name_key = lower(btrim($2))` | A tick | `uq_meetup_people_meetup_id_name_key` |
| Q8 | The bulk `UPDATE … FROM unnest(…)` of §2.1 step 7 | Store shares and custom amounts | PK of `meetup_people` (≤ 60 rows) |

All run on a meetup of at most 60 people and a few hundred order lines, so each is index-probed and small; the 300 ms write target of merged §6 is met with margin. The share arithmetic is in Go on `math/big`.

## 5. Privacy and integrity notes

- `bill_total`, `ship`, `discount`, `tip`, `split_mode`, `has_paid`, `custom_share`, `share_amount` stay private columns (merged §8): they appear only in the organizer's and admin's `GET …/split` and in a guest's own share. The public meetup read still lists columns explicitly, never `*`.
- `accounts.bank_code`, `bank_account_number` and `bank_account_holder` are read through `auth`'s exported functions, **never joined into a billing query**, never put in a response struct, never logged. The only place the number leaves the process is inside a VietQR payload string, which billing builds in memory per request and does not store.
- Not enforced by a `CHECK` (application, inside the billing transaction): shares add up exactly to `to_pay` in `orders`/`equal` mode and none is negative; the payer counts as paid; `to_pay` ≤ 999.999.999.999 (B3).
- A billing request never changes `final_slot`, `venue_id`, `people`, `orders` rows or a guest's token.

## 6. Migration plan

One file, applied on boot by `internal/db.Migrate`, number after the last merged migration; `20260107000000_meetups_orders_locked_at` (if another story already used the prefix, the file name is the tie-break and nothing here depends on its position).

| Direction | Statements | Safe on a populated table? |
|---|---|---|
| **Forward** (`.up.sql`) | `ALTER TABLE meetups ADD COLUMN IF NOT EXISTS orders_locked_at timestamptz NULL;` then `UPDATE meetups SET orders_locked_at = updated_at WHERE orders_locked_at IS NULL AND status IN ('orders-locked','settled');` | **Yes.** Adding a nullable column with no default is a catalogue-only change in PostgreSQL 16 (no rewrite, no long lock). The backfill touches only locked or settled meetups (tens to low thousands), changes no other column (`updated_at` is read, not written), and runs inside the migration's transaction. **Assumption stated:** a meetup already `settled` is taken to have had its orders locked (a bill follows the lock in every screen), so a tick removed on it later returns to `orders-locked`; a `settled` meetup an admin set by hand from `scheduled` would be given the wrong return state once, which the admin can correct by hand. Re-running is a no-op (`IF NOT EXISTS`; the `UPDATE` only matches `NULL`) |
| **Backward** (`.down.sql`) | `ALTER TABLE meetups DROP COLUMN IF EXISTS orders_locked_at;` | **Yes, with a stated loss.** Dropping a column is catalogue-only. The data lost is the "was locked" fact of existing meetups; it is derived (backfilled above) so a later `up` restores it for meetups still `orders-locked`/`settled`. Run only after the lock story's code that reads the column is rolled back too, because both depend on the same column |

No data migration for shares: `share_amount` and `custom_share` already exist; seeded meetups already hold the shares the data story wrote (`share_amount` literals computed with the same rule), and their `custom_share` is `0`.

## 7. Requirement coverage

| Requirement | Where it lands |
|---|---|
| BILL-001 pt 3–7, AC-6, AC-7, AC-10 | `meetups.bill_total/ship/discount/tip` (existing), §2.1, B3 |
| BILL-001 pt 9, AC-9 | State gate in §2.1 step 2 (`status = 'polling'`) |
| BILL-002 pt 2–5, AC-1…AC-15 | Share rule in services §3.7; `custom_share`, `share_amount` (existing) |
| BILL-002 pt 7 (custom gap) | Computed, not stored: `gap = to_pay − Σ shares` |
| BILL-003 pt 1–6 | `meetup_people.has_paid`, §2.2; settle/unsettle in §2.1 step 8 and `meetups.orders_locked_at` (§3) |
| BILL-004, BILL-005 | §2.3 reads; no table; payload built in memory from `accounts` through `auth` |
| Open question 2 (custom storage) | B4 |
