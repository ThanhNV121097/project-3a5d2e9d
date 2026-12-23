# Test cases — Site data from the database

Module: `data` · Story: `docs/data/stories/site-data-from-the-database.md` · Requirements: DATA-001 … DATA-007 (`docs/data/SRS.md`) · Contract: `docs/architecture/services.md` §2 and §3.1

**Risk level: high.** The story writes the six collections the owner edits, decides who may read a real meetup's bill, responses and orders, and holds the owner-only write rule. A leaked `dietary` field or a write without the owner's session is a privacy or integrity defect, so every criterion has at least one case and each denial has its own case.

## Conventions used in these cases

- Paths are the backend's own (`/v1/...`); a browser reaches them as `/api/v1/...`.
- **Owner session**: the admin cookie `chot_admin_session`, obtained by `POST /v1/admin/sessions` with the `ADMIN_EMAIL` / `ADMIN_PASSWORD` values (secrets, never written in a case).
- **Organizer session**: the cookie `chot_session` of an organizer account. Until the `auth` story provides sign-in, `set_db_state` inserts an organizer `sessions` row (kind `organizer`) for the named account.
- **Real meetup**: a `meetups` row with source `app`, with its invite code, organizer account, responses and orders, arranged with `set_db_state` until the `meetups` story creates them through the app. Its ids are written in each case as `<real meetup>`, `<its code>`.
- **Edit token**: a value `X-Edit-Token` whose sha256 is stored on the `meetup_people` row, arranged with `set_db_state` until the `meetups` story issues tokens.
- **Rate-limit reset**: the in-memory add counter starts at zero because the tester restarts the backend before the case.
- **Unknown field, generic routes**: `422 VALIDATION_FAILED` with `details[].code = UNKNOWN_FIELD` naming the field (contract §2.5 exception for DATA-004 pt 5).
- **Unknown field, public adds** (`POST /v1/responses`, `POST /v1/orders`): `400 MALFORMED_REQUEST` with `UNKNOWN_FIELD`; the fields the server sets itself are accepted and ignored.
- Every error body has the envelope `{"error": {"code", "message", "details"?, "request_id"}}` (contract §2.3).

## Storage and seed

**Scenario**: Venues list after the seed equals venues.json
**Given**: The seed has run; `code/frontend/src/data/venues.json` at the commit under test is the reference.
**When**: `GET /v1/venues?limit=100`
**Then**: `total` equals the number of records in `venues.json`; for every record its `name`, `area`, `kind`, `tagline`, `blurb`, `good_for`, `group_max`, `seats`, `image` and `image_back` equal the file's values exactly.
Traces: SC-1 (DATA-001 AC-1)
Check: fetch_url

**Scenario**: Seeded menu item keeps its price and size_up
**Given**: The seed has run; take one id from `menu_items.json` and its `price` and `size_up`.
**When**: `GET /v1/menu_items/<that id>`
**Then**: The response `price` and `size_up` equal the file's values exactly (integers, no rounding).
Traces: SC-2 (DATA-001 AC-2)
Check: fetch_url

**Scenario**: Drinks without a sort follow the file's order
**Given**: The seed has run; `drinks.json` lists its ids in an order.
**When**: `GET /v1/drinks` with no `sort` parameter, `limit=100`
**Then**: The `items` ids come in exactly the order of `drinks.json`.
Traces: SC-3 (DATA-001 AC-3)
Check: fetch_url

**Scenario**: A 25-character drink name is refused and nothing is stored
**Given**: The owner session; a drink `<drink id>` exists with its seeded name, which the test records first.
**When**: `PUT /v1/drinks/<drink id>` with `name` set to 25 characters (for example `aaaaaaaaaaaaaaaaaaaaaaaaa`).
**Then**: `422 VALIDATION_FAILED`, `details` contains `{"field": "name", "code": "TOO_LONG"}`; a following `GET /v1/drinks/<drink id>` returns the name recorded before the PUT.
Traces: SC-4 (DATA-001 AC-4, DATA-004 AC-6)
Check: fetch_url

