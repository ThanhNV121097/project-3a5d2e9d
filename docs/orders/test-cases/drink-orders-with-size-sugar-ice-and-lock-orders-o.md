# Test cases — Drink orders with size, sugar, ice and Lock orders: orders (guest side)

Module: `orders` · Story: `docs/orders/stories/drink-orders-with-size-sugar-ice-and-lock-orders-o.md` · Requirements: ORD-001 … ORD-004 (SRS `docs/orders/SRS.md`)
Risk: **high** — the stored price per cup, the name ownership rule and the 409 lock are money- and ownership-bearing, so every write rule has an API case as well as a page case.
Covered criteria: SC-1 … SC-40 (each has at least one case; `Traces:` names it).

## Fixtures

Created with `set_db_state` before the run (or present in the seed), and put back afterwards:

- **F1 — meetup "Hem 24"**: status `scheduled`, venue "Hem 24", organizer account named "Mai". Its id is `{id}` and its invite code is `{code}` (the code the fixture returns). No people yet.
- **F2 — meetup "Polling"**: status `polling`, no venue, code `{code-polling}`.
- **F3 — venue "Hem 24" menu**: "Cà phê sữa" (kind coffee, note "Condensed milk", price 35.000 ₫, size_up 10.000 ₫); "Bạc xỉu" (kind coffee, note "Milk coffee", price 40.000 ₫, size_up 10.000 ₫); "Trà đào" (kind tea, note "Peach tea", price 40.000 ₫, size_up 0).
- **F4 — venue "Cộng 1" menu**: "Sinh tố bơ" (kind juice and smoothie, price 45.000 ₫, size_up 0). Not on F1's venue.
- **F5 — a device that answered the survey as "Khanh"** on F1: the survey name is kept on that device.
- Orders are written only through the endpoints or the page; a case that needs an order line already stored creates it with `POST /v1/orders` first.
- Until the organizer lock story lands, a meetup is put into `orders-locked` or `settled` by seeding its `status` with `set_db_state`.
- `{item:Cà phê sữa}` and the other item ids are the fixture's ids.

## Scenarios

### Page: the menu and the options

**Scenario**: Guest order page shows its header, steps, menu grouped by kind and the "Your order" panel
**Given**: F1 is `scheduled` with venue "Hem 24"; the visitor has no session and no edit token.
**When**: the visitor opens `/join/{code}/order`.
**Then**: the visible text contains the eyebrow "Your drinks", the `h1` "Pick your drink", the lede "From Hem 24's menu. Size, sugar and ice are yours to set.", the steps "Answer", "Drinks" and "Pay", the item names "Cà phê sữa", "Bạc xỉu" and "Trà đào" under their kind headings, and the panel heading "Your order".
Traces: SC-1 (ORD-001 AC-1)
Check: render_url

**Scenario**: A menu row shows its name, its note and its size-M price
**Given**: F1 as above.
**When**: the visitor opens `/join/{code}/order`.
**Then**: the row for "Cà phê sữa" shows its name, the note "Condensed milk" and the price `35.000 ₫`; the row for "Bạc xỉu" shows `40.000 ₫`.
Traces: SC-2 (ORD-001 AC-2)
Check: render_url

**Scenario**: Pressing a menu row opens its options and turns its icon into a minus
**Given**: F1 as above; the menu is shown with every row closed.
**When**: the visitor presses the row "Cà phê sữa".
**Then**: the options well opens under that row (its "Size", "Sugar" and "Ice" groups are visible) and the row's icon changes from plus to minus (its `aria-expanded` reads `true`).
Traces: SC-3 (ORD-001 AC-3)
Check: interact_page

**Scenario**: Pressing an open row again closes its options
**Given**: F1 as above; the row "Cà phê sữa" is open.
**When**: the visitor presses "Cà phê sữa" a second time.
**Then**: the options well under "Cà phê sữa" is no longer visible and its `aria-expanded` reads `false`.
Traces: SC-4 (ORD-001 AC-4)
Check: interact_page

**Scenario**: A meetup still collecting answers shows the not-yet line and no menu
**Given**: F2 is `polling` (no venue).
**When**: the visitor opens `/join/{code-polling}/order`.
**Then**: the visible text contains "The venue is not chosen yet. Come back once the time and venue are locked."; no menu item name ("Cà phê sữa", "Bạc xỉu", "Trà đào") and no "Your order" panel is visible.
Traces: SC-5 (ORD-001 AC-5)
Check: render_url

