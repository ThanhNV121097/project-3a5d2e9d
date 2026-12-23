# SRS — Data (site data from the database)

Module: `data`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers only the function "Site data from the database". The error envelope and the exact routes are specified in the service contract (`docs/architecture/services.md`); this document fixes the observable behaviour.

## 1. Purpose

Today the pages read six collections — drinks, venues, menu_items, meetups, responses, orders — from JSON files bundled with the design. This module moves those records into the database, serves them through one paged, searchable API and makes the pages and the management area read and write the same stored records. Without it nothing a visitor or an organizer does survives a reload, and the owner's edits in the management area never reach the public pages.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Anyone, no session | Read what the read-visibility rule of DATA-003 pt 4 allows (venues, menu items and drinks in full; a meetup's public fields only with its invite code; the sample records); add (POST only) to `responses` and `orders`, within the rate limit |
| Guest with an edit token | A person who answered or ordered on a meetup by invite link (MTG-005) | Read their own answer and order lines; change them only through the module endpoints, never the generic routes |
| Organizer | Signed-in account (`auth`) | Read every field of the meetups they created and of those meetups' responses and orders; write only through the module endpoints of `meetups`, `orders` and `billing` |
| Owner | The site's admin, signed in at `/admin/sign-in` | Read every record in full; add, change and delete any record through the generic routes, and upload a picture, without the rate limit |
| Frontend data layer | `src/data/index.ts` | Reads through the API, writes with the session cookie |

"The owner's session" in this document is the admin session of the `admin` module. An organizer's account session (`auth` module) does not unlock these generic writes; organizers write through their own module's endpoints.

## 3. Scope

**In scope**

- Site data from the database

**Out of scope**

- Sign-in of the admin and the admin dashboard figures — `admin` module.
- Organizer-scoped lists, invite-code creation, edit tokens, lock rules, bill computation — each belongs to the module that owns the story (`meetups`, `orders`, `billing`); they sit on top of these tables.
- Any new collection, field or screen — deliberately not built; the schema is `src/data/schema.json`, unchanged.
- Components and pages — unchanged ("no component changes"; paging and lazy loading were designed against this contract).

## 4. Functional requirements

### 4.1 Site data from the database

**Requirement DATA-001 — Collections stored, seeded without loss**

*As the* owner, *I want* every record I edited in the Studio to be in the database exactly as it was, *so that* nothing is lost, renamed or re-priced.

Behaviour:

1. Each of the six collections is stored with one column per schema field; the record's id is its key; `_source` is stored as `source`.
2. Every record has an update time, set again by every write, and a position (its place in the original file; a record added later takes the largest position plus one).
3. A text field with a maximum length in the schema can never hold a longer value.
4. The database starts with every record of every JSON file, unchanged — same ids, names, prices, lists and pictures (`/images/...` paths are kept). No collection is exempt: the sample meetups (`m-sat`, `m-fri`, `m-reunion`, invite codes `sat-4k7x`, `fri-9m2p`, `reunion-2q8w`) and their responses and orders are seeded too, because the home band, the guest pages and the design's flows depend on them (open question 1).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The seed has run | `GET /v1/venues?limit=100` | `total` equals the number of records in `venues.json` and every record's name, area, kind, tagline, blurb, good_for, group_max, seats, image and image_back equals the file's |
| AC-2 | The seed has run | `GET /v1/menu_items/<id>` for a seeded id | `price` and `size_up` equal the file's values exactly |
| AC-3 | The seed has run | `GET /v1/drinks` without sort | The items come in the file's order |
| AC-4 | A text field with a schema max of 24 (drinks.name) | A 25-character name is written | The write is refused (DATA-004) and the stored value is unchanged |
| AC-5 | The seed has run | The files under `src/data/` are listed | Only `schema.json` and `index.ts` remain |
| AC-6 | The seed has run | `GET /v1/meetups/m-sat` | The record exists with `code` `sat-4k7x` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Re-run | The seed migration runs a second time | Not applicable: migrations run once; no record is duplicated |

**Data touched** — the six collections and fields of `schema.json`, plus `source`, `position`, `updated_at` on every one.

**Requirement DATA-002 — Paged, filtered, searched, sorted list**

*As a* visitor, *I want* lists to answer search, filters and order from the database, *so that* a page of twelve never hides matches that sit on another page.

Behaviour:

1. `GET /v1/<collection>` answers `{"items", "total", "page", "limit"}`; defaults are page 1 and limit 12; a limit above 100 answers 100 items.
2. `<field>=<value>` keeps records whose field equals the value; repeating the parameter keeps records matching any of the values; an empty value filters nothing.
3. `<field>_from=` and `<field>_to=` keep records inside an inclusive range (dates, prices, numbers).
4. `q=<words>` searches, ignoring case and Vietnamese accents ("ca phe" finds "Cà phê"), over the fields named by `search=<field,field>` or, when absent, over every text field.
5. `sort=<field>` sorts ascending and `sort=-<field>` descending, on any schema field including `updated_at` (then by id). With no sort the order is the design's own (position, then id) — the order the owner arranged.
6. `total` counts every record matching the filters, not only those on the page.
7. A filter or sort on a name the schema does not have is refused with 422 naming the parameter.
8. A list returns only the records the caller may read under the read-visibility rule of DATA-003 pt 4, and `total` counts only those. A caller who may read none gets 200 with empty `items` and `total` 0, never 403.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 15 menu items | `GET /v1/menu_items` | 12 items, `total` 15, `page` 1, `limit` 12 |
| AC-2 | 15 menu items | `GET /v1/menu_items?page=2` | 3 items |
| AC-3 | Any collection | `?limit=1000` | `limit` 100 and at most 100 items |
| AC-4 | Menu items of two venues | `?venue=<id>` | Only that venue's items, `total` counts all of them |
| AC-5 | Venues of kinds A, B and C | `?kind=A&kind=B` | Venues of kind A or B |
| AC-6 | A venue kind filter | `?kind=` | All venues, as if no filter |
| AC-7 | Menu items with prices 30.000, 45.000, 60.000 | `?price_from=40000&price_to=60000` | The 45.000 and 60.000 items (inclusive) |
| AC-8 | A venue named "Cà Phê Muối" on page 3 | `?q=ca phe muoi` | It is returned although it is not on page 1 |
| AC-9 | Venues with area and name | `?q=<an area word>&search=name` | Only a match on name counts |
| AC-10 | Venues | `?sort=-group_max` | Largest `group_max` first |
| AC-11 | A record was just edited | `?sort=-updated_at` | It is first |
| AC-12 | No sort given | `GET /v1/venues` | Items follow `position`, not the id or the update time |
| AC-13 | Any collection | `?nofield=1` | 422 naming `nofield` |
| AC-14 | A real meetup (not a sample) with 4 responses, no session | `GET /v1/responses?meetup=<its id>` | 200, `items` empty, `total` 0 |
| AC-15 | Two organizers A and B with one meetup each | A calls `GET /v1/meetups` | Only A's meetup (plus the samples) is listed and `total` counts only those |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Boundary | `page` beyond the last | `items` is empty, `total` unchanged |
| Invalid input | `page` or `limit` is not a positive number | 422 naming the parameter |
| Empty result | No record matches | `items` empty, `total` 0, status 200 |

**Data touched** — reads all fields of a collection.

**Requirement DATA-003 — One record**

*As a* visitor, *I want to* read one record by id, *so that* a detail page can open.

Behaviour:

1. `GET /v1/<collection>/<id>` answers the record with the same field names the JSON used.
2. An id that does not exist answers 404.
3. A field the schema marks `private` (responses.dietary) is returned only to the owner, to the organizer of the meetup it belongs to and to the response's own author (see MTG-005, MTG-009); every other caller gets the record without it.
4. **Read-visibility rule** — one rule per collection; every read criterion in `meetups`, `orders`, `billing` and `habits` follows it. A record the caller may not read answers 404 by id and is left out of lists (DATA-002 pt 8).
   - `venues`, `menu_items`, `drinks`: everyone, every field.
   - `meetups`: the meetup's organizer (the organizer session whose account created it) and the admin read every field. Anyone who presents the meetup's invite code — `code=<code>` as a filter on the list, or as a query parameter on the record read, which must equal the record's code — reads its public fields only: `id`, `code`, `title`, `description`, `organizer`, `payer`, `status`, `slots`, `final_slot`, `venue`, `candidate_venues`, `people`, `updated_at`. The private fields — `bill_total`, `ship`, `discount`, `tip`, `split_mode`, `paid`, the stored shares and `reminder_channel` — are returned only to the organizer and the admin, and to a guest only as that guest's own amount and paid state through the token-gated share endpoint of BILL-004. Anyone else gets 404 by id and no item in a list.
   - `responses` and `orders`: the meetup's organizer and the admin read all of them in full. A caller whose request carries an edit token (MTG-005) reads only the records that token owns. Anyone else reads none.
   - Sample records: the seeded `m-sat`, `m-fri` and `m-reunion` and their responses and orders — the records still carrying source `assumed`; every record made through the app carries source `app` — are readable by everyone: the meetups in their public fields, the responses without `dietary`, the orders in full. The home band (SITE-005) and `/split` (BILL-006) read them, and they stop being readable the day the owner deletes them or changes their source.
   - A name check on a meetup (ORD-003 pt 5, MTG-005 pt 4) is a separate answer that says only "taken" or "free" and returns no record.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Venue `hem-24` | `GET /v1/venues/hem-24` | The record with `name`, `area`, `good_for` (a list) as in the file |
