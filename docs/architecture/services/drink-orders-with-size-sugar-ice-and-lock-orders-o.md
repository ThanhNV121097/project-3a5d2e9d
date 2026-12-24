# Service contract extension — Drink orders with size, sugar, ice and Lock orders: orders (guest side, module `orders`)

Story: `docs/orders/stories/drink-orders-with-size-sugar-ice-and-lock-orders-o.md` · Requirements: ORD-001, ORD-002, ORD-003, ORD-004, DATA-005 · Tables: `docs/architecture/erd/drink-orders-with-size-sugar-ice-and-lock-orders-o.md`

This file **extends** `docs/architecture/services.md` §3.6, which already fixes the guest order routes (`POST /v1/orders`, `PUT /v1/meetups/{id}/orders/{name}`) and their line rules. It **adds one route** (`DELETE /v1/meetups/{id}/orders/{name}`, §3.3), **narrows** the order of checks the merged text leaves open, and **amends one merged rule** (`name-checks`, §3.4). It does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5), credentials (§2.2), the generic collection routes or the public adds baseline (`site-data-from-the-database.md` §4.8), nor the guest routes of the responses story (`invite-page-survey-answers-rsvp-add-to-calendar-re.md`). Out of this file, deliberately: `GET …/order-totals` and `POST …/lock-orders` (ORD-005, ORD-006: the organizer lock story). Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | **Mock vs. contract.** PR #34's `OrderPanel` reads all orders of the meetup, sends `price`, issues N writes and writes the meetup | All three go (ERD O1–O3). The panel calls the story's own client (§5) which sends one request per send. The merged shapes win everywhere: no response shape is changed to suit the mock; the **frontend changes** are the list in §5 | Reshaping the API to the mock: needs generic write access for guests |
| S2 | **Where in the order of checks does the menu-dependent 422 sit?** Merged §3.6 says "422 → 409 `NOT_LOCKED_YET`/`ORDERS_LOCKED` → 409 `NAME_TAKEN`". A `422` on `lines[i].item` or `lines[i].size` cannot be decided without the meetup's venue, which exists only after the meetup is read | Two families of 422. **No-database 422s** (shape, closed sets, lengths, counts, merged `qty`) come first, before the limiter. **Menu-dependent 422s** (`lines[i].item`, `lines[i].size`, `meetup`, `person` past 60 people) come **after** the state gate and before `NAME_TAKEN`. Order inside the transaction: meetup → state `409` → menu `422` → person → `NAME_TAKEN`. So SC-9 holds (a `polling` meetup has no venue: every item would be "unknown"; the guest is told `NOT_LOCKED_YET`, not a misleading 422) and a guest composing while the organizer locks gets `ORDERS_LOCKED` | Menu 422 before the state: a locked or not-yet meetup answers a confusing `UNKNOWN_REFERENCE` |
| S3 | **Limiter position** (G8 of the responses story prefers "limiter last"; `data` S6 fixes "limiter before the transaction" for public adds) | **`data` S6 stands for `POST /v1/orders`:** (A) no-database checks → (B) `Adds.Allow` → (C) transaction. A request refused in (C) (`ORDERS_LOCKED`, `NOT_LOCKED_YET`, `NAME_TAKEN`, an unknown meetup, a menu 422) **has used one add**; a request refused in (A) (`person` 31 chars, `qty` 21, 21 lines, bad `sugar`) has not (SC-33). `PUT` and `DELETE` are not adds and never touch the limiter (SC-37). The `GET` of own lines and `name-checks` are not limited | Limiter last: one extra read of `meetups` before every refusal and an attacker probing ids for free |
| S4 | **`edit_token` in the 201** — merged §3.6 says "only when this call created the person"; the responses story (G7) says "whenever this call issued a token (a new person, or the organizer's own row that had none)" | **G7 wins** (it is the later, wider statement and the organizer must be able to order as a guest on the same footing as in the survey). The key is present only in the body of the call that issued the token, never on a read, never on a `PUT` | Two rules for the same key |
| S5 | **404 vs 403 on a replacement** — merged §3.6 lists "`NOT_FOUND`: the name is not on the meetup **or has no lines yet**" | 404 for "no lines yet" is given **only to the owner of the name**. A caller who does not own a name that is on the meetup gets `403` whether or not the person has lines (ERD §2.2). Otherwise the split would answer "who has ordered?" to anyone holding the invite code | Merged order: leaks order status of every name |
| S6 | **Removing lines.** The brief and SRS open question 2 say the server lets the token holder delete their own lines until the lock; the merged contract has no such route and the generic `DELETE /v1/orders/{id}` is admin-only (`401`, ORD-004 pt 3) | Add **`DELETE /v1/meetups/{id}/orders/{name}`** (§3.3), no body, no screen, same credential rule and state gates as the `PUT`. A guest who wants "fewer lines" still sends the `PUT` | Not adding it: SC-39's "remove" is untestable on its own and the stated rule is false |
| S7 | **Admin on these routes.** Merged text: the admin's `POST` is "without the limit and without a token issued"; the lock "refuses every write… not the admin's generic routes" | On `POST /v1/orders` with the cart body, `PUT` and `DELETE`: the **status gates bind every caller, the admin included**; the admin skips only the limiter and is never issued a token (the person is created with `edit_token_hash NULL`, ERD §2.4). The admin's flat single-line `POST` and the generic `PUT`/`DELETE` of `data` are untouched (baseline writer: no gates). Tests for the admin are one `POST` (no limit, no token) and one refused `PUT` after the lock | Admin bypass on the guest routes: the one caller who is allowed to bypass already has the generic routes |
| S8 | **Name check for the organizer.** Merged `name-checks` answers `YOURS` only when the token owns the name, so the organizer, opening the guest page signed in, types their own name, gets `TAKEN`, and the design disables Send. The server would have accepted the order (credential rule, organizer's tokenless row) | **Amend merged §3.5 `name-checks` (additive):** `name_state` is also `YOURS` when the request carries the organizer's session and the name is the organizer's own row of this meetup **and that row has no token yet**. Everything else is unchanged. The change is one branch in the `meetups` package, made by this story's BE (the function already holds the caller) and tested here (§6, test 13). The responses story's survey page benefits too | Leaving it: the organizer can never order through the invite link, contradicting SRS §2 |
| S9 | **Own-lines read page size.** `GET /v1/orders` defaults to `limit` 12; a person may hold 20 lines | The client **always sends `limit=100`** (the clamp of §2.4) on this read, so one page holds every line (≤ 20). No new route, no change to `data` | A bounded non-paged list endpoint: a second read path next to the generic one |
| S10 | **A menu of one venue** is read with the public `GET /v1/menu_items?venue={id}` (already in `data`), `limit` ≤ 100 | Unchanged. A venue's menu of up to 100 items fits one page; the UI's `pageSize: 60` becomes `100` only if a venue exceeds 60 (today the largest has 6–8). Not a new route | `GET /v1/meetups/{id}/menu`: a duplicate of a public list |

## 2. Shapes and cross-cutting rules for the guest order routes

**Order line** (merged §3.0, restated because the page renders exactly this):

```json
{
  "id": "9c1f…",
  "meetup": "6f1c…",
  "person": "Khanh",
  "item": "ca-phe-sua",
  "size": "L",
  "sugar": 30,
  "ice": "less",
  "note": "extra shot",
  "qty": 2,
  "price": 45000,
  "updated_at": "2026-12-23T10:19:32+07:00"
}
```

`price` is VND **per cup** (an integer, `size_up` included for `L`); the page shows `price × qty`. `person` is the name as stored (the first spelling typed, case and inner spaces kept). `source`, `_source`, `person_id` and `edit_token_hash` never appear. Lines come back in the order they were sent.

**Request line** (the same four rules on `POST` and `PUT`):

| Field | Type | Required | Rule (detail code) |
|---|---|---|---|
| `item` | string | yes | `REQUIRED` when blank. Must be an item of **the meetup's locked venue** (`UNKNOWN_REFERENCE`, menu-dependent) |
| `size` | string | yes | `M` or `L` (`NOT_ALLOWED`); `L` only when the item's `size_up > 0` (`NOT_ALLOWED`, menu-dependent) |
| `sugar` | integer | yes | one of 0, 30, 50, 70, 100 (`NOT_ALLOWED`) |
| `ice` | string | yes | `none`, `less`, `regular`, `hot` (`NOT_ALLOWED`) |
| `note` | string | no (`""`) | trimmed, ≤ 50 characters (`TOO_LONG` at 51); a control character is `INVALID_FORMAT` |
| `qty` | integer | yes | 1–20 (`OUT_OF_RANGE`) |

`details[].field` is `lines[i].<name>` (`lines[2].qty`), `person`, `lines` or `meetup`. **All problems of one request are returned together** within the stage that found them (no-database stage, then menu-dependent stage). A wrong JSON type (`"qty": "2"`, `"sugar": 45.5`) is `400 MALFORMED_REQUEST`.

**Cart rules.** `lines` is required: missing or `[]` → `422 REQUIRED` on `lines`; more than 20 **as sent** → `422 TOO_MANY` on `lines`, refused in the no-database stage with nothing stored and no add used (SC-33). Lines with the same `item`, `size`, `sugar`, `ice` and trimmed `note` are **merged** into one stored line by summing `qty`; a merged `qty` over 20 → `422 OUT_OF_RANGE` on the later line's `qty` (SC-31 for a single line of 21 is the same code). Cart order is kept for the first occurrence of each merged line.

**`person`** — trimmed, 1–30 characters (`REQUIRED` when blank, `TOO_LONG` at 31 — SC-28, `INVALID_FORMAT` for a control character); compared by `name_key`. In the `PUT`/`DELETE` path it is the `{name}` (URL-encoded; a `/` arrives as `%2F`; the handler never splits the raw path); over 30 → `422 TOO_LONG` on `name`.

**Prices.** `price`, `id`, `source`, `_source`, `created_at`, `updated_at` sent at the top level or inside a line of a `POST` are **accepted and ignored** (merged §2.5 second exception; SC-17). Any other undefined field, and **any** undefined field on `PUT`/`DELETE`, is `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD`). `DELETE` takes no body.

