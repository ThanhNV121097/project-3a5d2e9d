# Test cases — Organizer drink totals and Lock orders

Module: `orders` · Story: `docs/orders/stories/organizer-drink-totals-and-lock-orders.md` · Requirements: ORD-005, ORD-006 (`docs/orders/SRS.md`)
Contract: `docs/architecture/services.md` §3.6 (`GET /v1/meetups/{id}/order-totals`, `POST /v1/meetups/{id}/lock-orders`, and the order writes that answer 409 after the lock).

**Risk level: high.** The lock fixes what the bill is split by; a write that slips past the lock, or a totals figure that differs from the stored lines, changes money. Every write path after the lock and every denial is covered.

**Fixtures used below** (created through the API before each case; none is a seed record):
- *Meetup A*: created by the organizer account, title "Chốt test", venue `Hem 24` locked, status `scheduled`, people Lan and Khanh. Orders: Lan 2 × "Cà phê sữa" size M (35.000 ₫ each, sugar 50, ice regular); Khanh 1 × "Trà đào" size M (45.000 ₫, sugar 50, ice regular).
- *Meetup B*: as Meetup A, with status `polling` (no venue locked yet).
- *Meetup C*: a meetup owned by a second organizer account created through `POST /v1/accounts`.
- Expected totals for Meetup A: cups 3, total `115.000 ₫` (115000).

## Coverage map

| Criterion | Cases |
|---|---|
| SC-1 | 1.1, 1.2 |
| SC-2 | 2.1 |
| SC-3 | 3.1 |
| SC-4 | 4.1, 4.2 |
| SC-5 | 5.1, 5.2 |
| SC-6 | 6.1 |
| SC-7 | 7.1 |
| SC-8 | 8.1, 8.2 |
| SC-9 | 9.1 |
| SC-10 | 10.1, 10.2 |
| SC-11 | 11.1, 11.2 |
| SC-12 | 12.1, 12.2 |
| SC-13 | 13.1 |
| SC-14 | 14.1 |
| SC-15 | 15.1 |
| SC-16 | 16.1 |
| SC-17 | 17.1, 17.2 |
| SC-18 | 18.1 |
| SC-19 | 19.1 |
| SC-20 | 20.1 |
| SC-21 | 21.1 |
| SC-22 | 22.1 |
| SC-23 | 23.1 |
| SC-24 | 24.1 |
| SC-25 | 25.1, 25.2 |
| SC-26 | 26.1 |
| SC-27 | 27.1, 27.2 |
| Contract | C1 … C8 |

## Organizer totals page (ORD-005)

**Scenario 1.1: Figures and cards for two people (SC-1)**
**Given**: Meetup A exists and the organizer is signed in in the browser.
**When**: the organizer opens `/meetups/<id of Meetup A>/orders`.
**Then**: the page shows the figure "Cups" with `3` and the figure "Total" with `115.000 ₫`, and one card for "Khanh" (total `45.000 ₫`) followed by one card for "Lan" (total `70.000 ₫`), in that order by name.
Traces: SC-1 (ORD-005 AC-1)
Check: render_url

**Scenario 1.2: "By person" is the pressed default toggle (SC-1)**
**Given**: Meetup A exists and the organizer is signed in.
**When**: the organizer opens `/meetups/<id of Meetup A>/orders` and reads the toggles without pressing anything.
**Then**: the control labelled "By person" has `aria-pressed="true"` and the control labelled "By drink" has `aria-pressed="false"`.
Traces: SC-1 (ORD-005 AC-1)
Check: interact_page

**Scenario 2.1: Eyebrow, title and lede (SC-2)**
**Given**: Meetup A exists and the organizer is signed in.
**When**: the organizer opens `/meetups/<id of Meetup A>/orders`.
**Then**: the page shows the eyebrow text "Drink orders", the meetup title "Chốt test" as the `h1`, and the lede "Read it out at the counter: by person, or by drink."
Traces: SC-2 (ORD-005 AC-1)
Check: render_url

