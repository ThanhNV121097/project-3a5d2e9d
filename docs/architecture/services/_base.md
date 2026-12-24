# Service & Interface Design — Chốt

Last updated: 2026-12-23
Source: `docs/{site,data,auth,admin,meetups,orders,billing,habits}/SRS.md`, `docs/architecture/erd.md`, `docs/architecture/overview.md`

Every path below is written as the backend mounts it, **without `/api`**. Browsers reach it as `/api/v1/...`; the edge strips `/api`.

## 1. Service map

```mermaid
flowchart LR
    Browser[Vite + React frontend] -->|"HTTPS /api/v1, JSON, cookies"| API[Go API service]
    API -->|SQL| DB[(PostgreSQL 16)]
    API -->|files| Disk[(UPLOAD_DIR / STORAGE_URL)]
```

| Service | Responsibility | Owns (tables) | Depends on | Deploy unit |
|---|---|---|---|---|
| `api` (Go, one `main` at `cmd/api`) | Every route in this document, split in code into seven module packages | all tables of the ERD (ownership by module below) | PostgreSQL; the upload directory | one container |

**Why these boundaries** — single service: no boundary justified yet. One team, one deploy cadence, one database, one replica (in-memory rate limiter). Modules are Go packages under `internal/<module>/`, each with `Register(mux, deps)`; the boundary between them is an exported Go function, never a table reached around its owner.

### 1.1 Table ownership (each ERD entity has exactly one writer)

| Module (package) | Owns and is the only writer of | Reads (through the owner's exported functions) |
|---|---|---|
| `data` | `venues`, `menu_items`, `drinks`; the generic admin writes of every collection; uploads | — |
| `auth` | `accounts` (organizer rows and bank/reminder fields), `sessions` where `kind='organizer'` | — |
| `admin` | the admin account upsert at boot; `sessions` where `kind='admin'`; no other table | meetups, responses, orders, menu_items, venues (aggregates only) |
| `meetups` | `meetups` (create, status `polling`→`scheduled`, `final_slot`, `venue_id`, `reminder_channel`), `meetup_slots`, `meetup_candidate_venues`, `meetup_people` (name, `name_key`, `position`, `edit_token_hash`), `responses`, `response_free_slots` | `venues`, `accounts` |
| `orders` | `orders`; the transition `scheduled`→`orders-locked` on `meetups.status` (through `meetups.SetStatus`) | `menu_items`, `meetup_people` |
| `billing` | `meetups.bill_total/ship/discount/tip/split_mode`, `meetup_people.has_paid/custom_share/share_amount`, the transition to/from `settled` (through `meetups.SetStatus`) | `orders`, `accounts` (bank fields) |
| `habits` | nothing (read-only) | `meetups`, `responses`, `orders`, `menu_items`, `venues`, `accounts` |

`data`'s generic admin routes write `meetups`, `responses`, `orders` rows on the admin's behalf by calling the owning module's validation (`meetups.AdminWrite`, `orders.AdminWrite`); they never run their own SQL against those tables. `SetStatus` is the single place that checks the legal status moves (§3.4).

## 2. Cross-cutting contract

### 2.1 Base

- Base URL: `{scheme}://{host}/api/v1` from a browser; the backend's own routes are `/v1/...` and `/healthz` (unversioned liveness: `{"status":"ok"}` after migrations).
- Content type: `application/json; charset=utf-8` for every request body and response, except `POST /v1/uploads` (`multipart/form-data`) and `GET /v1/files/{name}` (an image). A write whose `Content-Type` is not `application/json` answers `400 MALFORMED_REQUEST`.
- Versioning: URL path major version (`/v1`). A new major only for breaking changes.
- Trace header: `X-Request-Id` accepted, generated if absent, echoed on every response, present in every log line (`apikit.RequestID`).
- Field names `snake_case` (the names of `src/data/schema.json`). Query parameters `snake_case`. Enum values below keep the SRS spellings (`polling`, `orders-locked`, `not-going`, `under-40`, `M`, `L`) because they are stored and drawn that way — **deviation** from `UPPER_SNAKE`, recorded in §8. The enums introduced by this document (`READY`, `TAKEN`, …) are `UPPER_SNAKE`.
- **Money** is a JSON integer of whole VND (`bigint`), `0..999999999999`, always a number, never a string, never a fraction. **Moments** are RFC 3339 **with the `+07:00` offset** (`2026-12-26T15:00:00+07:00`); input in any offset is accepted and normalised to the same instant, output is always `+07:00` — **deviation** from "UTC `Z`", forced by the SRS (Vietnam clock) and recorded in §8. Day, week (Monday start) and part-of-day bucketing use `bizclock` and `AT TIME ZONE 'Asia/Ho_Chi_Minh'`; `now()` is never used in query logic.
- IDs are strings. The six collections keep their slug-or-uuid text ids (`hem-24`, `m-sat`); account and session ids never appear on the wire.
- CORS is not enabled: the browser only talks same-origin through the edge.

### 2.2 Authentication and authorization

Three credentials exist. A request is judged by the family of the route it reaches, in this order of credentials: **admin session → organizer ownership → guest edit token**.

| Aspect | Decision |
|---|---|
| Admin / organizer mechanism | Opaque random 32-byte value in an `HttpOnly; SameSite=Lax; Path=/` cookie (`Secure` when the request came over HTTPS, per `X-Forwarded-Proto`). Cookie `chot_session` for organizers, `chot_admin_session` for admin — a different name and a different `sessions.kind`, so an organizer cookie never reaches an admin route. Only its sha256 is stored. No signing secret exists, so nothing to configure or leak |
| Lifetime | Sliding: 30 days idle (`last_used_at` bumped on use, at most once a minute); ends at sign-out. No refresh endpoint |
| Guest mechanism | `X-Edit-Token: <43-char base64url>`: a random 32-byte value returned **once**, in the body of the first write under a name on a meetup (`edit_token`); stored hashed on `meetup_people`; kept on the guest's device. One token serves the answer, RSVP, order and share of one name on one meetup |
| Roles | `admin`, `organizer` (an account), `guest` (a token). A visitor with none is anonymous |
| Enforcement point | Middleware resolves the credentials into a `Caller{Admin, AccountID, EditToken}` once per request; each **handler** then authorizes per resource (owner of this meetup? token of this name?). Route-level checks alone are never enough |
| Status rules | No session on an organizer/admin route → `401 UNAUTHENTICATED`. Organizer session on an admin route → `403 PERMISSION_DENIED`. Organizer on another organizer's meetup → `404 NOT_FOUND`. Guest token missing/wrong on an existing guest record → `403 PERMISSION_DENIED` (never 401: a guest has no sign-in to be asked for). A guest token on an organizer route → `403`. Sample records follow DATA-003 pt 4 |
| CSRF | Cookies are `SameSite=Lax` and every write needs `Content-Type: application/json` (or multipart for upload), which a cross-site form cannot send without a CORS preflight that this service never approves |
| Passwords | `password.Hash/Check` (bcrypt cost 12); 8–60 chars as typed; never returned or logged |
| Starting accounts | At start the backend upserts the **admin** (`ADMIN_EMAIL`, `ADMIN_PASSWORD`, role `admin`) and, when both are set, one **organizer** (`ORGANIZER_EMAIL`, `ORGANIZER_PASSWORD`, role `organizer`, name derived from the email). A pair that is empty is skipped. The values come from `request_secret` (the system fills them); no default password exists anywhere |
| Secrets the project makes itself | None. Sessions and edit tokens are random values stored hashed; there is no signing key to fall back on, so there is nothing to fail closed |

**Read visibility** (DATA-003 pt 4) is implemented once per collection as a function in the owning module and reused by every list, by-id read and module endpoint. A record the caller may not read answers 404 by id and is left out of lists; a list never answers 403.

### 2.3 Error contract

Every non-2xx response, from every endpoint, has this shape (implemented by `apikit.Write`):

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Some values are not valid.",
    "details": [ { "field": "name", "code": "TOO_LONG", "message": "At most 30 characters." } ],
    "request_id": "01HX…"
  }
}
```

Consumers branch on `code` (and `details[].code`); `message` is display text that may be reworded and is not part of the contract. `details` is omitted when empty. No SQL, paths, stack traces or hostnames ever appear in it; they are logged against `request_id`.

**Error catalog** — closed set for the whole project (the constants in `apikit`).

| Code | HTTP | Meaning | Retryable |
|---|---|---|---|
| `MALFORMED_REQUEST` | 400 | Body is not valid JSON, a field has the wrong type, the body is over its cap, `Content-Type` is wrong, or the body carries a field this contract does not define (`details[].code = UNKNOWN_FIELD`) | no |
| `VALIDATION_FAILED` | 422 | Well-formed request whose values break a rule — length, range, format, blank, closed set, a reference that points nowhere, an unknown filter/sort name | no |
| `UNAUTHENTICATED` | 401 | No or ended session; also a failed sign-in (`details[].code = INVALID_CREDENTIALS`) | no |
| `PERMISSION_DENIED` | 403 | Credential present but not allowed (organizer on an admin route; a guest with a missing or wrong edit token; asking for another person's habits) | no |
| `NOT_FOUND` | 404 | Does not exist **or is not visible to this caller** | no |
| `CONFLICT` | 409 | Unique or state invariant; always carries one `details[].code` from the table below | no |
| `RATE_LIMITED` | 429 | Too many requests; `Retry-After` in seconds | yes, after the wait |
| `INTERNAL` | 500 | Unexpected failure, including a query or insert that failed | yes |
| `UNAVAILABLE` | 503 | The database refused the connection or the process is shutting down | yes |

**Validation detail codes** (`details[].code` on 422 and 400): `REQUIRED`, `TOO_LONG`, `TOO_SHORT`, `OUT_OF_RANGE`, `INVALID_FORMAT`, `NOT_ALLOWED` (value outside a closed set), `NOT_UNIQUE` (a repeated slot), `NOT_IN_MEETUP` (a time or name that is not on this meetup), `UNKNOWN_REFERENCE`, `UNKNOWN_PARAMETER`, `UNKNOWN_FIELD`, `TOO_MANY`, `IN_THE_PAST`. `details[].field` is the JSON field name (`lines[2].qty` for an item in a list) or the query-parameter name.

**`CONFLICT` detail codes** (the closed set a 409 carries): `EMAIL_TAKEN`, `NAME_TAKEN`, `SURVEY_CLOSED` (answer written after the lock), `NOT_LOCKED_YET` (order/bill before time and venue are locked), `ORDERS_LOCKED`, `MEETUP_SETTLED`, `ALREADY_LOCKED`, `REFERENCED` (delete of a venue/menu item still used; `message` names the referencing collection).

### 2.4 Pagination

One scheme for every list that can grow: **offset pages** `{"items", "total", "page", "limit"}`.

```
GET /v1/venues?page=2&limit=12&sort=-group_max
```

```json
{ "items": [ … ], "total": 15, "page": 2, "limit": 12 }
```

| Aspect | Decision |
|---|---|
| Style | offset (`page` from 1, `limit`). **Deviation** from the cursor default, forced by DATA-002 and the frontend `useCollection`/`loadMore` contract; justified because every paged list is a small, admin-curated or per-organizer set (tens to low thousands) read through `total` |
| Default / max limit | 12 / 100 |
| Over the max limit | **clamped to 100** and echoed in `limit` — **deviation** from "reject", forced by DATA-002 AC-3 (`?limit=1000` answers `limit` 100). A `page` or `limit` that is not a positive integer is `422` naming it |
| Beyond the last page | `200`, `items` empty, `total` unchanged |
| Default sort | `position, id` (the owner's order) for the six collections; `sort=<field>` ascending, `sort=-<field>` descending, always with `id` appended as the tiebreaker so pages never drift. Other lists state their own sort |
| Bounded non-paged lists | A list that is bounded by the contract (a person's order lines ≤ 20, shares of one meetup, top-N tiles) answers `{"items":[…]}` with no `total/page/limit`. The key is always `items` (**deviation** from `data`, so the frontend reads one shape) |

### 2.5 Validation boundary

The edge of validation is the **handler package of each module**: `apikit.Decode` (strict JSON: unknown field → `400 MALFORMED_REQUEST` with `UNKNOWN_FIELD`; wrong type → 400; body capped at 64 KiB, upload 5 MB) followed by the module's `validate` function that checks length, range, format, closed sets, references and the state rule, and answers `422 VALIDATION_FAILED` naming every offending field. Database `CHECK` constraints are a second line only: a violated CHECK that slips through is `422` via `apikit.Fail`, a unique violation is `409`. Code below the handler trusts its inputs and does not re-validate.

A request field the contract does not define is rejected with `400 MALFORMED_REQUEST` (`UNKNOWN_FIELD`), never accepted and ignored. This includes a client-supplied `id`, `code`, `status`, `account_id`, `price`, `rsvp` initial value, `created_at`/`updated_at` on a route that does not list it as writable. **Exception forced by DATA-004 pt 5/pt 7:** on the generic collection routes a field the schema does not name answers `422 VALIDATION_FAILED` naming it (`UNKNOWN_FIELD`), and a `readonly` field answers `422 NOT_ALLOWED`; the generic routes keep the SRS's status, every other route in this document answers 400. **Second exception, forced by DATA-005 pt 4 / AC-5:** on the two public adds (`POST /v1/responses`, `POST /v1/orders`) the fields the server sets itself (`id`, `rsvp`, `source`, `price`, `created_at`, `updated_at`) are accepted and **ignored** when a visitor sends them; any other undefined field is still `400`. Query parameters not defined for an endpoint answer `422` (`UNKNOWN_PARAMETER`), matching DATA-002 pt 7.

Text is trimmed of surrounding whitespace before length checks; a name is compared by `name_key` (`lower(btrim(name))`). Lengths count characters, not bytes.

### 2.6 Idempotency

No `Idempotency-Key` header exists; an unknown header is ignored. Each write is made safe by its own rule, stated per endpoint: `PUT` and `DELETE` are idempotent; sign-up and guest creation are guarded by a unique key (`email`, `(meetup, name_key)`) so a retry answers 409; the lock endpoints answer 409 `ALREADY_LOCKED` the second time except `lock-orders`, which is idempotent (200 when already locked, ORD-006 pt 4). **`POST /v1/my-meetups` is not idempotent** — a retry after a lost response makes a second meetup with another code — so the client must not auto-retry it; the user sees the first one in `/meetups`.

### 2.7 Rate limits

In-memory per replica (`ratelimit.New`), reset on restart; not applied to a request carrying the admin session.

| Limit | Key | Applies to | On exceed |
|---|---|---|---|
| 20 add requests / hour | client address | `POST /v1/responses`, `POST /v1/orders`, and `PUT …/rsvps/{name}` when it creates a response; **a replacement with a valid edit token is not an add** | 429, `Retry-After` |
| 10 sign-ups / hour | client address | `POST /v1/accounts` | 429 |
| 10 failures / 15 min | the lower-cased email, both the organizer and the admin sign-in | `POST /v1/sessions`, `POST /v1/admin/sessions` — a success does not count; **while blocked even the right password is refused** | 429 |

Client address: the last `X-Forwarded-For` entry the edge appended; `RemoteAddr` when the header is absent.

### 2.8 Payload caps and timeouts

JSON body ≤ 64 KiB; arrays: `slots` ≤ 10, `candidate_venues` ≤ 3, `free_slots` ≤ 10, order `lines` ≤ 20, custom shares ≤ 60. Inbound: `ReadHeaderTimeout` 5 s, handler timeout 15 s (upload 30 s); every DB call runs under the request context with a 5 s statement timeout.

## 3. Endpoints

**Reading this section.** *Universal errors* — `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint, and `400 MALFORMED_REQUEST` on every endpoint that takes a body — are not repeated per endpoint. Every other error an endpoint can return is listed in its table; there are no others. `Auth` names who may call; "organizer of {id}" means the organizer session whose account created that meetup, "admin" the admin session; an admin may call every organizer and guest endpoint (precedence of §2.2). `{id}` is a meetup id, `{name}` a person's name (URL-encoded, ≤ 30 chars, matched by `name_key`).