**Strictness and limits.** Body ≤ 64 KiB; `Content-Type: application/json` required on `POST` and `PUT`. Every response of these routes carries `Cache-Control: no-store` and `X-Request-Id`. The limiter is the one shared `Deps.Adds` (`ratelimit.New(20, time.Hour)`, key `ratelimit.ClientIP(r)`) used by `data` and `meetups`; the 429 is written with `apikit.Write(w, r, apikit.E(429, apikit.CodeRateLimited, "Too many requests. Try again later."))` plus `Retry-After`, never `ratelimit.Refuse` (no `request_id` in its body). Logging: never the token, a name, a note or a request body.

**Credential rule** — merged §3.5, applied by `meetups.ResolvePerson` (ERD §2.4): allowed when `sha256(X-Edit-Token)` equals the person's stored hash (constant-time), or the caller is the admin, or the caller is the meetup's organizer and the person is the organizer's own row **while it has no token yet**. Anything else is `403 PERMISSION_DENIED`, nothing written; a guest never gets `401`. The generic `PUT`/`DELETE` of `orders` answer a guest `401` (SC-37 refusals, §3.7).

## 3. Endpoints

Universal: `500 INTERNAL`, `503 UNAVAILABLE`; `400 MALFORMED_REQUEST` on every route with a body (not JSON, wrong `Content-Type`, over 64 KiB, a field of the wrong JSON type, an undefined field with `UNKNOWN_FIELD`). Not repeated per route.