**Scenario 3.1: "By drink" shows the table and "By person" returns to the cards (SC-3)**
**Given**: Meetup A exists, the organizer is signed in and the page is open on "By person".
**When**: the organizer presses "By drink", reads the table, then presses "By person".
**Then**: after "By drink" a table is shown with the column headers "Cups", "Drink", "For" and "Amount", and the person cards are no longer shown; after "By person" the cards for "Khanh" and "Lan" are shown again and the table is gone.
Traces: SC-3 (ORD-005 AC-2)
Check: interact_page

**Scenario 4.1: Identical cups from two people form one row (SC-4)**
**Given**: Meetup A's orders are replaced so that Lan has 1 × "Cà phê sữa" size M, sugar 50, ice regular, and Khanh has 1 × the same drink with the same choices.
**When**: the organizer opens the page and presses "By drink".
**Then**: the table has one row with "Cups" `2`, the drink "Cà phê sữa", and "For" naming both "Khanh" and "Lan", and no second row for that drink.
Traces: SC-4 (ORD-005 AC-3)
Check: interact_page

**Scenario 4.2: Drink rows are ordered most cups first, ties by drink name (SC-4)**
**Given**: Meetup D has orders: 3 cups of "Trà đào" (size M, sugar 50, ice regular), 2 cups of "Cà phê sữa" (same choices), 2 cups of "Bạc xỉu" (same choices), spread over two people.
**When**: the organizer calls `GET /v1/meetups/<id of Meetup D>/order-totals` with the organizer session.
**Then**: the response is `200` and `by_drink` lists the item names in the order "Trà đào" (cups 3), "Bạc xỉu" (cups 2), "Cà phê sữa" (cups 2), the two ties sorted by `item_name`.
Traces: SC-4 (ORD-005 AC-3), contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario 5.1: A person who has not ordered is listed under "Waiting for" (SC-5)**
**Given**: Meetup A's people are Lan, Khanh and Mai, and Mai has no order lines.
**When**: the organizer opens `/meetups/<id of Meetup A>/orders` on "By person".
**Then**: below the cards the page shows the text "Waiting for" followed by "Mai", and "Mai" has no card.
Traces: SC-5 (ORD-005 AC-4)
Check: render_url

**Scenario 5.2: The endpoint lists waiting people in people order (SC-5)**
**Given**: the Meetup A state of Scenario 5.1.
**When**: the organizer calls `GET /v1/meetups/<id of Meetup A>/order-totals`.
**Then**: `200` and `waiting_for` equals `["Mai"]`, and `by_person` contains exactly the entries "Khanh" and "Lan".
Traces: SC-5 (ORD-005 AC-4), contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario 6.1: A line of one cup has no "1 ×" prefix (SC-6)**
**Given**: Meetup A, where Khanh's only line is 1 × "Trà đào" (45.000 ₫).
**When**: the organizer opens the page on "By person".
**Then**: Khanh's card shows the line "Trà đào" with `45.000 ₫` and the text "1 ×" does not appear anywhere in Khanh's card.
Traces: SC-6 (ORD-005 AC-5)
Check: render_url

**Scenario 7.1: A line of two cups shows the multiplier and the line total (SC-7)**
**Given**: Meetup A, where Lan's line is 2 × "Cà phê sữa" at 35.000 ₫ each, size M, sugar 50, ice regular.
**When**: the organizer opens the page on "By person".
**Then**: Lan's card shows the initial "L", the name "Lan", the person total `70.000 ₫`, and the line reads "2 ×" with the amount `70.000 ₫`, and the choices appear as text (size M, 50% sugar, regular ice).
Traces: SC-7 (ORD-005 AC-6)
Check: render_url

