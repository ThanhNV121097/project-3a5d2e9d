# Story — Organizer drink totals and Lock orders

Module: `orders` · Implements: ORD-005, ORD-006 (`docs/orders/SRS.md`)

## User story

As an organizer, I want to read the drink orders by person and by drink and then lock them, so that what I say at the counter and what the bill is split by stay fixed.

## In scope

- Page `/meetups/:id/orders` (`Orders`, `OrderSheet`): eyebrow "Drink orders", meetup title as `h1`, lede, figures "Cups" and "Total" (VND).
- Toggles "By person" (default) and "By drink"; "Waiting for" line; "We could not find this meetup" state.
- Lock panel in three states, the confirm question "Lock the orders?" ("Yes, lock orders" / "Not yet"), and the banner with the "Split and pay" link to `/meetups/:id/split`.
- Backend (package `internal/orders`): organizer read of totals for an own meetup; lock endpoint moving `scheduled` → `orders-locked`; every order write of a locked meetup answers 409.
- Sign-in redirect to `/sign-in?next=…` when signed out.

## Out of scope

- Guest order page, options, cart, sending and changing an own order (ORD-001…004): story "Drink orders with size, sugar, ice and Lock orders: orders".
- The split page itself (`/meetups/:id/split`): `billing`; this story only links to it.
- Unlocking orders: deliberately not offered.
- Menu management, sending orders to the venue, online payment (AFTER LAUNCH, not drawn).
- Organizer editing guests' orders.

## UI scope

Screen "Drink orders (organizer)" with states: by person; by drink; time not locked; orders open; confirm lock; orders locked; could not find. Built from the approved design (`Orders`, `OrderSheet`, panel, Button, toggles); tokens only, VND via `formatPrice`, mobile usable at 320 px.

## Acceptance criteria

SC-1 [ORD-005 AC-1]: With Lan 2 cups (70.000 ₫) and Khanh 1 cup (45.000 ₫), `/meetups/<id>/orders` shows "Cups" 3, "Total" `115.000 ₫`, "By person" pressed, and cards for Khanh and Lan sorted by name.
SC-2 [ORD-005 AC-1]: The page shows the eyebrow "Drink orders", the meetup title as `h1` and the lede "Read it out at the counter: by person, or by drink."
SC-3 [ORD-005 AC-2]: Pressing "By drink" shows a table with columns Cups, Drink, For, Amount; "By person" returns to the cards.
SC-4 [ORD-005 AC-3]: Two people with the same drink, size, sugar and ice give one row with cups 2 and "For" naming both; rows are ordered most cups first, ties by drink name.
SC-5 [ORD-005 AC-4]: A person on the meetup who has not ordered appears after "Waiting for" under the cards.
SC-6 [ORD-005 AC-5]: A line of 1 cup shows no "1 ×" prefix.
SC-7 [ORD-005 AC-6]: A line of 2 cups at 35.000 ₫ shows `2 ×` and `70.000 ₫`; each card shows initial, name, person total and choices as text.
SC-8 [ORD-005 AC-7]: Another organizer's meetup id or an unknown id shows "We could not find this meetup"; the API answers 404.
SC-9 [ORD-005 AC-8]: After a guest adds a line, reloading the page includes it in the figures.
SC-10 [ORD-005 Not permitted]: Signed out, the page redirects to `/sign-in?next=…`.
SC-11 [ORD-005 Empty]: With no order, Cups is 0, Total `0 ₫`, no cards, and "Waiting for" lists everyone.
SC-12 [ORD-005 pt 5]: Totals and amounts equal the sum of stored price × cups per line, using the price stored when each line was sent.
SC-13 [ORD-006 AC-1]: With status polling the panel says "Lock the time and venue first, then guests can order." with "Back to the meetup" and no lock button.
SC-14 [ORD-006 AC-2]: With status scheduled the panel says "Orders are open. Guests can still add and change their drinks." with a primary "Lock orders".
SC-15 [ORD-006 AC-3]: Pressing "Lock orders" shows "Lock the orders?", "Guests can no longer add or change their drinks. This cannot be undone." and the buttons "Yes, lock orders" and "Not yet".
SC-16 [ORD-006 AC-4]: "Not yet" closes the question and the status stays scheduled.
SC-17 [ORD-006 AC-5]: "Yes, lock orders" shows the banner "Orders are locked. Guests can no longer change their drinks." and the status becomes orders-locked.
SC-18 [ORD-006 AC-9]: In the locked state (orders-locked or settled) a "Split and pay" link goes to `/meetups/<id>/split`.
SC-19 [ORD-006 AC-6]: After the lock, a guest add of an order line answers 409 with a message that orders are locked.
SC-20 [ORD-006 AC-7]: After the lock, a guest change or removal of a line answers 409 and the lines are unchanged.
SC-21 [ORD-006 AC-8]: After the lock, the organizer posting an order line answers 409.
SC-22 [ORD-006 AC-10]: Another organizer calling the lock gets 404 and the status is unchanged.
SC-23 [ORD-006 AC-11]: Locking a meetup with status polling answers 409 and the status is unchanged.
SC-24 [ORD-006 AC-12]: Locking an already locked meetup leaves it orders-locked and returns success.
SC-25 [ORD-006 Upstream failure]: When the lock request fails, no banner shows and a message says orders were not locked; the confirm question can be retried.
SC-26 [ORD-006 pt 5]: No screen offers a way to undo the lock.
SC-27 [ORD-005 Responsive]: At 320 px the page has no horizontal scroll, and the toggles, cards and table remain usable (table scrolls inside its own container).

## Assumptions

- The By-drink "For" column lists names sorted alphabetically; identical cups from one person are counted in cups, name listed once.
- A person is "waiting" when on the meetup's people list with no order lines.
- Lock is one `POST` to the orders module, judged by organizer session; the read of totals uses the same ownership rule (404 otherwise).
- Settled meetups show the locked banner too.

## Dependencies

- Story "Drink orders with size, sugar, ice and Lock orders: orders" (order endpoints, orders table use, draft/sent flow).
- `meetups` (lock of time and venue sets status `scheduled`; people), `auth` (organizer session), `data` (orders and menu items tables).
- `billing` provides `/meetups/:id/split`; the link works once it lands.
- No external accounts or keys.