### 3.1 `POST /v1/orders` — a guest sends their order (cart form)

**Purpose** — store every line of a cart under a name, all or none. **Traces to** — ORD-002 pt 5, ORD-003 pt 6, ORD-004 (Not yet / Locked), DATA-005 pt 1–2. **Auth** — none; an organizer session is a visitor for the limiter and may own the organizer's own tokenless row (ERD §2.4); an admin session skips the limiter and is never issued a token (S7). **Not idempotent**: a retry after a lost `201` is `409 NAME_TAKEN` (the person now has lines), and the token that `201` carried is lost, so the guest uses another name or the organizer reads it (the same accepted limit as the survey, responses G12).

Request body:

```json
{ "meetup": "6f1c…", "person": "Khanh",
  "lines": [ { "item": "ca-phe-sua", "size": "L", "sugar": 30, "ice": "less", "note": "", "qty": 2 } ] }
```

`meetup` is required (`REQUIRED` / `UNKNOWN_REFERENCE`). The flat single-line body of the admin's generic form (no `lines`) from a visitor is `422 REQUIRED` on `lines` (merged §3.6, `data` §4.8). Optional header `X-Edit-Token`: the token of a person who already exists under that name **without lines** (a guest who answered the survey first, or the organizer who holds one). Then no new token is issued.