**Scenario**: Sample meetups are seeded with their invite codes
**Given**: The seed has run.
**When**: `GET /v1/meetups/m-sat?code=sat-4k7x`, `GET /v1/meetups/m-fri?code=fri-9m2p`, `GET /v1/meetups/m-reunion?code=reunion-2q8w`
**Then**: Each answers `200` with `code` equal to the id's code shown in the request (`sat-4k7x`, `fri-9m2p`, `reunion-2q8w`); `GET /v1/orders?meetup=m-fri` returns a non-empty `items` (the seeded orders of the sample meetup).
Traces: SC-5 (DATA-001 AC-6)
Check: fetch_url

**Scenario**: A record added later takes the largest position
**Given**: The owner session; `GET /v1/venues?limit=100` is recorded first and its last item is `<last id>`.
**When**: `POST /v1/venues` with all required schema fields valid, then `GET /v1/venues?limit=100`.
**Then**: The `POST` answers `201` with a server-made `id`; in the second list the new venue is the last item (default order is `position`, then id, so a position of max+1 places it last).
Traces: SC-6 (DATA-001 pt 2)
Check: fetch_url

**Scenario**: Every write sets updated_at again
**Given**: The owner session; a venue `<venue id>` whose `updated_at` is recorded first.
**When**: `PUT /v1/venues/<venue id>` changing `tagline` to a different valid value.
**Then**: The response's `updated_at` is later than the recorded value; a following `GET /v1/venues/<venue id>` shows the same later `updated_at` and the new tagline.
Traces: SC-6 (DATA-001 pt 2, DATA-004 AC-2)
Check: fetch_url

## List, filter, search, sort

**Scenario**: First page of fifteen menu items holds twelve and the second holds three
**Given**: `menu_items` holds exactly 15 records (the seed, or records the tester adds with the owner session until it does).
**When**: `GET /v1/menu_items`, then `GET /v1/menu_items?page=2`
**Then**: The first answers `items` of length 12, `total` 15, `page` 1, `limit` 12; the second answers `items` of length 3 and `total` 15.
Traces: SC-7 (DATA-002 AC-1, AC-2)
Check: fetch_url

**Scenario**: A page beyond the last is empty with the total unchanged
**Given**: `menu_items` holds 15 records.
**When**: `GET /v1/menu_items?page=99`
**Then**: `200`, `items` is an empty list, `total` is 15, `page` is 99.
Traces: SC-7 (DATA-002 boundary: page beyond the last)
Check: fetch_url

**Scenario**: A limit above 100 is clamped to 100
**Given**: Any collection with more than 100 records, or the seed's collection size recorded first.
**When**: `GET /v1/venues?limit=1000`
**Then**: `200`, `limit` is 100 and `items` holds at most 100 records.
Traces: SC-8 (DATA-002 AC-3)
Check: fetch_url

**Scenario**: Filter by venue returns only that venue's items with the full total
**Given**: Two seeded venues `hem-24` and `<second venue id>`; the menu items of `hem-24` are counted in `menu_items.json` as `<n>`.
**When**: `GET /v1/menu_items?venue=hem-24&limit=1`
**Then**: `200`; every item's `venue` is `hem-24`; `total` equals `<n>` (it counts all matches, not the one item on this page).
Traces: SC-9 (DATA-002 AC-4)
Check: fetch_url

**Scenario**: Repeated kind filter matches either value; empty value filters nothing
**Given**: The seeded venues include kinds `Specialty coffee` and `Street stall`.
**When**: `GET /v1/venues?kind=Specialty coffee&kind=Street stall&limit=100`, then `GET /v1/venues?kind=&limit=100`
**Then**: The first answers only venues whose `kind` is one of the two values, with `total` equal to the number of such venues in `venues.json`; the second answers every venue, `total` equal to the number in `venues.json`.
Traces: SC-10 (DATA-002 AC-5, AC-6)
Check: fetch_url

**Scenario**: Price range is inclusive at both ends
**Given**: Menu items priced 30000, 45000 and 60000 VND exist (seeded, or added by the owner session).
**When**: `GET /v1/menu_items?price_from=40000&price_to=60000&limit=100`
**Then**: `200`; the returned items are exactly those priced 45000 and 60000; the 30000 item is absent.
Traces: SC-11 (DATA-002 AC-7)
Check: fetch_url

