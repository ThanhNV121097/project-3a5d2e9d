# Service contract extension — Site data from the database (module `data`)

Story: `docs/data/stories/site-data-from-the-database.md` · Requirements: DATA-001 … DATA-007 · Tables: `docs/architecture/erd/site-data-from-the-database.md`

This file **extends** `docs/architecture/services.md` §3.1 (platform) and §3.2 (generic collections). It does not redefine the error envelope (§2.3), the pagination scheme (§2.4), the validation boundary (§2.5) or the rate limits (§2.7); it makes them executable for this story and records where the story needed a decision the merged text leaves open. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

There is no UI pull request, so there is no mock module. The "existing shape" the frontend renders is the old `src/data/index.ts` with `schema.json` and the six JSON files; it was read and judged. Where this file departs from it, the frontend change is named.

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | The merged text gives `POST /v1/responses` and `POST /v1/orders` to the `meetups` and `orders` stories, and has `data` call `meetups.AdminWrite` / `orders.AdminWrite`. Those stories merge after this one, yet SC-28, SC-34…37 must pass here | `data` ships a **baseline writer** for each of the six collections (admin create/replace/delete, and the two public adds) in `internal/data`, and takes them through one seam: `Deps.Writers map[string]Writer`. When the `meetups` / `orders` story lands it registers its own writer for `meetups`, `responses` / `orders` and the generic route calls that instead; the route, the credential check and the limiter stay in `data`. The baseline enforces schema-level rules only (types, lengths, closed sets, references, composite membership); it does **not** enforce the state rules (`SURVEY_CLOSED`, `NOT_LOCKED_YET`, `ORDERS_LOCKED`, item belongs to the locked venue, merging identical lines, `NAME_TAKEN` on a name that has a token, issuing an `edit_token`). Those arrive with the owning story | Waiting for the other stories: blocks this one on three unbuilt ones. Duplicating the routes in each story: `ServeMux` panics on a duplicate pattern |
| S2 | The admin and organizer sessions come from stories that merge later | `data` depends on two small interfaces and never on those packages (§2). `internal/server` is given an adapter by each of those stories (one line each). Until then the server wires `NoCredentials` (nobody is admin, nobody is signed in): every generic write answers 401, which is the safe failure | Importing `admin`/`auth` packages that do not exist yet |
| S3 | The frontend's `saveRecord` sends **the whole row** it was given (`id`, `updated_at`, `created_at`, `_source`, `code`, `price`, computed `drinks_from`…), but §2.5 refuses a readonly or unknown field with 422 | The strictness stays on the server. **`saveRecord` strips** what the server must not receive: the row's `id` goes to the URL; only keys that are non-readonly fields of that collection in `schema.json` are sent in the body, plus `_source` when present (admin only; ignored for anyone else). This is a rewrite inside `src/data/index.ts`, which the story owns; no component changes | Making the server ignore readonly fields: violates §2.5/DATA-004 pt 7 as written, and a typo in a field name would be silently dropped |
| S4 | Absent `final_slot` / `venue` on a meetup: services §3.0 says `null` | **The key is omitted** (see ERD §2). One exported serialiser, used by every endpoint that returns a meetup. Clients treat absent and `null` alike | `null`: `HistoryTable` formats `m.final_slot` unguarded; `null` reads as 1970 |
| S5 | One limiter or one per route | One shared `ratelimit.New(20, time.Hour)` in `Deps.Adds`, counted by `ratelimit.ClientIP(r)`; the `meetups` story's RSVP-that-creates uses the same instance (§2.7) | Two limiters: 40 adds an hour |
| S6 | Does a request refused with 422 use up the allowance? | **Not if it is refused before the store is reached** (case "21 lines": the allowance is not used, test-cases file). Order on a public add: (A) no-database checks — content type, JSON shape, field types and lengths, closed sets, `lines` count — then (B) `limiter.Allow` → 429, then (C) the transaction (references, rows). A failure in (C) (unknown meetup, name taken) has used one add. The admin session skips (B) | Counting at entry: a typo burns the allowance. Counting after the insert: a script gets unlimited attempts at the expensive part |
| S7 | `private` filters | A filter, range, sort or default-`q` scope on a private field (`meetups.bill_total/ship/discount/tip/split_mode/reminder_channel/paid`, `responses.dietary`) is **admin-only**: anyone else gets `422 NOT_ALLOWED` naming the parameter. Without this a visitor reads `bill_total` by probing `?bill_total_from=100000` | Applying the filter only to rows the caller may read in full: mixes two projections in one `total` and is easy to get wrong |
| S8 | The 429 body | `ratelimit.Refuse` writes the envelope without `request_id`. `data` calls `Limiter.Allow` itself (it must skip the admin) and answers with `apikit.Write(w, r, apikit.E(429, apikit.CodeRateLimited, …))` plus `Retry-After` in seconds, so every error carries its request id | Using `Wrap`: it would limit the owner (run ae9de8bf), and its body lacks `request_id` |
| S9 | `limit` above 100 and the admin's `pageSize: 200` (`admin/Form.tsx` loads ref choices with it) | The server clamps to 100 (merged §2.4). `useCollection` sends `limit = min(pageSize, 100)`. A ref select therefore offers at most the first 100 records of the referenced collection; today that is 5 venues, 30 menu items and the app's meetups. Raising this is a later story, not a silent bigger limit | A higher cap: breaks SC-8 and the deployment check |