Order of work: (1) `Content-Type`, strict decode → `400`; (2) no-database rules of §2 (all collected) → `422`; (3) **limiter** (skipped for the admin) → `429`; (4) the transaction of ERD §2.1: meetup `422` → state `409` → menu `422` → person (`TOO_MANY` `422` / `NAME_TAKEN` `409`) → has-lines `409` → insert.

**Success** — `201`, body `{"items": [Order line…], "edit_token": "…"}`; `edit_token` (43 base64url characters) appears only when this call issued a token (S4). The name is added to the meetup's `people` in the same transaction if absent; present once afterwards (SC-30).

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `VALIDATION_FAILED` | 422 | `person` `REQUIRED` / `TOO_LONG` / `INVALID_FORMAT` / `TOO_MANY` (past 60 people); `lines` `REQUIRED` / `TOO_MANY`; `lines[i].item` `REQUIRED` / `UNKNOWN_REFERENCE`; `lines[i].size`, `.sugar`, `.ice` `NOT_ALLOWED`; `lines[i].note` `TOO_LONG` / `INVALID_FORMAT`; `lines[i].qty` `OUT_OF_RANGE`; `meetup` `REQUIRED` / `UNKNOWN_REFERENCE` | the rules of §2; nothing stored |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` | meetup status `polling` (no venue): SC-9 |
| `CONFLICT` | 409 | `ORDERS_LOCKED` | status `orders-locked` or `settled`: SC-39 |
| `CONFLICT` | 409 | `NAME_TAKEN` | the name is on the meetup and the caller does not own it; or the caller owns it and the person already has lines (use the `PUT`); two devices claiming one free name at once: the second (the unique index is the arbiter, ERD §2.4) |
| `RATE_LIMITED` | 429 | — | the 21st add request in an hour from the address (the whole cart counts as one); `Retry-After` |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` | an undefined field |

Nothing is stored on any non-2xx.

### 3.2 `PUT /v1/meetups/{id}/orders/{name}` — a guest replaces their own order

**Purpose** — replace every earlier line of one person in one step. **Traces to** — ORD-004 pt 2–3. **Auth** — the credential rule (§2). **Not an add**: no limiter (SC-37). Idempotent (same body, same lines; ids and `updated_at` move).

`{id}` a meetup id; `{name}` the person's name. Request `{"lines": [ line… ]}`, 1–20, the line rules and cart merge of §2 (an order can never be sent empty: `[]` is `422 REQUIRED` on `lines`). No other field is allowed (`UNKNOWN_FIELD`).

Order of work: `400` → no-database `422` of §2 → transaction of ERD §2.2: meetup `404` → person `404` → credential `403` → state `409` → has-lines `404` → menu `422` → replace.

**Success** — `200`, `{"items": [Order line…]}`, in cart order. Old lines deleted and new ones inserted in one transaction, priced from the menu at that moment (ERD O6). No `edit_token`.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `NOT_FOUND` | 404 | — | unknown meetup; the name is not on it; the caller owns the name and it has no lines yet (the first send is the `POST`) |
| `PERMISSION_DENIED` | 403 | — | no token, wrong token, malformed token, or the organizer's session on a guest's name (S5: even when the person has no lines); lines unchanged (SC-37) |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` / `ORDERS_LOCKED` | status `polling` / `orders-locked` or `settled`; lines unchanged (SC-39) |
| `VALIDATION_FAILED` | 422 | as §3.1 minus `meetup` and `person` (the name is the path's) | nothing replaced, the old lines are all still present (SC-36) |

### 3.3 `DELETE /v1/meetups/{id}/orders/{name}` — remove one's own order

**Purpose** — delete every line of one person until the lock (S6). **Traces to** — ORD-004 pt 3, SRS open question 2. **Auth** — the credential rule. **Not an add.** No body (a body is `400`). Idempotent.

**Success** — `204`, no body. The person stays on the meetup. Order of work: meetup `404` → person `404` → credential `403` → state `409` → delete (an owner with no lines also gets `204`).

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `NOT_FOUND` | 404 | — | unknown meetup; the name is not on it |
| `PERMISSION_DENIED` | 403 | — | as §3.2 |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` / `ORDERS_LOCKED` | as §3.2; lines unchanged |