**Scenario**: Accent-insensitive search finds a venue on page three
**Given**: The venue "Cà Phê Muối" exists and sits on page 3 of `GET /v1/venues?limit=12` with no filter (the tester confirms the position first; if it sits elsewhere the case is recorded UNVERIFIED with that reason).
**When**: `GET /v1/venues?q=ca phe muoi`
**Then**: `200`; the items include the venue "Cà Phê Muối" on page 1 of the search result.
Traces: SC-12 (DATA-002 AC-8)
Check: fetch_url

**Scenario**: Search restricted to a field ignores matches in other fields
**Given**: A venue `<venue id>` whose `area` is `District 3` and whose `name` does not contain `District 3`.
**When**: `GET /v1/venues?q=District 3&search=name&limit=100`, then `GET /v1/venues?q=District 3&limit=100`
**Then**: The first answer does not include `<venue id>`; the second, searching every text field, does include it.
Traces: SC-13 (DATA-002 AC-9)
Check: fetch_url

**Scenario**: Sort by group_max descending and ascending
**Given**: The seeded venues have distinct `group_max` values.
**When**: `GET /v1/venues?sort=-group_max&limit=100`, then `GET /v1/venues?sort=group_max&limit=100`
**Then**: The first lists the venues in decreasing `group_max`, the largest first; the second lists them in increasing `group_max`.
Traces: SC-14 (DATA-002 AC-10)
Check: fetch_url

**Scenario**: A just-edited record is first when sorted by updated_at descending
**Given**: The owner session; a venue `<venue id>` the owner has just changed with `PUT /v1/venues/<venue id>`.
**When**: `GET /v1/venues?sort=-updated_at&limit=12`
**Then**: `200`; the first item's `id` is `<venue id>`.
Traces: SC-15 (DATA-002 AC-11)
Check: fetch_url

**Scenario**: No sort follows position, not id or update time
**Given**: The seed has run; `venues.json` lists its ids in an order that is not alphabetical.
**When**: `GET /v1/venues?limit=100` with no `sort` parameter
**Then**: `items` ids come in exactly the order of `venues.json` (position, then id).
Traces: SC-16 (DATA-002 AC-12)
Check: fetch_url

**Scenario**: Unknown filter or sort name is refused and named
**Given**: The seed has run.
**When**: `GET /v1/venues?nofield=1`, then `GET /v1/venues?sort=nofield`
**Then**: Each answers `422 VALIDATION_FAILED` with `details` containing `{"field": "nofield", "code": "UNKNOWN_PARAMETER"}` in the first and `{"field": "sort", ...}` naming `nofield` in the second.
Traces: SC-17 (DATA-002 AC-13, pt 7; contract §2.5 UNKNOWN_PARAMETER)
Check: fetch_url

**Scenario**: Invalid page or limit is refused and named
**Given**: The seed has run.
**When**: `GET /v1/venues?page=0`, `GET /v1/venues?page=abc`, `GET /v1/venues?limit=-1`
**Then**: Each answers `422 VALIDATION_FAILED` with `details[].field` equal to `page` (first two) and `limit` (third).
Traces: SC-17 (DATA-002 failure: invalid page or limit)
Check: fetch_url

**Scenario**: No match answers an empty list with total 0
**Given**: The seed has run.
**When**: `GET /v1/venues?q=zzzqqxxnomatch`
**Then**: `200`, `items` is an empty list, `total` is 0.
Traces: SC-18 (DATA-002 empty result)
Check: fetch_url

## One record and visibility

**Scenario**: One venue is read by id with the JSON's field names
**Given**: The seed has run; venue `hem-24` exists in `venues.json`.
**When**: `GET /v1/venues/hem-24`
**Then**: `200`; the body has `name`, `area`, and `good_for` as a JSON list, equal to the file's values.
Traces: SC-19 (DATA-003 AC-1)
Check: fetch_url

**Scenario**: Unknown id answers 404 in the error envelope
**Given**: The seed has run; no venue `nope` exists.
**When**: `GET /v1/venues/nope`
**Then**: `404` with body `error.code` equal to `NOT_FOUND` and a `request_id` present.
Traces: SC-19 (DATA-003 AC-2; contract §2.3)
Check: fetch_url

**Scenario**: A sample response hides dietary from a visitor
**Given**: The seed has run; sample response `r-sat-3` carries dietary text in `responses.json`; no session and no token.
**When**: `GET /v1/responses/r-sat-3`
**Then**: `200`; the body has no `dietary` key.
Traces: SC-20 (DATA-003 AC-3)
Check: fetch_url