### 3.0 Shared shapes

**Meetup — public fields** (anyone who presents the invite code; sample meetups for everyone): `id`, `code`, `title`, `description`, `organizer`, `payer`, `status` (`polling` | `scheduled` | `orders-locked` | `settled`), `slots` (list of moments, proposed order), `final_slot` (moment | null), `venue` (venue id | null), `candidate_venues` (list of venue ids), `people` (list of names, in order), `updated_at`.
**Meetup — full** (organizer of it, admin): the public fields plus `bill_total`, `ship`, `discount`, `tip` (VND), `split_mode` (`orders` | `equal` | `custom`), `paid` (names ticked paid), `reminder_channel` (`email` | `zalo`).
**Venue**: `id`, `name`, `area`, `kind`, `tagline`, `blurb`, `good_for` (list), `group_max`, `seats`, `image`, `image_back`, `updated_at`, and the read-only computed `drinks_from` (VND, the cheapest size-M `menu_items.price` of the venue, `0` when it has no items; SITE-004/006/007). The admin additionally reads `_picture` and `_source`.
**Menu item**: `id`, `venue`, `name`, `note`, `kind`, `price` (size M), `size_up` (extra for L, `0` = no L), `updated_at`. **Drink**: `id`, `name`, `note`, `kind`, `price`, `image`, `updated_at`.
**Response (survey answer)**: `id`, `meetup`, `name`, `free_slots` (list of moments), `area`, `budget`, `favourite`, `dietary` (private), `rsvp` (`pending` | `going` | `not-going`), `updated_at`.
**Order line**: `id`, `meetup`, `person`, `item` (menu item id), `size` (`M` | `L`), `sugar` (`0`,`30`,`50`,`70`,`100`), `ice` (`none` | `less` | `regular` | `hot`), `note` (≤ 50), `qty` (1–20), `price` (VND per cup, set by the server), `updated_at`.
**Account** (own): `email`, `name`, `role` (`organizer` | `admin`); with the bank and reminder fields on `/v1/accounts/me` only.
Closed sets: `area` ∈ {`District 1`, `District 3`, `District 7`, `Bình Thạnh`, `Phú Nhuận`, `Anywhere`}; `budget` ∈ {`under-40`, `40-60`, `60-90`, `over-90`}; venue `kind` ∈ {`Specialty coffee`, `Street stall`, `Rooftop`, `Tea house`, `Work café`}; item/drink `kind` ∈ {`coffee`, `tea`, `milk tea`, `juice and smoothie`, `soda`}. Adding a value to any closed set is **breaking** for a client that switches on it (clients must treat an unknown value as display-only text).