**Scenario**: With orders locked every menu row is disabled and cannot be opened
**Given**: F1 is `orders-locked` (seeded for this case).
**When**: the visitor opens `/join/{code}/order` and presses the row "Cà phê sữa".
**Then**: every menu row's button is `disabled`, and after the press no options well is visible under any row.
Traces: SC-6 (ORD-001 AC-6)
Check: interact_page

**Scenario**: An unknown invite link shows the bad-link heading
**Given**: no meetup has the code `nope`.
**When**: the visitor opens `/join/nope/order`.
**Then**: the `h1` reads exactly "This invite link does not work".
Traces: SC-7 (ORD-001 AC-7)
Check: render_url

**Scenario**: The menu lists only the venue's own items
**Given**: F1 (venue "Hem 24") and F4 (venue "Cộng 1", item "Sinh tố bơ") exist.
**When**: the visitor opens `/join/{code}/order`.
**Then**: the visible text contains "Cà phê sữa", "Bạc xỉu" and "Trà đào", and does not contain "Sinh tố bơ".
Traces: SC-8 (ORD-001 AC-8)
Check: render_url

**Scenario**: A menu order write for a meetup whose time and venue are not locked is refused
**Given**: F2 is `polling`; no order line exists for it.
**When**: a client sends `POST /v1/orders` with body `{"meetup": "{id-polling}", "person": "Khanh", "lines": [{"item": "{item:Cà phê sữa}", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1}]}`.
**Then**: the response is `409` with `error.code` `CONFLICT` and `details[0].code` `NOT_LOCKED_YET`; a following `GET /v1/orders?meetup={id-polling}` with no token returns no line for "Khanh".
Traces: SC-9 (ORD-001 Not yet; contract POST /v1/orders)
Check: fetch_url

### Page: options well

**Scenario**: The "Size" group appears with "L +10.000 ₫" for an item that has an L extra
**Given**: F1; the item "Cà phê sữa" has size_up 10.000 ₫.
**When**: the visitor opens the row "Cà phê sữa".
**Then**: the options well shows a group labelled "Size" with the chips "M" and "L +10.000 ₫".
Traces: SC-10 (ORD-002 AC-1)
Check: interact_page

**Scenario**: No "Size" group for an item with no L extra
**Given**: F1; the item "Trà đào" has size_up 0.
**When**: the visitor opens the row "Trà đào".
**Then**: the options well shows the groups "Sugar" and "Ice" and no group labelled "Size".
Traces: SC-11 (ORD-002 AC-2)
Check: interact_page

**Scenario**: The options open with M, 50% sugar, "Regular ice" pressed and an empty note
**Given**: F1; no line in the draft.
**When**: the visitor opens the row "Cà phê sữa".
**Then**: the chip "M" has `aria-pressed="true"`, the chip "50%" has `aria-pressed="true"`, the chip "Regular ice" has `aria-pressed="true"`; each other chip in those groups has `aria-pressed="false"`; the "Note for the bar" field's value is empty. The sugar group offers exactly 0%, 30%, 50%, 70% and 100%; the ice group offers exactly "No ice", "Less ice", "Regular ice" and "Hot".
Traces: SC-12 (ORD-002 AC-3)
Check: interact_page

**Scenario**: Pressing L shows the unit price with the L extra added
**Given**: F1; "Bạc xỉu" has price 40.000 ₫ and size_up 10.000 ₫.
**When**: the visitor opens "Bạc xỉu" and presses the chip "L +10.000 ₫".
**Then**: the chip "L +10.000 ₫" has `aria-pressed="true"` and the unit price shown in the well reads `50.000 ₫`.
Traces: SC-13 (ORD-002 AC-4)
Check: interact_page

**Scenario**: The note keeps at most 50 characters
**Given**: F1; the options of "Cà phê sữa" are open.
**When**: the visitor types 51 characters (`a` repeated 51 times) into "Note for the bar".
**Then**: the field's value has length 50.
Traces: SC-14 (ORD-002 AC-5)
Check: interact_page

**Scenario**: "Add to my order" puts the drink with its choices into "Your order" and closes the well
**Given**: F1; the options of "Cà phê sữa" are open with the default choices.
**When**: the visitor presses the chip "30%", presses the chip "Less ice", then presses "Add to my order".
**Then**: the "Your order" panel lists one line for "Cà phê sữa" whose choices read as text include "30% sugar" and "Less ice"; the options well is no longer visible.
Traces: SC-15 (ORD-002 AC-6)
Check: interact_page