## 2. Package seams (`internal/data`)

```go
// Register mounts every route of this file on mux. server.Handler gains the pool: Handler(pool, ping).
func Register(mux *http.ServeMux, d Deps)

type Deps struct {
    Pool    *pgxpool.Pool
    Creds   Credentials          // NoCredentials{} until admin/auth wire theirs
    Adds    *ratelimit.Limiter   // shared 20/hour public-add allowance (S5)
    Upload  upload.Store         // upload.FromEnv()
    Writers map[string]Writer    // optional overrides per collection (S1)
}

// Credentials is all `data` knows of the other two credential families.
type Credentials interface {
    IsAdmin(r *http.Request) (bool, error)               // the admin session (cookie chot_admin_session)
    Account(r *http.Request) (accountID string, ok bool, err error) // the organizer session (cookie chot_session)
}

// Caller is resolved once per request. PersonIDs holds the meetup_people ids whose
// edit_token_hash equals sha256(X-Edit-Token) (zero or one; looked up only for responses/orders).
type Caller struct {
    Admin     bool
    AccountID string
    PersonIDs []string
}
```

Resolution order is admin → organizer → token (merged §2.2). A request that carries both cookies is judged as admin. Tests use fakes of `Credentials`; SC-20, 21, 23, 27 and 30 are run against the fake now and re-run end to end when `admin` and `auth` land. SC-27 inserts a `meetup_people` row with `edit_token_hash = sha256(<known token>)` directly, because the `meetups` story issues tokens later.

**SQL rule.** Identifiers (table, column, join, order) come only from a per-collection allow-list of Go constants built from `schema.json`; values are always `$n` arguments. The one place that assembles a statement carries `//nolint:gosec // identifiers come from the allow-list`, so `golangci-lint` (G201/G202) stays on for everything else.