**Scenario 8.1: Another organizer's meetup id shows the not-found state (SC-8)**
**Given**: Meetup C belongs to a second organizer account; the first organizer is signed in.
**When**: the first organizer opens `/meetups/<id of Meetup C>/orders`.
**Then**: the page shows "We could not find this meetup" and no figures or cards.
Traces: SC-8 (ORD-005 AC-7)
Check: render_url

**Scenario 8.2: Unknown and other-organizer ids answer 404 (SC-8)**
**Given**: the first organizer is signed in; Meetup C belongs to the second organizer.
**When**: the first organizer calls `GET /v1/meetups/<id of Meetup C>/order-totals`, and then `GET /v1/meetups/no-such-meetup/order-totals`.
**Then**: both answer `404` with error code `NOT_FOUND`, and neither body contains any order line or person name.
Traces: SC-8 (ORD-005 AC-7), contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario 9.1: A line added by a guest appears after the organizer reloads (SC-9)**
**Given**: Meetup A is open in the organizer's browser on the totals page showing "Cups" `3`; the status is still `scheduled`.
**When**: a guest posts a new order `POST /v1/orders` for the name "Mai" with one cart line 1 × "Cà phê sữa" size M, sugar 50, ice regular (and no `price` field), and the organizer then reloads the page.
**Then**: the POST answers `201`, and after the reload "Cups" shows `4` and "Total" shows `150.000 ₫`, with a card for "Mai".
Traces: SC-9 (ORD-005 AC-8)
Check: interact_page

**Scenario 10.1: Signed out, the page redirects to sign-in (SC-10)**
**Given**: no organizer session exists in the browser.
**When**: the visitor opens `/meetups/<id of Meetup A>/orders`.
**Then**: the browser lands on `/sign-in?next=` followed by the encoded path of the totals page, and the figures and cards are not shown.
Traces: SC-10 (ORD-005 Not permitted)
Check: render_url

**Scenario 10.2: The totals API answers 401 without a session (SC-10)**
**Given**: no session cookie is sent.
**When**: the client calls `GET /v1/meetups/<id of Meetup A>/order-totals`.
**Then**: `401` with error code `UNAUTHENTICATED`.
Traces: SC-10 (ORD-005 Not permitted), contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario 11.1: A meetup with no orders shows empty figures (SC-11)**
**Given**: Meetup E has people Lan and Khanh and no order lines.
**When**: the organizer opens `/meetups/<id of Meetup E>/orders`.
**Then**: "Cups" shows `0`, "Total" shows `0 ₫`, no person card is shown, and "Waiting for" lists "Lan" and "Khanh".
Traces: SC-11 (ORD-005 Empty)
Check: render_url

**Scenario 11.2: The endpoint answers empty totals (SC-11)**
**Given**: Meetup E as in Scenario 11.1.
**When**: the organizer calls `GET /v1/meetups/<id of Meetup E>/order-totals`.
**Then**: `200` with `cups` `0`, `total` `0`, `by_person` `[]`, `by_drink` `[]`, and `waiting_for` `["Lan","Khanh"]` in people order.
Traces: SC-11 (ORD-005 Empty), contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario 12.1: Totals equal the stored price times cups, using the price at send time (SC-12)**
**Given**: Meetup A; Lan's line was sent when "Cà phê sữa" cost 35.000 ₫; afterwards the admin changed that menu item's size-M price to 60.000 ₫ through the admin management list.
**When**: the organizer calls `GET /v1/meetups/<id of Meetup A>/order-totals`.
**Then**: `200`, Lan's `line_total` is `70000` with `price` `35000` and `qty` `2`, `total` is `115000`, and `by_drink` amounts are sums of stored `price` × `qty` (the drink "Cà phê sữa" has `amount` `70000`).
Traces: SC-12 (ORD-005 pt 5), contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario 12.2: The page's total equals the sum of its cards (SC-12)**
**Given**: Meetup A with Lan 2 × 35.000 ₫ and Khanh 1 × 45.000 ₫.
**When**: the organizer opens the page on "By person".
**Then**: "Total" shows `115.000 ₫`, which equals the card totals `70.000 ₫` plus `45.000 ₫`.
Traces: SC-12 (ORD-005 pt 5)
Check: render_url