**Meetup status machine** — the only legal moves; `meetups.SetStatus` refuses anything else:

```
polling --lock--> scheduled --lock-orders--> orders-locked
scheduled | orders-locked --(every non-payer ticked, bill saved, shares add up)--> settled
settled --(a tick removed or the bill changed so the condition fails)--> orders-locked if orders_locked_at is set, else scheduled
```

The "if orders were locked" rule of BILL-003 pt 4 needs one fact the ERD does not hold: **`meetups.orders_locked_at timestamptz NULL`**, written by `lock-orders` and never cleared. It is added by the `orders` story's migration (an additive ERD extension, step 6 of that story); until it exists `settled` reverts to `scheduled`. An admin editing `status` through the generic route is not bound by the machine (DATA-004), only by the `CHECK` that ties `final_slot`/`venue` to the status.

### 3.1 Platform (module `data`)

#### `GET /healthz`
Liveness, answers `200 {"status":"ok"}` once migrations ran. Auth: none. Not versioned; no errors beyond `503 UNAVAILABLE` while the database is down.

#### `GET /v1/files/{name}`
**Purpose** — serve an uploaded picture. **Traces to** — DATA-006 pt 3. **Auth** — none.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `name` | path | string | yes | a name `upload` itself wrote; anything else (`..`, `/`, `\`, encoded dots, unknown extension) is 404 — `apikit.PathGuard` |

**Success** — `200`, `image/webp`, `Cache-Control: public, max-age=31536000, immutable`. **Errors** — `404 NOT_FOUND` (unknown or unsafe name).

#### `POST /v1/uploads`
**Purpose** — upload a picture, get its url. **Traces to** — DATA-006. **Auth** — admin.

Request: `multipart/form-data`, one part `file` (type sniffed from the bytes, ≤ 5 MB, resized to WebP via `upload.FromEnv().FromRequest`). Success `201` `{"url": "/api/v1/files/ab12….webp"}` (or `STORAGE_URL/…`).

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `PERMISSION_DENIED` | 403 | organizer session |
| `VALIDATION_FAILED` | 422 | `file` missing (`REQUIRED`), not an image (`INVALID_FORMAT`), over 5 MB (`OUT_OF_RANGE`) |

### 3.2 Generic collections (module `data`)

Six collections: `drinks`, `venues`, `menu_items`, `meetups`, `responses`, `orders` (the path segment `{collection}`; any other name is `404 NOT_FOUND`). The field names are those of `src/data/schema.json` (`venue`, `meetup`, `item` are ids). These routes serve the public pages' reads and the **admin's** writes; organizers and guests write through the module endpoints of §3.3–3.8.

#### `GET /v1/{collection}`
**Purpose** — paged, filtered, searched, sorted list. **Traces to** — DATA-002, DATA-003, SITE-002…007, MTG-003 (AC-12), MTG-008, ORD-005, BILL-006, DATA-007. **Auth** — none; the result is whatever the caller may read (§2.2 read visibility).

| Name | In | Type | Required | Constraints | Description |
|---|---|---|---|---|---|
| `page`, `limit` | query | int | no | positive integers; defaults 1 and 12; `limit` clamped to 100 | §2.4 |
| `{field}` | query | string | no | a scalar schema field; repeat the parameter for "any of"; an empty value filters nothing | equality filter |
| `{field}_from`, `{field}_to` | query | string/int | no | inclusive range on a date or number field | range |
| `q` | query | string | no | ≤ 80 chars | accent- and case-insensitive search (`chot_unaccent`) |
| `search` | query | string | no | comma list of text fields | restricts `q`; default every text field |
| `sort` | query | string | no | a scalar schema field, `-` prefix descending; `id` appended | default `position, id` |
| `code` | query | string | no | **`meetups` only**: the invite code; with it the list holds the one meetup with that code, in public fields | the way a guest page finds its meetup |

List-typed fields (`good_for`, `slots`, `candidate_venues`, `people`, `paid`, `free_slots`) are not filterable or sortable (`422 NOT_ALLOWED`). `meetups`, `responses`, `orders` are visible per DATA-003 pt 4: a meetup list without a credential is empty (plus the sample meetups); `responses`/`orders` need `meetup=<id>` plus a credential to return anything, and with only an edit token return only the records that token owns; `responses.dietary` is dropped for everyone but the author, the meetup's organizer and the admin. Sample records (`source = 'assumed'`) are readable by everyone, `dietary` removed.

**Success** — `200` `{ "items": [ record… ], "total": 15, "page": 1, "limit": 12 }`; each record carries the collection's fields (§3.0), moments with `+07:00`.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | unknown `{collection}` |
| `VALIDATION_FAILED` | 422 | bad `page`/`limit`; a filter/sort name the schema lacks (`UNKNOWN_PARAMETER`) or a list field (`NOT_ALLOWED`); `code` on a collection other than `meetups` |

#### `GET /v1/{collection}/{id}`
**Purpose** — one record. **Traces to** — DATA-003, SITE-007, MTG-003 AC-10. **Auth** — none (visibility as above). Extra query on `meetups`: `code=<invite code>` — must equal the record's code, else the record is hidden (`404`).
**Success** — `200` the record (public or full meetup fields by caller).

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | unknown collection or id; a record this caller may not read; a wrong `code` |
| `VALIDATION_FAILED` | 422 | an undefined query parameter |

#### `POST /v1/{collection}`
**Purpose** — admin adds a record. **Traces to** — DATA-004 pt 1, 5–7. **Auth** — admin. **Exception: `POST /v1/responses` and `POST /v1/orders` also accept visitors** (§3.5, §3.6), where they are the public adds; every other collection answers a visitor 401 and an organizer 403.
**Request** — the collection's writable schema fields (not `id`, `updated_at`, `code`, `price` on orders). `meetups`: `title` required; `slots`, `candidate_venues`, `people`, `paid` are lists replaced whole; `code` is made by the server, `account_id` stays null. `orders`: the flat single-line form (`meetup`, `person`, `item`, `size`, `sugar`, `ice`, `note`, `qty`); the admin's `price` is read-only and always the menu price.
**Success** — `201`, `Location: /v1/{collection}/{id}`, body = the record.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `PERMISSION_DENIED` | 403 | organizer session |
| `NOT_FOUND` | 404 | unknown collection |
| `VALIDATION_FAILED` | 422 | a value over its `max` (`TOO_LONG`), an unknown field (`UNKNOWN_FIELD`), a readonly field (`NOT_ALLOWED`), a reference that points nowhere (`UNKNOWN_REFERENCE`, field `venue`/`meetup`/`item`), a closed-set value outside its set |

Generic routes answer an unknown/readonly field with 422, not 400 — the exception recorded in §2.5.

#### `PUT /v1/{collection}/{id}`
**Purpose** — admin replaces a record's writable fields (**deviation** from `PATCH`: the frontend's `saveRecord` sends the whole record, DATA-004 pt 2); a writable field absent from the body resets to its default. `updated_at` is set. **Traces to** — DATA-004. **Auth** — admin; `401` without a session *whether or not an edit token is sent*, `403` organizer session.
**Request/Success** — as `POST`; `200` the record.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session (even for an unknown id, even with an edit token) |
| `PERMISSION_DENIED` | 403 | organizer session |
| `NOT_FOUND` | 404 | unknown collection or id |
| `VALIDATION_FAILED` | 422 | as `POST` |

Last write wins. Idempotent.

#### `DELETE /v1/{collection}/{id}`
**Purpose** — admin deletes a record. **Auth** — admin. **Success** — `204`. **Blast radius** (stated, not silent): deleting a `meetups` row also deletes its slots, candidate venues, people, responses and orders (ERD cascade); deleting a `venues`/`menu_items` row that anything references is refused.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session (the record is untouched) |
| `PERMISSION_DENIED` | 403 | organizer session |
| `NOT_FOUND` | 404 | unknown collection or id |
| `CONFLICT` | 409 | `REFERENCED`: a venue used by a menu item, meetup or candidate row; a menu item used by an order |

Idempotent in effect (the second delete is 404).

### 3.3 Organizer accounts (module `auth`)

#### `POST /v1/accounts`
**Purpose** — sign up as an organizer and be signed in. **Traces to** — AUTH-001. **Auth** — none. Rate limit: 10 / hour / client address.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `email` | string | yes | trimmed and lower-cased, valid address, ≤ 120 |
| `name` | string | no | ≤ 60; empty/absent → derived from the email's first part (`lan.tran@x.com` → `Lan Tran`) |
| `password` | string | yes | 8–60 characters as typed |

**Success** — `201`, `Set-Cookie: chot_session=…`, body `{"account": {"email","name","role":"organizer"}}`.

| Code | HTTP | Trigger |
|---|---|---|
| `VALIDATION_FAILED` | 422 | `email` empty/malformed/too long; `password` under 8 or over 60 |
| `CONFLICT` | 409 | `EMAIL_TAKEN` — the email (any case/spacing) has an account, including the admin's |
| `RATE_LIMITED` | 429 | 11th sign-up in an hour |

#### `POST /v1/sessions`
**Purpose** — organizer sign-in. **Traces to** — AUTH-002. **Auth** — none. Request `{"email","password"}` (the form's "Your name" is not sent). **Success** — `200`, `Set-Cookie: chot_session=…` (any earlier organizer cookie of this browser is revoked), body `{"account": {"email","name","role"}}`. Admin credentials are refused exactly like a wrong password.

| Code | HTTP | Trigger |
|---|---|---|
| `VALIDATION_FAILED` | 422 | `email` or `password` empty |
| `UNAUTHENTICATED` | 401 | `INVALID_CREDENTIALS` — unknown email, wrong password, or an admin account; one message, same timing (a dummy `password.Check` runs for an unknown email) |
| `RATE_LIMITED` | 429 | 10 failures for the email in 15 min — even with the right password |

#### `GET /v1/sessions/current`
**Purpose** — `useSession()`. **Traces to** — AUTH-003. **Auth** — none (it answers who the caller is). **Success** — `200` `{"account": {"email","name","role"} | null}` — `null`, not 401, for a visitor, so the app can probe without an error. Bumps `last_used_at`. Errors — none.

#### `DELETE /v1/sessions/current`
**Purpose** — sign out; deletes the session row and expires the cookie. **Auth** — none needed; **idempotent**: `204` with or without a session. Errors — none.

#### `GET /v1/accounts/me`
**Purpose** — the Account page. **Traces to** — AUTH-004. **Auth** — organizer.
**Success** — `200` `{"email","name","role","bank_code","bank_account_number","bank_account_holder","reminder_channel","remind_day_before","remind_hour_before"}` (`bank_*` are `""` when none saved). Errors — `401 UNAUTHENTICATED`.

#### `PATCH /v1/accounts/me`
**Purpose** — save bank or reminder choices. **Traces to** — AUTH-004. **Auth** — organizer. **Omitted field = unchanged**; `""` clears a bank field.

| Field | Type | Required | Constraints |
|---|---|---|---|
| `bank_code` | string | no | `""` or a code of `GET /v1/banks` |
| `bank_account_number` | string | no | `^[0-9]{0,20}$` |
| `bank_account_holder` | string | no | ≤ 60 |
| `reminder_channel` | string | no | `email` \| `zalo` |
| `remind_day_before`, `remind_hour_before` | boolean | no | |

After the merge `bank_code` and `bank_account_number` must be both empty or both set. An empty body `{}` is `422 REQUIRED`. **Success** — `200`, the same body as `GET`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no organizer session |
| `VALIDATION_FAILED` | 422 | a value outside its constraints; a half-set bank pair (field `bank_account_number`); empty body |

`name` and `email` are not editable (AUTH open question 2): sending them is `400 UNKNOWN_FIELD`.

#### `GET /v1/banks`
**Purpose** — the banks a QR can be drawn for, so the selector and the server's BIN table cannot drift. **Auth** — none. **Success** — `200` `{"items":[{"code":"VCB","name":"Vietcombank","bin":"970436"}, …]}` (ten banks, the list now in `src/lib/vietqr.ts`; the frontend may keep its copy until the Account story switches to this endpoint). Errors — none.

### 3.4 Admin (module `admin`)

#### `POST /v1/admin/sessions`
**Purpose** — admin sign-in. **Traces to** — ADM-001. Same body, limiter and answers as `POST /v1/sessions`, but it accepts only `role = 'admin'` accounts, sets `chot_admin_session`, and answers `{"account": {"email","name","role":"admin"}}`. An organizer's credentials are refused like a wrong password. Errors — `422 VALIDATION_FAILED`, `401 UNAUTHENTICATED` (`INVALID_CREDENTIALS`), `429 RATE_LIMITED`. Signing in as admin does not sign the browser in as an organizer.

#### `GET /v1/admin/sessions/current`
`200` `{"account": {...} | null}` for the admin cookie only (an organizer cookie reads `null`). `DELETE /v1/admin/sessions/current` — `204`, idempotent. Errors — none.

#### `GET /v1/admin/overview`
**Purpose** — every figure and chart of the dashboard, computed over all records. **Traces to** — ADM-002, ADM-003. **Auth** — admin. No query parameters (any → `422 UNKNOWN_PARAMETER`). Weeks start Monday and months follow the calendar on `Asia/Ho_Chi_Minh`; the month of a meetup is its `final_slot`, else its first slot.

**Success** — `200`

```json
{
  "meetups": { "total": 7, "in_progress": 4 },
  "organizers": 2,
  "cups": { "total": 30, "orders": 12 },
  "bills_fully_paid": { "count": 2, "of_settled": 3 },
  "meetups_by_month": [ { "month": "2026-12", "count": 5 } ],
  "cups_by_kind": [ { "kind": "coffee", "cups": 4 } ],
  "meetups_by_venue": [ { "venue": "hem-24", "name": "Hem 24", "count": 3 } ],
  "meetups_by_status": [ { "status": "polling", "count": 1 } ],
  "answers_collected": 9,
  "rsvp": { "going": 4, "not_going": 1, "pending": 4 },
  "outstanding_vnd": 95000,
  "meetups_per_week": [ { "week_start": "2026-12-28", "count": 2 } ]
}
```

`meetups_by_month` ascending by month, last 12; `cups_by_kind` and `meetups_by_venue` ranked descending, ties by name, top 10; `meetups_by_status` always the four statuses; `meetups_per_week` ascending, last 12 weeks (`week_start` a date, Monday); an empty chart is `[]` (the page reads "Nothing yet"). `outstanding_vnd` = the sum of `share_amount` of non-payer, unticked people on meetups with a saved bill. `bills_fully_paid.count` = settled meetups on which every non-payer is ticked. Never returns a name, dietary text or bank detail.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no admin session (an organizer cookie alone counts as none → 403) |
| `PERMISSION_DENIED` | 403 | an organizer session |
| `VALIDATION_FAILED` | 422 | an undefined query parameter |

Target p95 800 ms over 10,000 meetups and 100,000 orders (one query per figure group, using the ERD's indexes).

### 3.5 Meetups, survey, RSVP and lock (module `meetups`)

Guests find their meetup with `GET /v1/meetups?code=<code>` (§3.2): an empty list is the "This invite link does not work" state. All guest writes below name the meetup by its **id** and prove the name with `X-Edit-Token`.

**Guest credential rule** (used by every guest endpoint in §3.5–3.7). For a `{name}` that is on the meetup: the request is allowed when `X-Edit-Token` hashes to that person's `edit_token_hash`, or when the caller is the admin, or — only for the person that **is** the meetup's organizer and only while that person has no token yet — the organizer's own session (the first write under that name then issues a token, so the organizer can answer or order as a guest on the same footing). Otherwise `403 PERMISSION_DENIED`, nothing changed (the organizer included, for a guest's name). A name that is not on the meetup is `404` on the `PUT`/`GET` endpoints and a new person on the `POST` adds.

#### `POST /v1/my-meetups`
**Purpose** — open a meetup. **Traces to** — MTG-001, MTG-002. **Auth** — organizer. (`POST /v1/meetups` is the admin's generic route and answers an organizer 403.)

| Field | Type | Required | Constraints |
|---|---|---|---|
| `title` | string | yes | 1–80 |
| `description` | string | no | ≤ 300 |
| `slots` | list of moments | yes | 1–10, pairwise distinct, each after `bizclock.Now()` |
| `candidate_venues` | list of venue ids | yes (may be `[]`) | ≤ 3, distinct, each an existing venue |

**Success** — `201`, `Location: /v1/meetups/{id}`, body = **Meetup — full**: `status: "polling"`, `organizer` and `payer` = the account's name, `people` = `[that name]`, `split_mode: "orders"`, `reminder_channel` = the account's saved channel, bill fields `0`, and a server-made `code` (the title folded to lower-case letters and digits, cut to 12, `-`, four random `[a-z0-9]`; `meetup` when nothing usable; retried on collision; ≤ 20 chars). Slots are stored and returned with `+07:00`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no organizer session |
| `VALIDATION_FAILED` | 422 | `title` empty/over 80 (`field: title`); `description` over 300; `slots` empty, over 10, repeated (`NOT_UNIQUE`) or in the past (`IN_THE_PAST`, `slots[i]`); `candidate_venues` over 3 or an unknown id (`UNKNOWN_REFERENCE`, `candidate_venues[i]`) |

Not idempotent (§2.6). Writes the meetup, its slots, candidates and the organizer's person row in one transaction.

#### `GET /v1/my-meetups`
**Purpose** — the organizer's own meetups with the numbers the cards need. **Traces to** — MTG-003, HAB-006 (shape). **Auth** — organizer.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `state` | query | string | yes | `open` (not settled; sorted by `COALESCE(final_slot, first slot)` ascending, then id) \| `settled` (newest first by the same instant, then id) |
| `page`, `limit` | query | int | no | §2.4 |

**Success** — `200` `{ "items": [ {Meetup — full…, "answered_count": 3, "people_count": 5} ], "total", "page", "limit" }`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no organizer session |
| `VALIDATION_FAILED` | 422 | `state` missing or not one of the two; bad `page`/`limit` |

Only the caller's own meetups, never another organizer's.

#### `POST /v1/responses` — a guest sends a survey answer (public add)
**Purpose** — create the first answer under a name; the guest's account-free entry. **Traces to** — MTG-004, MTG-005 pt 1/4, DATA-005. **Auth** — none (admin also allowed, without the limit and without an issued token).

| Field | Type | Required | Constraints |
|---|---|---|---|
| `meetup` | string | yes | an existing meetup id the caller can see (invite code known through `GET`); unknown → `UNKNOWN_REFERENCE` |
| `name` | string | yes | 1–30 |
| `free_slots` | list of moments | no (default `[]`) | each one of the meetup's `slots`; ≤ 10 |
| `area` | string | no | closed set (§3.0) or `""` |
| `budget` | string | no | closed set or `""` |
| `favourite` | string | no | ≤ 80 |
| `dietary` | string | no | ≤ 120 |

`id`, `rsvp`, `source`, `created_at`, `updated_at` may be sent and are **ignored** (initial `rsvp` `pending`, source `app`) — the DATA-005 pt 4 exception to §2.5. `contact` is never sent (device-only).
Header `X-Edit-Token` may carry the token of a person who already exists under that name without a response (e.g. ordered first); then no new token is issued.

**Success** — `201`, `Location: /v1/responses/{id}`, body = the Response record **plus `edit_token`** (the raw token, returned only when this call created the person; the client must store it) — the one place a token is ever shown.

| Code | HTTP | Trigger |
|---|---|---|
| `VALIDATION_FAILED` | 422 | field rules above; `free_slots[i]` not a slot of the meetup (`NOT_IN_MEETUP`); `meetup` unknown |
| `CONFLICT` | 409 | `SURVEY_CLOSED` (status is not `polling`); `NAME_TAKEN` — the name (by `name_key`) is already on the meetup and the request's token does not own it, or it already has a response |
| `RATE_LIMITED` | 429 | the 21st add request in an hour from one address |

The person and the response are created in one transaction; two devices claiming one free name at once: the first insert wins, the second is `409 NAME_TAKEN`.

#### `PUT /v1/meetups/{id}/answers/{name}` — a guest changes their own answer
**Purpose** — replace the answer fields of one's own response. **Traces to** — MTG-004 pt 3, MTG-005. **Auth** — guest credential rule. Not an add (no rate limit).

**Request** — `free_slots`, `area`, `budget`, `favourite`, `dietary`, all required (the whole answer is replaced; send `""`/`[]` for empty). Name and RSVP cannot be changed here. **Success** — `200`, the Response record (with `dietary`, being the author's).

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | missing/wrong token for an existing name (never 401) |
| `NOT_FOUND` | 404 | unknown meetup; the name is not on it or has no response yet |
| `VALIDATION_FAILED` | 422 | as the create |
| `CONFLICT` | 409 | `SURVEY_CLOSED` once the time is locked |

Idempotent. There is no delete for guests (the generic `DELETE` answers 401).

#### `PUT /v1/meetups/{id}/rsvps/{name}` — going or not going
**Purpose** — set one's own RSVP. **Traces to** — MTG-006, MTG-011. **Auth** — guest credential rule.
**Request** `{"rsvp": "going" | "not-going"}` (`pending` cannot be set: `422 NOT_ALLOWED`). **Success** — `200` `{"name","rsvp"}`; `201` plus `edit_token` when the name had no person yet and this press created a response (name only, other fields empty; counts as **one add request** toward the limit; the person is added to `people`).

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | missing/wrong token for an existing name; the organizer pressing for a guest's name |
| `NOT_FOUND` | 404 | unknown meetup |
| `VALIDATION_FAILED` | 422 | `rsvp` missing or outside the set; `name` over 30 |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` (status `polling`); `MEETUP_SETTLED` (read-only once settled) |
| `RATE_LIMITED` | 429 | only on the creating press |

Idempotent when the person exists.

#### `GET /v1/meetups/{id}/name-checks`
**Purpose** — "taken or free", with no record returned. **Traces to** — ORD-003 pt 5, MTG-004 pt 5, DATA-003 pt 4. **Auth** — the invite code or an organizer/admin session.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `name` | query | string | yes | 1–30 |
| `code` | query | string | one of `code` or session | must equal the meetup's code |

Optional `X-Edit-Token`. **Success** — `200` `{"name": "Khanh", "name_state": "FREE" | "TAKEN" | "YOURS"}` — `YOURS` when the token owns that name, `TAKEN` when the name is on the meetup otherwise.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | unknown meetup, wrong code, or no code and no organizer/admin session |
| `VALIDATION_FAILED` | 422 | `name` missing or over 30; undefined parameter |

#### `GET /v1/meetups/{id}/results`
**Purpose** — the organizer's tally per time slot and the four summary tiles. **Traces to** — MTG-008, MTG-009, MTG-011. **Auth** — organizer of `{id}` or admin.

**Success** — `200`

```json
{
  "answered": 4, "total_people": 5,
  "slots": [ { "starts_at": "2026-12-26T15:00:00+07:00", "free_count": 3, "free_names": ["Lan","Khanh","Mai"], "is_best": true } ],
  "areas": [ { "value": "District 1", "count": 3 } ],
  "budgets": [ { "value": "40-60", "count": 2 } ],
  "favourites": [ { "value": "cà phê sữa", "count": 2 } ],
  "dietary": [ { "name": "Linh", "text": "no peanuts" } ],
  "people": [ { "name": "Lan", "rsvp": "going" } ],
  "rsvp_summary": { "going": 2, "not_going": 1, "pending": 2 }
}
```

`slots` in the order proposed; `is_best` marks every slot with the highest `free_count` when at least one answer exists (none when nobody answered); the client preselects the earliest. `answered` = responses with at least a survey answer plus any response; `total_people` = people on the meetup. `areas`, `budgets`, `favourites` ranked by count then value, top four, empty values left out; `dietary` lists each person who gave a note, in people order; `people[].rsvp` is `pending` for a person without a response.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `PERMISSION_DENIED` | 403 | a guest edit token sent without a session (it never opens this route) |

#### `POST /v1/meetups/{id}/lock`
**Purpose** — lock one proposed time and a venue. **Traces to** — MTG-010. **Auth** — organizer of `{id}` or admin.
**Request** `{"final_slot": moment, "venue": venue id}`, both required. **Success** — `200`, **Meetup — full** with `status: "scheduled"`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `VALIDATION_FAILED` | 422 | `final_slot` not one of the meetup's slots (`NOT_IN_MEETUP`); `venue` unknown (`UNKNOWN_REFERENCE`); either missing |
| `CONFLICT` | 409 | `ALREADY_LOCKED` — status is not `polling` (two locks at once: the conditional `UPDATE … WHERE status='polling'` lets one through) |

Cannot be undone from the screens.

#### `PUT /v1/meetups/{id}/reminder-channel`
**Purpose** — save how reminders will go out (nothing is sent: AFTER LAUNCH). **Traces to** — MTG-012. **Auth** — organizer of `{id}` or admin.
**Request** `{"reminder_channel": "email" | "zalo"}`. **Success** — `200`, **Meetup — full**.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `VALIDATION_FAILED` | 422 | value outside the set (e.g. `sms`), field `reminder_channel` |

Idempotent.

### 3.6 Drink orders (module `orders`)

#### `POST /v1/orders` — a guest sends their order (public add)
**Purpose** — the first send of a cart under a name. **Traces to** — ORD-002, ORD-003, DATA-005 pt 1–2. **Auth** — none (admin allowed, without the limit and without a token issued).

Two body shapes, chosen by which key is present — exactly one of `lines` or `item`:
- **Cart (visitors and organizers)**: `{"meetup": id, "person": name, "lines": [ line… ]}`, 1–20 lines, stored **all or none**.
- **Single line (admin only; the management list's form)**: the flat fields `meetup`, `person`, `item`, `size`, `sugar`, `ice`, `note`, `qty`. A visitor sending it gets the same 422 as a cart without `lines`.

| Line field | Type | Required | Constraints |
|---|---|---|---|
| `item` | string | yes | a menu item of **the meetup's locked venue** (`UNKNOWN_REFERENCE` otherwise) |
| `size` | string | yes | `M` \| `L`; `L` only when the item's `size_up` > 0 (`NOT_ALLOWED`, `lines[i].size`) |
| `sugar` | int | yes | 0, 30, 50, 70, 100 |
| `ice` | string | yes | `none`, `less`, `regular`, `hot` |
| `note` | string | no | ≤ 50 |
| `qty` | int | yes | 1–20 |

`person` 1–30 chars. A browser-sent `price`, `id`, `source`, `updated_at` is **ignored** (DATA-005 AC-5); the stored `price` is always the item's `price` (+ `size_up` for L) at the moment of sending. Identical lines in one cart (same item, size, sugar, ice, note) are merged by summing `qty` (> 20 → `422 OUT_OF_RANGE` on `qty`).

**Success** — `201`, body `{"items": [Order line…], "edit_token": "…"}`; `edit_token` is present only when this call created the person (otherwise the caller's own token is already on the device). Adds the name to `people` if absent.

| Code | HTTP | Trigger |
|---|---|---|
| `VALIDATION_FAILED` | 422 | any line rule; `lines` empty or over 20 (`TOO_MANY`, field `lines`); `person` empty/over 30 (field `person`); `meetup` unknown |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` (status `polling`: no venue); `ORDERS_LOCKED` (status `orders-locked` or `settled`); `NAME_TAKEN` — the name is on the meetup and the token does not own it, or the person already has lines (use the `PUT`) |
| `RATE_LIMITED` | 429 | the 21st add request in an hour — the whole cart counts as one |

Checks run in the order 422 → 409 `NOT_LOCKED_YET`/`ORDERS_LOCKED` → 409 `NAME_TAKEN`, so a guest composing while the organizer locks gets `ORDERS_LOCKED`.

#### `PUT /v1/meetups/{id}/orders/{name}` — a guest replaces their own order
**Purpose** — replace every earlier line of one person in one step. **Traces to** — ORD-004. **Auth** — guest credential rule. Not an add (no limit).
**Request** `{"lines": [ line… ]}`, 1–20 (an order can never be sent empty). **Success** — `200` `{"items": [Order line…]}` — old lines deleted and new ones inserted in one transaction.

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | missing/wrong token (organizer included, for a guest's name) |
| `NOT_FOUND` | 404 | unknown meetup; the name is not on it or has no lines yet (the first send is the `POST`) |
| `VALIDATION_FAILED` | 422 | as the `POST` line rules |
| `CONFLICT` | 409 | `NOT_LOCKED_YET`; `ORDERS_LOCKED` |

Idempotent. A guest reads their own lines back with `GET /v1/orders?meetup={id}` and `X-Edit-Token` (§3.2).

#### `GET /v1/meetups/{id}/order-totals`
**Purpose** — the organizer's totals by person and by drink. **Traces to** — ORD-005. **Auth** — organizer of `{id}` or admin.

**Success** — `200`

```json
{
  "cups": 3, "total": 115000,
  "by_person": [ { "name": "Khanh", "total": 45000,
      "lines": [ { "item": "ca-phe-sua", "item_name": "Cà phê sữa", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1, "price": 45000, "line_total": 45000 } ] } ],
  "waiting_for": ["Mai"],
  "by_drink": [ { "item": "ca-phe-sua", "item_name": "Cà phê sữa", "size": "M", "sugar": 50, "ice": "regular", "cups": 2, "for": ["Khanh","Lan"], "amount": 80000 } ]
}
```

`by_person` sorted by name; `waiting_for` = people with no lines, in people order; `by_drink` groups identical cups (same item, size, sugar, ice; notes excluded), most cups first, ties by `item_name` then `item`. `total`/`amount` are the sums of stored `price × qty`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `PERMISSION_DENIED` | 403 | edit token without a session |

#### `POST /v1/meetups/{id}/lock-orders`
**Purpose** — "Chốt order": fix the orders. **Traces to** — ORD-006. **Auth** — organizer of `{id}` or admin. No body (`{}` required; anything else is 400). **Success** — `200`, **Meetup — full** with `status: "orders-locked"` and `orders_locked_at` set. **Idempotent**: already `orders-locked` or `settled` answers `200` unchanged. From then on every write of `orders` answers `409 ORDERS_LOCKED`, whoever sends it (guest `POST`/`PUT`, the organizer's own, not the admin's generic routes).

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` |

### 3.7 Bill, shares and QR (module `billing`)

**Share rule** (normative: BILL-002 and its AC-1…AC-15 are the test vectors). `to_pay = max(0, bill_total + ship − discount + tip)`. `ordered_i` = Σ `price × qty` of person *i*'s lines. All arithmetic is integer, done in `math/big` (a product of two 10¹²-scale amounts overflows int64). *Orders mode*: exact share = `to_pay × ordered_i / Σordered` (all-zero orders behave as *equal*); *equal mode*: `to_pay / n`. Every non-payer's share is the exact share **rounded up to the next 1.000 ₫**; the payer's share is `to_pay − Σ(others)`; when that is negative the payer gets 0 and the excess is given back from the others in 1.000 ₫ steps, one per person, starting with the largest round-up (ties: lower in `people` first), until Σ(others) ≤ `to_pay`, the remainder going to the payer (< 1.000 ₫). *Custom mode*: the typed `custom_share` of each person is the share and nothing is adjusted. The payer is the meetup's `payer` (the organizer). When `bill_total = 0` **no bill is saved**: shares are computed on the fly with `Σordered` as the bill (and the same `ship/discount/tip`), nothing is stored, and `is_bill_saved` is `false`.

#### `GET /v1/meetups/{id}/split`
**Purpose** — the organizer's split page. **Traces to** — BILL-001, BILL-002, BILL-003, BILL-005 pt 3. **Auth** — organizer of `{id}` or admin.

**Success** — `200`

```json
{
  "meetup": "m-reunion", "title": "Reunion", "payer": "Mai", "status": "orders-locked",
  "bill_total": 850000, "ship": 20000, "discount": 50000, "tip": 30000, "split_mode": "equal",
  "is_bill_saved": true, "order_sum": 115000, "to_pay": 850000,
  "shares_total": 850000, "gap": 0,
  "collected": 211000, "unpaid_count": 3,
  "shares": [ { "name": "Khanh", "is_payer": false, "ordered_amount": 45000, "custom_share": 0, "share": 213000,
                "is_paid": false, "qr_state": "READY", "qr_payload": "000201…6304ABCD" } ]
}
```

`gap` = `to_pay − shares_total` (positive: "short", negative: "over"; always `0` outside `custom`). `collected` = Σ shares of people with `is_paid` (the payer always counts). `unpaid_count` = non-payers not ticked. `shares` in `people` order. `qr_state` is evaluated in this order: `NOTHING_TO_TRANSFER` (the person is the payer, is paid, or their share is 0) → `MISSING_ACCOUNT` (the organizer's account has no bank and number) → `READY`; `qr_payload` is non-null only for `READY`: the VietQR string (EMVCo tag 38, NAPAS `A000000727` / `QRIBFTTA`, CRC16-CCITT-FALSE) built by the **same algorithm as `src/lib/vietqr.ts`** — amount = the share, note = the meetup title folded to ASCII ≤ 25 chars; one shared test vector is committed on both sides. The bank, number and holder are never fields of this body.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's (`We could not find this meetup`) |
| `PERMISSION_DENIED` | 403 | edit token without a session |

#### `PUT /v1/meetups/{id}/split`
**Purpose** — save the money and the way to share it; the server recomputes and stores every `share_amount`. **Traces to** — BILL-001, BILL-002. **Auth** — organizer of `{id}` or admin. Every change of the page is one call (the whole panel is replaced).

| Field | Type | Required | Constraints |
|---|---|---|---|
| `bill_total`, `ship`, `discount`, `tip` | int | yes | whole VND 0–999999999999; a fraction or negative is `422` |
| `split_mode` | string | yes | `orders` \| `equal` \| `custom` |
| `custom_shares` | list | yes (may be `[]`) | ≤ 60 items `{"name": string, "amount": int}`; `name` must be on the meetup, unique; `amount` 0–999999999999. Kept in every mode so switching mode does not lose typing |

**Success** — `200`, the same body as `GET`. After saving, the server re-evaluates the status: settled when `to_pay > 0`, a bill is saved (`bill_total > 0`), the shares add up (`gap = 0`) and every non-payer is ticked; and back from `settled` when that no longer holds (§3.0). Allowed in `scheduled`, `orders-locked` and `settled`.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `VALIDATION_FAILED` | 422 | a money field negative, fractional or above the cap (`OUT_OF_RANGE`, its field); `split_mode` outside the set; `custom_shares[i].amount` out of range or `.name` not on the meetup (`NOT_IN_MEETUP`) or repeated |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` |

Idempotent.

#### `PUT /v1/meetups/{id}/payments/{name}`
**Purpose** — tick or untick that a person has paid. **Traces to** — BILL-003. **Auth** — organizer of `{id}` or admin; a guest token answers 403.
**Request** `{"is_paid": true | false}`. **Success** — `200`, the same body as `GET …/split` (so the progress and the status are those the server decided). Re-evaluates settled/unsettled as above.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `PERMISSION_DENIED` | 403 | a guest edit token (a guest cannot tick) |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `VALIDATION_FAILED` | 422 | `is_paid` missing/not boolean; `{name}` is not on the meetup (field `paid`, `NOT_IN_MEETUP`) |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` |

Idempotent. The payer's own tick may be stored but never changes anything (the payer always counts as paid).

#### `GET /v1/meetups/{id}/shares/{name}` — "My share"
**Purpose** — a guest's own amount, paid state, drinks and QR. **Traces to** — BILL-004, BILL-005. **Auth** — the edit token of `{name}`, or the organizer's session when `{name}` is the payer, or the admin.

**Success** — `200`

```json
{
  "meetup": "m-sat", "title": "Saturday catch-up", "payer": "Mai", "name": "Khanh",
  "amount": 213000, "is_paid": false, "is_payer": false, "is_bill_saved": true,
  "lines": [ { "item_name": "Cà phê sữa", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1, "price": 35000 } ],
  "qr_state": "READY", "qr_payload": "000201…"
}
```

Only this person's data; `lines` is `[]` when they ordered nothing. No bank, account number or holder field exists in the answer; the payload is returned only to a caller holding this name's token (or the payer's organizer session for the payer's own card, which is `NOTHING_TO_TRANSFER`).

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | missing/wrong token for this name (no amount, no payload) |
| `NOT_FOUND` | 404 | unknown meetup; `{name}` is not on it |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` |

### 3.8 Habits (module `habits`)

#### `GET /v1/habits`
**Purpose** — the signed-in organizer's personal statistics. **Traces to** — HAB-001…HAB-006. **Auth** — organizer. A person is the account's `name_key` matched against `meetup_people.name_key`.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `person` | query | string | no | omitted = the caller; present it must equal the caller's name (by `name_key`) or the answer is 403 |

**Success** — `200`

```json
{
  "person": "Lan",
  "figures": { "meetups": 5, "times_paid": 2, "you_owe": 75000, "owed_to_you": 55000 },
  "free_grid": [ { "day": 5, "part": "AFTERNOON", "count": 3 } ],
  "top_drinks": [ { "name": "Cà phê sữa", "cups": 4 } ],
  "top_venues": [ { "venue": "hem-24", "name": "Hem 24", "visits": 3 } ],
  "you_owe": [ { "meetup": "m-fri", "title": "Friday drinks", "payer": "Mai", "amount": 40000 } ],
  "owed_to_you": [ { "meetup": "m-fri", "title": "Friday drinks", "person": "Khanh", "amount": 35000 } ],
  "history": [ { "meetup": "m-fri", "date": "2026-12-26T15:00:00+07:00", "title": "Friday drinks", "venue": "hem-24", "venue_name": "Hem 24", "people_count": 4, "bill_total": 850000, "still_owe_count": 0 } ]
}
```

`free_grid` always has 21 entries (`day` 0 = Monday … 6 = Sunday, `part` `MORNING` before 12:00 | `AFTERNOON` 12:00–16:59 | `EVENING` from 17:00, all on the Vietnam clock); `count` = free ticks in the person's answers on those cells plus one per settled meetup locked in the cell. `top_drinks` ≤ 5 (cups summed across sizes per drink name; ties by name); `top_venues` ≤ 10 (settled meetups only; ties by name); `you_owe`/`owed_to_you` are the meetups with a saved bill (`bill_total > 0`) in status `orders-locked` or `settled`, non-payer, not ticked, never the payer's own share, each capped at 200 rows and summing to the two figures; `history` is the person's **settled** meetups, newest first by `final_slot`, capped at 500; `still_owe_count` is the number of unticked non-payers (the page writes "All paid" for 0). Never includes another person's dietary text, bank detail or share outside the person's own meetups.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no organizer session |
| `PERMISSION_DENIED` | 403 | `person` is someone else |
| `VALIDATION_FAILED` | 422 | an undefined query parameter; `person` over 60 chars |

Target p95 800 ms for a person with 200 meetups on 10,000.

#### `GET /v1/habits/suggestion` — P3, built by the last plan item
**Purpose** — one suggested day-and-part and one venue with reasons. **Traces to** — HAB-007. **Auth** — organizer; same `person` rule as above. The route is **reserved**: until the story lands it answers `404 NOT_FOUND`; adding it is additive.
**Success** — `200` `{"day": 5, "part": "AFTERNOON", "time_reason": "…", "venue": "hem-24", "venue_name": "Hem 24", "venue_reason": "…", "answers_free": 7, "answers_total": 9, "visits": 3, "budget": "40-60" | null}` — the reasons are display text; the counts are the contract.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session |
| `PERMISSION_DENIED` | 403 | `person` is someone else |
| `NOT_FOUND` | 404 | fewer than two settled meetups of the caller (no panel), or the story is not built yet |

Read-only: creates, saves and sends nothing.

### 3.9 What has no endpoint

| Requirement | Why |
|---|---|
| ADM list screens (six management lists) | They are the generic routes of §3.2 with the admin session |
| MTG-007 add to my calendar | `.ics`/Google links built in the browser from the locked slot (`src/lib/calendar.ts`); no key, no request |
| MTG-012 sending reminders, MTG-013 Google Calendar event and email invites | AFTER LAUNCH — drawn in `<AfterLaunch>`; no endpoint, table, job or key; only the channel is saved (§3.5) |
| BILL-006 `/split` calculator | Computed in the browser; its starting rows read the sample meetup `m-reunion` through `GET /v1/orders?meetup=m-reunion` and `GET /v1/meetups/m-reunion` |
| SITE-001, 002 (layout), 008, 009, SITE shell, policies, not-found | Presentation / static `content.json` words; the cart badge is the browser's own draft (ORD-003 pt 7) |
| SITE-005 survey-results band | Tallies the sample meetup's responses read through `GET /v1/responses?meetup=m-sat` (sample records are public, `dietary` removed); `/results` is organizer-only |
| SITE-003 live figures | `total` of `GET /v1/venues?limit=1` and `GET /v1/menu_items?limit=1` |

## 4. Asynchronous work

| Name | Trigger | Payload | Retry | Backoff | Dead letter | Idempotent |
|---|---|---|---|---|---|---|
| Idle-session purge | in-process ticker, hourly, started by `main` | `DELETE FROM sessions WHERE last_used_at < $1` (30 days before `bizclock.Now()`) | next tick | — | none | yes |

No queue, no worker and no reminder job exist: sending reminders and the Google Calendar event are AFTER LAUNCH. Expiry is judged on every read; the purge only reclaims space, so a missed tick has no visible effect. The job stops with the process (context cancelled on shutdown).

## 5. External integrations

| System | Purpose | Protocol | Timeout | Retry | On failure | Secrets |
|---|---|---|---|---|---|---|
| PostgreSQL 16 | all storage | pgx pool | 5 s per statement; start-up waits for the database (`db.Open`) | none in handlers (a transaction is retried by the user, not the code) | `503 UNAVAILABLE` for a refused connection / shutdown, `500 INTERNAL` otherwise; the user sees "try again" | `DATABASE_URL` |
| Upload directory / `STORAGE_URL` | picture files | local filesystem (or a public host the admin serves) | 30 s per upload | none | `500 INTERNAL`; the picture field keeps its old value | `UPLOAD_DIR`, `STORAGE_URL` (no credentials) |

**There is no third-party call.** Google Calendar, email, Zalo and any payment gateway are AFTER LAUNCH: no key is requested, no callback address needs registering at a provider (no `request_setup`), no endpoint exists. A transfer is outside the app and is marked by the organizer.

Credentials the service reads (all in `code/backend/.env.example`, no values): `DATABASE_URL`, `PORT`/`APP_PORT`, `APP_ENV`, `BUSINESS_TIMEZONE` (`Asia/Ho_Chi_Minh`), `UPLOAD_DIR`, `STORAGE_URL`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `ORGANIZER_EMAIL`, `ORGANIZER_PASSWORD`. The last four are declared with `request_secret` and filled by the system; the backend creates or updates each account at start from them and skips a pair that is empty. There is no default password in the source.

## 6. Non-functional targets

| Aspect | Target |
|---|---|
| p95 latency (read) | 200 ms for lists and by-id reads; 800 ms for `/v1/admin/overview` (10,000 meetups, 100,000 orders) and `/v1/habits` (200 meetups for the person, 10,000 meetups in all) |
| p95 latency (write) | 300 ms (sign-in/sign-up are bcrypt-bound, ≤ 600 ms) |
| Availability | single replica; readiness is `/healthz` after migrations |
| Rate limit | §2.7 |
| Payload cap | 64 KiB JSON, 5 MB upload |
| Timeout (inbound) | 15 s handler, 30 s upload, 5 s header read |

## 7. Observability

- One structured log line per request: `request_id`, method, path **pattern** (not the raw path, which holds names), status, duration ms, caller kind (`admin` | `organizer` | `guest` | `anonymous`) — never the account email.
- Metrics per route pattern: request rate, error rate by `code`, duration histogram; 429 and 409 counted separately.
- Never logged: passwords, session cookies, `X-Edit-Token`, bank number/holder, `dietary` text, QR payloads, full request bodies. A guest's name appears in no log line.

## 8. Contract evolution

| Change | Additive or breaking | Migration path |
|---|---|---|
| This document (first version) | — | The frontend `src/data/index.ts` already speaks `{items,total,page,limit}` and `/api/v1/<collection>`; every module endpoint is new |
| Computed read-only `venues.drinks_from` | additive | Not in `schema.json`; the client may ignore it. The studio/admin form never sends it (read-only → 422 if sent) |
| `GET /v1/banks` | additive | Frontend keeps `src/lib/vietqr.ts` BANKS until the Account story switches over |
| Enum spellings kept as the SRS draws them (`polling`, `not-going`, `under-40`, `M`) instead of `UPPER_SNAKE` | recorded deviation | Fixed by the stored data and design; not changed |
| Moments with `+07:00`, money as VND integers, collections as `{items,…}`, offset paging with the `limit` clamp | recorded deviations | Forced by the SRS and the existing frontend data layer; changing any is breaking |
| New value in a closed set (`area`, `budget`, venue/item `kind`, status) | breaking for a client that switches on it | Clients treat unknown values as plain text; ship the server value and client rendering together |
| `GET /v1/habits/suggestion` | additive | Reserved path, answers 404 until HAB-007 lands |
| `orders_locked_at` on `meetups` | additive (database only) | `orders` story migration; not on the wire |
| Reminders, Google Calendar event, online payment | additive when built | New endpoints and new `request_secret`s then; none now |

Deprecation follows the conventions: `Deprecation` header and a date, replacement shipped first, `410` only after the date.

## 9. Open questions

| Question | Owner | Blocking |
|---|---|---|
| `meetups.orders_locked_at` is needed so "a tick removed on a settled meetup returns to `orders-locked` if orders were locked, else `scheduled`" (BILL-003 pt 4) is decidable; the ERD has no such column. Proposed: add it in the `orders` story's migration | TL (ERD extension at the orders story's step 6) | no — until then the revert is `scheduled` |
| The SRS lets a bill be saved while orders are still open, so a later order write can make the stored `share_amount` (orders mode) stale | TL | no — decided: `GET …/split` and `GET …/shares/{name}` compute shares live from the current orders; the stored `share_amount` is refreshed by `PUT …/split`, `PUT …/payments/{name}` and `lock-orders`, and is what habits and the admin `outstanding_vnd` read; it is final once orders are locked |
| `ORD-004` AC says organizers cannot change a guest's order, but the organizer may order "as a guest": this document gives the organizer's own person the token flow of §3.5 (first write under their own name issues a token) | PM | no |
| Two people with one name merge in statistics and cannot both join one meetup (HAB open question 3, ERD `uq…name_key`) | PM | no |
| The client address behind the edge for the 20/h limit is the last `X-Forwarded-For` entry; if the deployment adds another proxy hop the limit would be shared by many guests | TL (deployment) | no |

## 10. Traceability

Every requirement that reads or writes data maps to at least one endpoint; every endpoint traces back. "—" means presentation only.

| Requirement | Endpoint(s) |
|---|---|
| SITE-001 shell | — (static; cart badge and account link read `GET /v1/sessions/current`) |
| SITE-002 hero | `GET /v1/drinks` |
| SITE-003 how it works | `GET /v1/venues?limit=1`, `GET /v1/menu_items?limit=1` (`total`) |
| SITE-004 venue row | `GET /v1/venues` (`drinks_from`) |
| SITE-005 survey band | `GET /v1/meetups/m-sat`, `GET /v1/responses?meetup=m-sat` |
| SITE-006 venues list | `GET /v1/venues?kind=` |
| SITE-007 venue detail | `GET /v1/venues/{id}`, `GET /v1/menu_items?venue=`, `GET /v1/venues` |
| SITE-008, SITE-009 | — (static words, not-found page) |
| DATA-001 seed | — (migration `20260102000200_seed_collections`); verified through `GET /v1/{collection}` |
| DATA-002 list | `GET /v1/{collection}` |
| DATA-003 one record + visibility | `GET /v1/{collection}/{id}`; name check `GET /v1/meetups/{id}/name-checks` |
| DATA-004 admin writes | `POST`, `PUT`, `DELETE /v1/{collection}[/{id}]` |
| DATA-005 public adds | `POST /v1/responses`, `POST /v1/orders` |
| DATA-006 upload | `POST /v1/uploads`, `GET /v1/files/{name}` |
| DATA-007 frontend data layer | — (client code over `GET`/`POST`/`PUT`/`DELETE /v1/{collection}`) |
| AUTH-001 sign up | `POST /v1/accounts` |
| AUTH-002 sign in | `POST /v1/sessions` |
| AUTH-003 session, sign-out | `GET`, `DELETE /v1/sessions/current` |
| AUTH-004 account page | `GET`, `PATCH /v1/accounts/me`, `GET /v1/banks` |
| ADM-001 admin sign-in | `POST /v1/admin/sessions`, `GET`/`DELETE /v1/admin/sessions/current` |
| ADM-002 admin only | every admin route's 401/403 (§3.2, §3.4) |
| ADM-003 overview | `GET /v1/admin/overview` |
| MTG-001 open a meetup | `POST /v1/my-meetups`, `GET /v1/venues` |
| MTG-002 invite code | `POST /v1/my-meetups` (code), `GET /v1/meetups?code=` |
| MTG-003 my meetups, history | `GET /v1/my-meetups`, `GET /v1/meetups` |
| MTG-004 invite page, survey | `GET /v1/meetups?code=`, `POST /v1/responses`, `PUT /v1/meetups/{id}/answers/{name}`, `GET /v1/responses?meetup=` |
| MTG-005 edit only own | the guest credential rule (§3.5) on every guest endpoint; `X-Edit-Token` |
| MTG-006 going / not going | `PUT /v1/meetups/{id}/rsvps/{name}` |
| MTG-007 add to calendar | — (browser-built links) |
| MTG-008 results per slot | `GET /v1/meetups/{id}/results` |
| MTG-009 allergies organizer-only | `GET /v1/meetups/{id}/results` (`dietary`), `dietary` rule on §3.2 reads |
| MTG-010 lock time and venue | `POST /v1/meetups/{id}/lock` |
| MTG-011 who is coming | `GET /v1/meetups/{id}/results` (`people`, `rsvp_summary`) |
| MTG-012 reminder channel | `PUT /v1/meetups/{id}/reminder-channel` (sending: AFTER LAUNCH, none) |
| MTG-013 Google Calendar event | — (AFTER LAUNCH, drawn only) |
| ORD-001 venue menu | `GET /v1/menu_items?venue=`, `GET /v1/meetups?code=` |
| ORD-002 options and pricing | the line rules of `POST /v1/orders` |
| ORD-003 cart and send | `POST /v1/orders`, `GET /v1/meetups/{id}/name-checks` |
| ORD-004 change own order | `PUT /v1/meetups/{id}/orders/{name}`, `GET /v1/orders?meetup=` with token |
| ORD-005 totals | `GET /v1/meetups/{id}/order-totals` |
| ORD-006 lock orders | `POST /v1/meetups/{id}/lock-orders` |
| BILL-001 bill entry | `GET`, `PUT /v1/meetups/{id}/split` |
| BILL-002 modes and rounding | `PUT /v1/meetups/{id}/split` (share rule §3.7) |
| BILL-003 mark paid, settle | `PUT /v1/meetups/{id}/payments/{name}`, `PUT …/split` |
| BILL-004 my share | `GET /v1/meetups/{id}/shares/{name}` |
| BILL-005 QR | `qr_state`/`qr_payload` of `GET …/split` and `GET …/shares/{name}` |
| BILL-006 quick splitter | — (browser only; reads sample orders via `GET /v1/orders?meetup=m-reunion`) |
| HAB-001…HAB-006 | `GET /v1/habits` |
| HAB-007 suggestion | `GET /v1/habits/suggestion` (reserved) |

**Every endpoint traces to a requirement:** §3.1 → DATA-006; §3.2 → DATA-002…005, SITE-*, MTG-003/008, ORD-001/005; §3.3 → AUTH-*; §3.4 → ADM-*; §3.5 → MTG-001…012; §3.6 → ORD-002…006; §3.7 → BILL-001…005; §3.8 → HAB-*.

