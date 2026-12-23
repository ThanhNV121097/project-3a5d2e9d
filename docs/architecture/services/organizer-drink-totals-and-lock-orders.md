# Service contract extension — Organizer drink totals and Lock orders (module `orders`)

Story: `docs/orders/stories/organizer-drink-totals-and-lock-orders.md` · Requirements: ORD-005, ORD-006 · Tables: `docs/architecture/erd/organizer-drink-totals-and-lock-orders.md`

This file **extends** `docs/architecture/services.md` §3.6, which already fixes `GET /v1/meetups/{id}/order-totals` and `POST /v1/meetups/{id}/lock-orders` with their bodies and status codes. Both are built as written. This file **adds two keys** to the totals body (S2), **closes** what the merged text leaves open (the order of checks, the lock's empty body, sort order, the `403` rule, every error code), and lists the frontend changes the swap needs. It adds no route and no error code, and it does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5), credentials (§2.2) or the guest order routes of `drink-orders-with-size-sugar-ice-and-lock-orders-o.md`. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | **Mock vs. contract.** The page reads the generic `orders`, `menu_items` and `meetups` lists, groups and sums in the browser, and locks by writing the whole meetup (ERD L1, L2) | The page calls the two merged routes and nothing else for this screen. **No response shape is changed to suit the mock**; the frontend changes are the list in §5 | Reshaping the API to the mock: needs the generic `PUT /v1/meetups/{id}` opened to organizers, and a client that sums money |
| S2 | **The totals body has no title or status**, but the page needs the meetup title (`h1`), the status (three panel states, the locked banner) and a 404 state, and the merged text would make it read a second record (`GET /v1/my-meetups/{id}`, owned by the survey-results story, which may not be merged when this page is swapped) | **Two keys are added to the top level of the totals body: `title` and `status`**, read from the same snapshot as the figures. Everything else is the merged body, untouched. One request therefore draws the whole page, and the status the banner shows can never disagree with the cups beside it | Reading `GET /v1/my-meetups/{id}` as well: a second request, a build-order dependency on another story's client, and a window in which the two answers disagree (an order arrives between them) |
| S3 | **Credentials.** Merged §3.6 answers `401` with no session and `403` for "an edit token without a session"; the survey-results story chose `401` for the same case on its routes | **Merged §3.6 stands for this module's two routes** (it is the text billing's routes share): no organizer or admin session and no `X-Edit-Token` → `401 UNAUTHENTICATED`; no session **and** an `X-Edit-Token` present → `403 PERMISSION_DENIED`. A token **with** a session is ignored. The page never sends a token, so the screens only ever see `401` | Switching to `401` for both: contradicts the merged text and billing's identical rule for a status the UI never produces |
| S4 | **Admin** | An admin session is accepted on both routes and is not filtered by ownership (merged §2.2). The admin cookie alone is enough (unlike `/v1/my-meetups`, which is the organizer's) | Organizer only: the admin overview already links to meetups and would get a `401` on its own data |
| S5 | **Order of checks** (merged lists errors, not which wins) | `credential (401/403) → Content-Type and body (400, lock only) → meetup by id and ownership (404) → state (409) → work`. A request that is both unknown-meetup and malformed is `404` for the lock only if the body is well-formed; a malformed body is `400` first, **before** the meetup is read, because it says nothing about any meetup | `404` before `400`: a client could not tell a bad body from a missing meetup |
| S6 | **The lock's empty body.** Merged text says both "no body" and "`{}` required" | The client sends `{}` with `Content-Type: application/json`. The server accepts **`{}` or an empty body** (both mean "no fields"); any field → `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD`); a body that is not a JSON object → `400`. A wrong or missing `Content-Type` with a non-empty body → `400`; with an empty body it is ignored (a `curl -X POST` works) | Requiring exactly `{}`: a harmless empty request is refused for no gain |
| S7 | **Repeat lock** | `200` with **Meetup — full** unchanged (`orders-locked`, `settled`). It is not `409 ALREADY_LOCKED` (that code belongs to the time-and-venue lock, where the repeat is an error): ORD-006 AC-12 and SC-24 require success. A repeat may only backfill `orders_locked_at` (ERD L6) | `409 ALREADY_LOCKED`: contradicts AC-12; a retry after a lost `200` would show an error for a lock that worked |
| S8 | **What "every order write is `409`" covers** | It is the orders package's one `gate(status)` (guest-orders S2, S7), used by `POST /v1/orders` (cart), `PUT` and `DELETE /v1/meetups/{id}/orders/{name}`, **for every caller: guest, the organizer and the admin**. Not covered, deliberately: the admin's flat single-line `POST /v1/orders` and the generic `PUT`/`DELETE` of `data`, which are the admin's baseline writers (merged §3.6 "not the admin's generic routes"). This story adds tests that run each covered route after the lock | Gating the admin's generic routes: breaks the management list's correction of a wrong line |
| S9 | **Sorting.** The mock sorts with the browser's `localeCompare` and the PR re-sorts by drink name | The **server** sorts and the browser renders in the order received (ERD L7): people by `chot_unaccent(name_key)` then `name_key`; drinks by cups descending, then `item_name` (folded the same way), then `item`, `size`, `sugar`, `ice`. `by_drink[].for` is each name once, in the people order above | Sorting in both places: two orders that differ on accents |
| S10 | **Page cache** | Both routes: `Cache-Control: no-store`, `Vary: Cookie`, `X-Request-Id`. The totals are fetched on every mount of the page and again after a lock; there is no module-level cache (a guest order is counted after the organizer reloads, SC-9) | Caching in the client: SC-9 would show stale figures |

## 2. Shapes

**Totals body** — the merged body plus `title` and `status` (S2). Example for SC-1 (Lan 2 cups at 35.000 ₫, Khanh 1 cup at 45.000 ₫, Mai on the meetup with no order):

```json
{
  "title": "Saturday catch-up",
  "status": "scheduled",
  "cups": 3,
  "total": 115000,
  "by_person": [
    { "name": "Khanh", "total": 45000,
      "lines": [ { "item": "ca-phe-sua", "item_name": "Cà phê sữa", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1, "price": 45000, "line_total": 45000 } ] },
    { "name": "Lan", "total": 70000,
      "lines": [ { "item": "tra-dao", "item_name": "Trà đào", "size": "M", "sugar": 30, "ice": "less", "note": "no jelly", "qty": 2, "price": 35000, "line_total": 70000 } ] }
  ],
  "waiting_for": ["Mai"],
  "by_drink": [
    { "item": "tra-dao", "item_name": "Trà đào", "size": "M", "sugar": 30, "ice": "less", "cups": 2, "for": ["Lan"], "amount": 70000 },
    { "item": "ca-phe-sua", "item_name": "Cà phê sữa", "size": "M", "sugar": 50, "ice": "regular", "cups": 1, "for": ["Khanh"], "amount": 45000 }
  ]
}
```

| Field | Type | Meaning |
|---|---|---|
| `title`, `status` | string | The meetup's title and status (`polling` \| `scheduled` \| `orders-locked` \| `settled`), as stored |
| `cups`, `total` | integer | Σ `qty`; Σ stored `price × qty` in whole VND. `0` and `0` with no order |
| `by_person[]` | list | One entry per person with at least one line, sorted (S9). `name` as stored (first spelling typed); `total` = Σ `line_total`; `lines` in the order they were sent (`position, id`), **one entry per stored line** (the orders story already merged identical lines of one send) |
| `by_person[].lines[]` | object | `item` (menu item id), `item_name`, `size` (`M`\|`L`), `sugar` (0, 30, 50, 70, 100), `ice` (`none`\|`less`\|`regular`\|`hot`), `note` (≤ 50, may be `""`), `qty` (1–20), `price` (VND **per cup as stored when sent**, `size_up` included), `line_total` (= `price × qty`). No `id`: the page keys a line by its place in the person's list |
| `waiting_for[]` | list of string | People on the meetup with no line, in `people` order (the organizer's own row first when they have not ordered). Empty when everyone has ordered |
| `by_drink[]` | list | One entry per identical cup — same `item`, `size`, `sugar`, `ice`; **the note is not part of the key** (a note-only difference is the same cup at the counter) — sorted (S9). `cups` = Σ `qty`; `for` = each person once (a person with two such lines counts both in `cups`, appears once); `amount` = Σ `price × qty` of the group's lines (a group whose lines were sent at different prices is summed at each line's own price) |

Invariants the tests assert: `cups` = Σ `by_person[].lines[].qty` = Σ `by_drink[].cups`; `total` = Σ `by_person[].total` = Σ `by_drink[].amount`; every name in `for` is the `name` of a `by_person` entry; a person is in `by_person` **or** `waiting_for`, never both.

**Meetup — full** (the lock's answer): as merged §3.0, `status: "orders-locked"`; `orders_locked_at` is **not** a field of the shape (the merged lock text's "and `orders_locked_at` set" refers to the database column; the page and tests read `status`).

## 3. Endpoints

Universal: `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint. Not repeated per route. Both routes require an organizer or admin session (S3).

### 3.1 `GET /v1/meetups/{id}/order-totals` — the organizer's totals

**Purpose** — the cups and money of a meetup, by person and by drink, and who has not ordered. **Traces to** — ORD-005 (SC-1…SC-12, SC-27). **Auth** — organizer of `{id}`, or admin (S3, S4). No body; no query parameter is defined (any → `422 UNKNOWN_PARAMETER`).

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `id` | path | string | yes | a meetup id |

**Success** — `200`, the body of §2. Read-only; allowed for a meetup in **any** status, including `polling` (all zero, `waiting_for` = everyone) and `settled` (the page shows the locked banner and the figures).

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no, unknown, expired or signed-out session and no edit token (SC-10: the page then redirects to `/sign-in?next=…`) |
| `PERMISSION_DENIED` | 403 | — | no session and an `X-Edit-Token` header (S3) |
| `NOT_FOUND` | 404 | — | unknown id; another organizer's meetup; a meetup with no account (a sample). One answer, nothing tells them apart (SC-8) |
| `VALIDATION_FAILED` | 422 | `UNKNOWN_PARAMETER` | an undefined query parameter |
| `INTERNAL` | 500 | — | a query failed |

### 3.2 `POST /v1/meetups/{id}/lock-orders` — "Lock orders"

**Purpose** — fix the orders: `scheduled` → `orders-locked`. **Traces to** — ORD-006 (SC-13…SC-26). **Auth** — organizer of `{id}`, or admin (S3, S4). **Request** — `{}` or an empty body (S6).

**Success** — `200`, **Meetup — full** with `status: "orders-locked"` (just locked, or already `orders-locked` / `settled`: S7). `Cache-Control: no-store`.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no organizer or admin session and no token |
| `PERMISSION_DENIED` | 403 | — | no session and an `X-Edit-Token` header |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` where applicable | not JSON, a JSON value that is not an object, any field, a non-empty body with the wrong `Content-Type` (S6) |
| `NOT_FOUND` | 404 | — | unknown id or another organizer's; **the status is unchanged** (SC-22) |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` | the status is `polling` (SC-23); unchanged |
| `INTERNAL` | 500 | — | a query or the `AfterLock` hook failed; the whole transaction is rolled back, the status is unchanged (SC-25: the page shows no banner and the failure message) |

Concurrency (ERD L3): the transaction takes the meetup row `FOR UPDATE`. Of an order write and a lock racing, whichever holds the row first completes; a write after the lock answers `409 ORDERS_LOCKED`. Two simultaneous locks both answer `200`: the second finds `orders-locked` and writes nothing.

### 3.3 The `ORDERS_LOCKED` answer on the order writes (S8)

Defined by the guest-orders story and **tested here** for every caller:

| Route | Caller | After the lock |
|---|---|---|
| `POST /v1/orders` (cart) | a guest with a new name (SC-19) | `409 CONFLICT`, `details[0].code = ORDERS_LOCKED`, `message` "Orders are locked. Guests can no longer change their drinks."; nothing stored |
| `PUT /v1/meetups/{id}/orders/{name}` | the guest holding the token (SC-20) | `409 ORDERS_LOCKED`; the lines are unchanged |
| `DELETE /v1/meetups/{id}/orders/{name}` | the guest holding the token (SC-20) | `409 ORDERS_LOCKED`; the lines are unchanged |
| `POST /v1/orders` (cart) | the signed-in organizer, ordering through the invite link (SC-21) | `409 ORDERS_LOCKED` |

A valid body is sent in each test: a body that is itself invalid is `422` first (the no-database stage of guest-orders S2), which would hide the `409`.

## 4. Package seams (`internal/orders`)

```go
// Deps gains one optional hook. Everything else is the guest-orders story's Deps.
type Deps struct {
    // …Pool, Admin, Sessions, Adds as in the guest-orders story…
    // AfterLock runs inside the lock's transaction once it has moved scheduled -> orders-locked.
    // server wires billing.Refresh here when billing is merged; nil before that.
    AfterLock func(ctx context.Context, tx pgx.Tx, meetupID string, now time.Time) error
}

// Register (already mounts PUT and DELETE /v1/meetups/{id}/orders/{name}) adds two routes:
//   GET  /v1/meetups/{id}/order-totals
//   POST /v1/meetups/{id}/lock-orders
// Both have more segments than data's /v1/{collection}/{id}, so ServeMux selects them. Nothing is mounted under /api.
func Register(mux *http.ServeMux, d Deps)
```

- **Files:** `totals.go` (read, grouping, sort), `lock.go` (transition), and their tests. No change to the guest routes' files.
- **Credentials:** one helper `organizerOrAdmin(r)` returning `Caller{Admin bool; AccountID string}` or the S3 error; the two handlers call it, and `ownedMeetup(ctx, q, caller, id)` is the only place that decides ownership (`ErrNotFound` for a missing row and another account's alike). It is the same rule as the `meetups` package's helper of the same name; if that one is exported by the time the BE is written, call it rather than copy it.
- **Status gate** is the existing `gate(status)`; this story adds no second status check on the order routes. The lock uses the `canMove` table of merged §3.0 for `scheduled → orders-locked` and writes the status in its own guarded `UPDATE` (ERD §2.1 step 3) because it also sets `orders_locked_at`, which a status-only `SetStatus` cannot.
- **Serialisers:** Meetup — full by the exported one of `internal/data`; the totals body by one struct in `totals.go` (the key set exists once). Money is `int64`.
- **Clock:** `bizclock.Now()`; no `now()` in SQL.
- **Errors:** `apikit.E(...)` and `apikit.Fail` only; no new code, no new `CONFLICT` detail (`NOT_LOCKED_YET` and `ORDERS_LOCKED` exist).
- **Logging:** the request id, the meetup id and the outcome; never a name, a note, an amount list or a body.

## 5. What changes in the frontend

The swap is one new client file plus edits to `Orders.tsx` and `OrderSheet.tsx`. Routes, content keys (including the `pages.orders.lock.failed` key PR #39 added), `lib/drinks.ts` and `RequireSignIn` are unchanged. Every difference from the approved UI is listed.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/organizer-drink-totals-and-lock-orders.ts` (the story's own; same basename as the story slug). Exports `useOrderTotals(id)` returning `{ totals?: OrderTotals, loading: boolean, reload(): void }` and `lockOrders(id): Promise<Meetup>`; plus the types `OrderTotals`, `PersonTotals`, `DrinkTotals` mirroring §2. `useOrderTotals` calls `GET {VITE_API_URL ?? "/api"}/v1/meetups/{id}/order-totals` with `credentials: "include"` on mount and on `reload`, aborts on unmount, **no module-level cache** (S10). `loading` is true until the first answer; `totals` is `undefined` after a `404` (the existing "We could not find this meetup" state). A `401` calls `sessionLost()` so `RequireSignIn` redirects to `/sign-in?next=/meetups/<id>/orders` (SC-10) | the story's single swap point; S1, S2 |
| F2 | `lockOrders` sends `POST …/lock-orders` with `Content-Type: application/json`, body `{}`, same-origin cookies, **no retry**. On `2xx` it returns the Meetup — full. Any non-`2xx` or a rejected `fetch` **rejects**; a `409` also triggers a reload of the totals so a `polling` or already-changed status is drawn; a `401` calls `sessionLost()`. It does not write the data layer's `meetups` record: the page draws from the totals' `status` | SC-17, SC-23, SC-25 |
| F3 | `Orders.tsx`: `useRecord("meetups")`, the two `useCollection` reads and `saveRecord` go; the page reads `const { totals, loading, reload } = useOrderTotals(id)`. Title, `locked`/`open`, figures (`cups`, `total`) and `waiting` (`waiting_for`) come from `totals`. The PR's loading guard (`!totals && loading` → busy section) and the 404 state stay. `lock()` becomes `await lockOrders(id)` → `reload()` → `setAsking(false)`; a rejection keeps the question open and sets `failed` exactly as PR #39 already does (the code there only swaps what is awaited). The `ordersLocked` helper of `lib/drinks.ts` still decides the banner from `totals.status`; `m.id` in the two links becomes the route's `id` | S1, S2, SC-25 |
| F4 | `OrderSheet.tsx` props change from `{orders, items, view, waiting}` to `{totals, view}`. **By person** maps `totals.by_person` (initial, `name`, `total`, each line's `qty`, `item_name`, `line_total`, and `useChoiceText()` on `{size, sugar, ice, note}`), then `waiting_for`. **By drink** maps `totals.by_drink` in the order received (`cups`, `item_name` with the choices text of `{size, sugar, ice, note: ""}`, `for.join(", ")`, `amount`); row key `item|size|sugar|ice`; line key = index in the person's list. The `items` lookup, the imports of `totalsByPerson`/`totalsByItem` and the sort/dedup PR #39 added to this file are **deleted** (S9). Markup, tokens, the `min-w-[560px]` table inside `overflow-x-auto` and the `1 ×` rule are unchanged | S9, SC-3…SC-7, SC-27 |
| F5 | `lib/drinks.ts` (`totalsByPerson`, `totalsByItem`, `cupsOf`, `totalOf`) and its tests stay: other stories still use them. Nothing new is added to `content.json` | stories stay independent |
| F6 | Demo/Studio: when `useDemo()` is true (never set on the deployed site) `useOrderTotals` builds the same `OrderTotals` from the sample collections with the helpers above, and `lockOrders` writes the in-memory record as the mock does; the same path the other stories keep. Dead on the deployed site | the Studio and the walk draw the page without a session |
| F7 | Tests: `src/test/organizer-drink-totals-and-lock-orders.test.ts` for the client with `fetch` stubbed — the body mapping, a `404` giving `totals: undefined`, a `401` calling `sessionLost`, `lockOrders` body `{}` and "no retry", a `409` reloading, a `500` rejecting. The by-person and by-drink rules live on the backend (§6) | the rules moved |

## 6. Test obligations (backend)

Run against a real Postgres (`TEST_DATABASE_URL`), not a fake pool, through the real `server.Handler`, with the organizer and admin credentials as fakes of the `Deps` interfaces until the real adapters are wired. A locked-state fixture sets `status = 'orders-locked'` on a meetup that already holds `final_slot` and `venue_id` (`ck_meetups_locked_has_time_venue`).

1. **Totals** (SC-1, SC-4, SC-5, SC-6, SC-7, SC-11, SC-12): the vector of §2 gives the exact body; two people with one identical drink give one `by_drink` row with `cups 2` and `for` naming both; a person with two identical lines differing only by note counts both cups and appears once; ties sort by `item_name`; accents sort as their base letter (`Ân` between `An` and `Bình`); a person with no line is in `waiting_for` and not in `by_person`; a meetup with no order is `cups 0`, `total 0`, empty lists, `waiting_for` = everyone. The invariants of §2 hold on a random 60-person, 1 200-line fixture.
2. **Stored prices** (SC-12): after `UPDATE menu_items SET price = price + 5000` the totals do not move.
3. **Fresh read** (SC-9): a guest `POST /v1/orders` then the totals include it, with no cache between.
4. **Not found and credentials** (SC-8, SC-10, SC-22): another organizer's id, an unknown id and a sample meetup are `404` for both routes; no cookie is `401`; a token with no cookie is `403`; a cookie with a token is served; an admin cookie alone is served; an unknown query parameter is `422 UNKNOWN_PARAMETER`; the headers `Cache-Control: no-store` and `Vary: Cookie` are present.
5. **Lock** (SC-14, SC-17, SC-23, SC-24): `scheduled` → `200`, `status` `orders-locked`, `orders_locked_at` set, `updated_at` moved; a second call → `200`, nothing else changed; `polling` → `409 NOT_LOCKED_YET` and the row untouched; `settled` → `200` unchanged; an admin-set `orders-locked` row with a `NULL` moment gets it filled and its `updated_at` kept (L6); a body `{"status":"x"}` → `400 UNKNOWN_FIELD`; an empty body → `200`.
6. **Atomicity** (SC-25): with `AfterLock` returning an error the answer is `500`, the status is still `scheduled` and `orders_locked_at` is `NULL`; with the hook `nil` the lock works.
7. **Every write after the lock** (SC-19, SC-20, SC-21): the four rows of §3.3 answer `409 ORDERS_LOCKED` with the lines of the person unchanged (read back by id), and the admin's flat single-line `POST` is still allowed (S8).
8. **Race** (ORD-006 pt 3): a goroutine sending a cart and one locking, repeated 50 times with a barrier — in every round either the order is in the totals and the cart answered `201`, or it answered `409` and is absent; no round has a `201` missing from the totals read after the lock.
9. **Migration** (ERD §6): applied on a database where billing's migration already ran and on one where it did not, in both orders, gives one `orders_locked_at` column; the `.down.sql` leaves it in place; the backfill fills only `orders-locked` and `settled` rows.

## 7. Traceability

| Story criterion | Where |
|---|---|
| SC-1…SC-7, SC-11, SC-12, SC-27 | §2, §3.1, F3–F4, tests 1–2 |
| SC-8, SC-10, SC-22 | §3.1, §3.2, S3, test 4 |
| SC-9 | S10, F1, test 3 |
| SC-13…SC-18, SC-26 | page states from `status` (F3); no unlock route exists |
| SC-19…SC-21 | §3.3, S8, test 7 |
| SC-23, SC-24 | §3.2, S7, test 5 |
| SC-25 | §3.2 `INTERNAL`, F2–F3, test 6 |