## Lock orders panel (ORD-006)

**Scenario 13.1: Status polling shows the not-yet panel (SC-13)**
**Given**: Meetup B (status `polling`) exists and the organizer is signed in.
**When**: the organizer opens `/meetups/<id of Meetup B>/orders`.
**Then**: the panel shows "Lock the time and venue first, then guests can order." and a button "Back to the meetup", and no button "Lock orders" is shown.
Traces: SC-13 (ORD-006 AC-1)
Check: render_url

**Scenario 14.1: Status scheduled shows the open panel with a primary lock button (SC-14)**
**Given**: Meetup A (status `scheduled`) and the organizer is signed in.
**When**: the organizer opens the totals page.
**Then**: the panel shows "Orders are open. Guests can still add and change their drinks." and a button "Lock orders" styled as the primary action.
Traces: SC-14 (ORD-006 AC-2)
Check: render_url

**Scenario 15.1: "Lock orders" asks for confirmation and changes nothing yet (SC-15)**
**Given**: Meetup A with status `scheduled`, the organizer signed in on the totals page.
**When**: the organizer presses "Lock orders".
**Then**: the question "Lock the orders?" appears with "Guests can no longer add or change their drinks. This cannot be undone." and the buttons "Yes, lock orders" and "Not yet"; the "Lock orders" button is no longer shown; the status remains `scheduled`.
Traces: SC-15 (ORD-006 AC-3)
Check: interact_page

**Scenario 16.1: "Not yet" closes the question and keeps the status (SC-16)**
**Given**: Meetup A with status `scheduled`, and the confirm question of Scenario 15.1 is open.
**When**: the organizer presses "Not yet", then reloads the page.
**Then**: the question is closed, and after the reload the panel reads "Orders are open. Guests can still add and change their drinks." with the "Lock orders" button, and no banner "Orders are locked." is shown.
Traces: SC-16 (ORD-006 AC-4)
Check: interact_page

**Scenario 17.1: "Yes, lock orders" shows the locked banner (SC-17)**
**Given**: Meetup A with status `scheduled`, the confirm question is open.
**When**: the organizer presses "Yes, lock orders".
**Then**: the banner "Orders are locked. Guests can no longer change their drinks." is shown and the "Lock orders" button and the question are no longer shown.
Traces: SC-17 (ORD-006 AC-5)
Check: interact_page

**Scenario 17.2: The lock sets the meetup to orders-locked (SC-17)**
**Given**: Meetup A with status `scheduled`.
**When**: the organizer calls `POST /v1/meetups/<id of Meetup A>/lock-orders` with the organizer session and an empty JSON body `{}`, then calls `GET /v1/meetups/<id of Meetup A>`.
**Then**: the POST answers `200` with `status` `orders-locked` and a non-null `orders_locked_at`; the GET shows `status` `orders-locked`.
Traces: SC-17 (ORD-006 AC-5), contract (POST /v1/meetups/{id}/lock-orders)
Check: fetch_url

**Scenario 18.1: The locked banner links to the split page (SC-18)**
**Given**: Meetup A has been locked (status `orders-locked`) and the organizer is on the totals page.
**When**: the organizer presses the link "Split and pay".
**Then**: the browser route becomes `/meetups/<id of Meetup A>/split`.
Traces: SC-18 (ORD-006 AC-9)
Check: interact_page

**Scenario 19.1: A guest add after the lock is refused (SC-19)**
**Given**: Meetup A has status `orders-locked`.
**When**: a guest posts `POST /v1/orders` for a new name "Hoa" with one valid cart line 1 × "Cà phê sữa" size M, sugar 50, ice regular.
**Then**: `409` with error code `CONFLICT`, detail code `ORDERS_LOCKED`, and a message saying orders are locked; nothing is stored and "Hoa" is not in `people`.
Traces: SC-19 (ORD-006 AC-6)
Check: fetch_url