The page never calls it (no control is drawn); it exists for the rule and for SC-39.

### 3.4 `GET /v1/meetups/{id}/name-checks` — the early "taken" warning (existing; amended by S8)

`?name=<typed name>&code=<invite code>` and the token for **this name** in `X-Edit-Token` if the device has one. `200` `{"name":"Khanh","name_state":"FREE"|"TAKEN"|"YOURS"}` — `YOURS` when the token owns the name **or, new in this story, when the request carries the organizer's session and the name is the organizer's own row of this meetup with no token yet** (S8); `TAKEN` when the name is on the meetup otherwise (it does **not** say whether the person ordered, ERD O5); `FREE` when it is not on it. Errors, rate and auth as merged §3.5 (`404` unknown meetup or wrong code, `422` name missing/over 30, `UNKNOWN_PARAMETER`). The panel calls it debounced (400 ms), only when the typed name differs from the name already saved on this device and is not blank; `TAKEN` shows `pages.joinorder.panel.taken` and disables Send (SC-27). It is a **hint**, not a gate: the `409 NAME_TAKEN` on the send is the authority.

### 3.5 `GET /v1/orders?meetup={id}` — a guest reads their own lines (existing, `data` §4.1)

No new behaviour; this story depends on it and tests it through the real stack. With `X-Edit-Token` for the guest's name: `200 {"items":[Order line…],"total":n,"page":1,"limit":100}` holding only the lines whose `person_id` the token owns, in `position, id` order (cart order). The client sends **`limit=100`** (S9). With no token, a wrong token, a malformed token or another meetup's token: `200`, `items: []`, `total: 0` — a list never answers 401 or 403. The generic `GET /v1/orders/{id}` follows the same predicate (`404` for anyone else). Readable regardless of the meetup's status: after the lock the guest still sees "Your order is final" lines (SC-38). The organizer and the admin read every line of their meetups through the same route (not used by this page).

### 3.6 The reads the page needs besides orders (existing, `data` §4.1)

| Call | Used for | Notes |
|---|---|---|
| `GET /v1/meetups?code={code}` | the meetup's `id`, `status`, `venue`, `organizer`, `people`, `code` | public projection; empty `items` is the "This invite link does not work" state (SC-7). Already read by `useJoin` |
| `GET /v1/venues?limit=…` | the venue's name for the lede | already read by `useJoin` |
| `GET /v1/menu_items?venue={venue id}&limit=100` | the menu, grouped by `kind` in the client, in `position, id` order | public; **only that venue's items** (SC-8). Sent only when `meetup.venue` is set; the page shows the not-yet state otherwise (SC-5) and no request is made |

### 3.7 Routes that must refuse a guest (tests only)

`PUT /v1/orders/{id}` and `DELETE /v1/orders/{id}` with or without a token → `401 UNAUTHENTICATED` (`data` §4.4–4.5: the credential is judged before the id is looked up; SC-37). `POST /v1/meetups` and `PUT /v1/meetups/{id}` from a guest → `401`. A visitor's flat single-line `POST /v1/orders` → `422 REQUIRED` on `lines`.

## 4. Package seams (`internal/orders`)

```go
// Deps: what the guest order routes need. Adds is the same instance data and meetups use (data S5).
type Deps struct {
    Pool   *pgxpool.Pool
    Admin  interface{ IsAdmin(r *http.Request) (bool, error) }                           // data.Credentials
    Sessions interface{ Account(r *http.Request) (accountID string, ok bool, err error) } // auth.Sessions
    Adds   *ratelimit.Limiter
}

// Register mounts PUT and DELETE /v1/meetups/{id}/orders/{name}. They have more path segments than
// data's /v1/{collection}/{id}, so ServeMux selects them; no pattern conflict. The lock story adds its two
// routes (order-totals, lock-orders) to the same function.
func Register(mux *http.ServeMux, d Deps)

// OrderWriter is registered by server as data.Deps.Writers["orders"]: the cart form of POST /v1/orders (§3.1).
// The admin's flat single-line form, and admin create/replace/delete, are delegated to the baseline writer it wraps (S7).
func OrderWriter(d Deps, baseline data.Writer) data.Writer
```