**Scenario**: A real response's dietary is shown to the owner
**Given**: A real meetup `<real meetup>` with a response `<real response>` whose `dietary` holds text; the owner session.
**When**: `GET /v1/responses/<real response>` with the owner session cookie; then the same request with no session.
**Then**: With the owner session `200` and `dietary` is present with the stored text; with no session `200` and no `dietary` key.
Traces: SC-20 (DATA-003 AC-4)
Check: fetch_url

**Scenario**: A real meetup is 404 by id to a visitor and to another organizer
**Given**: A real meetup `<real meetup>` created by organizer B; a signed-in session for organizer A (`set_db_state`).
**When**: `GET /v1/meetups/<real meetup>` with no session; then with organizer A's session.
**Then**: Both answer `404` with `error.code` `NOT_FOUND`; neither body contains the meetup's `title`.
Traces: SC-21 (DATA-003 AC-5, AC-9)
Check: fetch_url

**Scenario**: The invite code reads the public fields only; a wrong code is 404
**Given**: The real meetup `<real meetup>` with invite code `<its code>`.
**When**: `GET /v1/meetups/<real meetup>?code=<its code>`, then `GET /v1/meetups/<real meetup>?code=<another code>`.
**Then**: The first answers `200` with the public fields (`id`, `code`, `title`, `description`, `organizer`, `payer`, `status`, `slots`, `final_slot`, `venue`, `candidate_venues`, `people`, `updated_at`) and no `bill_total`, `paid`, `reminder_channel`, `ship`, `discount`, `tip`, `split_mode` or share key; the second answers `404`.
Traces: SC-22 (DATA-003 AC-6, AC-7)
Check: fetch_url

**Scenario**: The organizer's session and the admin read every field of a real meetup
**Given**: The real meetup `<real meetup>` created by organizer B, with `bill_total` set; organizer B's session; the owner session.
**When**: `GET /v1/meetups/<real meetup>` with organizer B's session, then with the owner session.
**Then**: Both answer `200` and both bodies contain `bill_total`, `paid` and `reminder_channel`.
Traces: SC-23 (DATA-003 AC-8)
Check: fetch_url

**Scenario**: Sample meetup and sample orders are readable without a session
**Given**: The seed has run; no session and no token.
**When**: `GET /v1/meetups/m-sat`, then `GET /v1/orders?meetup=m-fri&limit=100`.
**Then**: The meetup answers `200` with its public fields; the orders answer `200` with the sample order lines in full (`item`, `size`, `sugar`, `ice`, `qty`, `price` present on each).
Traces: SC-24 (DATA-003 AC-11)
Check: fetch_url

**Scenario**: A real meetup's orders and responses are empty to a visitor with no token
**Given**: The real meetup `<real meetup>` has at least one response and one order; no session and no token.
**When**: `GET /v1/orders?meetup=<real meetup>`, then `GET /v1/responses?meetup=<real meetup>`.
**Then**: Each answers `200` with `items` an empty list and `total` 0; neither answers `403`.
Traces: SC-25 (DATA-003 AC-12, DATA-002 AC-14)
Check: fetch_url

**Scenario**: An organizer's meetup list holds only their own meetups and the samples
**Given**: Organizer A has one real meetup `<meetup A>`; organizer B has one real meetup `<meetup B>`; organizer A's session.
**When**: `GET /v1/meetups?limit=100`
**Then**: `200`; the items are `<meetup A>` and the sample meetups `m-sat`, `m-fri`, `m-reunion` only; `<meetup B>` is absent; `total` equals the number of those items.
Traces: SC-26 (DATA-002 AC-15)
Check: fetch_url

**Scenario**: An edit token lists only the responses it owns
**Given**: A real meetup with two responses: `<response of Khanh>` owned by the edit token `<token>` (sha256 stored on his `meetup_people` row by `set_db_state`) and one other response owned by another name.
**When**: `GET /v1/responses?meetup=<real meetup>` with header `X-Edit-Token: <token>`.
**Then**: `200`; `items` holds only `<response of Khanh>`; `total` is 1.
Traces: SC-27 (DATA-003 AC-10). Until the `meetups` story issues tokens, the token fixture is arranged by `set_db_state`; the case is not reclassified.
Check: fetch_url

## Writes, public adds and upload

