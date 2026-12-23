# Story — Drink orders with size, sugar, ice and Lock orders: orders (guest side)

Module: `orders` · Requirements: ORD-001, ORD-002, ORD-003, ORD-004 (SRS `docs/orders/SRS.md`)

## Split note

The SRS carries 59 criteria for six requirements, far above the ~40 a single verification round can cover. This story keeps the **guest side** (ORD-001 to ORD-004: the menu, the options, the cart, sending, changing your own order, and the server refusing writes once orders are locked). The **organizer side** (ORD-005 totals by person and by drink, ORD-006 "Lock orders" button and its confirm) is split into the plan item "Organizer drink totals and Lock orders" and depends on this story ("Drink orders with size, sugar, ice and Lock orders: orders").

## User story

As a **guest** (anyone with the invite link, no account), I want to pick drinks from the locked venue's menu with size, sugar, ice and a note, send them as my order and change them until the organizer locks, so that the organizer knows what to order and the bill can be split by what I had.

## In scope

- Page `/join/:code/order` (JoinOrder, MenuList, DrinkOptions, OrderPanel): menu grouped by kind, options well, "Your order" cart panel, sent state, locked state, not-yet state, bad-link state.
- Backend of this module: read the venue menu for a meetup code, name-taken check, send an order (all lines, all or none), replace own order with the edit token (MTG-005), read own lines, server-side pricing from the menu, validation, 409 once the meetup status is `orders-locked` or `settled` (or not yet `scheduled`), 20-adds-an-hour rate limit (a cart counts as one add; a replacement does not count).
- Header cart badge showing cups in the draft.
- Money in VND (`35.000 ₫`).

## Out of scope

- Organizer page `/meetups/:id/orders`, totals, "Waiting for", and the "Lock orders" button and endpoint (ORD-005, ORD-006): separate plan item, depends on this one. Until it lands, tests put a meetup into `orders-locked` by seeding its status.
- Online payment, a checkout page, the scaffold's `CartDrawer` (the cart is the "Your order" panel); the order is never shown as paid.
- Menu items and their management (`data`, `admin`); sending orders to the venue.
- Splitting money and the `/join/:code/pay` page content (`billing`); this story only links to it.
- Cancelling a whole order: no control is drawn; a guest sends fewer lines (an order cannot be empty).

## UI scope

Screens from the approved design: My drinks `/join/:code/order` with states default (menu, empty order), options open, sent, orders locked, venue not chosen yet, invite link does not work. Option chips are buttons with `aria-pressed`; steppers labelled "One fewer" / "One more"; usable at 320 px; the order panel is below the menu on a phone and sticky beside it from 1024 px. Styling uses design tokens only. Mock first, then the API replaces it.

## Acceptance criteria