| AC-2 | No such id | `GET /v1/venues/nope` | 404 |
| AC-3 | A sample response with dietary text (`r-sat-3`), no session | `GET /v1/responses/r-sat-3` | The record has no `dietary` field |
| AC-4 | A real response with dietary text, the owner's session | `GET` | `dietary` is present |
| AC-5 | A real meetup of organizer B, no session | `GET /v1/meetups/<its id>` | 404 |
| AC-6 | The same meetup | `GET /v1/meetups/<its id>?code=<its code>` | 200 with the public fields only; no `bill_total`, `paid` or `reminder_channel` key |
| AC-7 | The same meetup | `GET /v1/meetups/<its id>?code=<another code>` | 404 |
| AC-8 | The same meetup, organizer B's session or the admin's | `GET /v1/meetups/<its id>` | 200 with every field |
| AC-9 | The same meetup, organizer A's session | `GET /v1/meetups/<its id>` | 404 |
| AC-10 | Khanh's device with his edit token, two responses on the meetup | `GET /v1/responses?meetup=<its id>` | Only Khanh's response, `total` 1 |
| AC-11 | The sample meetup `m-sat`, no session | `GET /v1/meetups/m-sat` and `GET /v1/orders?meetup=m-fri` | The meetup in public fields; the sample orders in full |
| AC-12 | A real meetup's orders, a device with no token | `GET /v1/orders?meetup=<its id>` | 200, no items |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not found | Unknown id | 404 with the error envelope of the service contract |

**Data touched** — one record, any collection.

**Requirement DATA-004 — Owner writes**

*As the* owner, *I want to* add, change and delete records from the management area, *so that* the site and the database are one.

Behaviour:

1. `POST /v1/<collection>` adds a record; the server makes its id, `created_at` and `updated_at` and answers it.
2. `PUT /v1/<collection>/<id>` changes it and sets `updated_at`; `DELETE` removes it.
3. On these generic routes every `POST` (except the public adds of DATA-005), `PUT` and `DELETE` answers 401 without the owner's (admin) session — including a PUT or DELETE of an existing record — and 403 with an organizer's session. An edit token is not accepted on them.
4. **Write precedence.** Writes belong to three families, and a request is judged by the family of the route it reaches, in this order of credentials: the admin session, then organizer ownership, then the edit token.
   - Generic routes (this module): the admin session only (pt 3).
   - Organizer endpoints of `meetups`, `orders` and `billing` (create a meetup, lock, reminder channel, lock orders, bill, split mode, paid ticks): the session of the meetup's own organizer, or the admin's. No session answers 401; another organizer's session answers 404 on the meetup as that module's criteria say; a guest's token answers 403.
   - Guest endpoints of `meetups` and `orders` (own answer, own RSVP, own order lines): the edit token of that name on that meetup, or the admin's session. A missing or wrong token on an existing record answers 403, never 401, because a guest has no sign-in to be asked for.
   The same request therefore has one status: a `PUT /v1/responses/<id>` with no session answers 401 whether or not a token is sent; the guest's own change goes to the guest endpoint, where a missing token answers 403.