**Scenario 20.1: A guest change or removal after the lock is refused and nothing changes (SC-20)**
**Given**: Meetup A has status `orders-locked`; Lan's lines are 2 × "Cà phê sữa" (as Scenario 1.1), and Lan's edit token is known to the test.
**When**: a guest sends `PUT /v1/meetups/<id of Meetup A>/orders/Lan` with `X-Edit-Token` set to Lan's token and a body with one line 1 × "Cà phê sữa" size M, sugar 50, ice regular (a change), and then with a body containing a different single line (a removal of the earlier line).
**Then**: both requests answer `409` with detail code `ORDERS_LOCKED`; `GET /v1/orders?meetup=<id of Meetup A>` with Lan's token still returns Lan's original 2 cups.
Traces: SC-20 (ORD-006 AC-7)
Check: fetch_url

**Scenario 21.1: The organizer's own order post is refused after the lock (SC-21)**
**Given**: Meetup A has status `orders-locked` and the organizer is signed in.
**When**: the organizer posts `POST /v1/orders` with the organizer session for "Organizer" with one valid cart line 1 × "Cà phê sữa" size M, sugar 50, ice regular.
**Then**: `409` with detail code `ORDERS_LOCKED`; the totals endpoint still shows `cups` `3`.
Traces: SC-21 (ORD-006 AC-8)
Check: fetch_url

**Scenario 22.1: Another organizer's lock is refused and changes nothing (SC-22)**
**Given**: Meetup C belongs to the second organizer, status `scheduled`; the first organizer is signed in.
**When**: the first organizer calls `POST /v1/meetups/<id of Meetup C>/lock-orders` with `{}`, then the second organizer calls `GET /v1/meetups/<id of Meetup C>`.
**Then**: the POST answers `404` with error code `NOT_FOUND`, and the GET shows `status` `scheduled`.
Traces: SC-22 (ORD-006 AC-10), contract (POST /v1/meetups/{id}/lock-orders)
Check: fetch_url

**Scenario 23.1: Locking a meetup that is still polling is refused (SC-23)**
**Given**: Meetup B has status `polling`, the organizer signed in.
**When**: the organizer calls `POST /v1/meetups/<id of Meetup B>/lock-orders` with `{}`, then `GET /v1/meetups/<id of Meetup B>`.
**Then**: the POST answers `409` with detail code `NOT_LOCKED_YET`; the GET shows `status` `polling`.
Traces: SC-23 (ORD-006 AC-11), contract (POST /v1/meetups/{id}/lock-orders)
Check: fetch_url

**Scenario 24.1: A second lock leaves the meetup locked without error (SC-24)**
**Given**: Meetup A has been locked once; the first `POST /v1/meetups/<id of Meetup A>/lock-orders` answered `200` and its `orders_locked_at` value was recorded.
**When**: the organizer calls `POST /v1/meetups/<id of Meetup A>/lock-orders` with `{}` again, then `GET /v1/meetups/<id of Meetup A>`.
**Then**: the second POST answers `200` with `status` `orders-locked`, the GET shows `status` `orders-locked`, and `orders_locked_at` equals the recorded value.
Traces: SC-24 (ORD-006 AC-12), contract (POST /v1/meetups/{id}/lock-orders)
Check: fetch_url

**Scenario 25.1: A failed lock shows a message, no banner, and can be retried (SC-25)**
**Given**: Meetup A has status `scheduled`, the organizer is on the totals page with the confirm question open, and the database is then made unavailable with `set_db_available` (the backend keeps running).
**When**: the organizer presses "Yes, lock orders".
**Then**: the banner "Orders are locked. Guests can no longer change their drinks." is not shown, a message says the orders were not locked, and the question with "Yes, lock orders" and "Not yet" is still available to press again; after the database is restored, pressing "Yes, lock orders" shows the banner.
Traces: SC-25 (ORD-006 Upstream failure)
Check: interact_page