SC-1 [ORD-001 AC-1]: For a scheduled meetup at "Hem 24", `/join/<code>/order` shows the eyebrow "Your drinks", `h1` "Pick your drink", the lede naming the venue, the steps "Answer", "Drinks" (filled), "Pay", the menu grouped by kind and the "Your order" panel.
SC-2 [ORD-001 AC-2]: A menu row shows the item's name, its note and its size-M price, e.g. `35.000 ₫`.
SC-3 [ORD-001 AC-3]: Pressing a row opens its options under it and the row icon becomes a minus.
SC-4 [ORD-001 AC-4]: Pressing an open row closes its options.
SC-5 [ORD-001 AC-5]: For a meetup still collecting answers the page shows "The venue is not chosen yet. Come back once the time and venue are locked." and no menu or order panel.
SC-6 [ORD-001 AC-6]: When orders are locked every menu row is disabled and cannot be opened.
SC-7 [ORD-001 AC-7]: `/join/nope/order` shows `h1` "This invite link does not work".
SC-8 [ORD-001 AC-8]: Only the meetup's venue's items are listed.
SC-9 [ORD-001 Not yet]: An order write for a meetup whose time and venue are not locked is refused with 409; nothing is stored.
SC-10 [ORD-002 AC-1]: For an item with an L extra of 10.000 ₫ the "Size" group shows M and "L +10.000 ₫".
SC-11 [ORD-002 AC-2]: For an item with no L extra no "Size" group shows.
SC-12 [ORD-002 AC-3]: The options open with M, 50% and "Regular ice" pressed (exactly one chip per group) and an empty note; the groups offer 0/30/50/70/100% and "No ice", "Less ice", "Regular ice", "Hot".
SC-13 [ORD-002 AC-4]: With price 40.000 ₫ and extra 10.000 ₫, pressing L shows unit price `50.000 ₫`.
SC-14 [ORD-002 AC-5]: Typing 51 characters in "Note for the bar" keeps only 50.
SC-15 [ORD-002 AC-6]: With 30% sugar and "Less ice", "Add to my order" puts the drink with those choices into "Your order" and closes the well; "Close" closes it without adding.
SC-16 [ORD-002 AC-7]: Adding the same drink with the same choices twice gives one line with 2 cups.
SC-17 [ORD-002 AC-8]: A browser price of 1 for a 40.000 ₫ item is ignored; the stored price per cup is 40.000 ₫ (L adds the menu's extra).
SC-18 [ORD-002 AC-9]: Sugar 45 or ice `crushed` is refused with 422 naming the field; nothing stored.
SC-19 [ORD-002 AC-10]: Size L for an item with no L extra, or an item not on the meetup's venue menu, is refused with 422 naming `size` / the item field.
SC-20 [ORD-002 Boundary/Price change]: A note of exactly 50 characters is accepted, 51 gives 422; a later menu price change does not alter lines already sent.
SC-21 [ORD-003 AC-1]: With nothing picked the panel shows "Your order", "Your name", "Nothing yet. Pick a drink from the menu.", "Total" `0 ₫`, a disabled "Send my order" and "Add your name and a drink first."
SC-22 [ORD-003 AC-2]: Two cups of a 35.000 ₫ drink show the line `70.000 ₫` and total `70.000 ₫`; each line shows the name and choices as text (size, "{n}% sugar", ice, note).
SC-23 [ORD-003 AC-3]: "One more" raises cups and total by one cup's price (maximum 20).
SC-24 [ORD-003 AC-4]: "One fewer" on a 1-cup line leaves it at 1.
SC-25 [ORD-003 AC-5]: "Remove" removes the line and updates the total.
SC-26 [ORD-003 AC-6]: With name "Khanh" and a line, "Send my order" stores the order in one request and the panel shows "Thanks, Khanh". The name field holds at most 30 characters and is prefilled with the survey name on this device.
SC-27 [ORD-003 AC-7]: When "Lan" ordered on another device, typing "lan " shows "Someone with this name has already ordered. Use a different name." and disables sending; the server answers 409 to the send itself. The name check answers only taken or free.
SC-28 [ORD-003 AC-8]: A 31-character name is refused with 422 naming `person`.
SC-29 [ORD-003 AC-9]: With three cups in the draft the header cart badge reads 3 on any page.
SC-30 [ORD-003 AC-10]: After sending, the meetup's people contain the name exactly once.
SC-31 [ORD-003 AC-11]: 21 cups on one line is 422 naming `qty`.
SC-32 [ORD-003 AC-12]: With 19 adds used this hour, a cart of 3 lines answers 201, stores 3 lines and counts as one add; the next add request answers 429 with a try-later message.
SC-33 [ORD-003 AC-13]: A cart of 21 distinct lines is 422 naming `lines`; nothing stored.
SC-34 [ORD-003 Upstream failure]: If the send fails the draft stays and a message says the order was not sent.
SC-35 [ORD-004 AC-1]: After sending, the panel shows "Thanks, Khanh", "Your order is in. You can change it until {organizer} locks the orders.", the lines with cups, choices and price, "Change my order" and "See my share".
SC-36 [ORD-004 AC-2, AC-3]: "Change my order" loads the lines into the draft; sending again replaces all earlier lines in one step (a failed request leaves the old lines intact).
SC-37 [ORD-004 AC-4]: A replacement for "Khanh" from a device without the edit token (or with a wrong one, including the organizer) is 403 and the lines are unchanged; a guest reads back only their own lines; a replacement does not count toward the rate limit.
SC-38 [ORD-004 AC-5, AC-7]: With orders locked, Khanh's device shows "Orders are locked. Your order is final." with no "Change my order"; a guest who ordered nothing sees "You did not order a drink."
SC-39 [ORD-004 AC-6, ORD-003 Locked]: With status `orders-locked` or `settled`, any add, change or remove of an order line, from anyone, is 409 and lines are unchanged.
SC-40 [ORD-004 AC-8]: "See my share" goes to `/join/<code>/pay`.

## Dependencies

- Meetups story (invite code, people, edit token MTG-005, lock of time and venue making status `scheduled`) and the data story (menu_items, orders table, rate limit, seed) must land first.
- Organizer lock story ("Organizer drink totals and Lock orders") depends on this one; this story only honours the resulting status.
- No external account or key.

## Assumptions

- The edit token is the one issued by the meetups story for this meetup and name.
- Every venue shown has menu items (an empty menu is not designed).
- Maximum 20 lines per send and 20 cups per line.