- **One serialiser** for the Order line: the exported one of `internal/data` (the key set of §2 exists once). The response of `POST`/`PUT` is built from the `RETURNING` rows, not from a second read.
- **Person and token** only through `meetups.ResolvePerson` and `meetups.IssueToken` (ERD §2.4); `orders` has no `crypto/rand` and no `INSERT INTO meetup_people`.
- **Pricing** is one function `priceOf(item, size) int64` (`price`, plus `size_up` for `L`), used by the insert and by the tests; money is `int64`, never `float`.
- **Status gate** is one function `gate(status) error` returning the `NOT_LOCKED_YET` / `ORDERS_LOCKED` conflicts, used by `POST`, `PUT` and `DELETE`, so the three cannot disagree. The lock story's endpoint writes the status through `meetups.SetStatus`; this story never writes `meetups`.
- **Limiter use:** `d.Adds.Allow(ratelimit.ClientIP(r))` exactly where §3.1 puts it; a request refused earlier never calls it; the admin never reaches it.
- **Clock:** `bizclock.Now()` for `created_at`/`updated_at`; no `now()` in SQL.
- **Transaction helper:** one `inTx(ctx, pool, fn)` with the 5 s statement timeout; a `pgconn` `23505` on `uq_meetup_people_meetup_id_name_key` inside `ResolvePerson` is `NAME_TAKEN`; any other unexpected constraint error is `apikit.Fail` (`23514` → 422, `23505` → 409, the rest `500 INTERNAL`).

## 5. What changes in the frontend

