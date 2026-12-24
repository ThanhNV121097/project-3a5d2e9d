# ERD extension — Drink orders with size, sugar, ice and Lock orders: orders (guest side, module `orders`)

Story: `docs/orders/stories/drink-orders-with-size-sugar-ice-and-lock-orders-o.md` · Requirements: ORD-001, ORD-002, ORD-003, ORD-004 · Engine: PostgreSQL 16

This file **extends** the project ERD. `orders`, `menu_items`, `meetup_people` and `meetups` are already fully specified (columns, CHECKs, foreign keys with `ON DELETE`, indexes and the queries they serve) in the merged ERD §4.4, §4.6, §4.9 and §4.12, and `data` already added `idx_orders_position_id` and `idx_orders_updated_at_id`; `meetups` already added `uq_meetup_people_edit_token_hash`. They are **not restated**. This story adds **no table, no column, no index and no migration**. It records how the guest order endpoints write the existing tables (statements, lock order, concurrency), the decisions the mock left open, and the queries it runs.

There is no mock module of server data. The frontend's "mock" for this story is what PR #34's `OrderPanel` does today: it reads **every** order of the meetup through the generic collection hook, deletes the guest's old rows one by one, then `saveRecord`s each new row **with a browser-computed `price`**, then writes the whole **meetup** to add the name to `people`. It also keeps the draft in `src/lib/cart.ts` (`localStorage`, `agentteam:cart`) and the guest's name in `src/lib/mock/guest.ts`. All three were read and judged; the last two are device-only data and stay. What the schema takes from the first, and what it refuses, is in §1.