**Scenario**: The owner creates, changes and deletes a venue
**Given**: The owner session; a valid venue body with every required schema field.
**When**: `POST /v1/venues` with that body; then `GET /v1/venues/<new id>`; then `PUT /v1/venues/<new id>` changing `tagline`; then `GET /v1/venues/<new id>`; then `DELETE /v1/venues/<new id>`; then `GET /v1/venues/<new id>`.
**Then**: The `POST` answers `201` with a server-made `id`; the first `GET` returns the record; the `PUT` answers `200` and the next `GET` shows the new tagline; the `DELETE` answers `204`; the last `GET` answers `404`.
Traces: SC-28 (DATA-004 AC-1, AC-2, AC-3)
Check: fetch_url

**Scenario**: A write with no session is refused and changes nothing
**Given**: The seed has run; venue `hem-24` with its `tagline` recorded; no session; a valid `X-Edit-Token` value sent on one of the two requests.
**When**: `PUT /v1/venues/hem-24` with a changed tagline (with and without the token header), then `DELETE /v1/venues/hem-24` with no session.
**Then**: Each answers `401` with `error.code` `UNAUTHENTICATED`; `GET /v1/venues/hem-24` afterwards returns the recorded tagline and the venue still exists.
Traces: SC-29 (DATA-004 AC-4, AC-5, AC-10; the token is ignored on a generic route)
Check: fetch_url

**Scenario**: Creating a venue with no session answers 401
**Given**: The seed has run; a valid venue body; no session.
**When**: `POST /v1/venues` with that body; then `GET /v1/venues?limit=100`.
**Then**: `401` with `error.code` `UNAUTHENTICATED`; the venue is absent from the list (`total` unchanged).
Traces: SC-29 (DATA-004 AC-4 for POST), SC-34 (other collection without a session)
Check: fetch_url

**Scenario**: An organizer's session is forbidden on generic writes
**Given**: Organizer A's session; venue `hem-24` with its `tagline` recorded.
**When**: `POST /v1/venues` with a valid body; `PUT /v1/venues/hem-24` with a changed tagline; `DELETE /v1/venues/hem-24`.
**Then**: Each answers `403` with `error.code` `PERMISSION_DENIED`; `GET /v1/venues/hem-24` returns the recorded tagline and the venue exists; the list `total` is unchanged.
Traces: SC-30 (DATA-004 AC-9)
Check: fetch_url

**Scenario**: An unknown body field is refused and named
**Given**: The owner session; venue `hem-24` with its `tagline` recorded.
**When**: `PUT /v1/venues/hem-24` with a body that sets a valid `tagline` and a field `colour` set to `red`.
**Then**: `422 VALIDATION_FAILED` with `details` containing `{"field": "colour", "code": "UNKNOWN_FIELD"}`; `GET /v1/venues/hem-24` returns the recorded tagline (nothing stored).
Traces: SC-31 (DATA-004 AC-7, pt 5; contract §2.5 generic-route exception)
Check: fetch_url

**Scenario**: A readonly field set by the caller is refused and nothing is stored
**Given**: The owner session; venue `hem-24` with its `updated_at` and `tagline` recorded.
**When**: `PUT /v1/venues/hem-24` with a valid `tagline` and a `updated_at` value of `2000-01-01T00:00:00+07:00`; then `PUT /v1/venues/hem-24` with a `code` value set.
**Then**: Each answers `422 VALIDATION_FAILED` with `details[].code` `NOT_ALLOWED` naming `updated_at` and `code` respectively; `GET /v1/venues/hem-24` returns the recorded `tagline` and `updated_at`.
Traces: SC-31 (DATA-004 pt 7; contract §2.5 readonly rule)
Check: fetch_url

**Scenario**: A menu item pointing at a missing venue is refused
**Given**: The owner session; a valid menu item body with `venue` set to `no-such-venue`.
**When**: `POST /v1/menu_items` with that body.
**Then**: `422 VALIDATION_FAILED` with `details` containing `{"field": "venue", "code": "UNKNOWN_REFERENCE"}`; `GET /v1/menu_items?limit=100` total is unchanged.
Traces: SC-32 (DATA-004 AC-8)
Check: fetch_url