The swap is one new file plus edits to `OrderPanel`. Pages keep their names and content keys; every difference from the approved UI is listed. `JoinOrder`, `MenuList`, `DrinkOptions`, `GuestSteps`, `lib/cart.ts` (draft, badge) and `lib/drinks.ts` are **untouched**.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/drink-orders-with-size-sugar-ice-and-lock-orders-o.ts` (the story's own; same basename as the story slug). It exports `sendOrder(meetup, person, lines)` (`POST`), `replaceOrder(meetup, name, lines)` (`PUT`) and `useMyOrder(meetup, name)` (`GET /v1/orders?meetup={id}&limit=100` with the device's token for that name; no request and `[]` when there is no name or no token). Lines go out as `{item, size, sugar, ice, note, qty}` decoded from the cart variant by `decodeChoice`; **`price` is not sent** (O1). Every request goes to `${VITE_API_URL ?? "/api"}/v1/…` with `credentials: "include"`, `Content-Type: application/json` and `X-Edit-Token` when the device holds a token for the name. Results are a plain union `{ok: true, items, token?} | {ok: false, status, code, field?}`; the client never throws for a 4xx | the story's single swap point |
| F2 | **Token and name check are the responses story's, reused.** `tokenFor(code, name)`, `rememberToken(code, name, token)` and `checkName(meetup, name)` come from `src/lib/invite-page-survey-answers-rsvp-add-to-calendar-re.ts` (map `chot:token:{code}` = `{ [name_key]: token }`). This story **depends on that file**; if it has not merged when the orders UI-swap starts, the swap waits rather than writing a second token store | one token store per device (responses G4) |
| F3 | `OrderPanel.send`: replaces the three `saveRecord`/`deleteRecord` blocks and the meetup write with **one call**: `replaceOrder` when the device has a token for the name **and** `mine` is non-empty, otherwise `sendOrder`. On success: `rememberToken` first when `edit_token` came back, then `saveGuest(meetup.code, {name: items[0].person, contact: guest.contact})`, `setActiveCode`, `clearCart`, `setEditing(false)`, then refetch `mine` and the meetup (so `people` and the sent panel are current). The send button is disabled while a request is in flight (a double click must not make a second `POST`, which would be `NAME_TAKEN` before the first response's token is stored) | O3, S4 |
| F4 | `OrderPanel` error mapping, from the panel's own message keys: `409 NAME_TAKEN` → `pages.joinorder.panel.taken` (draft kept; if the device holds a token for the name the panel first refetches `mine`, because the order may already exist from another tab); `403` (a `PUT`) → new `pages.joinorder.panel.elsewhere`; `429` → new `pages.joinorder.panel.limited`; `409 ORDERS_LOCKED` or `NOT_LOCKED_YET` → no message: refetch the meetup and let `JoinOrder`/`OrderPanel` render the locked or not-yet wording of SC-5/SC-38 (the draft stays in `agentteam:cart`); `422`, `5xx`, a rejected `fetch`, an unreadable body → the existing `pages.joinorder.panel.failed` (SC-34) with the draft kept and nothing cleared | SC-26, 27, 32, 34, 37, 39 |
| F5 | The "taken" warning: `taken` comes from `checkName` (debounced, §3.4) instead of `orders.items.some(...)`. The `orders` collection read and `same()` for other people's lines are removed from `OrderPanel`; `mine` comes from `useMyOrder(meetup, guest.name)`. `aria-describedby`, the message and the disabled Send are unchanged | O2, SC-27 |
| F6 | **The draft is priced from the menu, never from the past.** (a) `change()` ("Change my order") loads each line with `unitPrice(menuItem, o.size)` from the `items` prop, falling back to the stored `o.price` only if the item is absent; (b) when the panel mounts with a loaded menu it removes from the draft any line whose item id is not on this venue's menu (the cart is one `localStorage` key for the whole device, ERD O10). The sent state keeps showing the **server's** `price × qty` | O6, O10, SC-17 |
| F7 | New strings in `content.json`, English, under `pages.joinorder.panel`: `limited` "Too many orders from this connection for now. Try again in a little while.", `elsewhere` "This order was sent from another device, so you cannot change it from here." Nothing else is added | SC-32, SC-37 |
| F8 | `useJoin` is **not** changed by this story. Its `answers`/`mine` rewrite belongs to the responses story (its F6); `JoinOrder` reads only `meetup`, `venue`, `loading` from it | stories stay independent |
| F9 | `JoinPay`/`useShare` (the "See my share" page) read the `orders` collection to compute a share. After this story a guest's `GET /v1/orders` returns only their own lines, so that read cannot show other people's cups. Replacing it is the **billing** story's work (its token-gated share endpoint); this story's only touch is the link `/join/{code}/pay` (SC-40), which is unchanged | cross-story consequence, named so billing is not surprised |
| F10 | The frontend tests for the panel are rewritten against the client with `fetch` stubbed (one `POST`, the F3/F4 tables, token stored, no `saveRecord`, no `price` in the body). The rules themselves (lengths, closed sets, pricing, gates) are tested on the backend (§6) | the rules moved |

## 6. Test obligations (backend)

Run against a real Postgres (`TEST_DATABASE_URL`), not a fake pool, through the real `server.Handler`. Each item names the story criteria it proves. A locked meetup is built by `UPDATE meetups SET status = 'orders-locked'` on a meetup that already holds `final_slot` and `venue_id`.

1. **Send** (SC-26, 30): `POST` a cart of 3 lines → `201`, `items` in cart order with server prices, `edit_token` of 43 characters when the person is new; the stored hash is `sha256(token)` and the raw token is in no table; `people` holds the name once; a cart of three identical lines → one stored line with `qty` 3; a second `POST` with the token → `409 NAME_TAKEN`.
2. **Pricing** (SC-17, 20): a body with `"price": 1` at the top and in a line → stored price is the menu's (`L` adds `size_up`); change `menu_items.price` afterwards → the stored lines are unchanged; a `PUT` after the change re-prices at the new menu price (O6).
3. **Validation** (SC-18, 19, 28, 31, 33): `sugar` 45, `ice` `crushed`, `size` `XL`; `L` on an item with `size_up = 0` (`lines[i].size`); an item of another venue (`lines[i].item`); `note` of 50 accepted and 51 → `422`; `person` 30 accepted and 31 → `422` on `person`; `qty` 0 and 21 → `lines[0].qty`; two lines that merge to 21 cups → `OUT_OF_RANGE`; 20 lines accepted, 21 → `TOO_MANY` on `lines`; `lines` missing and `[]` → `REQUIRED`; every problem of one request returned together; nothing stored in any case; `"qty": "2"` → `400`; an unknown field → `400 UNKNOWN_FIELD`; a flat single-line body from a visitor → `422 REQUIRED` on `lines`.
4. **State** (SC-9, 39): `POST`, `PUT`, `DELETE` on `polling` → `409 NOT_LOCKED_YET`; on `orders-locked` and on `settled` → `409 ORDERS_LOCKED`; lines unchanged; the admin session is refused the same on the guest routes (S7); the check order of S2 (a locked meetup with an unknown item answers `409`, not `422`).
5. **Ownership** (SC-36, 37): `PUT` with the token → `200`; no token, wrong token, malformed token, the organizer's session on a guest's name, and a token of another person → `403` with the stored lines byte-identical (ids and `updated_at` included); `403` is the same for a name on the meetup that has **no** lines (S5); `404` for a name not on the meetup and for the owner with no lines; `DELETE` by the owner → `204`, the person still in `people`; `DELETE` by another → `403`.
6. **Replacement is atomic** (SC-36): a `PUT` whose third line is invalid leaves the old lines untouched; a forced failure after the `DELETE` and before the `INSERT` (a test hook on the transaction helper) rolls back to the old lines; `people` holds the name once after three replacements.
7. **Reads** (SC-35, 37, 38): two guests ordered; guest 1's token → `total` 1 person's lines in cart order, `limit` 100 returns all 20 lines of a full order; no token and wrong token → `items: []`; `GET /v1/orders/{id}` of another's line → `404`; reads work after the lock.
8. **Limit** (SC-32): 19 adds used, a cart of 3 lines → `201`, stored 3, counted as one; the next add → `429` with `Retry-After` and a body with `request_id`; replacements, `DELETE`s, `403`s and every no-database `422` (SC-33's 21 lines) use no allowance; a refusal in the transaction (`ORDERS_LOCKED`, `NAME_TAKEN`) has used one (S3); the limiter is the **same instance** `POST /v1/responses` uses; the admin session is never limited.
9. **Concurrency** (SC-27, 39): two goroutines `POST` the same free name → one `201`, one `409 NAME_TAKEN`, one `meetup_people` row, one set of lines; a lock committed in a second real transaction while orders are in flight: every order either commits before it or answers `409`, and no line commits after it (O4); two first orders of different new names on one meetup both succeed with distinct `position`s.
10. **Organizer as guest** (S4, S8): the organizer's session ordering under the organizer's name → `201` with `edit_token` and the token stored on the row; a later `PUT` with that token → `200`; the name check as the organizer with no token → `YOURS`; as a visitor → `TAKEN`.
11. **People cap** (responses E5): the 61st new name → `422 TOO_MANY` on `person`.
12. **Paths**: a name with `/`, `%`, a space and a Vietnamese diacritic round-trips through the `PUT` and `DELETE` paths; a 31-character path name → `422 TOO_LONG` on `name`; no route is mounted under `/api` (the route table is asserted).
13. **Name check** (SC-27): `FREE`, `TAKEN`, `YOURS`; the answer for a person who answered the survey but has no lines is the same as for one who ordered (O5).
14. **Refusals** (SC-37): generic `PUT`/`DELETE /v1/orders/{id}` with and without a token → `401`.
15. **Performance** (NFR): with 10,000 stored orders, a 10-line `POST` and a 10-line `PUT` answer within 500 ms at p95 over 200 runs on the test database.
16. **Logging**: a captured log of the whole suite contains no token, no guest name and no note.

## 7. Requirement coverage

| Story criteria | Where |
|---|---|
| SC-9, SC-39 | §3.1–§3.3 `409`, S2, S7, test 4 |
| SC-17, SC-20 | §2 prices, ERD O1/O6, tests 1–2 |
| SC-18, SC-19, SC-28, SC-31, SC-33 | §2 rules, §3.1 table, test 3 |
| SC-26, SC-30, SC-32 | §3.1, S3, tests 1, 8 |
| SC-27 | §3.4, S8, ERD O5, tests 9–10, 13 |
| SC-34 | F3, F4 (client; the server answers a clean `5xx`/`4xx`) |
| SC-35, SC-36, SC-37, SC-38 | §3.2, §3.5, F3–F5, tests 5–7 |
| SC-8 | §3.6, §3.1 menu `422`, test 3 |
| SC-1 … SC-7, SC-10 … SC-16, SC-21 … SC-25, SC-29, SC-40 | frontend only (F1–F10 touch none of them): the reads of §3.6, the draft in `lib/cart.ts` |