**Scenario**: "Close" closes the well without adding a line
**Given**: F1; the options of "Cà phê sữa" are open; the draft is empty.
**When**: the visitor presses the chip "30%" and then presses "Close".
**Then**: the options well is no longer visible and the "Your order" panel still reads "Nothing yet. Pick a drink from the menu." with the total `0 ₫`.
Traces: SC-15 (ORD-002 AC-6, the "Close" clause)
Check: interact_page

**Scenario**: The same drink with the same choices added twice is one line with 2 cups
**Given**: F1; the draft is empty.
**When**: the visitor opens "Cà phê sữa", presses "Add to my order", opens "Cà phê sữa" again with the same default choices and presses "Add to my order" a second time.
**Then**: the "Your order" panel has exactly one line for "Cà phê sữa" and that line shows `2` cups.
Traces: SC-16 (ORD-002 AC-7)
Check: interact_page

**Scenario**: The server prices the cup from the menu and ignores a browser-sent price
**Given**: F1; "Bạc xỉu" has price 40.000 ₫ and size_up 10.000 ₫.
**When**: a client sends `POST /v1/orders` with body `{"meetup": "{id}", "person": "Lan", "lines": [{"item": "{item:Bạc xỉu}", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1, "price": 1}]}`, and then a second send from a new name "Mai2" with `"size": "L"` in place of `"M"` and `"price": 1`.
**Then**: both answers are `201`; the stored line for "Lan" has `price` `40000`; the stored line for "Mai2" has `price` `50000`; in neither line is the browser's `1` stored.
Traces: SC-17 (ORD-002 AC-8; contract POST /v1/orders, ignored fields)
Check: fetch_url

**Scenario**: A sugar value outside the set is refused with 422 naming the field
**Given**: F1; the draft is empty; no line is stored for "Khanh".
**When**: a client sends `POST /v1/orders` with body `{"meetup": "{id}", "person": "Khanh", "lines": [{"item": "{item:Cà phê sữa}", "size": "M", "sugar": 45, "ice": "regular", "note": "", "qty": 1}]}`.
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines[0].sugar` and `code` is `NOT_ALLOWED`; `GET /v1/orders?meetup={id}` with no token returns no line for "Khanh".
Traces: SC-18 (ORD-002 AC-9, sugar part)
Check: fetch_url

**Scenario**: An ice value outside the four is refused with 422 naming the field
**Given**: F1; no line is stored for "Khanh".
**When**: a client sends `POST /v1/orders` with body `{"meetup": "{id}", "person": "Khanh", "lines": [{"item": "{item:Cà phê sữa}", "size": "M", "sugar": 50, "ice": "crushed", "note": "", "qty": 1}]}`.
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines[0].ice` and `code` is `NOT_ALLOWED`; no line is stored for "Khanh".
Traces: SC-18 (ORD-002 AC-9, ice part)
Check: fetch_url

**Scenario**: Size L for an item with no L extra is refused with 422 naming `size`
**Given**: F1; "Trà đào" has size_up 0.
**When**: a client sends `POST /v1/orders` with body `{"meetup": "{id}", "person": "Khanh", "lines": [{"item": "{item:Trà đào}", "size": "L", "sugar": 50, "ice": "regular", "note": "", "qty": 1}]}`.
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines[0].size` and `code` is `NOT_ALLOWED`; nothing is stored.
Traces: SC-19 (ORD-002 AC-10, size part)
Check: fetch_url

**Scenario**: An item that is not on the meetup's venue menu is refused with 422 naming the item
**Given**: F1 (venue "Hem 24"); "Sinh tố bơ" belongs to venue "Cộng 1".
**When**: a client sends `POST /v1/orders` with body `{"meetup": "{id}", "person": "Khanh", "lines": [{"item": "{item:Sinh tố bơ}", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1}]}`.
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines[0].item` and `code` is `UNKNOWN_REFERENCE`; nothing is stored.
Traces: SC-19 (ORD-002 Invalid input, item not on the venue menu)
Check: fetch_url