**Scenario**: Deleting a referenced venue answers 409 naming the referencing collection
**Given**: The owner session; venue `hem-24` is referenced by at least one seeded menu item.
**When**: `DELETE /v1/venues/hem-24`; then `GET /v1/venues/hem-24`.
**Then**: `409 CONFLICT` with `details` containing `{"code": "REFERENCED"}` and a `message` naming the collection `menu_items`; the following `GET` answers `200` and the venue still exists.
Traces: SC-33 (DATA-004 failure: referenced record; contract §2.3 REFERENCED)
Check: fetch_url

**Scenario**: PUT or DELETE of an unknown id answers 404
**Given**: The owner session; no venue `no-such-venue` exists.
**When**: `PUT /v1/venues/no-such-venue` with a valid body; then `DELETE /v1/venues/no-such-venue`.
**Then**: Each answers `404` with `error.code` `NOT_FOUND`; the list `total` is unchanged.
Traces: SC-33 (DATA-004 failure: not found)
Check: fetch_url

**Scenario**: A visitor's survey answer is added without a session and starts pending
**Given**: A real meetup `<real meetup>` with its invite code; no session; no token.
**When**: `POST /v1/responses` with `meetup` `<real meetup>`, `name` `Lan`, and valid `free_slots`, `area`, `budget`, `favourite`.
**Then**: `201` with a server-made `id` and `rsvp` `pending`; the `POST` to any other collection without a session (see the case above) answers `401`.
Traces: SC-34 (DATA-005 AC-1, AC-4)
Check: fetch_url

**Scenario**: A visitor's order price is the menu price and visitor-set fields are ignored
**Given**: A real meetup `<real meetup>` with a menu item `<item>` whose menu price is `<price>` (read from `menu_items`); no session.
**When**: `POST /v1/orders` with one line for `<item>` and a visitor-supplied `price` of 1 and a visitor-supplied `id` `visitor-chosen-id`.
**Then**: `201`; the returned line's `price` equals `<price>` and not 1; the returned `id` is not `visitor-chosen-id`.
Traces: SC-35 (DATA-005 AC-5; contract §2.5 public-add exception)
Check: fetch_url

**Scenario**: The twenty-first add request in an hour is refused with 429
**Given**: The tester has restarted the backend (counter at zero); no session; the caller has made 20 `POST /v1/responses` in the hour, each valid.
**When**: The 21st `POST /v1/responses` with valid fields.
**Then**: `429` with `error.code` `RATE_LIMITED` and a `Retry-After` header in seconds; a `GET` of the survey list for that meetup shows no record from the 21st request.
Traces: SC-36 (DATA-005 AC-2)
Check: fetch_url

**Scenario**: The owner's session is never rate limited
**Given**: The tester has restarted the backend; the owner session; 24 valid `POST /v1/venues` already made this hour.
**When**: The 25th `POST /v1/venues` with a valid body.
**Then**: `201` with a server-made `id`.
Traces: SC-36 (DATA-005 AC-3)
Check: fetch_url

**Scenario**: One order request of three lines counts as one add request
**Given**: The tester has restarted the backend; no session; 19 add requests already made this hour.
**When**: `POST /v1/orders` carrying 3 valid lines for one meetup and one person; then one more `POST /v1/responses` with valid fields.
**Then**: The first answers `201` with 3 lines stored (`GET` of the lines shows 3 for that person); the second answers `429` with `RATE_LIMITED`, so the 3-line request counted as the 20th add.
Traces: SC-37 (DATA-005 AC-7, AC-8)
Check: fetch_url

**Scenario**: An order of twenty-one lines is refused and nothing is stored
**Given**: The tester has restarted the backend; no session; a real meetup `<real meetup>` and person `Lan`.
**When**: `POST /v1/orders` with a `lines` list of 21 valid lines.
**Then**: `422 VALIDATION_FAILED` with `details` containing `{"field": "lines", "code": "TOO_MANY"}`; the caller's add counter is not used up by it, and `GET /v1/orders?meetup=<real meetup>` shows no line for `Lan`.
Traces: SC-37 (DATA-005 AC-9)
Check: fetch_url

**Scenario**: A visitor's undefined field on a public add is refused with 400
**Given**: A real meetup `<real meetup>`; no session.
**When**: `POST /v1/responses` with valid fields plus an undefined field `colour` set to `red`.
**Then**: `400 MALFORMED_REQUEST` with `details` containing `{"field": "colour", "code": "UNKNOWN_FIELD"}`; no record is stored.
Traces: contract (POST /v1/responses; §2.5 public-add rule: undefined field is 400)
Check: fetch_url