**Database errors.** `apikit.Classify` maps 23505 → 409 and 23514 → 422 only. `data` additionally maps `23503` (foreign key): on DELETE → `409 CONFLICT` with `REFERENCED` and a message naming the referencing table (found from the constraint's table via `pgconn.PgError.TableName`, never the SQL); on insert/update → `422` `UNKNOWN_REFERENCE` (a safety net; references are checked first). It never answers 500 for these.

## 3. Read-visibility rule (DATA-003 pt 4) as predicates

One Go function per collection returns a SQL predicate and, per row, which projection applies. Lists, by-id reads and every module endpoint of later stories reuse it; a record the predicate rejects is **404 by id and absent from a list**, and a list never answers 403.

| Collection | A row is readable when | Projection |
|---|---|---|
| `venues`, `menu_items`, `drinks` | always | every field (`_source`, `_picture` only for the admin) |
| `meetups` | `source = 'assumed'` OR caller is admin OR `account_id = caller.AccountID` (organizer signed in) OR `code = ANY(request code values)` (a `code=` list filter, or `?code=` on the record) | **full** for admin and the creating organizer; **public** for everyone else (`id, code, title, description, organizer, payer, status, slots, final_slot, venue, candidate_venues, people, updated_at`; no `bill_total, ship, discount, tip, split_mode, paid, reminder_channel`) |
| `responses`, `orders` | `source = 'assumed'` OR admin OR the row's meetup has `account_id = caller.AccountID` OR `person_id = ANY(caller.PersonIDs)` | `dietary` is present only for admin, the meetup's organizer and the author (`person_id` in `PersonIDs`); otherwise the key is omitted, **sample rows included** |

Consequences, each a test case: an anonymous `GET /v1/orders?meetup=<real id>` is `200` with `items: []`, `total: 0` (SC-25); `GET /v1/orders?meetup=m-fri` returns the sample orders in full (SC-24); a token holder sees only their own rows (`total` 1 of 2, SC-27); an organizer's meetup list is their own plus the samples and `total` counts only those (SC-26); a real meetup by id is 404 for no session and for another organizer, 200 public with the right `code`, 404 with a wrong one (SC-21, 22). Samples stop being readable the day the owner deletes them or changes their `source` (DATA-003 pt 4).

A meetup id is also the **capability to add** to it (S1): public adds need only that the meetup exists. Real meetup ids are `gen_random_uuid()::text` (not guessable) and are learned through `GET /v1/meetups?code=`.

## 4. Endpoints

Universal: `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint; `X-Request-Id` echoed; moments are RFC 3339 with `+07:00`; money is an integer of VND; ids are strings; an unknown `{collection}` is `404 NOT_FOUND` before anything else. The six names are `drinks`, `venues`, `menu_items`, `meetups`, `responses`, `orders`.

### 4.1 `GET /v1/{collection}` — list (extends services §3.2)

**Auth** none; result = rows the caller may read (§3). **Traces to** DATA-002, DATA-003 pt 4, SC-1…18, 24…27.

| Parameter | Rule |
|---|---|
| `page`, `limit` | decimal positive integers, each at most once; default 1 and 12; `limit` above 100 is **answered 100** and echoed. `0`, negative, `abc`, `1.5`, repeated → `422 INVALID_FORMAT` naming the parameter |
| `{field}` | any scalar schema field of the collection (also `id`); value compared for equality (exact, case-sensitive); repeat = any of; empty value = no filter. `number`/`price` values must be integers, `updated_at`/`final_slot` RFC 3339, else `422 INVALID_FORMAT`. For `ref` fields the value is the id; `name`/`person` compare `meetup_people.name` |
| `{field}_from`, `{field}_to` | inclusive range on `price`, `number` fields, `updated_at`, `final_slot`; empty = no bound; `from > to` is a valid, empty result. On any other field → `422 NOT_ALLOWED` |
| `q` | ≤ 80 characters (`TOO_LONG`). Split on whitespace; **every** word must occur, ignoring case and accents (`chot_unaccent(lower(col)) LIKE`, with `%`, `_`, `\` escaped), in at least one searched field |
| `search` | comma list of text/longtext field names that `q` searches; a name that is not a searchable field → `422 UNKNOWN_PARAMETER` naming `search`. Absent or empty = every `text`/`longtext` field that is not `readonly`, `hidden`, a `ref`, or private to this caller |
| `sort` | `field` ascending or `-field` descending, one field, any scalar schema field including `updated_at`; `id` is always appended. Absent or empty = `position, id` |
| `code` | `meetups` only (the invite code; repeated = any of). On another collection it is an unknown parameter |

Any other parameter → `422 UNKNOWN_PARAMETER` naming it; a list-typed field (`good_for`, `slots`, `candidate_venues`, `people`, `paid`, `free_slots`) or a private field for a non-admin → `422 NOT_ALLOWED` naming it. All problems of one request are returned together in `details`.

**Success** `200` `{ "items": [record…], "total": n, "page": p, "limit": l }`. `total` counts every readable match (a separate `COUNT` with the same predicate). A page past the last is `items: []` with `total` unchanged; no match is `200`, `items: []`, `total: 0`. Record fields are the JSON's field names (merged §3.0 shapes); list fields are JSON lists, assembled for the whole page with **one batched query per child table** (`WHERE meetup_id = ANY($1)`), never one per row.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | unknown collection |
| `VALIDATION_FAILED` | 422 | the parameter rules above; `details[].code` ∈ `INVALID_FORMAT`, `UNKNOWN_PARAMETER`, `NOT_ALLOWED`, `TOO_LONG` |

**Performance.** `limit=12` on `venues` ≤ 300 ms and `q=` over 10,000 rows ≤ 500 ms at p95: one statement for the page, one for the count, three or four small ones for child lists; each under the request context with a 5 s statement timeout. `idx_*_updated_at_id` and `idx_*_position_id` (ERD §3) serve the two default orders.

### 4.2 `GET /v1/{collection}/{id}` — one record

**Auth** none; visibility as §3. Extra query parameter on `meetups` only: `code=<invite code>`, which must equal the record's code; any other parameter → `422 UNKNOWN_PARAMETER`. **Success** `200` the record in the projection of §3. **Traces to** SC-19…23.

| Code | HTTP | Trigger |
|---|---|---|
| `NOT_FOUND` | 404 | unknown collection or id; a row the caller may not read; a wrong `code` |
| `VALIDATION_FAILED` | 422 | an undefined query parameter |

### 4.3 `POST /v1/{collection}` — the owner adds a record

**Auth** admin. **Order of checks:** (1) credential: no admin session → `401 UNAUTHENTICATED` if no organizer session either, `403 PERMISSION_DENIED` with one — an edit token is never accepted; (2) `Content-Type: application/json` else `400 MALFORMED_REQUEST`; (3) body ≤ 64 KiB decoded into a map; (4) validation, all problems together; (5) one transaction.

Request: the collection's non-readonly schema fields (merged §3.2 and ERD §2), plus optional `_source`. Not accepted: `id`, `code`, `updated_at`, `created_at`, orders `price` (`422 NOT_ALLOWED`), any name the schema lacks (`422 UNKNOWN_FIELD` — the DATA-004 exception to §2.5's 400). Required fields per `schema.json` (`required: true`) → `422 REQUIRED`. Text over its `max` → `422 TOO_LONG` (characters, after trimming); a value outside `options` → `422 NOT_ALLOWED`; a `ref` that points nowhere → `422 UNKNOWN_REFERENCE`; wrong JSON type for the field → `422 INVALID_FORMAT`.

The server makes `id` (`gen_random_uuid()::text`), `position` (`COALESCE(MAX(position), -1) + 1`), `source` (`_source` when the admin sent one, else `app`), `created_at`/`updated_at` (`bizclock.Now()`), a meetup's `code`, an order's `price`, a response's person row. **Success** `201`, `Location: /v1/{collection}/{id}`, body = the stored record as the admin reads it.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session. **Exception:** `POST /v1/responses` and `POST /v1/orders` take visitors (§4.7) |
| `PERMISSION_DENIED` | 403 | an organizer session |
| `NOT_FOUND` | 404 | unknown collection |
| `MALFORMED_REQUEST` | 400 | not JSON, wrong content type, body over 64 KiB |
| `VALIDATION_FAILED` | 422 | the rules above (`REQUIRED`, `TOO_LONG`, `NOT_ALLOWED`, `UNKNOWN_FIELD`, `UNKNOWN_REFERENCE`, `NOT_IN_MEETUP`, `OUT_OF_RANGE`, `INVALID_FORMAT`, `NOT_UNIQUE`, `TOO_MANY`) |
| `CONFLICT` | 409 | a person's name already on the meetup with a response (`NAME_TAKEN`) |

Nothing is stored on any 4xx (one transaction, validation first). The database CHECKs are the second line: a CHECK that still fires is `422` through `apikit.Fail` (SC-4).

### 4.4 `PUT /v1/{collection}/{id}` — the owner replaces a record

**Auth** admin; **`401` with no session whether or not an edit token is sent, and even for an unknown id** (the credential is judged before the id is looked up; the deployment's go-live check sends exactly this); `403` for an organizer. Body and validation as `POST`. A writable field absent from the body is reset to its default (`''`, `0`, `[]`); `_source`, `position` and `created_at` are kept when not sent. `updated_at` is set to `bizclock.Now()`. List fields of a meetup are applied as the diff of ERD §2 (kept rows keep their id, token, paid tick and share), in one transaction; a response or order's `name`/`person` changes the person row (rename). **Success** `200` the record. Last write wins; idempotent. **Traces to** SC-28, 29, 30, 31, 32.

Errors as `POST`, plus `404 NOT_FOUND` for an unknown id **after** the credential passes, and `422` `NOT_IN_MEETUP` when `final_slot` is not among the resulting `slots` or a `paid`/response name is not among the resulting `people`.

### 4.5 `DELETE /v1/{collection}/{id}`

**Auth** admin (401 / 403 as above, judged first). **Success** `204`, then the id is `404`. `404 NOT_FOUND` for an unknown id. `409 CONFLICT` with `details[].code = REFERENCED` and a message naming the referencing table when the row is still used: a venue by `menu_items`, `meetups.venue` or `meetup_candidate_venues`; a menu item by `orders`. Deleting a meetup also deletes its slots, candidate venues, people, responses, ticks and orders (ERD cascade; stated blast radius). Deleting a `responses` or `orders` row leaves the person row. **Traces to** SC-28, 29, 33.

### 4.6 `POST /v1/uploads` — a picture

**Auth** admin (`401` none, `403` organizer). `multipart/form-data`, part `file`, handled by `upload.FromEnv().FromRequest(w, r, "file")`: type sniffed from the bytes, ≤ 5 MB, resized, stored as WebP. **Success** `201` `{"url": "<STORAGE_URL>/<name>.webp"}` or, without a storage host, `{"url": "/api/v1/files/<name>.webp"}`. `422 VALIDATION_FAILED` for a missing part (`REQUIRED`), a non-image (`INVALID_FORMAT`) or an oversize file (`OUT_OF_RANGE`) — `upload.Status(err)` maps these. Handler timeout 30 s. The returned url is what the record's `image` field stores; seeded pictures keep `/images/…` (SC-38).

### 4.7 `GET /v1/files/{name}`

Mounted with `upload.FromEnv().Files()` at `GET /v1/files/`; `apikit.PathGuard` already answers `404` for a name that climbs. `200 image/webp`, `Cache-Control: public, max-age=31536000, immutable`.

### 4.8 Public adds — `POST /v1/responses` and `POST /v1/orders`

**Auth** none (the admin session is also accepted and is never limited; an organizer session is treated as a visitor and limited). These are the only generic writes a visitor makes, and only `POST`; `PUT`/`DELETE` on them stay admin-only (401). The `meetups` / `orders` stories own the full rules of services §3.5 / §3.6 and replace the baseline through `Deps.Writers` (S1); this section is what **this story** delivers and tests. Order of work is S6: (A) no-database checks, (B) limiter, (C) transaction.

**`POST /v1/responses`** — body fields `meetup` (required), `name` (required, 1–30), `free_slots`, `area` (closed set or `""`), `budget` (closed set or `""`), `favourite` (≤ 80), `dietary` (≤ 120). `id`, `rsvp`, `source`, `_source`, `created_at`, `updated_at` are **accepted and ignored** (stored: new id, `rsvp = 'pending'`, `source = 'app'`); any other undefined field is `400 MALFORMED_REQUEST` with `UNKNOWN_FIELD` (merged §2.5 second exception; `apikit.Decode` into a struct does this). (C) creates the `meetup_people` row for the name if the meetup has none (position = max + 1), inserts the response and its ticks (each must be one of the meetup's slots, `422 NOT_IN_MEETUP`). `201`, body = the Response record **without** `edit_token` (baseline; the `meetups` story adds it).

**`POST /v1/orders`** — body `{ "meetup", "person", "lines": [ {item, size, sugar, ice, note, qty}… ] }`, 1–20 lines. `id`, `price`, `source`, `_source`, `created_at`, `updated_at` are ignored at the top level and in each line; other undefined fields are `400`. A visitor's flat single-line body (no `lines`) is `422 REQUIRED` on `lines`; the flat form belongs to the admin's generic `POST` (§4.3), which always prices from the menu. An empty `lines` is `422 REQUIRED` on `lines`; more than 20 is **`422 TOO_MANY` naming `lines`**, refused in (A), nothing stored, no allowance used. Each line: `item` an existing menu item (`UNKNOWN_REFERENCE`, field `lines[i].item`), `size` `M`|`L` (`L` only if `size_up > 0`, `NOT_ALLOWED`), `sugar` ∈ {0,30,50,70,100}, `ice` closed set, `note` ≤ 50, `qty` 1–20. The stored `price` is the item's price (+ `size_up` for `L`) read in the same transaction. All lines are stored or none. `201` body `{"items": [Order line…]}` (the shape of services §3.6, minus `edit_token`).

| Code | HTTP | Trigger |
|---|---|---|
| `MALFORMED_REQUEST` | 400 | not JSON, wrong content type, an undefined field |
| `VALIDATION_FAILED` | 422 | field rules; `lines` empty/over 20; `meetup` unknown (`UNKNOWN_REFERENCE`); a tick not in the meetup (`NOT_IN_MEETUP`) |
| `CONFLICT` | 409 | `NAME_TAKEN` — the person already has a response (responses) |
| `RATE_LIMITED` | 429 | the 21st add request an hour from one address (`Retry-After`, no record stored) |

One request is one add whatever it carries (SC-37). A change made by a guest to their own record is **not** an add and is not served here: it goes to the guest endpoints of services §3.5/§3.6, where the token is judged (merged §2.2).

## 5. Frontend data layer — `src/data/index.ts` (DATA-007)

The only frontend file this story changes. Every file in `src/data/` except `schema.json` is deleted (the six JSON files and the old `index.ts` content); no component, page, test or `lib/` file changes (SC-43).

**Exports kept, with what each returns** (all are imported somewhere: `editable.tsx`, `admin/fields.tsx`, `admin/store.ts`, `lib/format.ts`, tests): `useCollection`, `useRecord`, `schema`, `saveRecord`, `deleteRecord`, `uploadPicture`, `newId`, `setCollection`, `collections`, `stretched`, `LONG_WORD`, `SLOW_DATA_MS`, and the types `Source`, `Row`, `Field`, `Collection`, `Filter`, `Query`. `useCollection` still returns `{ items, total, pages, page, hasMore, loading, error, loadMore }`; `useRecord` `{ item, loading, error }`.

### 5.1 Requests

Base `import.meta.env.VITE_API_URL ?? "/api"`; every request `credentials: "include"`, `Accept: application/json`. One function, `request()`, is the single path of every hook fetch and is wrapped in `track()` (SC-42); writes are **not** tracked (a write is a click, not first data).

| `Query` | Sent as |
|---|---|
| `page`, `pageSize` | `page`, `limit = min(pageSize ?? 12, 100)` |
| `where[k]` plain value | `k=v`; `""`, `undefined`, `[]`, a range with neither end send nothing |
| `where[k]` list | `k=a&k=b` (repeated) |
| `where[k] = {from, to}` | `k_from=`, `k_to=` |
| `q`, `search` | `q=`, `search=a,b` |
| `sort` | `sort=` |

Parameters are built with `URLSearchParams` (so `+07:00` is encoded). The loaded page is **never filtered or sorted in the browser** (SC-40); the old `matches`, `sorted`, `fold`, `inRange` helpers are deleted.

### 5.2 `useCollection(name, query)`

- **Paged mode** (`query.page` given): fetches that page alone; `items` is that page. A server answer with `items: []` and `total > 0` (the visitor narrowed a filter while on page 7) makes the hook ask once for the last page and return it as `page` — the old hook's clamp, done with the server's `total`; `pages = max(1, ceil(total / limit))`.
- **Append mode** (no `page`): fetches page 1 on mount and whenever `name` or the query changes (the key is `JSON.stringify` of `where, q, search, sort, pageSize`); `loadMore()` fetches the next page and appends (de-duplicated by `id`); `hasMore = items.length < total`. SC-39: 15 venues, `pageSize` 12 → 12, then `loadMore` → 15.
- A response from a request that is no longer current (the query changed, the component unmounted) is dropped (abort + a request counter).
- `loading` is true from the first render until the first answer or failure, and while a page is being fetched. **`error`** is an `Error` carrying the server's `error.message` (or "The data could not be loaded." when the answer is not JSON or the network fails); on failure `items` is `[]` and `total` 0 for the first page, and the items already shown are kept for a failed `loadMore` with `error` set. A stale list is never presented as fresh: a new query clears `items` before its answer arrives (SC-39).
- A write to the collection (`saveRecord`, `deleteRecord`) bumps a per-collection version held in a module-level store read through `useSyncExternalStore`; every mounted `useCollection` and `useRecord` of that name fetches again (append mode refetches the pages already shown, in one request of `limit = pages × pageSize` clamped to 100, else page by page). `drinks_from` is computed on read, so a page showing it refreshes when `venues` is refetched; a write to `menu_items` therefore also bumps `venues`.

### 5.3 `useRecord(name, id)`

`GET /v1/{name}/{id}`. `404` → `{ item: undefined, loading: false, error: null }` (not found is not an error, SC-43); any other failure sets `error`. `id` undefined → no request. Refetches on a write to the collection. Always through `track()`.

### 5.4 Writes

| Function | Request | Returns | On a non-2xx |
|---|---|---|---|
| `saveRecord(name, row)` | `row.id` non-empty → `PUT /v1/{name}/{id}`; empty or absent → `POST /v1/{name}`. Body = the writable schema fields of `row` + `_source` (S3) | the saved record from the answer | throws `Error(message)` — the server's `error.message`, plus the field names of `details` when there are any, e.g. `Some values are not valid. (name)`; the module's `writeError()` already wraps it for the screen |
| `deleteRecord(name, id)` | `DELETE /v1/{name}/{id}` | `void` | throws the same way (a 409 says which collection still uses the record) |
| `uploadPicture(file)` | `POST /v1/uploads`, multipart part `file` | the `url` string | throws the same way |

After a 2xx `saveRecord` and `deleteRecord` call `invalidate(name)` (5.2). `newId` stays exported and unchanged (the admin store re-exports it; the server makes ids and ignores it). The long-data and slow-data passes (`stretched`, `agentteam:slow-data`) stay: `stretched` is applied to the rows a hook receives when `agentteam:long-data` is set, and slow-data holds every hook in `loading` for `SLOW_DATA_MS` through `track()`.

### 5.5 `collections()` and `setCollection()`

`admin/fields.tsx` resolves a ref's label (`nameIn`) and infers choices (`fieldsOf`) from `collections()[name]`, and the Studio frame (`editable.tsx`) sends it and applies `setCollection`. So `collections()` returns **the records the hooks have loaded so far, merged by id, per collection**, and `setCollection(name, rows)` replaces that collection's entry and notifies the hooks; in the Studio's `?canvas` mode the hooks read that entry and make no request. To keep ref labels right on a list that shows a ref column (a menu item's venue, an order's menu item), the first `useCollection` of a collection that has `ref:` fields also loads page 1 of each referenced collection with `limit = 100` into the same store, through `track()`. That is two or three extra small requests on an admin list, and no component changes.

### 5.6 What a visitor sees while the API is down

`useCollection` shows `error` with an empty list and `useRecord` an `error` with no item; there is no separate error screen (SRS DATA-007 failure table). The 1.5 s first-load hold ends when the requests end, answered or not.

## 6. Interim behaviour of existing screens (known, not fixed here)

The pages were drawn against a store any code could write. After this story only the admin writes generic records. These call sites keep calling `saveRecord`/`deleteRecord` unchanged because the story forbids component changes; they are rewired by the story named, which owns that screen:

| Call site | Call | Now answers | Fixed by |
|---|---|---|---|
| `GuestSurvey` | `POST responses` for a new answer works (public add); then `PUT meetups` to add the name, and `PUT responses` when `mine.id` exists | the first works; the others `401` | `meetups` (the answer endpoint; the person is already created by the add) |
| `GuestLocked` | `PUT responses` with `rsvp` | 401 | `meetups` (RSVP endpoint) |
| `LockPanel`, `ReminderPanel`, `NewMeetup` | `PUT`/`POST meetups` | 401 for a visitor and 403 for an organizer | `meetups` (lock, reminder channel, `POST /v1/my-meetups`) |
| `OrderPanel` | `DELETE orders`, `POST orders` (flat), `PUT meetups` | 401 | `orders` |
| `Orders`, `MeetupSplit` | `PUT meetups` (lock orders, bill, paid) | 401/403 | `orders`, `billing` |

Until each lands, those buttons fail with the server's message through the screen's own error handling; the read side (every page and list) works fully. This is the cost of landing the data layer first as the plan orders it, and it is why every one of those stories must replace its call site in its own UI step rather than rely on the generic route. **Raised to PM/TL for the sequencing of stories 5–9 so the plan does not publish a build with these buttons dead.**

## 7. Tests this design requires (backend, `TEST_DATABASE_URL`)

- Seed: counts per collection equal the JSON files at the commit the migration was generated from (venues 5, menu items 30, drinks 9, meetups 9, responses 18, orders 25); field equality for every venue and every menu item; file order = `position` order; shares of every seeded billed meetup sum to the amount to pay. Note the story's "15 menu items" criteria (SC-7, SC-9) need their own fixture rows (e.g. a test schema or ids prefixed `t-`) because the seed has 30.
- The parameter table of §4.1 row by row (repeat, empty, range inclusive, accent-folded `q`, `search`, `sort` ascending/descending/`updated_at`, unknown and private names, bad `page`/`limit`, `limit=1000`).
- The visibility matrix of §3: {anonymous, organizer A, organizer B, token holder, admin} × {sample, real} × {meetups, responses, orders} × {list, by id, by id with `code`}, with the fakes of §2.
- Write precedence: no session, organizer, token-only and admin against `POST`/`PUT`/`DELETE`, existing and unknown ids; nothing stored on any refusal.
- The limiter: 20 adds then 429 and nothing stored; 3-line order = one add; 21 lines = 422 with the allowance unused; the admin's 25th add is 201. `RATELIMIT_TEST_WINDOW` shortens the hour in tests, as the scaffold provides.
- Referenced delete → 409 `REFERENCED` naming `menu_items`; meetup delete cascades.
- Frontend (`npm test`, fetch mocked): the request URLs of §5.1, `loadMore`, error and stale-list behaviour, invalidation after a write, `useRecord` 404, `track()` called once per hook request.

## 8. Traceability

| Criteria | Section |
|---|---|
| SC-1…6 (storage, seed, `position`, `updated_at`) | ERD file §4–5; §4.3, §4.4 |
| SC-7…18 (list) | §4.1 |
| SC-19…27 (one record, visibility) | §3, §4.2 |
| SC-28…33 (owner writes) | §4.3–4.5, §2 (23503 mapping) |
| SC-34…37 (public adds, limit) | §4.8, S5, S6 |
| SC-38 (upload) | §4.6, §4.7 |
| SC-39…43 (frontend) | §5 |

## 9. Contract changes this file makes to the merged documents

Additive or clarifying only; nothing a merged story relies on is broken. (1) `meetups.account_id` is created by the `data` migration; `auth` migration #5 shrinks to the foreign key (ERD file C2). (2) `final_slot` / `venue` keys are omitted, not `null`, while empty (S4). (3) Private-field filters are admin-only (S7). (4) A request refused before the store does not use the add allowance (S6). (5) The `Deps.Writers` seam (S1). The `auth`, `meetups` and `orders` story designs must read these five.
