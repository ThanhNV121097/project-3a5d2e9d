# Story — Site data from the database

Module: `data` · Requirements: DATA-001 … DATA-007 (`docs/data/SRS.md`)

## User story

As the **owner** (admin), I want every record the design shows to live in the database and be served through one paged, searchable API, so that the public pages, the management area and the database always show the same records and nothing I edited in the Studio is lost.

Supporting actors: a **visitor** reads lists and adds survey answers and orders without an account; a **guest with an edit token** and an **organizer** read under the visibility rule.

## In scope

- Tables for `drinks`, `venues`, `menu_items`, `meetups`, `responses`, `orders`: one column per `schema.json` field, `source`, `position`, `updated_at`, length CHECKs, foreign keys for `ref:` fields, index on `(updated_at DESC, id)`.
- Seed migration: every record of every `src/data/*.json`, unchanged (sample meetups, responses and orders included, source `assumed`).
- Generic routes `GET/POST /v1/<collection>`, `GET/PUT/DELETE /v1/<collection>/<id>`: paging, filters, ranges, accent-insensitive `q`/`search`, sort, 422/404/401/403/409/429 behaviour, the read-visibility rule, `private` fields.
- `POST /v1/uploads` and `/v1/files/`.
- Frontend: rewrite of `src/data/index.ts` only; delete every other file in `src/data/` except `schema.json`.
- Assumptions decided here: sample records are identified by `source = assumed` (SRS open question 3); the creating account is stored on a meetup as an extra internal column the schema does not expose (open question 4); deleting a referenced record answers 409 (open question 2); the sample records are kept (open question 1).

## Out of scope (with reason)

- Admin sign-in and the admin session itself — `admin` story; this story only consumes the admin guard.
- Organizer sign-in/sessions — `auth` story; the organizer branch of the visibility rule reads the session it provides.
- Organizer endpoints (create meetup, invite code, lock, bill, paid ticks), guest endpoints, edit-token issuing, reminders — `meetups`, `orders`, `billing` stories. This story supplies the tables and the visibility functions they reuse.
- Any new collection, field, screen or component change; AFTER LAUNCH features (Google Calendar, sending reminders).
- Admin dashboard figures — `admin` story.

## UI scope

No screen of its own. Every existing page and the management area keep their look and now load through `useCollection`/`useRecord`. Observable states: loading (first-load hide up to 1.5 s via `track()`), error (hook `error`, empty list), not found (`useRecord` no item), "load more" appending the next page. No design tokens are added.

## Acceptance criteria

### Storage and seed
- SC-1 [DATA-001 AC-1]: After the seed, `GET /v1/venues?limit=100` has `total` equal to the number of records in `venues.json`, and each record's name, area, kind, tagline, blurb, good_for, group_max, seats, image and image_back equal the file's.
- SC-2 [DATA-001 AC-2]: `GET /v1/menu_items/<seeded id>` returns `price` and `size_up` exactly equal to the file's values.
- SC-3 [DATA-001 AC-3]: `GET /v1/drinks` with no sort lists items in the file's order.
- SC-4 [DATA-001 AC-4, DATA-004 AC-6]: Writing a 25-character `drinks.name` is refused with 422 naming `name`, and the stored value is unchanged; the database also rejects it (CHECK).
- SC-5 [DATA-001 AC-6]: `GET /v1/meetups/m-sat` exists with `code` `sat-4k7x`; `m-fri` (`fri-9m2p`) and `m-reunion` (`reunion-2q8w`) are also seeded with their responses and orders.
- SC-6 [DATA-001 pt 2]: Every record has `updated_at` and `position`; a record added later gets the largest position plus one, and every write sets `updated_at` again.

### List, filter, search, sort
- SC-7 [DATA-002 AC-1, AC-2]: With 15 menu items, `GET /v1/menu_items` returns 12 items, `total` 15, `page` 1, `limit` 12; `?page=2` returns 3; a page beyond the last returns empty `items` with `total` unchanged.
- SC-8 [DATA-002 AC-3]: `?limit=1000` answers `limit` 100 and at most 100 items on any collection.
- SC-9 [DATA-002 AC-4]: `?venue=<id>` returns only that venue's items, and `total` counts all of them.
- SC-10 [DATA-002 AC-5, AC-6]: Repeating a parameter (`?kind=A&kind=B`) returns records matching either value; `?kind=` (empty) returns everything.
- SC-11 [DATA-002 AC-7]: `price_from=40000&price_to=60000` returns the 45.000 and 60.000 items (inclusive both ends).
- SC-12 [DATA-002 AC-8]: `?q=ca phe muoi` returns the venue "Cà Phê Muối" even when it sits on page 3 of the unfiltered list.
- SC-13 [DATA-002 AC-9]: `?q=<area word>&search=name` counts only matches on `name`.
- SC-14 [DATA-002 AC-10]: `?sort=-group_max` lists the largest `group_max` first; `sort=<field>` ascending.
- SC-15 [DATA-002 AC-11]: After a record is edited, `?sort=-updated_at` lists it first (ties by id).
- SC-16 [DATA-002 AC-12]: With no sort, `GET /v1/venues` follows `position`, then id.
- SC-17 [DATA-002 AC-13, pt 7]: An unknown filter or sort name (`?nofield=1`, `?sort=nofield`) answers 422 naming the parameter; `page=0`, `page=abc` or `limit=-1` also answer 422 naming the parameter.
- SC-18 [DATA-002 empty result]: No match answers 200 with empty `items` and `total` 0.