**Scenario**: The owner uploads a PNG and the url serves an image
**Given**: The owner session; a valid PNG file of a few kilobytes.
**When**: `POST /v1/uploads` as multipart with the file in part `file`; then `GET` of the returned `url`.
**Then**: The upload answers `201` with `{"url": ...}`; the `GET` of the url answers `200` with an image content type.
Traces: SC-38 (DATA-006 AC-1)
Check: fetch_url

**Scenario**: Upload without a session is refused
**Given**: No session; the same valid PNG file.
**When**: `POST /v1/uploads` with the file in part `file`.
**Then**: `401` with `error.code` `UNAUTHENTICATED`.
Traces: SC-38 (DATA-006 AC-2)
Check: fetch_url

**Scenario**: Upload of a text file or no file is refused with 422
**Given**: The owner session.
**When**: `POST /v1/uploads` with a text file (`notes.txt`) in part `file`; then `POST /v1/uploads` with no `file` part.
**Then**: Each answers `422 VALIDATION_FAILED` with `details[].field` equal to `file`.
Traces: SC-38 (DATA-006 AC-3, failure: invalid input)
Check: fetch_url

**Scenario**: A seeded venue keeps its /images/ picture path
**Given**: The seed has run; venue `hem-24` has `image` in `venues.json` starting with `/images/`.
**When**: `GET /v1/venues/hem-24`
**Then**: `200`; `image` starts with `/images/` and equals the file's value.
Traces: SC-38 (DATA-006 AC-4)
Check: fetch_url

## Contract rules for the endpoints of this story

**Scenario**: A write without a JSON content type is refused with 400
**Given**: The owner session; venue `hem-24`.
**When**: `PUT /v1/venues/hem-24` with header `Content-Type: text/plain` and a valid JSON body.
**Then**: `400 MALFORMED_REQUEST`; the venue is unchanged.
Traces: contract (§2.1 Content type; §2.3 MALFORMED_REQUEST)
Check: fetch_url

**Scenario**: The request id is echoed and present in every error body
**Given**: The seed has run.
**When**: `GET /v1/venues/nope` with request header `X-Request-Id: test-req-1`.
**Then**: `404`; the response header `X-Request-Id` is `test-req-1`; the body's `error.request_id` is `test-req-1`.
Traces: contract (§2.1 Trace header; §2.3 envelope)
Check: fetch_url

**Scenario**: A store failure answers 500 INTERNAL without internal detail
**Given**: The seed has run; the tester renames the `venues` table for the duration of the case and restores it afterwards.
**When**: `GET /v1/venues?limit=12`
**Then**: `500` with `error.code` `INTERNAL`, a `request_id`, and a `message` containing no SQL, table name or host name.
Traces: contract (§2.3 INTERNAL; the backend rule for a failed query)
Check: fetch_url

**Scenario**: A refused database connection answers 503 UNAVAILABLE
**Given**: The seed has run; the tester takes the database away with `set_db_available` while the backend keeps running.
**When**: `GET /v1/venues?limit=12`
**Then**: `503` with `error.code` `UNAVAILABLE`; the body contains no SQL or host name. The tester restores the database afterwards.
Traces: contract (§2.3 UNAVAILABLE; §2.1 dependency refused the connection)
Check: fetch_url

## Frontend data layer

**Scenario**: The first page shows twelve venues and load more appends the rest
**Given**: Fifteen venues exist; the browser opens the venues list page (`/venues`) with the default build (no `VITE_API_URL`).
**When**: The visitor waits for the first page to show, then presses the "load more" control once.
**Then**: Twelve venue cards are shown first; after the press exactly fifteen are shown; the requests the page sent include `/api/v1/venues` with `limit=12` and then `page=2`.
Traces: SC-39 (DATA-007 AC-1; the base is `/api` when `VITE_API_URL` is unset)
Check: interact_page

**Scenario**: A failing API shows an error and no stale venue as fresh
**Given**: The tester renames the `venues` table so the list query fails with 500 for the case; the browser opens `/venues`.
**When**: The page finishes loading.
**Then**: The hook reports its error through the page's own wording and no venue card is shown; the restored table is put back afterwards.
Traces: SC-39 (DATA-007 AC-3, failure: upstream failure)
Check: render_url