**Scenario 25.2: The lock answers 503 when the database refuses the connection (SC-25)**
**Given**: Meetup A has status `scheduled`; the database is made unavailable with `set_db_available`.
**When**: the organizer calls `POST /v1/meetups/<id of Meetup A>/lock-orders` with `{}`.
**Then**: `503` with error code `UNAVAILABLE`, and after the database is restored `GET /v1/meetups/<id of Meetup A>` shows `status` `scheduled`.
Traces: SC-25 (ORD-006 Upstream failure), contract (POST /v1/meetups/{id}/lock-orders)
Check: fetch_url

**Scenario 26.1: No control offers to undo the lock (SC-26)**
**Given**: Meetup A has status `orders-locked`; the organizer is on the totals page.
**When**: the organizer reads the page.
**Then**: the page text contains the banner "Orders are locked. Guests can no longer change their drinks." and does not contain the words "Unlock", "Undo" or "Reopen", and no button with those words is present.
Traces: SC-26 (ORD-006 pt 5)
Check: render_url

## Layout (ORD-005 Responsive)

**Scenario 27.1: At 320 px the page has no horizontal scroll (SC-27)**
**Given**: Meetup A with status `scheduled` and the organizer signed in, the viewport is 320 px wide.
**When**: the organizer opens the totals page.
**Then**: the document's scroll width is not greater than 320 px, and the element `main` is no wider than the viewport.
Traces: SC-27 (ORD-005 Responsive)
Check: measure_styles

**Scenario 27.2: At 320 px the toggles and the table remain usable inside their container (SC-27)**
**Given**: Meetup A with status `scheduled`, viewport 320 px, the organizer on the totals page.
**When**: the organizer presses "By drink" and then reads the table's wrapper.
**Then**: "By drink" and "By person" are both reachable and pressable; the table's wrapper element has computed `overflow-x` of `auto` or `scroll`, and the page itself does not scroll horizontally.
Traces: SC-27 (ORD-005 Responsive)
Check: interact_page

## Contract (services.md §3.6)

**Scenario C1: The totals response has the contract's shape (contract)**
**Given**: Meetup A as in Scenario 1.1.
**When**: the organizer calls `GET /v1/meetups/<id of Meetup A>/order-totals`.
**Then**: `200` with the top-level keys `cups` (3), `total` (115000), `by_person`, `waiting_for` and `by_drink`; each `by_person` entry has `name`, `total` and `lines`, and each line has `item`, `item_name`, `size`, `sugar`, `ice`, `note`, `qty`, `price` and `line_total`; each `by_drink` entry has `item`, `item_name`, `size`, `sugar`, `ice`, `cups`, `for` and `amount`.
Traces: contract (GET /v1/meetups/{id}/order-totals)
Check: fetch_url

**Scenario C2: A guest edit token without a session is refused on the totals (contract)**
**Given**: Meetup A exists; Lan's edit token is known to the test; no session cookie is sent.
**When**: a client calls `GET /v1/meetups/<id of Meetup A>/order-totals` with header `X-Edit-Token` set to Lan's token.
**Then**: `403` with error code `PERMISSION_DENIED`, and no order line or amount is in the body.
Traces: contract (GET /v1/meetups/{id}/order-totals), contract (§2.2 status rules)
Check: fetch_url

**Scenario C3: The admin session may read any meetup's totals (contract)**
**Given**: Meetup A exists; the admin is signed in through the admin sign-in and no organizer session is sent.
**When**: the admin calls `GET /v1/meetups/<id of Meetup A>/order-totals`.
**Then**: `200` with `cups` `3` and `total` `115000`.
Traces: contract (GET /v1/meetups/{id}/order-totals, auth: organizer of {id} or admin)
Check: fetch_url

