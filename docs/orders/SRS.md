# SRS — Orders (drinks with size, sugar and ice, and Lock orders)

Module: `orders`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers only the function "Drink orders with size, sugar, ice and Lock orders: orders". There is no online payment: the order totals feed the bill split in `billing`.

## 1. Purpose

Once a meetup's time and venue are locked, each person picks drinks from the venue's menu with size, sugar, ice and a note, and the organizer reads the totals by person and by drink to say them at the counter, then locks the orders. Without it the bill cannot be split by what each person had, and the organizer would collect orders in a chat.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Guest | Anyone with the invite link, no account | Order from the venue's menu; change only their own order until orders are locked |
| Organizer | Signed-in owner of the meetup | Read all orders, totals by person and by drink; press "Lock orders"; may also order as a guest through the invite link |
| Other organizer | Another signed-in organizer | Nothing on this meetup (refused as not found) |
| Admin | Operator | Reads and edits orders through the management list (`data`) |

## 3. Scope

**In scope**

- Drink orders with size, sugar, ice and Lock orders: orders

**Out of scope**

- Taking payment online (card, MoMo, VNPay) — AFTER LAUNCH if the owner wants it; not drawn in the design, so nothing is drawn. Payment is by bank transfer after the meetup, tracked in `billing`. An order is never shown as paid here.
- A cart drawer or checkout page — deliberately not built: the cart is the "Your order" panel on the guest order page; the scaffold's `CartDrawer` is not part of the approved design.
- The menu itself (venue menu items) and its management — `data` and `admin` modules.
- Sending orders to the venue — deliberately not built; the organizer reads it out at the counter.
- Splitting the money — `billing` module.

## 4. Functional requirements

### 4.1 Drink orders with size, sugar, ice and Lock orders: orders

**Requirement ORD-001 — The guest order page and the venue menu**

*As a* guest, *I want to* see the locked venue's menu, *so that* I can pick my drink.

Behaviour:

1. `/join/:code/order` needs no account. It shows the eyebrow "Your drinks", the title "Pick your drink" (`h1`), the lede "From {venue}'s menu. Size, sugar and ice are yours to set.", the drink tiles, the three step pills "Answer", "Drinks", "Pay" with "Drinks" filled, a menu on the left and the panel "Your order" on the right (below the menu on a phone; sticky beside it from 1024 px).
2. The menu lists the locked venue's items grouped by kind (coffee, tea, milk tea, juice and smoothie, soda), each group with its kind as a small heading and an orange bar; each item is a ruled row showing its name, its note and its size-M price in VND with a plus icon (minus when open). Pressing a row opens its options under it (ORD-002); pressing again closes it.
3. While the venue is not yet chosen (the meetup is still collecting answers) the lede is replaced by "The venue is not chosen yet. Come back once the time and venue are locked." and no menu or order panel is shown.
4. When orders are locked every menu row is disabled and cannot be opened.
5. An invite link that matches no meetup shows `h1` "This invite link does not work".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A scheduled meetup at "Hem 24" | `/join/<code>/order` loads | The eyebrow, `h1`, lede naming the venue, tiles, steps and the menu with groups by kind and the "Your order" panel show |
| AC-2 | A menu item "Cà phê sữa" priced 35.000 ₫ | The menu renders | The row shows its name, its note and `35.000 ₫` |
| AC-3 | A row | It is pressed | Its options open under it and the icon becomes a minus |
| AC-4 | An open row | It is pressed again | The options close |
| AC-5 | A meetup still collecting answers | The page loads | "The venue is not chosen yet. Come back once the time and venue are locked." shows and there is no menu |
| AC-6 | Orders locked | The page loads | Every menu row is disabled |
| AC-7 | `/join/nope/order` | It loads | "This invite link does not work" |
| AC-8 | The meetup's venue is Hem 24 | The menu renders | Only Hem 24's items are listed |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not found | Unknown code | "This invite link does not work" |
| Not yet | Time and venue not locked | The not-yet line; no ordering; an order write is refused with 409 |
| Empty | The venue has no menu items | Not applicable: the design draws no empty menu; the owner keeps every venue's menu filled (open question 1) |