**Scenario**: The search box sends q to the API and shows a match from page two
**Given**: The venues list page at `/venues`; a venue whose name is found only on page 2 of the unfiltered list.
**When**: The visitor types that word into the search box bound to `q`.
**Then**: The requests the page sent include `q=<word>`; the matching venue is shown; no request is replaced by a filter over the loaded page (the page's requests carry the query).
Traces: SC-40 (DATA-007 AC-2)
Check: interact_page

**Scenario**: A save with a value over the schema max shows the server's message
**Given**: The owner signed in at `/admin/sign-in` with the owner session; the management area venue editor is open on `hem-24`; `schema.json` gives the `tagline` max as `<max>`.
**When**: The owner types a tagline of `<max> + 1` characters into the tagline field and presses save.
**Then**: The editor shows the server's message naming `tagline` (the error is an `Error` carrying the server's text); after a reload `GET /v1/venues/hem-24` returns the old tagline.
Traces: SC-41 (DATA-007 AC-5)
Check: interact_page

**Scenario**: A delete the server refuses shows the server's message
**Given**: The owner session in the management area; venue `hem-24` is referenced by menu items.
**When**: The owner presses delete on `hem-24` and confirms.
**Then**: The editor shows the server's message that names `menu_items`; the venue still appears in the venues list after a reload.
Traces: SC-41 (DATA-007 AC-5 for deleteRecord; contract §2.3 REFERENCED)
Check: interact_page

**Scenario**: A saved tagline shows on the page without a reload
**Given**: The venue page `/venues/hem-24` is open in the browser; the owner saves a changed tagline in the management area in the same browser session.
**When**: The owner saves the changed tagline.
**Then**: The venue page shows the new tagline without a page reload.
Traces: SC-41 (DATA-007 AC-4)
Check: manual
Reason: `interact_page` drives one page and reloads it on navigation; it cannot hold the venue page open while a second screen saves and then observe the first page changing without a reload.

**Scenario**: Content stays hidden on first load until the hooks' requests end
**Given**: A fresh browser on the first load of the venues page, with the API answering slowly (the tester cannot delay responses).
**When**: The page is opened.
**Then**: The page content is hidden until the hook requests end or 1.5 seconds pass; nothing moves once the records land.
Traces: SC-42 (DATA-007 AC-6)
Check: manual
Reason: `render_url` sees the settled page only; no instrument holds an API response back to observe the hidden interval.

**Scenario**: The data folder holds only the schema and the hook file
**Given**: The branch under test.
**When**: The files under `code/frontend/src/data/` are listed.
**Then**: Exactly `index.ts` and `schema.json` remain; no component file is changed by the story.
Traces: SC-43 (DATA-007 AC-7, DATA-001 AC-5)
Check: manual
Reason: none of the listed instruments reads the repository tree or the diff; a reviewer checks the file listing and the changed-file list of the pull request.

**Scenario**: An unknown record shows the page's not-found text and no item
**Given**: The seed has run; no venue `nope` exists.
**When**: The visitor opens `/venues/nope`.
**Then**: The page shows its own "could not find" text and no venue name or picture.
Traces: SC-43 (DATA-007 AC-7 for `useRecord`: unknown id yields no item)
Check: render_url

## Not checked here

- Admin sign-in and the owner session cookie itself — `admin` story; the owner-session cases above assume that route exists and fail as UNVERIFIED if it does not.
- Organizer sign-in and sessions — `auth` story; organizer sessions are arranged with `set_db_state` here.
- Creating real meetups through the app, the edit token being issued on the first write, lock and bill rules — `meetups`, `orders`, `billing` stories; real meetups and tokens are arranged here.
- A re-run of the seed not duplicating records — DATA-001 failure table lists it as "not applicable: migrations run once"; checking it means restarting the service and reading its start-up log, which no listed instrument reads.
- The database `CHECK (char_length ≤ max)` behind SC-4 — a second line that only a bypassed handler would reach; the API refusal is the observable check above.
- Organizer endpoints of `meetups` that answer `NOT_FOUND` to another organizer's writes — `meetups` story.
- Any AFTER LAUNCH feature — none is in this story.