**Scenario**: A note of exactly 50 characters is accepted and 51 is refused
**Given**: F1; no line is stored for "Lan" or "Mai2".
**When**: a client sends `POST /v1/orders` for person "Lan" with a line whose `note` is 50 characters, then for person "Mai2" with a line whose `note` is 51 characters.
**Then**: the first answer is `201`; the second is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines[0].note`; "Lan"'s line stores the 50-character note and nothing is stored for "Mai2".
Traces: SC-20 (ORD-002 Boundary)
Check: fetch_url

**Scenario**: A menu price change does not alter a line sent before the change
**Given**: F1; "Bạc xỉu" has been sent by "Lan" at price 40.000 ₫ (the stored `price` is `40000`); the fixture then sets the menu price of "Bạc xỉu" to 45.000 ₫ with `set_db_state`.
**When**: a client reads `GET /v1/orders?meetup={id}` with "Lan"'s edit token in `X-Edit-Token`.
**Then**: the line for "Bạc xỉu" still has `price` `40000`.
Traces: SC-20 (ORD-002 Price change)
Check: fetch_url

### Page: the "Your order" panel

**Scenario**: The empty panel shows its wording, a total of 0 ₫ and a disabled send button
**Given**: F1; the visitor has no draft and no survey name on this device.
**When**: the visitor opens `/join/{code}/order`.
**Then**: the panel shows the heading "Your order", the field label "Your name", the text "Nothing yet. Pick a drink from the menu.", the label "Total" with `0 ₫`, the text "Add your name and a drink first." is visible, and the button "Send my order" is `disabled`.
Traces: SC-21 (ORD-003 AC-1)
Check: interact_page

**Scenario**: Two cups of a 35.000 ₫ drink show the line price and the total, with choices as text
**Given**: F1; the draft is empty.
**When**: the visitor opens "Cà phê sữa", presses "Add to my order" with the defaults, then presses "One more" on that line.
**Then**: the line shows `2` cups, its choices read as text "M", "50% sugar", "Regular ice", its line price reads `70.000 ₫` and the "Total" reads `70.000 ₫`.
Traces: SC-22 (ORD-003 AC-2)
Check: interact_page

**Scenario**: "One more" raises the cups and the total by one cup's price
**Given**: F1; a line of "Cà phê sữa" with 1 cup at 35.000 ₫ is in the draft; the total reads `35.000 ₫`.
**When**: the visitor presses "One more" on that line.
**Then**: the line shows `2` cups and the line price `70.000 ₫`; the "Total" reads `70.000 ₫`.
Traces: SC-23 (ORD-003 AC-3)
Check: interact_page

**Scenario**: "One more" stops at 20 cups
**Given**: F1; a line of "Cà phê sữa" with 20 cups is in the draft.
**When**: the visitor presses "One more" on that line.
**Then**: the line still shows `20` cups and the "One more" button is `disabled`.
Traces: SC-23 (ORD-003 AC-3, maximum 20 of the story)
Check: interact_page

**Scenario**: "One fewer" on a 1-cup line leaves it at 1
**Given**: F1; a line of "Cà phê sữa" with 1 cup is in the draft.
**When**: the visitor presses "One fewer" on that line.
**Then**: the line still shows `1` cup and the total is unchanged at `35.000 ₫`.
Traces: SC-24 (ORD-003 AC-4)
Check: interact_page

**Scenario**: "Remove" takes the line out and updates the total
**Given**: F1; two lines are in the draft: "Cà phê sữa" (1 cup, 35.000 ₫) and "Trà đào" (1 cup, 40.000 ₫); the total reads `75.000 ₫`.
**When**: the visitor presses "Remove" on the line "Trà đào".
**Then**: the line for "Trà đào" is no longer shown and the "Total" reads `35.000 ₫`.
Traces: SC-25 (ORD-003 AC-5)
Check: interact_page

**Scenario**: Sending the cart stores the order and shows the thanks line
**Given**: F1; the draft has one line of "Cà phê sữa" (1 cup); the name field holds "Khanh".
**When**: the visitor presses "Send my order".
**Then**: the panel shows "Thanks, Khanh"; a following `GET /v1/orders?meetup={id}` with Khanh's `X-Edit-Token` (issued in the send's `201` body) returns one line for "Cà phê sữa" with `qty` 1.
Traces: SC-26 (ORD-003 AC-6)
Check: interact_page

**Scenario**: The name field holds at most 30 characters and is prefilled with the survey name on this device
**Given**: F5 — "Khanh" answered the survey on this device; the visitor opens `/join/{code}/order`.
**When**: the visitor reads the "Your name" field, then types 31 characters into it.
**Then**: the field's value reads "Khanh" before typing; after typing 31 characters the field's value has length 30.
Traces: SC-26 (ORD-003 AC-6, the field clause)
Check: interact_page

**Scenario**: A name already ordered on another device is shown as taken, and sending is disabled
**Given**: F1; "Lan" has an order stored with her edit token on device 1; device 2 has a draft line.
**When**: on device 2 the visitor types "lan " into "Your name".
**Then**: the message "Someone with this name has already ordered. Use a different name." is visible and the button "Send my order" is `disabled`.
Traces: SC-27 (ORD-003 AC-7, page part)
Check: interact_page

**Scenario**: The name check answers only taken or free, and a send under a taken name is refused with 409
**Given**: F1; "Lan" has an order stored with her edit token; device 2 holds no token.
**When**: a client sends `GET /v1/meetups/{id}/name-checks?name=lan%20` and then `POST /v1/orders` with body `{"meetup": "{id}", "person": "lan ", "lines": [{"item": "{item:Cà phê sữa}", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1}]}` with no token.
**Then**: the name check answers `200` with `name_state` `TAKEN` and no order lines in its body; the send answers `409` with `error.code` `CONFLICT` and `details[0].code` `NAME_TAKEN`; nothing is stored under "lan".
Traces: SC-27 (ORD-003 AC-7, server part)
Check: fetch_url

**Scenario**: A 31-character name is refused with 422 naming `person`
**Given**: F1; no line is stored under the 31-character name.
**When**: a client sends `POST /v1/orders` with `person` of 31 characters and one valid line.
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `person` and `code` is `TOO_LONG`; nothing is stored.
Traces: SC-28 (ORD-003 AC-8)
Check: fetch_url

**Scenario**: The header cart badge shows the cups in the draft on any page
**Given**: F1; the draft is empty.
**When**: the visitor opens "Cà phê sữa", presses "Add to my order" three times (each time with the same choices), then opens `/`.
**Then**: the header cart link on `/` shows a badge whose text is `3`.
Traces: SC-29 (ORD-003 AC-9)
Check: interact_page

**Scenario**: After a send the meetup's people contain the name exactly once
**Given**: F1; no one has ordered yet; a draft line exists and the name is "Khanh".
**When**: the visitor sends the order; then a client sends `PUT /v1/meetups/{id}/orders/Khanh` with one line and Khanh's token.
**Then**: `GET /v1/meetups/{id}?code={code}` returns `people` with the name "Khanh" exactly once.
Traces: SC-30 (ORD-003 AC-10)
Check: fetch_url

**Scenario**: 21 cups on one line is refused with 422 naming `qty`
**Given**: F1; no line is stored for "Khanh".
**When**: a client sends `POST /v1/orders` with one line of `qty` 21.
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines[0].qty` and `code` is `OUT_OF_RANGE`; nothing is stored.
Traces: SC-31 (ORD-003 AC-11)
Check: fetch_url