### One record and visibility
- SC-19 [DATA-003 AC-1, AC-2]: `GET /v1/venues/hem-24` returns the record with `good_for` as a list and the JSON's field names; an unknown id answers 404 in the error envelope.
- SC-20 [DATA-003 AC-3, AC-4]: `responses.dietary` is absent for a sample response (`r-sat-3`) with no session and present for the owner's session (and for the meetup's organizer).
- SC-21 [DATA-003 AC-5, AC-9]: A real meetup is 404 by id with no session and for another organizer's session.
- SC-22 [DATA-003 AC-6, AC-7]: With `?code=<its code>` the real meetup answers 200 with public fields only (no `bill_total`, `paid`, `reminder_channel`, shares); a wrong code answers 404.
- SC-23 [DATA-003 AC-8]: The meetup's organizer session or the admin reads every field.
- SC-24 [DATA-003 AC-11]: With no session, `m-sat` reads in its public fields and `GET /v1/orders?meetup=m-fri` returns the sample orders in full.
- SC-25 [DATA-003 AC-12, DATA-002 AC-14]: For a real meetup with no session and no token, `GET /v1/orders?meetup=<id>` and `GET /v1/responses?meetup=<id>` answer 200 with empty `items` and `total` 0, never 403.
- SC-26 [DATA-002 AC-15]: Organizer A listing `GET /v1/meetups` sees only A's meetups plus the samples, and `total` counts only those.
- SC-27 [DATA-003 AC-10]: A request carrying a valid edit token lists only the responses that token owns (`total` 1 among two). Verified end to end once the `meetups` story issues tokens; until then against a seeded token fixture.

### Writes, public adds, upload
- SC-28 [DATA-004 AC-1, AC-2, AC-3]: With the owner's session, POST returns 201 with a server-made id and the record appears in the list; PUT changes the field and moves `updated_at` later; DELETE answers 204 and the record is then 404.
- SC-29 [DATA-004 AC-4, AC-5, AC-10]: PUT or DELETE of an existing record with no session answers 401 (with or without an edit token) and the record is unchanged; POST `/v1/venues` with no session answers 401.
- SC-30 [DATA-004 AC-9]: An organizer's session on a generic POST/PUT/DELETE answers 403 and changes nothing.
- SC-31 [DATA-004 AC-7, pt 7]: A body with an unknown field (`colour`) answers 422 naming it; a caller-set readonly value (`updated_at`, `code`, orders `price`) is ignored or refused and the server fills it; nothing is stored on 422.
- SC-32 [DATA-004 AC-8]: POST `menu_items` with a `venue` that does not exist answers 422 naming `venue`.
- SC-33 [DATA-004 referenced record]: Deleting a venue referenced by a menu item answers 409 naming the referencing collection; PUT or DELETE of an unknown id answers 404.
- SC-34 [DATA-005 AC-1, AC-4]: With no session, POST `/v1/responses` with valid fields answers 201 (server sets id, `rsvp` `pending`, source `app`); POST to any other collection answers 401.
- SC-35 [DATA-005 AC-5]: A visitor POST of an order with `price` 1 stores the menu price; visitor-supplied id, timestamps and source are ignored.
- SC-36 [DATA-005 AC-2, AC-3]: The 21st add request an hour from one client address answers 429 and stores nothing; the owner's session is never limited (25th add answers 201).
- SC-37 [DATA-005 AC-7, AC-8, AC-9]: One order POST carrying 3 lines stores 3 lines and counts as one add request; 21 lines answer 422 naming `lines` with nothing stored.
- SC-38 [DATA-006 AC-1…AC-4]: With the owner's session a PNG upload answers `{"url": ...}` and the url serves an image; no session answers 401; a text file or no file answers 422; seeded venues keep `/images/...` paths.

### Frontend data layer
- SC-39 [DATA-007 AC-1, AC-3]: With 15 venues and page size 12, `useCollection` shows 12, then `loadMore` appends the other 3; a failing API sets `error` and shows no stale item as fresh; the base is `VITE_API_URL` else `/api`.
- SC-40 [DATA-007 AC-2]: Typing in a search box bound to `q` sends a request carrying `q=<word>` (with `search`, `sort`, filters) and shows a match found only on page 2; the loaded page is never filtered in the browser.
- SC-41 [DATA-007 AC-4, AC-5]: After the owner saves a changed tagline via `saveRecord`, a page showing that venue shows the new value without reload; a 422 makes `saveRecord` (and `deleteRecord`, `uploadPicture`) throw an `Error` containing the server's message.
- SC-42 [DATA-007 AC-6]: On first load, page content stays hidden until the hooks' requests end or 1.5 s pass (every hook request goes through `track()`).
- SC-43 [DATA-007 AC-7, DATA-001 AC-5]: `src/data/` contains only `index.ts` and `schema.json`; exports and signatures are kept, no component file changes, and `useRecord` of an unknown id yields no item.

## Dependencies

- Scaffold packages `apikit`, `ratelimit`, `upload`, `bizclock`, `db.Migrate`.
- `admin` story provides the admin session guard; `auth` the organizer session; `meetups` the edit tokens. This story defines interfaces for the three credentials and tests against fakes so it can merge first; SC-20, 21, 23, 27, 30 are re-checked end to end as those stories land.
- Data: `src/data/*.json` and `schema.json` present on main.

## Size note

43 criteria sit on one table set, one route family and one file; splitting would write the same endpoints twice.