**Scenario C4: The lock without a session is refused (contract)**
**Given**: Meetup A has status `scheduled`; no session cookie is sent.
**When**: a client calls `POST /v1/meetups/<id of Meetup A>/lock-orders` with `{}`.
**Then**: `401` with error code `UNAUTHENTICATED`, and `GET /v1/meetups/<id of Meetup A>` still shows `status` `scheduled`.
Traces: contract (POST /v1/meetups/{id}/lock-orders)
Check: fetch_url

**Scenario C5: A guest edit token is refused on the lock (contract)**
**Given**: Meetup A has status `scheduled`; Lan's edit token is known to the test; no session cookie is sent.
**When**: a client calls `POST /v1/meetups/<id of Meetup A>/lock-orders` with `X-Edit-Token` set to Lan's token and `{}`.
**Then**: `403` with error code `PERMISSION_DENIED`, and the status stays `scheduled`.
Traces: contract (POST /v1/meetups/{id}/lock-orders), contract (§2.2: a guest token on an organizer route is 403)
Check: fetch_url

**Scenario C6: A body field the lock does not define is rejected (contract)**
**Given**: Meetup A has status `scheduled` and the organizer session is held.
**When**: the organizer calls `POST /v1/meetups/<id of Meetup A>/lock-orders` with the body `{"status":"orders-locked"}`.
**Then**: `400` with error code `MALFORMED_REQUEST` and detail code `UNKNOWN_FIELD`; the status stays `scheduled`.
Traces: contract (POST /v1/meetups/{id}/lock-orders), contract (§2.5 unknown field is 400)
Check: fetch_url

**Scenario C7: Locking a settled meetup answers 200 unchanged (contract)**
**Given**: Meetup S has status `settled` (set up through the billing flow) and `orders_locked_at` is set.
**When**: the organizer calls `POST /v1/meetups/<id of Meetup S>/lock-orders` with `{}`.
**Then**: `200` with `status` `settled` and `orders_locked_at` unchanged.
Traces: contract (POST /v1/meetups/{id}/lock-orders, idempotent for settled)
Check: fetch_url

**Scenario C8: A PUT of an order after the lock answers 409 with the detail code (contract)**
**Given**: Meetup A has status `orders-locked`; Khanh's edit token is known to the test and Khanh has 1 line.
**When**: a guest calls `PUT /v1/meetups/<id of Meetup A>/orders/Khanh` with `X-Edit-Token` set to Khanh's token and a body with one valid line.
**Then**: `409` with error code `CONFLICT` and detail code `ORDERS_LOCKED`.
Traces: contract (PUT /v1/meetups/{id}/orders/{name}), SC-20 (ORD-006 AC-7)
Check: fetch_url

## Not checked here

- Two lock requests landing at the same instant (the conditional update race): needs two requests issued simultaneously, which no instrument in this pipeline does. Only the sequential case (Scenario 24.1) is checked.
- Settled meetups showing the locked banner (ORD-006 assumption): needs the `billing` settle flow, built by the `billing` story; its banner case belongs to that story.
- The "Split and pay" target page `/meetups/:id/split`: built by `billing`; this story checks only the link's route (Scenario 18.1).
- Guest-side reading of "Your order is final" after the lock: ORD-004, the story "Drink orders with size, sugar, ice and Lock orders: orders".

## Read-back

Criteria SC-1 … SC-27 each have at least one case in the coverage map above (SC-1, SC-9, SC-12 and SC-27 have two). Contract cases C1 … C8 cover the organizer totals endpoint, the lock endpoint (auth, body rule, settled, 404/409 paths) and the order-write 409 after the lock.

Open point for TL (not resolved here): the SRS lists "Upstream failure" for the lock but does not name the message text; Scenario 25.1 checks only "a message says the orders were not locked", as the story wording does.