**Scenario**: A cart of 3 lines counts as one add, and the next add is refused with 429
**Given**: F1; 19 add requests have already been made this hour from the same client address (sent by the tester with `POST /v1/orders` as distinct single-line carts under 19 distinct names).
**When**: a client sends `POST /v1/orders` for person "Khanh" with 3 distinct lines (the 20th add), then `POST /v1/orders` for person "Lan" with one line (the 21st add).
**Then**: the first send answers `201` with 3 stored lines for "Khanh"; the second answers `429` with `error.code` `RATE_LIMITED` and a `Retry-After` header.
Traces: SC-32 (ORD-003 AC-12)
Check: fetch_url

**Scenario**: A cart of 21 distinct lines is refused with 422 naming `lines`, and nothing is stored
**Given**: F1; no line is stored for "Khanh".
**When**: a client sends `POST /v1/orders` with 21 distinct lines (distinct items, sizes, sugar or ice values).
**Then**: the response is `422` with `error.code` `VALIDATION_FAILED` and a detail whose `field` is `lines` and `code` is `TOO_MANY`; `GET /v1/orders?meetup={id}` with no token returns no line for "Khanh".
Traces: SC-33 (ORD-003 AC-13)
Check: fetch_url

**Scenario**: A failed send keeps the draft and says the order was not sent
**Given**: F1; the draft holds one line of "Cà phê sữa" and the name "Khanh"; the next `POST /v1/orders` from the page is answered `500` by the server (forced with `interact_page`).
**When**: the visitor presses "Send my order".
**Then**: a message saying the order was not sent is visible (the wording the design draws for it); the draft still holds the "Cà phê sữa" line with 1 cup and the name "Khanh"; the panel does not show "Thanks, Khanh".
Traces: SC-34 (ORD-003 Upstream failure)
Check: interact_page