5. A value longer than the schema's `max`, or a field the schema does not name, is refused with 422 naming the field; nothing is stored.
6. A reference field (`ref:<collection>`) must point to an existing record, else 422 naming the field.
7. A `readonly` field (`updated_at`, `code`, orders.price) cannot be set by the caller; the server fills it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The owner's session | `POST /v1/venues` with valid fields | 201 with a server-made id; the venue appears in `GET /v1/venues` |
| AC-2 | The owner's session | `PUT /v1/venues/<id>` changing `tagline` | The stored tagline changes and `updated_at` is later |
| AC-3 | The owner's session | `DELETE /v1/venues/<id>` | 204; `GET` of it is 404 |
| AC-4 | No session | `PUT /v1/venues/<existing id>` | 401 and the record is unchanged |
| AC-5 | No session | `DELETE /v1/venues/<existing id>` | 401 and the record still exists |
| AC-6 | The owner's session | A 25-character `drinks.name` | 422 naming `name` |
| AC-7 | The owner's session | A body with field `colour` | 422 naming `colour` |
| AC-8 | The owner's session | `POST /v1/menu_items` with `venue` pointing nowhere | 422 naming `venue` |
| AC-9 | An organizer's session | `PUT /v1/venues/<id>` | 403 and the record is unchanged |
| AC-10 | A guest's valid edit token, no session | `PUT /v1/responses/<id>` on the generic route | 401 and the record is unchanged (the guest's change goes to the guest endpoint, MTG-005) |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | No session | 401, no change |
| Not permitted | An organizer's session on a generic route | 403, no change |
| Not found | PUT or DELETE of an unknown id | 404 |
| Conflict | Two owners edit the same record | Last write wins |
| Referenced record | A venue referenced by a menu item is deleted | 409 with a message naming the referencing collection (open question 2) |

**Data touched** — any collection; every field of `schema.json`.

**Requirement DATA-005 — Visitors add to public collections, rate limited**

*As a* guest, *I want to* send my survey answer or my drink order without an account, *so that* I can take part from an invite link.

Behaviour:

1. `responses` and `orders` — the collections public pages add to — accept `POST` without a session, and only POST. On `orders` the body may be one line or a list of at most 20 lines for one meetup and one person (a whole cart); the lines are stored all or none, and a list of more than 20 is refused with 422 naming `lines`.
2. The rate limit counts add requests, not records: a caller without a session may send at most 20 add requests an hour (counted by the caller's client address); the 21st is refused with 429 and a message saying to try later. A survey answer, a response made by pressing an RSVP option for a name with no answer yet (MTG-006), and the first send of an order — however many lines it carries — each count as one. A guest changing or replacing their own record with an edit token (MTG-005, ORD-004) is not an add and does not count.
3. The owner's session is never limited: the 21st, 100th add request an hour is accepted.
4. The server sets every field a visitor must not choose: id, timestamps, `rsvp` initial value `pending`, source `app`, and an order's `price` (priced from the menu, ORD-002). A visitor-supplied value for these is ignored.
5. A visitor cannot PUT or DELETE through the generic routes (401, DATA-004 pt 3); a guest changing their own record uses the guest endpoints of MTG-005 and ORD-004, where the edit token is judged (DATA-004 pt 4).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No session | `POST /v1/responses` with valid fields | 201 |
| AC-2 | No session, 20 adds this hour | A 21st `POST` | 429 |
| AC-3 | The owner's session, 25 adds this hour | The 25th `POST` | 201 |
| AC-4 | No session | `POST /v1/venues` | 401 |
| AC-5 | No session | `POST /v1/orders` with `price` 1 | 201 and the stored price is the menu price, not 1 |
| AC-6 | No session | `PUT /v1/responses/<id>` | 401, with or without an edit token |
| AC-7 | No session, 19 add requests this hour | One `POST /v1/orders` carrying 3 lines | 201 with 3 lines stored; it counted as the 20th add request |
| AC-8 | The same caller right after AC-7 | Another `POST` | 429 |
| AC-9 | No session | One `POST /v1/orders` carrying 21 lines | 422 naming `lines`; nothing stored |
| AC-10 | A guest with a valid token, 20 add requests already used | Replaces their own order lines through the order endpoint | Accepted: a replacement is not an add |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Limit | More than 20 add requests an hour | 429; nothing stored |
| Invalid input | A field over its `max` or unknown | 422 naming the field |

**Data touched** — responses, orders.

**Requirement DATA-006 — Picture upload**

*As the* owner, *I want to* upload a picture for a venue or drink, *so that* an image field stores a usable address.

Behaviour:

1. `POST /v1/uploads` (multipart, field `file`) with the owner's session stores the picture (WebP, resized) and answers `{"url": ...}`; an image field then stores that url.
2. Without the owner's session the answer is 401; a missing or non-image file is 422.
3. Files are served under `/v1/files/` when the run has no storage host. Seeded pictures keep their `/images/...` paths, served by the frontend.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The owner's session | A valid PNG is uploaded | `{"url": ...}` and the url answers an image |
| AC-2 | No session | An upload | 401 |
| AC-3 | The owner's session | A text file is uploaded | 422 |
| AC-4 | A seeded venue | Its record is read | `image` still starts with `/images/` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | No session | 401 |
| Invalid input | No file or not an image | 422 |

**Data touched** — an image url on any image field.

**Requirement DATA-007 — Frontend data layer**

*As a* visitor or the owner, *I want* every page to read the stored records and show a save at once, *so that* the site, the management area and the database agree.

Behaviour:

1. `useCollection` fetches the first page on mount and appends the next on `loadMore`; it reports `loading` while a request runs and an `error` when one fails; it sends its whole query (filters, `q`, `search`, `sort`) to the API and never filters the loaded page in the browser.
2. `useRecord` fetches one record by id and reports not found as no item.
3. The API base is `VITE_API_URL`, else `/api`.
4. `saveRecord`, `deleteRecord` and `uploadPicture` call the writes of DATA-004 with the session cookie, throw an `Error` carrying the server's message on any non-2xx answer, and after a successful write make every `useCollection` and `useRecord` reading that collection fetch again.
5. Every request a hook makes goes through `track()` so that, on the first load, page content stays hidden until those requests end (at most 1.5 s).
6. `schema.json` and the exports of `src/data/index.ts` (`useCollection`, `useRecord`, `schema`, the types) and what each returns are kept; no component changes.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 15 venues | A page asks for page size 12 | 12 items show; `loadMore` appends the remaining 3 |
| AC-2 | A search box bound to `q` | The visitor types a word found only on page 2 | A request carries `q=<word>` and the match shows |
| AC-3 | The API answers 500 | A list loads | The hook reports `error` and no stale item is shown as fresh |
| AC-4 | A page showing a venue and the management area open | The owner saves a changed tagline | The page shows the new tagline without a reload |
| AC-5 | A write the server refuses with 422 "name" | `saveRecord` is called | It throws an Error whose message contains the server's message |
| AC-6 | First load | The page loads | Content is hidden until the hooks' requests end or 1.5 s pass |
| AC-7 | The build | `src/data/` is listed | Only `index.ts` and `schema.json` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Upstream failure | The API is unreachable | The hook's `error` is set, the list is empty; the page's own wording decides what it shows (the design draws no separate error screen) |
| Not found | `useRecord` of an unknown id | No item; each page shows its own "could not find" text |

**Data touched** — all collections, through the API.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| (none) | This module has no screen of its own; every page and management screen is drawn by another module and is unchanged | DATA-007 | Not applicable |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | `GET /v1/venues?limit=12` answers within 300 ms at p95 on a database holding the seed plus 10,000 orders |
| Performance | `q=` search over 10,000 records answers within 500 ms at p95 |
| Security | Every generic write answers 401 without the owner's session; the only writes without one are the 20-per-hour public add requests (DATA-005) and the token-judged guest endpoints of `meetups` and `orders` |
| Privacy | A real meetup's bill fields, responses and orders are read only by its organizer, the admin and (for the caller's own records) the holder of the edit token (DATA-003 pt 4); `responses.dietary` is never returned to anyone else |
| Integrity | Existing seeded records are byte-for-byte equal to the JSON (names, prices, lists) after migration |

## 7. Dependencies and assumptions

- **Depends on:** the `admin` module for the owner's session; the scaffold's rate-limit and upload packages.
- **Assumption:** the six collections in `schema.json` are final for the first release.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. Are the sample meetups, responses and orders kept in the first release? | Yes, so the home band and the guest pages have something to show; the owner can delete them in the management area | Stakeholder |
| 2. Deleting a venue or menu item that other records reference | Refuse with 409 | TL |
| 3. How the server tells a sample record from a real one for reads (DATA-003 pt 4) | The `source` field: `assumed` for seeded records, `app` for records the app makes; TL may use another marker if the observable behaviour is the same | TL |
| 4. How a meetup knows the account that created it, as the schema has only the organizer's name | TL adds the creating account to the stored meetup; the organizer's name stays what the pages show | TL |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Site data from the database | DATA-001 … DATA-007 | `test-cases/site-data-from-the-database.md` |