**Data touched** — reads the meetup (status, venue), the venue's menu items (name, note, kind, price, size_up).

**Requirement ORD-002 — Size, sugar, ice and note**

*As a* guest, *I want to* set size, sugar, ice and a note for each drink, *so that* the cup is how I like it.

Behaviour:

1. The options well shows: "Size" with the chips M and L (L labelled with its extra price, e.g. "L +10.000 ₫") only when the item has an extra for L; "Sugar" with the chips 0%, 30%, 50%, 70%, 100%; "Ice" with the chips "No ice", "Less ice", "Regular ice", "Hot"; "Note for the bar" (up to 50 characters); the unit price in VND for the chosen size; a soft button "Close" and a primary button "Add to my order".
2. The starting choice is M, 50% sugar, regular ice, no note. Exactly one chip per group is pressed at a time.
3. The unit price shown is the item's price, plus its L extra when L is chosen.
4. "Add to my order" puts one cup with those choices into "Your order" and closes the well. Adding the same drink with the same choices again increases that line's cups.
5. The price per cup that is stored is worked out by the server from the venue's menu for the item and size; a price sent by the browser is ignored.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | An item with size_up 10.000 ₫ | Its options open | The "Size" group shows M and "L +10.000 ₫" |
| AC-2 | An item with size_up 0 | Its options open | No "Size" group shows |
| AC-3 | The options | They open | M, 50% and the third ice chip ("Regular ice") are pressed and the note is empty |
| AC-4 | Price 40.000 ₫, size_up 10.000 ₫ | L is pressed | The unit price shows `50.000 ₫` |
| AC-5 | The note | 51 characters are typed | Only 50 are kept |
| AC-6 | A choice of 30% sugar and "Less ice" | "Add to my order" is pressed | "Your order" has the drink with those choices and the well closes |
| AC-7 | The same drink and choices | Added twice | One line with 2 cups |
| AC-8 | A browser sends price 1 for a 40.000 ₫ item | The order is sent | The stored price per cup is 40.000 ₫ |
| AC-9 | A sugar value of 45 or ice `crushed` | It is sent | 422 naming the field |
| AC-10 | Size L for an item with no L extra | It is sent | 422 naming `size` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Sugar outside 0/30/50/70/100, ice outside the four, size outside M/L, note over 50, an item not on the meetup's venue menu | 422 naming the field; nothing stored |
| Boundary | Note of exactly 50 characters | Accepted |
| Price change | The menu price changes after an order was sent | Existing lines keep the price they were sent at |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| item | menu item id | yes | on the meetup's venue menu |
| size | `M`/`L` | yes | L only if the item has an L extra |
| sugar | number | yes | 0, 30, 50, 70 or 100 |
| ice | text | yes | `none`, `less`, `regular`, `hot` |
| note | text | no | up to 50 |
| qty | number | yes | 1–20 |
| price | VND | system | set by the server from the menu |

**Requirement ORD-003 — Your order (the cart) and sending it**

*As a* guest, *I want to* see what I picked with the total and send it, *so that* the organizer knows what to order.

Behaviour:

1. The panel "Your order" shows "Your name" (up to 30 characters, prefilled with the name this device used on the survey), the lines picked and "Total" in VND.
2. Each line shows the drink name, its choices as text (size, "{n}% sugar", ice words, the note), its price (cups × unit price), a stepper ("One fewer" / "One more", 1 to 20) and a remove button ("Remove").
3. With no lines the panel says "Nothing yet. Pick a drink from the menu." and the total is `0 ₫`.
4. The button "Send my order" is disabled until there is a name and at least one line; while it is disabled the hint "Add your name and a drink first." shows.
5. When another device has already ordered under the same name (ignoring case and spaces) the message "Someone with this name has already ordered. Use a different name." shows and sending is disabled. The panel learns this from the name check of DATA-003 pt 4 (it answers only "taken" or "free"; a guest cannot read other people's order lines) or from the 409 of the send itself.
6. Sending is one request carrying every cart line (at most 20 lines, stored all or none, DATA-005 pt 1): it stores one order line per cart line against the meetup under the name, adds the name to the meetup's people if absent, empties the panel's draft and shows the sent state (ORD-004). The rate limit counts add requests, so sending a cart of any number of lines counts as one add toward the 20 an hour per caller (DATA-005 pt 2).
7. The header cart link's badge shows the number of cups in the draft.
8. Nothing here takes payment: the total is what the order costs, and how it is paid is shown on the "My share" page (`billing`).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The guest has not picked anything | The panel renders | Title "Your order", "Your name", "Nothing yet. Pick a drink from the menu.", "Total" `0 ₫` and a disabled "Send my order" with "Add your name and a drink first." |
| AC-2 | Two cups of a 35.000 ₫ drink | The panel renders | The line shows `70.000 ₫` and the total `70.000 ₫` |
| AC-3 | A line | "One more" is pressed | Cups and the total go up by one cup's price |
| AC-4 | A line with 1 cup | "One fewer" is pressed | The stepper stays at 1 (it does not go below) |
| AC-5 | A line | Its remove button is pressed | The line leaves and the total updates |
| AC-6 | Name "Khanh" and a line | "Send my order" is pressed | The order is stored for Khanh and the sent state shows "Thanks, Khanh" |
| AC-7 | "Lan" ordered on device 1 | Device 2 types "lan " as its name | "Someone with this name has already ordered. Use a different name." shows and the send button is disabled |
| AC-8 | A name of 31 characters | It is sent | 422 naming `person` |
| AC-9 | Three cups in the draft | Any page loads | The header cart badge reads 3 |
| AC-10 | An order is sent | The meetup's people are read | The name is present once |
| AC-11 | 21 cups on one line | It is sent | 422 naming `qty` |
| AC-12 | 19 add requests already used this hour | A cart of 3 lines is sent | 201, 3 lines stored; it counted as one (the 20th) and the next add request answers 429 |
| AC-13 | A cart of 21 distinct lines | It is sent | 422 naming `lines`; nothing stored |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | Empty name, no lines, a cup count outside 1–20 | Send disabled in the panel; the server answers 422 naming the field |
| Taken name | Another device's name | Message above and 409 from the server |
| Locked | Orders are locked while the guest is composing | The send is refused with 409 and the panel shows the locked wording of ORD-004 after a reload |
| Rate limit | More than 20 add requests an hour | 429 and a message to try later |
| Upstream failure | The send fails | The draft stays and a message says the order was not sent |

**Data touched** — orders (meetup, person, item, size, sugar, ice, note, qty, price), the meetup's people.

**Requirement ORD-004 — Change only your own order until locked**

*As a* guest, *I want to* change my order after sending it, *so that* I can fix a mistake before the organizer locks.

Behaviour:

1. After sending, the panel shows "Thanks, {name}" with the text "Your order is in. You can change it until {organizer} locks the orders.", the lines (cups × name, choices, price), a button "Change my order" and a button "See my share" to `/join/:code/pay`.
2. "Change my order" brings the lines back into the draft, where cups can be changed and lines removed; sending again replaces the person's earlier lines in one step (nothing is left half-saved). A whole order cannot be sent empty, so the page offers no way to cancel it entirely (open question 2).
3. The same edit token as MTG-005 proves ownership: another device cannot change or replace this name's lines (403), the organizer included; only the admin lists can. The replacement goes to the order endpoint of this module, which judges the token (a missing or wrong one is 403); the generic `PUT` or `DELETE` answers 401 without the admin session (DATA-004 pt 4). A replacement is not an add and does not count toward the rate limit (DATA-005 pt 2). A guest reads back only their own lines (DATA-003 pt 4).
4. Once the organizer has locked the orders the sent state shows "Orders are locked. Your order is final." and no "Change my order" button; a guest who ordered nothing sees "You did not order a drink.".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Khanh sent 2 cups | The panel renders | "Thanks, Khanh", the "until {organizer} locks" text, 2 cups listed, "Change my order" and "See my share" |
| AC-2 | The sent state | "Change my order" is pressed | The draft holds Khanh's lines |
| AC-3 | The draft changed to 1 cup | It is sent | Khanh's order has exactly that 1 cup and no old line remains |
| AC-4 | Khanh's order | Device 2 sends a replacement for "Khanh" without the token | 403 and Khanh's lines are unchanged |
| AC-5 | Orders locked | Khanh's device loads the page | "Orders are locked. Your order is final." shows and there is no "Change my order" |
| AC-6 | Orders locked | A change is sent | 409 and the lines are unchanged |
| AC-7 | Orders locked, Mai never ordered | Mai's device loads | "You did not order a drink." shows |
| AC-8 | The sent state | "See my share" is pressed | The route is `/join/<code>/pay` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | No or wrong edit token | 403 |
| Locked | Status orders-locked or settled | 409 on every order write |
| Conflict | Two devices edit one name at once | The one with the token wins; the other gets 403 |

**Data touched** — the person's own order lines.

**Requirement ORD-005 — Organizer's totals by person and by drink**

*As an* organizer, *I want to* read the orders by person and by drink, *so that* I can say them at the counter.

Behaviour:

1. `/meetups/:id/orders` (signed-in, own meetup) shows the eyebrow "Drink orders", the meetup title as `h1`, the lede "Read it out at the counter: by person, or by drink.", and two figures "Cups" (total cups) and "Total" (VND).
2. Two toggles "By person" (default) and "By drink" switch the view.
3. By person: one card per person who ordered, sorted by name, with their initial, name, total in VND and each line as "{qty} × {drink}" (the multiplier only when more than one), its line price and its choices as text. Under the cards, when someone on the meetup has not ordered, "Waiting for" followed by their names.
4. By drink: a table with the columns "Cups", "Drink", "For" and "Amount": one row per identical cup (same drink, size, sugar and ice) with the cups, the drink's name and its choices, the people it is for, and the amount in VND; most cups first, ties by drink name.
5. Totals and amounts are the sums of stored price × cups per line.
6. A meetup that does not exist or is not the signed-in organizer's shows "We could not find this meetup".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Orders: Lan 2 cups (70.000 ₫), Khanh 1 cup (45.000 ₫) | `/meetups/<id>/orders` loads | "Cups" 3, "Total" `115.000 ₫`, "By person" pressed with cards for Khanh and Lan |
| AC-2 | The same data | "By drink" is pressed | The table with columns Cups, Drink, For, Amount shows |
| AC-3 | Lan and Khanh both ordered the same drink, size, sugar and ice | "By drink" shows | One row with cups 2 and "For" naming both |
| AC-4 | A person on the meetup who has not ordered | "By person" shows | "Waiting for" lists that person |
| AC-5 | A line with 1 cup | The card renders | No "1 ×" prefix shows |
| AC-6 | A line with 2 cups at 35.000 ₫ | The card renders | The line shows `2 ×` and `70.000 ₫` |
| AC-7 | Another organizer's meetup id | The page loads | "We could not find this meetup" |
| AC-8 | A guest adds a line | The organizer reloads | The figures include it |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed out | Sent to `/sign-in?next=…` |
| Not found | Unknown or not own meetup | "We could not find this meetup"; the API answers 404 |
| Empty | No order yet | Cups 0, Total `0 ₫`, no cards, "Waiting for" lists everyone |

**Data touched** — reads orders of the meetup, menu items (name), the meetup's people.

**Requirement ORD-006 — Lock orders ("Chốt order")**

*As an* organizer, *I want to* lock the orders, *so that* what I say at the counter and what the bill is split by stay fixed.

Behaviour:

1. A panel under the figures shows one of three states by the meetup's status: still collecting answers — "Lock the time and venue first, then guests can order." with a button "Back to the meetup"; time and venue locked (orders open) — "Orders are open. Guests can still add and change their drinks." with a primary button "Lock orders"; orders locked or settled — the banner "Orders are locked. Guests can no longer change their drinks." with a link "Split and pay" to `/meetups/:id/split`.
2. Pressing "Lock orders" asks "Lock the orders?" with "Guests can no longer add or change their drinks. This cannot be undone." and two buttons "Yes, lock orders" and "Not yet" (which closes the question and changes nothing).
3. "Yes, lock orders" moves the meetup to status `orders-locked`. From then on every write to orders of that meetup is refused with 409, whoever sends it and whatever its kind (add, change, remove).
4. Only the meetup's own organizer can lock; locking a meetup that is still collecting answers is refused with 409; locking twice leaves it locked.
5. The lock cannot be undone from the screens.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Status polling | The page loads | "Lock the time and venue first, then guests can order." and "Back to the meetup"; no lock button |
| AC-2 | Status scheduled | The page loads | "Orders are open. Guests can still add and change their drinks." and "Lock orders" |
| AC-3 | Status scheduled | "Lock orders" is pressed | "Lock the orders?", the explanation and "Yes, lock orders" / "Not yet" show |
| AC-4 | The question | "Not yet" is pressed | The question closes and the status is still scheduled |
| AC-5 | The question | "Yes, lock orders" is pressed | The banner "Orders are locked. Guests can no longer change their drinks." shows and the status is orders-locked |
| AC-6 | Orders locked | A guest adds an order line | 409 |
| AC-7 | Orders locked | A guest changes or removes a line | 409 |
| AC-8 | Orders locked | The organizer posts an order line | 409 |
| AC-9 | Orders locked | The banner renders | A "Split and pay" link goes to `/meetups/<id>/split` |
| AC-10 | Another organizer | Calls the lock | 404 |
| AC-11 | Status polling | The lock is sent | 409 |
| AC-12 | Orders locked | The lock is sent again | The meetup is still orders-locked, no error |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Not the meetup's organizer | 404 |
| Locked | Any order write after the lock | 409 with a message that orders are locked |
| Too early | The meetup is still collecting answers | 409 |
| Upstream failure | The lock save fails | The banner is not shown and a message says orders were not locked |

**Data touched** — meetups.status (`scheduled` → `orders-locked`).

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| My drinks | `/join/:code/order` — JoinOrder, MenuList, DrinkOptions, OrderPanel | ORD-001 … ORD-004 | default (menu, empty order); options open; sent; orders locked; venue not chosen yet; invite link does not work |
| Drink orders (organizer) | `/meetups/:id/orders` — Orders, OrderSheet | ORD-005, ORD-006 | by person; by drink; time not locked; orders open; confirm lock; orders locked; could not find |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | Sending an order of 10 lines answers within 500 ms at p95 with 10,000 orders stored |
| Integrity | A replacement of a person's order is atomic: after a failed request the earlier lines are all still present |
| Security | A browser-supplied price is never stored; ownership is checked on the server |
| Localisation | Money as `35.000 ₫`; the ice and size choices carry the words of the design |
| Accessibility | Option chips are buttons with `aria-pressed`; the steppers carry "One fewer" / "One more"; fields labelled; keyboard operable |
| Responsive | Usable at 320 px with no horizontal page scroll; the order panel sits below the menu |

## 7. Dependencies and assumptions

- **Depends on:** `meetups` (lock of time and venue, the edit token MTG-005, people), `data` (menu items, orders table, rate limit), `billing` (consumes totals).
- **Assumption:** every venue shown to guests has menu items.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. A venue with no menu items | The menu area is empty and the order panel still shows; the owner is expected to fill menus | Stakeholder |
| 2. Cancelling a whole order (the brief: a participant can remove their own order) | The design draws no control for it; add nothing, and the guest sends an order with fewer lines. The server still lets the edit-token holder delete their own lines until the lock | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Drink orders with size, sugar, ice and Lock orders: orders | ORD-001, ORD-002, ORD-003, ORD-004, ORD-005, ORD-006 | `test-cases/drink-orders-with-size-sugar-ice-and-lock-orders-orders.md` |