### Sent state, change, lock

**Scenario**: The sent state shows the thanks line, the lines, "Change my order" and "See my share"
**Given**: F1; "Khanh" has sent 2 cups of "Cà phê sữa"; the organizer's name is "Mai".
**When**: the visitor (on Khanh's device) opens `/join/{code}/order`.
**Then**: the visible text contains "Thanks, Khanh", "Your order is in. You can change it until Mai locks the orders.", the line "Cà phê sữa" with `2` cups, and the buttons "Change my order" and "See my share".
Traces: SC-35 (ORD-004 AC-1)
Check: interact_page

**Scenario**: "Change my order" brings Khanh's lines back into the draft
**Given**: F1; the sent state of "Khanh" with 2 cups of "Cà phê sữa" is shown.
**When**: the visitor presses "Change my order".
**Then**: the "Your order" draft shows one line for "Cà phê sữa" with `2` cups and the name field reads "Khanh".
Traces: SC-36 (ORD-004 AC-2)
Check: interact_page

**Scenario**: Sending the changed draft replaces Khanh's earlier lines in one step
**Given**: F1; "Khanh" has 2 cups of "Cà phê sữa" stored; the draft was brought back by "Change my order".
**When**: the visitor presses "One fewer" on the line (so 1 cup remains) and then presses "Send my order".
**Then**: `GET /v1/orders?meetup={id}` with Khanh's token returns exactly one line for "Khanh" with `qty` 1; no earlier 2-cup line remains.
Traces: SC-36 (ORD-004 AC-3)
Check: interact_page

**Scenario**: A failed replacement leaves the earlier lines intact
**Given**: F1; "Khanh" has 2 cups of "Cà phê sữa" stored; the draft has been changed to 1 cup; the next `PUT /v1/meetups/{id}/orders/Khanh` from the page is answered `500` by the server (forced with `interact_page`).
**When**: the visitor presses "Send my order".
**Then**: the message that the order was not sent is visible; then `GET /v1/orders?meetup={id}` with Khanh's token still returns Khanh's 2-cup line.
Traces: SC-36 (ORD-004 Integrity, failed request)
Check: interact_page

**Scenario**: A replacement without the edit token, or with a wrong one or the organizer's session, is refused with 403
**Given**: F1; "Khanh" has 2 cups of "Cà phê sữa" stored with Khanh's token; the organizer "Mai" is signed in.
**When**: a client sends `PUT /v1/meetups/{id}/orders/Khanh` with body `{"lines": [{"item": "{item:Bạc xỉu}", "size": "M", "sugar": 50, "ice": "regular", "note": "", "qty": 1}]}` (a) with no `X-Edit-Token`, (b) with a wrong 43-character token, (c) with the organizer's session cookie and no token.
**Then**: each of (a), (b), (c) answers `403` with `error.code` `PERMISSION_DENIED`; `GET /v1/orders?meetup={id}` with Khanh's token still returns Khanh's 2 lines of "Cà phê sữa" and no "Bạc xỉu" line.
Traces: SC-37 (ORD-004 AC-4)
Check: fetch_url

**Scenario**: A guest reads back only their own lines, and a replacement does not count toward the rate limit
**Given**: F1; "Khanh" and "Lan" each have stored lines; 19 add requests have been made this hour from the same client address.
**When**: a client sends `GET /v1/orders?meetup={id}` with Khanh's token; then sends 25 `PUT /v1/meetups/{id}/orders/Khanh` requests, each with Khanh's token and one valid line.
**Then**: the read-back returns only Khanh's lines (no line for "Lan"); all 25 replacements answer `200`, none `429`; a following add `POST /v1/orders` for a new name answers `201` (it is the 20th add).
Traces: SC-37 (ORD-004 AC-3, read-back and "not an add")
Check: fetch_url

**Scenario**: Once orders are locked the sent state says the order is final and offers no change
**Given**: F1 is seeded to `orders-locked`; "Khanh" has sent 2 cups; the visitor is on Khanh's device.
**When**: the visitor opens `/join/{code}/order`.
**Then**: the visible text contains "Orders are locked. Your order is final."; the button "Change my order" does not exist in the page.
Traces: SC-38 (ORD-004 AC-5)
Check: interact_page

**Scenario**: A guest who ordered nothing sees "You did not order a drink." once orders are locked
**Given**: F1 is seeded to `orders-locked`; "Hoa" has never ordered; the visitor is on Hoa's device with no draft.
**When**: the visitor opens `/join/{code}/order`.
**Then**: the visible text contains "You did not order a drink."
Traces: SC-38 (ORD-004 AC-7)
Check: interact_page

**Scenario**: With orders locked every add, replacement and removal is refused with 409 and the lines do not change
**Given**: F1 is seeded to `orders-locked`; "Khanh" has 2 cups of "Cà phê sữa" stored.
**When**: a client sends `POST /v1/orders` for a new name "Lan" with one line; then sends `PUT /v1/meetups/{id}/orders/Khanh` with one line and Khanh's token, and with an empty lines list `{"lines": []}` in a further request.
**Then**: the add and the replacement each answer `409` with `error.code` `CONFLICT` and `details[0].code` `ORDERS_LOCKED`; the empty-list request answers `422` (an order cannot be empty) and the lines do not change; `GET /v1/orders?meetup={id}` with Khanh's token still returns Khanh's 2-cup line and no line for "Lan".
Traces: SC-39 (ORD-004 AC-6; ORD-003 Locked)
Check: fetch_url

**Scenario**: With status `settled` every add and replacement is refused with 409
**Given**: F1 is seeded to `settled`; "Khanh" has 2 cups of "Cà phê sữa" stored.
**When**: a client sends `POST /v1/orders` for a new name "Lan" with one line; then sends `PUT /v1/meetups/{id}/orders/Khanh` with one valid line and Khanh's token.
**Then**: both answer `409` with `error.code` `CONFLICT` and `details[0].code` `ORDERS_LOCKED`; Khanh's lines are unchanged and no line is stored for "Lan".
Traces: SC-39 (ORD-004 AC-6; ORD-003 Locked, settled)
Check: fetch_url

**Scenario**: "See my share" goes to the pay page of the same meetup
**Given**: F1; "Khanh" has sent an order and the sent state is shown.
**When**: the visitor presses "See my share".
**Then**: the browser's path is `/join/{code}/pay`.
Traces: SC-40 (ORD-004 AC-8)
Check: interact_page

## Not checked here

- **Criteria not covered by a case:** none. All 40 story criteria have at least one case above.
- **Performance** (ORD-002 / NFR: a 10-line send answers within 500 ms at p95 with 10,000 orders): needs a load generator with 10,000 stored orders; no instrument in this pipeline produces that. Not a case here.
- **Two devices editing one name at the same instant** (ORD-004 failure "Conflict"): two requests landing at the same moment cannot be made to race from these instruments. Only the sequential form (token owner wins, other gets 403) is covered by the 403 case above.
- **The layout at 320 px and the sticky order panel from 1024 px** (ORD-001 point 1, NFR Responsive): these are design-walk checks (`test_design_ui`), not criteria of this story's SC list; not repeated here.
- **Admin single-line form of `POST /v1/orders`** (the management list): owned by the `data` and `admin` stories; this story does not test it.
- **Organizer totals and "Lock orders"** (ORD-005, ORD-006): the organizer story "Organizer drink totals and Lock orders", tested there. This story only seeds the status.

## Coverage check

| Criterion | Cases |
|---|---|
| SC-1 … SC-9 (page and not-yet) | Page: C1–C9 |
| SC-10 … SC-20 (options and note) | C10–C20 (SC-15 has two cases, SC-17 and SC-20 one each for their two parts) |
| SC-21 … SC-34 (panel, send, rate limit, failure) | C21–C34 |
| SC-35 … SC-40 (sent state, change, lock, share) | C35–C40 and the cases for SC-36, SC-37, SC-38, SC-39 |

Every criterion SC-1 … SC-40 has at least one case whose `Traces:` line names it. Failure cases: SC-9 (not yet), SC-18, SC-19, SC-27 (taken name), SC-28, SC-31, SC-33, SC-34 (send failure), SC-36 (replacement failure), SC-37 (403), SC-39 (409 lock), SC-32 (429). Boundary cases: SC-14 (51 characters), SC-20 (50 and 51), SC-23 (20 cups), SC-26 (30-character field), SC-31 (21 cups), SC-33 (21 lines).