## 1. Conflicts found and how they are resolved

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| O1 | **The mock writes `price`** (`price: l.price`, the browser's number) and the stored price must come from the menu (ORD-002 pt 5, SC-17) | The server prices every line in the transaction from `menu_items` (`price`, plus `size_up` when `size = 'L'`) and ignores a `price` that arrives. The frontend stops sending it. Nothing in the schema changes: `orders.price bigint` already exists and is already "set by the server". The stored value is never recomputed by a later menu change (SC-20) | Trusting the browser and re-checking: two sources of truth for money |
| O2 | **The mock reads every order of the meetup** (`useCollection("orders", {where:{meetup}})`) and derives "this name has ordered" from it | A guest can never read another person's lines (data §3 read rule: `person_id = ANY(caller.PersonIDs)`). The real read returns **only the caller's own lines**, so the client-side "taken" test cannot work and is **moved to the server**: the authority is `409 NAME_TAKEN` on the send; the early warning (SC-27) is the existing `GET /v1/meetups/{id}/name-checks`, which answers only `FREE`/`TAKEN`/`YOURS`. `OrderPanel` loses its `orders` collection read | Letting guests read all lines to keep the mock's logic: leaks who ordered what, and breaks ORD-004 pt 3 |
| O3 | **The mock sends N+1 writes** (delete each old row, insert each new row, then write the meetup). A crash leaves half an order, and a guest would need write access to `meetups` | One request per send: `POST /v1/orders` (cart) or `PUT /v1/meetups/{id}/orders/{name}` (replacement), one transaction each, all lines or none (ORD-003 pt 6, NFR Integrity). The server adds the person to `meetup_people` inside the same transaction; a guest client never writes `meetups` or deletes a generic `orders` row (both answer `401`, `data` §4.4–4.5) | Keeping per-row writes: not atomic (SC-36) and needs the generic `PUT`/`DELETE` opened to guests |
| O4 | **`FOR UPDATE` or `FOR SHARE` on the meetup row.** The merged ERD §4.12 says `FOR UPDATE`; the responses story (E2) uses `FOR SHARE` for answers | **`FOR UPDATE` for every order write, as the merged ERD says.** Reasons: (1) the lock endpoint's `UPDATE meetups SET status = 'orders-locked'` must serialise with an order in flight, and `FOR UPDATE` conflicts with the lock's row lock and with the responses story's `FOR SHARE` alike; (2) a new person takes `MAX(position)+1` in `meetup_people`, which two concurrent first-time orderers would both compute — `FOR UPDATE` makes orders of one meetup take turns, so `uq_meetup_people_meetup_id_position` cannot be hit by two orders. Cost: orders of one meetup are serialised (≤ 60 people, ≤ 20 lines each, a few statements per send: microseconds of waiting). No deadlock is possible: every writer takes the `meetups` row first and takes no other lock before it | `FOR SHARE` like answers: two simultaneous first orders can collide on `position` and a late order can slip past the lock |
| O5 | **What "taken" means.** ORD-003 pt 5 says "has already ordered"; the merged `POST /v1/orders` says `NAME_TAKEN` when the name is on the meetup and the token does not own it, **or** the person already has lines | **Merged rule kept.** The name check cannot say "ordered" without revealing who ordered, so `TAKEN` means "the name is on this meetup and this device's token does not own it" — a person who only answered the survey is also `TAKEN` for a *different* device. The page wording ("Someone with this name has already ordered…") is the approved design's and stays; it is accurate for the case the story tests (SC-27) and merely conservative for the other | Making `TAKEN` depend on having lines: lets anyone with the invite code probe who ordered |
| O6 | **Does a replacement re-price lines already sent?** SC-20: "a later menu price change does not alter lines already sent" | **A replacement is a new send and prices every line it carries at the menu's price at that moment.** A menu change never touches a stored line (nothing recomputes `orders.price`), but a guest who presses "Change my order" and sends again is sending new lines. The draft that "Change my order" loads is priced from the **current menu**, so the total the guest sees before sending is the total stored after it | Keeping each line's old price when the line is unchanged: needs per-line identity across a replace, a second pricing path, and shows the guest a total that differs from the draft |
| O7 | **Identical lines in one cart.** The merged contract merges them (summing `qty`); should the database forbid duplicates (`UNIQUE (person_id, menu_item_id, size, sugar, ice, note)`)? | **No constraint.** Merging is done by the application inside the send. A unique index would make the data migration fail on any seeded or admin-entered repeat, would turn an admin's second flat line into a `409`, and protects nothing the totals depend on: a repeated line adds up to the same cups and VND. The order write is already serialised per meetup (O4), so the app-side merge cannot race | A unique index: a populated-table migration that can fail, for a display nicety |
| O8 | **`meetups.orders_locked_at`** is promised by merged services §3.0/§10 to "the `orders` story's migration". The plan has split orders into two items | **It belongs to the item that writes it: "Organizer drink totals and Lock orders" (`POST …/lock-orders`, ORD-006).** This story only *reads* `meetups.status`; adding a column here that nothing in it reads or writes is scope without a criterion, and two stories adding it would collide. Until that story merges, `settled` reverts to `scheduled`, as the merged text already says | Adding it here: an unused column and a second migration if the lock story also adds it |
| O9 | **Lines per person.** Nothing in the schema bounds the number of `orders` rows of one person; the guest endpoint takes ≤ 20 lines per send and replaces the whole set | The bound is the send: a person's rows are **always replaced as a set**, so a person never holds more than 20 rows via guest routes. Admin generic adds are not bounded and need not be. No CHECK or trigger (cross-row) | A trigger counting rows: a cross-row lock for a size guard |
| O10 | **Cart lines of another meetup.** `src/lib/cart.ts` is one `localStorage` key for the device; a draft built for meetup A is still there on meetup B's page, whose venue has other menu items | The send would answer `422 UNKNOWN_REFERENCE` for `lines[i].item`. The frontend drops draft lines whose item is not on this venue's menu when the panel mounts with a loaded menu (§5 F6). Not a schema matter; recorded so nobody "fixes" it on the server by accepting items from any venue | Accepting any menu item on the server: breaks SC-19 (item not on the meetup's venue menu is refused) |

## 2. How the guest order endpoints write the existing tables

Written by module `orders`, the only writer of `orders` rows (merged services §1.1). `meetup_people` is written only through the exported `meetups.ResolvePerson` (§2.4): module `orders` never runs its own `INSERT INTO meetup_people`. Every statement below runs in one transaction under the request context and the 5 s statement timeout. `now` is `bizclock.Now()`; `now()` appears in no SQL. Identifiers are constants; values are `$n` arguments.

### 2.1 First send — `POST /v1/orders` (cart form)

Checks that need no database (shape, closed sets, lengths, counts, merged-line `qty`) and the add-limiter run **before** the transaction, in the order of `data` S6; the table below is the transaction (C).

| Step | Statement / rule |
|---|---|
| 1 | `SELECT status, venue_id, account_id FROM meetups WHERE id = $1 FOR UPDATE` (O4). No row → `422 UNKNOWN_REFERENCE` on `meetup` |
| 2 | State gate: `polling` → `409 NOT_LOCKED_YET`; `orders-locked` or `settled` → `409 ORDERS_LOCKED`. `scheduled` continues. (Status `scheduled` guarantees `venue_id` is set: `ck_meetups_locked_has_time_venue`) |
| 3 | Menu: `SELECT id, price, size_up FROM menu_items WHERE venue_id = $1 AND id = ANY($2)`. An id not returned → `422 UNKNOWN_REFERENCE` on `lines[i].item`; `size = 'L'` with `size_up = 0` → `422 NOT_ALLOWED` on `lines[i].size`. All problems of the request are returned together |
| 4 | Person: `meetups.ResolvePerson(tx, meetup, person, caller, create = true)` (§2.4). More than 60 people already → `422 TOO_MANY` on `person`. The caller does not own the name → `409 NAME_TAKEN` |
| 5 | `SELECT 1 FROM orders WHERE person_id = $1 LIMIT 1`; a row exists → `409 NAME_TAKEN` (the owner must use the `PUT`) |
| 6 | One statement, all lines: `INSERT INTO orders (id, meetup_id, person_id, menu_item_id, size, sugar, ice, note, qty, price, source, position, created_at, updated_at) SELECT … FROM unnest($arrays…)` with `price` taken from step 3 (`price + size_up` for `L`), `source 'app'`, `position = base + ordinal` where `base = COALESCE(MAX(position), -1) + 1` (data C4; two orders of *different* meetups may share a base, which is harmless: `position` is not unique and every list breaks ties by `id`), `created_at = updated_at = now`. `RETURNING` the rows in cart order |
| 7 | Commit. The raw token (when `ResolvePerson` issued one) is returned in the body once |

### 2.2 Replacement — `PUT /v1/meetups/{id}/orders/{name}`

Same lock and the same menu read, then, in this order:

| Step | Statement / rule |
|---|---|
| 1 | `SELECT status, venue_id FROM meetups WHERE id = $1 FOR UPDATE`; none → `404` |
| 2 | Person: `meetups.ResolvePerson(tx, meetup, name, caller, create = false)`. The name is not on the meetup → `404`. On the meetup and the caller does not own it → `403`, **whether or not the person has lines** (otherwise the 404/403 split would tell anyone with the invite code who has ordered, O5) |
| 3 | State gate as §2.1 step 2 (`409`), applied to every caller |
| 4 | `SELECT 1 FROM orders WHERE person_id = $1 LIMIT 1`; none → `404` (the first send is the `POST`) |
| 5 | Menu read and the `422`s of §2.1 step 3 |
| 6 | `DELETE FROM orders WHERE person_id = $1` then the one multi-row `INSERT` of §2.1 step 6, new ids, prices from the **current** menu (O6). Any failure rolls the whole transaction back: the earlier lines are all still present (ORD-004 pt 2, NFR Integrity) |
| 7 | Commit |

`person_id` and `name`/`name_key` of the person are never touched: the person is not renamed and `people` keeps the name once however often the order is replaced (SC-30).

### 2.3 Removal — `DELETE /v1/meetups/{id}/orders/{name}`

Steps 1–3 of §2.2, then `DELETE FROM orders WHERE person_id = $1` and commit; `204`. The person row stays (the name is still on the meetup and still owned by the token). It has no screen (the design draws no cancel control, SRS open question 2); it exists so that the rule "the edit-token holder may delete their own lines until the lock" is a tested server rule and so that SC-39's "remove" has a route to be refused on.

### 2.4 The person seam (owned by `meetups`)

```go
// ResolvePerson finds or (create = true) makes the meetup_people row of a name inside the caller's transaction.
// It is the logic of the responses ERD §2.1 steps 4–5, exported so orders does not write a second copy.
func ResolvePerson(ctx context.Context, tx pgx.Tx, meetupID, name string, c data.Caller, create bool) (Person, error)

type Person struct {
    ID       string
    Name     string // as stored; the response's `person`
    Owned    bool   // the caller's token, the organizer session on the organizer's own tokenless row, or the admin
    Created  bool   // this call inserted the row
    Token    string // the raw token, set only when this call issued one (new row, or the organizer's own tokenless row); never read back
}
```

`Created` → the new row takes `position = MAX+1` of the meetup and `edit_token_hash = sha256(newToken)` through the exported `meetups.IssueToken`; an organizer session on the organizer's own tokenless row stores a token on it and returns it (merged services §3.5 credential rule, responses G7). The insert is `INSERT … ON CONFLICT (meetup_id, name_key) DO NOTHING RETURNING id`: no row returned means someone holds the name and the function reads that row to decide `Owned`. If the responses story's BE has not exported this function when the orders BE starts, the orders BE extracts it from there (one function, two callers) rather than copying it.

## 3. Deltas to the merged tables

None. No table, column, constraint or index is added, changed or dropped. The indexes the queries below rely on already exist:

| Index | Defined in | Used here by |
|---|---|---|
| `uq_meetup_people_edit_token_hash` | responses ERD §3 | Q1 (token → person on every guest request) |
| `uq_meetup_people_meetup_id_name_key` | merged ERD §4.9 | Q3 (name → person), the `ON CONFLICT` arbiter |
| `idx_orders_person_id` | merged ERD §4.12 | Q5, Q7, Q8 (a person's lines) |
| `idx_orders_meetup_id` | merged ERD §4.12 | the generic `GET /v1/orders?meetup=` |
| `idx_orders_position_id` | data ERD §3 | Q6 (`MAX(position)`) |
| `idx_menu_items_venue_id_position` | merged ERD §4.4 | Q4 (the venue's menu) |

## 4. Queries this story runs, and the index each uses

| # | Query | Serves | Index / plan |
|---|---|---|---|
| Q1 | `SELECT id FROM meetup_people WHERE edit_token_hash = $1` | token → person (`Caller.PersonIDs`) on every guest request | `uq_meetup_people_edit_token_hash` |
| Q2 | `SELECT status, venue_id, account_id FROM meetups WHERE id = $1 FOR UPDATE` | the gate and the lock (O4) | PK |
| Q3 | `SELECT id, name, edit_token_hash, position FROM meetup_people WHERE meetup_id = $1 AND name_key = lower(btrim($2))` | resolve a name | `uq_meetup_people_meetup_id_name_key` |
| Q4 | `SELECT id, price, size_up FROM menu_items WHERE venue_id = $1 AND id = ANY($2)` | server-side pricing and the venue/size rules | `idx_menu_items_venue_id_position` (venue prefix, ≤ 100 rows) then PK |
| Q5 | `SELECT 1 FROM orders WHERE person_id = $1 LIMIT 1` | "has this person ordered" (`NAME_TAKEN` / `404`) | `idx_orders_person_id` |
| Q6 | `SELECT COALESCE(MAX(position), -1) + 1 FROM orders` | base position of the new rows | `idx_orders_position_id` (one backward index probe) |
| Q7 | `DELETE FROM orders WHERE person_id = $1` | replace / remove | `idx_orders_person_id` |
| Q8 | `INSERT … SELECT … FROM unnest(…) RETURNING …` | all lines of a send in one statement | none needed |
| Q9 | Guest read of own lines: the generic list of `data` (`orders` where `meetup_id = $1 AND person_id = ANY($2)`, `limit 100`) | `GET /v1/orders?meetup=` on page load and after each write | `idx_orders_person_id` |
| Q10 | Count of people before a new insert (`SELECT count(*) FROM meetup_people WHERE meetup_id = $1`), inside `ResolvePerson`, only when a new person would be made | the 60-person cap (responses E5) | `uq_meetup_people_meetup_id_name_key` prefix |

The number of statements per send is fixed (Q1–Q8 and Q10: at most ten round trips) whatever the number of lines or people; there is no per-line query. This is what keeps a 10-line send inside the 500 ms p95 budget at 10,000 stored orders (NFR Performance): every statement is a primary-key, unique-index or `person_id` probe.

## 5. Privacy and integrity notes

- `orders` rows carry no secret; the only personal data is the person's name (already public in `people`) and the free-text `note` (≤ 50). A guest-reachable body never contains another person's lines: the read rule is the single `data` predicate and this story adds **no second reader**.
- The raw edit token appears only in the body of the response that issued it. It, the guest's name and the notes never appear in a log line or an error `message`.
- Enforced by the database: reference integrity (`(person_id, meetup_id)`, `menu_item_id` `RESTRICT`), `size`, `sugar`, `ice`, `qty` ranges, `price` range, note length. Enforced by the application inside the locked transaction (cross-row or clock-dependent): the item is on the meetup's locked venue's menu, `L` only with `size_up > 0`, the status gate, identical-line merge, ≤ 20 lines per send, ≤ 60 people.
- The `menu_items` row an order points at is `RESTRICT`ed, so a menu item that was ordered can never vanish and the sent state can always print its name.

## 6. Migration plan

**No migration file is added by this story.**

| Direction | What | Safe on a populated table? |
|---|---|---|
| Forward | Nothing to apply. The code relies on tables and indexes that earlier migrations already create (`20260102000100_collections`; the responses story's `uq_meetup_people_edit_token_hash`) | n/a |
| Backward | Nothing to undo. Rolling the story back is a code deploy only; order rows written by it are ordinary `orders` rows, valid under the merged constraints | Yes — no schema change, no data change |

Prerequisites, in the order they must be merged: `data` (tables, seed, generic reads, shared limiter), `meetups` create/list and the responses story (edit token, `ResolvePerson`, name-checks), then this story. If `uq_meetup_people_edit_token_hash` is missing at run time, Q1 degrades to a scan; nothing breaks. `meetups.orders_locked_at` is **not** added here (O8). Tests that need a locked meetup set `meetups.status = 'orders-locked'` directly and must also hold `final_slot` and `venue_id` (the CHECK `ck_meetups_locked_has_time_venue`).

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-9, SC-39 (409 not yet / locked, nothing stored) | §2.1 steps 1–2, §2.2 step 3, §2.3, O4 |
| SC-17, SC-20 (server price, price change) | O1, O6, §2.1 step 3 and 6 |
| SC-18, SC-19, SC-28, SC-31, SC-33 (422s) | services file §2–§3 (validation), §2.1 step 3 |
| SC-26, SC-30, SC-32 (one request, person once, one add) | O3, §2.1 step 4 and 6, services file §3.1 |
| SC-27 (taken) | O2, O5, services file §3.4 |
| SC-35, SC-36, SC-37 (read back, atomic replace, ownership) | §2.2, Q9, O2 |
| SC-8 (only the venue's items) | the menu read is the public `menu_items?venue=` list (services file §3.6); the write refuses other venues' items (§2.1 step 3) |
| SC-1 … SC-7, SC-10 … SC-16, SC-21 … SC-25, SC-29, SC-34, SC-38, SC-40 | frontend only over the reads of services file §3.5–§3.7 |
