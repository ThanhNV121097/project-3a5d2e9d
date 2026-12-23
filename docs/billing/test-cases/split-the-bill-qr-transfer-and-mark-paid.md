# Test cases — Split the bill, QR transfer and mark paid

Module: `billing` · Story: `docs/billing/stories/split-the-bill-qr-transfer-and-mark-paid.md` · SRS: `docs/billing/SRS.md` (BILL-001 to BILL-005) · Contract: `docs/architecture/services.md` §3.7 and §2.

Risk level: **high**. The feature writes the money figures, moves the meetup to `settled`, and returns a payment payload to guests. Every acceptance criterion SC-1 to SC-44 has at least one case, and every endpoint of §3.7 has its success shape, its error envelope and its bad-request rule covered. BILL-006 (`/split` calculator) is out of this story's scope and is listed under "Not checked here".

## Fixtures

The tester arranges these before the run and restores them after each case (`set_db_state`). A case whose `Given` changes a fixture says so.

- **Organizer Mai**: signed in with the organizer account. Credentials come from the system secret `ORGANIZER_PASSWORD`; the cases never write the value.
- **Another organizer Ha**: owns meetup `m-other`.
- **`m-reunion`** (Mai's meetup): title `Reunion`, payer `Mai`, people in order `Mai`, `Khanh`, `Lan`, `An`. Status `orders-locked`, `orders_locked_at` set. Order lines: Khanh 1 × coffee 35.000 ₫ and 1 × tea 45.000 ₫; Lan 1 × coffee 35.000 ₫; An and Mai none. Order total 115.000 ₫. Bank saved: `bank_code` VCB, `bank_account_number` 0123456789, holder `MAI NGUYEN`. No bill saved (`bill_total` 0).
- **`m-polling`** (Mai's meetup): status `polling`, people `Mai`, `Khanh`.
- **`m-solo`** (Mai's meetup): status `orders-locked`, people `Mai` only.
- **Edit tokens**: Khanh's token is held on Khanh's device; Lan's token is held on Lan's device. A device holds only its own name's token.

## Automated coverage

### Organizer page and money (BILL-001)

**Scenario**: O-1 — The split page shows its copy and the four money fields
**Given**: `m-reunion` exists; Mai is signed in as the organizer.
**When**: `/meetups/m-reunion/split` is opened.
**Then**: The page shows the eyebrow `Split and pay`, the `h1` `Who owes what`, the line `For Reunion, paid by Mai`, the lede `Enter the bill, choose how to split it, and tick people off as they pay.`, a button `Back to the meetup`, and four labelled fields `Bill`, `Delivery`, `Discount`, `Tip`.
Traces: SC-1 (BILL-001 AC-1)
Check: render_url

**Scenario**: O-2 — Typing a bill echoes it formatted in VND
**Given**: `m-reunion` is open on the split page; the Bill field is empty.
**When**: `850000` is typed into the Bill field.
**Then**: The Bill field holds `850000`, and the text `850.000 ₫` is shown directly under it.
Traces: SC-2 (BILL-001 AC-2)
Check: interact_page

**Scenario**: O-3 — Non-digit characters are ignored
**Given**: `m-reunion` is open on the split page; the Bill field is empty.
**When**: `85abc0` is typed into the Bill field.
**Then**: The Bill field holds `850` and the echo under it reads `850 ₫`.
Traces: SC-3 (BILL-001 AC-3)
Check: interact_page

**Scenario**: O-4 — Total to collect is bill + delivery − discount + tip
**Given**: `m-reunion` is open on the split page; mode `Equally`.
**When**: Bill `850000`, Delivery `20000`, Discount `50000`, Tip `30000` are typed in that order.
**Then**: `Total to collect` shows `850.000 ₫`.
Traces: SC-4 (BILL-001 AC-4)
Check: interact_page

**Scenario**: O-5 — A discount larger than the rest shows zero, never a negative amount
**Given**: `m-reunion` is open on the split page.
**When**: Bill `100000`, Delivery `0`, Tip `0`, Discount `500000` are typed.
**Then**: `Total to collect` shows `0 ₫`; no minus sign appears anywhere in the total or the shares.
Traces: SC-5 (BILL-001 AC-5)
Check: interact_page

**Scenario**: O-6 — A saved bill is still there after a reload
**Given**: `m-reunion` is open; Bill `850000` and Tip `30000` have been typed and saved.
**When**: The page is reloaded.
**Then**: The Bill field holds `850000`, the Tip field holds `30000`, and `Total to collect` shows `880.000 ₫`.
Traces: SC-6 (BILL-001 AC-6)
Check: interact_page

**Scenario**: O-7 — With no bill saved, the Bill field starts at the order total
**Given**: `m-reunion` with no bill saved; its order lines total 115.000 ₫.
**When**: `/meetups/m-reunion/split` is opened.
**Then**: The Bill field holds `115000` and the echo under it reads `115.000 ₫`.
Traces: SC-7 (BILL-001 AC-7)
Check: interact_page

**Scenario**: O-8 — Another organizer's meetup shows the not-found page
**Given**: `m-other` belongs to organizer Ha; Mai is signed in.
**When**: `/meetups/m-other/split` is opened.
**Then**: The `h1` reads `We could not find this meetup`.
Traces: SC-8 (BILL-001 AC-8)
Check: render_url

**Scenario**: O-9 — Another organizer's split data is refused as not found
**Given**: `m-other` belongs to organizer Ha; Mai's session cookie is sent.
**When**: `GET /v1/meetups/m-other/split` is requested.
**Then**: The response is `404` with `error.code` `NOT_FOUND` and no bill, share or name in the body.
Traces: SC-8 (BILL-001 AC-8)
Check: fetch_url

**Scenario**: O-10 — A signed-out visitor is sent to sign-in
**Given**: No session cookie is held.
**When**: `/meetups/m-reunion/split` is opened.
**Then**: The browser lands on a path starting `/sign-in` whose query is `next=/meetups/m-reunion/split`.
Traces: SC-8 (BILL-001 pt 1 "Not permitted")
Check: interact_page

**Scenario**: O-11 — A bill cannot be saved while the meetup is still collecting answers
**Given**: `m-polling` is in status `polling`; Mai is signed in.
**When**: `PUT /v1/meetups/m-polling/split` is sent with body `{"bill_total":850000,"ship":0,"discount":0,"tip":0,"split_mode":"equal","custom_shares":[]}`.
**Then**: The response is `409` with `error.code` `CONFLICT` and `details[0].code` `NOT_LOCKED_YET`; a following `GET /v1/meetups/m-polling/split` still shows `bill_total` 0.
Traces: SC-9 (BILL-001 AC-9)
Check: fetch_url

**Scenario**: O-12 — A negative or fractional amount is refused and names the field
**Given**: `m-reunion`; no bill saved.
**When**: First `PUT /v1/meetups/m-reunion/split` is sent with `bill_total` `-1`; then a second is sent with `bill_total` `850.5`. Both bodies otherwise valid.
**Then**: Both responses are `422` with `error.code` `VALIDATION_FAILED` and `details[0].field` `bill_total`; a following `GET /v1/meetups/m-reunion/split` still shows `bill_total` 0.
Traces: SC-10 (BILL-001 AC-10)
Check: fetch_url

**Scenario**: O-13 — The VND ceiling is accepted, one above it is refused
**Given**: `m-reunion`; no bill saved.
**When**: `PUT …/m-reunion/split` is sent with `bill_total` `999999999999` (other fields 0, mode `equal`); then with `bill_total` `1000000000000`.
**Then**: The first answers `200` and the body's `bill_total` is the number `999999999999`; the second answers `422` with `details[0].field` `bill_total` and `details[0].code` `OUT_OF_RANGE`, and the stored bill stays `999999999999`.
Traces: SC-10 (BILL-001 pt 3 boundary)
Check: fetch_url

**Scenario**: O-14 — "Back to the meetup" leads to the meetup page
**Given**: `m-reunion` is open on the split page.
**When**: The button `Back to the meetup` is pressed.
**Then**: The browser path is `/meetups/m-reunion`.
Traces: SC-11 (BILL-001 AC-11)
Check: interact_page

**Scenario**: O-15 — A failed save keeps the previous figures and says so
**Given**: `m-reunion` with Bill `850000` saved and shown; the next `PUT …/m-reunion/split` is answered `500` by the server (held by the tester).
**When**: The Bill field is changed to `900000`.
**Then**: The Bill field and the shares still show the saved `850000` figures, and a message containing the words `not saved` is shown.
Traces: SC-12 (BILL-001 failure "Upstream failure")
Check: interact_page

### Split modes (BILL-002)

**Scenario**: M-1 — Equal split of 850.000 among four people
**Given**: `m-reunion` (people Mai, Khanh, Lan, An; payer Mai); no order lines needed for this mode.
**When**: `PUT …/m-reunion/split` is sent with `bill_total` 850000, `ship` 0, `discount` 0, `tip` 0, `split_mode` `equal`, `custom_shares` `[]`.
**Then**: The response is `200`; the shares are Khanh 213000, Lan 213000, An 213000 and the payer Mai 211000; their sum is `850000`; `to_pay` is 850000.
Traces: SC-13 (BILL-002 AC-1, AC-4: payer = to pay − others)
Check: fetch_url

**Scenario**: M-2 — By orders splits by what each person ordered
**Given**: A fixture meetup where only Lan has order lines of 70.000 ₫ and Khanh of 30.000 ₫ (payer Mai has none).
**When**: `PUT` is sent with `bill_total` 100000, `split_mode` `orders`, all extras 0.
**Then**: The response is `200`; Lan's share is 70000, Khanh's is 30000, the payer's is 0.
Traces: SC-14 (BILL-002 AC-2)
Check: fetch_url

**Scenario**: M-3 — By orders with nobody ordered behaves as equal
**Given**: `m-reunion` with its order lines removed for this case (no line for anyone).
**When**: `PUT` is sent with `bill_total` 850000, `split_mode` `orders`.
**Then**: The response is `200` and the shares equal those of M-1: Khanh 213000, Lan 213000, An 213000, payer Mai 211000.
Traces: SC-15 (BILL-002 AC-3)
Check: fetch_url

**Scenario**: M-4 — Delivery and tip are shared in proportion to the orders
**Given**: The fixture of M-2 (Lan 70.000 ₫, Khanh 30.000 ₫ of orders).
**When**: `PUT` is sent with `bill_total` 100000, `ship` 20000, `tip` 30000, `discount` 0, `split_mode` `orders`.
**Then**: The response is `200`; `to_pay` is 150000; Lan's share is 105000, Khanh's is 45000, the payer's is 0; the shares sum to 150000.
Traces: SC-16 (BILL-002 AC-5)
Check: fetch_url

**Scenario**: M-5 — Choosing a mode shows its hint, is saved, and survives a reload
**Given**: `m-reunion` is open on the split page; the three mode choices are shown.
**When**: The choice `Equally` is pressed; then the page is reloaded.
**Then**: Before the reload the hint `Everyone pays the same.` is shown. After the reload the `Equally` choice is the checked one, and the modes are a radio group (role `radiogroup` with three `radio` items).
Traces: SC-17 (BILL-002 AC-9)
Check: interact_page

**Scenario**: M-6 — Equal mode shows the total from the Bill field
**Given**: `m-reunion` is open on the split page; mode is not yet chosen.
**When**: The choice `Equally` is pressed and `850000` is typed into `Bill`.
**Then**: The element showing the total (`share-total`) reads `850.000 ₫`.
Traces: SC-18 (BILL-002 AC-10)
Check: interact_page

**Scenario**: M-7 — The shares add up exactly for a wide range of bills and people
**Given**: Three fixture meetups created for this case: (a) 30 people, payer among them; (b) 7 people; (c) 3 people. Each meetup has no bill saved beforehand.
**When**: `PUT` is sent with split mode `equal` and bills (a) 999999999999, (b) 1, (c) 123457 (extras 0).
**Then**: For each, the response is `200`; the sum of the `share` values equals `to_pay` exactly; no share is negative.
Traces: SC-19 (BILL-002 AC-11)
Check: fetch_url

**Scenario**: M-8 — The rounding rule gives the stated shares for the three worked examples
**Given**: Three fixture meetups, payer first in each people list: (a) 4 people `[payer, A, B, C]`, to pay 5000; (b) 3 people `[payer, A, B]`, to pay 1000; (c) 2 people `[payer, A]`, to pay 100500. Mode `equal`.
**When**: `PUT` is sent to each.
**Then**: (a) A 2000, B 2000, C 1000, payer 0; (b) A 1000, B 0, payer 0; (c) A 51000, payer 49500. In each the shares sum to `to_pay` and none is negative.
Traces: SC-20 (BILL-002 AC-13, AC-14, AC-15)
Check: fetch_url

**Scenario**: M-9 — Custom amounts short of the total show the gap
**Given**: `m-reunion` in mode `Custom`; Bill `600000`, Lan typed `300000`, Khanh typed `200000`.
**When**: The page has computed the shares.
**Then**: A line `100.000 ₫ still to assign (short)` is shown.
Traces: SC-21 (BILL-002 AC-6)
Check: interact_page

**Scenario**: M-10 — Custom amounts over the total show the excess
**Given**: `m-reunion` in mode `Custom`; Bill `600000`.
**When**: Lan is typed `400000` and Khanh `250000`.
**Then**: A line `50.000 ₫ still to assign (over)` is shown.
Traces: SC-21 (BILL-002 AC-7)
Check: interact_page

**Scenario**: M-11 — No gap line when custom amounts add up exactly
**Given**: `m-reunion` in mode `Custom`; Bill `600000`.
**When**: Lan is typed `350000` and Khanh `250000` (sum 600000).
**Then**: No line containing `still to assign` is shown.
Traces: SC-22 (BILL-002 AC-8)
Check: interact_page

**Scenario**: M-12 — A negative custom amount is refused and names the person's amount
**Given**: `m-reunion`; no bill saved.
**When**: `PUT` is sent with `split_mode` `custom` and `custom_shares` `[{"name":"Lan","amount":-5000}]`.
**Then**: The response is `422` with `error.code` `VALIDATION_FAILED` and `details[0].field` `custom_shares[0].amount`; nothing is saved.
Traces: SC-23 (BILL-002 AC-12)
Check: fetch_url

**Scenario**: M-13 — A mode outside the three is refused and names split_mode
**Given**: `m-reunion`.
**When**: `PUT` is sent with `split_mode` `tip`.
**Then**: The response is `422` with `error.code` `VALIDATION_FAILED` and `details[0].field` `split_mode`; nothing is saved.
Traces: SC-23 (BILL-002 failure "Invalid input")
Check: fetch_url

**Scenario**: M-14 — Nothing to pay gives zero shares and no transfer code
**Given**: `m-reunion`; bill `50000`, discount `50000`, ship 0, tip 0 saved, so `to_pay` is 0.
**When**: The split page is opened.
**Then**: Every person's share shows `0 ₫`; the card shows `Nothing to transfer for` followed by a name and no QR code is drawn.
Traces: SC-24 (BILL-002 failure "Boundary")
Check: interact_page

**Scenario**: M-15 — A one-person meetup gives that person the whole amount
**Given**: `m-solo` (people Mai only; payer Mai).
**When**: `PUT …/m-solo/split` is sent with `bill_total` 850000, `split_mode` `equal`.
**Then**: The response is `200` and the only share is Mai's 850000.
Traces: SC-24 (BILL-002 failure "Empty")
Check: fetch_url

### Paid ticks and settling (BILL-003)

**Scenario**: P-1 — Progress with four people counts the payer as paid
**Given**: `m-reunion` with bill 850000, mode `equal`, saved; nobody ticked.
**When**: The split page is loaded.
**Then**: The progress line reads `Collected 211.000 ₫ of 850.000 ₫` and `3 people still to pay`.
Traces: SC-25 (BILL-003 AC-1)
Check: render_url

**Scenario**: P-2 — Ticking Khanh moves the progress and sets the pressed state
**Given**: The state of P-1.
**When**: The button `Paid: Khanh` is pressed.
**Then**: `Paid: Khanh` has `aria-pressed` true; the progress reads `Collected 424.000 ₫ of 850.000 ₫` and `2 people still to pay`.
Traces: SC-26 (BILL-003 AC-2)
Check: interact_page

**Scenario**: P-3 — Pressing the tick again unticks Khanh and restores the figures
**Given**: The state of P-2 (Khanh ticked).
**When**: The button `Paid: Khanh` is pressed again.
**Then**: `Paid: Khanh` has `aria-pressed` false; the progress reads `Collected 211.000 ₫ of 850.000 ₫` and `3 people still to pay`.
Traces: SC-26 (BILL-003 AC-3)
Check: interact_page

**Scenario**: P-4 — One person left shows the singular
**Given**: `m-reunion` as in P-1; Khanh and Lan already ticked.
**When**: The page is in that state.
**Then**: The progress reads `1 person still to pay` (singular, no `people`).
Traces: SC-27 (BILL-003 AC-8)
Check: interact_page

**Scenario**: P-5 — Ticking the last person shows Everyone has paid and the meetup reads Settled
**Given**: `m-reunion` as in P-4 (only An unticked; bill 850000 equal; shares saved).
**When**: The button `Paid: An` is pressed; then `/meetups/m-reunion` is opened.
**Then**: The progress reads `Everyone has paid`; the meetup page shows `Settled`.
Traces: SC-27 (BILL-003 AC-4)
Check: interact_page

**Scenario**: P-6 — The server moves the meetup to settled when the last person is ticked
**Given**: As P-4 (only An unticked).
**When**: `PUT /v1/meetups/m-reunion/payments/An` is sent with `{"is_paid": true}`.
**Then**: The response is `200`; its `status` is `settled`; `unpaid_count` is 0.
Traces: SC-27 (BILL-003 AC-4)
Check: fetch_url

**Scenario**: P-7 — A custom split with a gap does not settle even when everyone is ticked
**Given**: `m-reunion` in mode `custom` with Bill 600000 and custom amounts Lan 300000, Khanh 200000 (gap 100000 short); Khanh, Lan and An ticked.
**When**: `GET /v1/meetups/m-reunion/split` is requested after the last tick.
**Then**: `gap` is 100000, `status` is `orders-locked` (not `settled`).
Traces: SC-28 (BILL-003 AC-5)
Check: fetch_url

**Scenario**: P-8 — No bill saved does not settle
**Given**: `m-reunion` with `bill_total` 0 (no bill saved); every non-payer ticked.
**When**: `GET /v1/meetups/m-reunion/split` is requested.
**Then**: `is_bill_saved` is `false`; `status` is `orders-locked`, not `settled`.
Traces: SC-28 (BILL-003 pt 4 condition "bill has been saved")
Check: fetch_url

**Scenario**: P-9 — Removing a tick on a settled meetup returns it to orders-locked
**Given**: `m-reunion` settled (all non-payers ticked, bill saved); `orders_locked_at` set.
**When**: `PUT /v1/meetups/m-reunion/payments/An` is sent with `{"is_paid": false}`.
**Then**: The response is `200` with `status` `orders-locked` and `unpaid_count` 1.
Traces: SC-29 (BILL-003 AC-6)
Check: fetch_url

**Scenario**: P-10 — Removing a tick on a settled meetup with orders not locked returns it to scheduled
**Given**: A fixture meetup settled with `orders_locked_at` null (no order lock ever happened); one non-payer ticked.
**When**: That person's tick is removed with `PUT …/payments/{name}` `{"is_paid": false}`.
**Then**: The response is `200` with `status` `scheduled`.
Traces: SC-29 (BILL-003 pt 4 "else scheduled")
Check: fetch_url

**Scenario**: P-11 — A guest cannot tick anyone
**Given**: `m-reunion`; Khanh's edit token is sent, with no organizer session.
**When**: `PUT /v1/meetups/m-reunion/payments/Lan` is sent with `{"is_paid": true}` and `X-Edit-Token` set to Khanh's token.
**Then**: The response is `403` with `error.code` `PERMISSION_DENIED`; Lan stays unpaid in a following `GET …/split`.
Traces: SC-30 (BILL-003 AC-7)
Check: fetch_url

**Scenario**: P-12 — A name that is not on the meetup is refused and names paid
**Given**: `m-reunion`; Mai's organizer session.
**When**: `PUT /v1/meetups/m-reunion/payments/Nobody` is sent with `{"is_paid": true}`.
**Then**: The response is `422` with `error.code` `VALIDATION_FAILED` and `details[0].field` `paid` and `details[0].code` `NOT_IN_MEETUP`.
Traces: SC-30 (BILL-003 failure "Invalid input")
Check: fetch_url

**Scenario**: P-13 — Ticks are as saved after a reload
**Given**: `m-reunion` with Khanh ticked and Lan unticked, saved.
**When**: The split page is reloaded.
**Then**: `Paid: Khanh` has `aria-pressed` true and `Paid: Lan` has `aria-pressed` false.
Traces: SC-31 (BILL-003 AC-10)
Check: interact_page

**Scenario**: P-14 — A failed tick save returns the tick to its earlier state with a message
**Given**: `m-reunion` with Khanh unticked; the next `PUT …/payments/Khanh` is answered `500` by the server (held by the tester).
**When**: The button `Paid: Khanh` is pressed.
**Then**: `Paid: Khanh` returns to `aria-pressed` false, the progress shows its earlier figures, and a message containing `not saved` is shown.
Traces: SC-31 (BILL-003 failure "Upstream failure")
Check: interact_page

### Guest share (BILL-004)

**Scenario**: G-1 — Khanh's device shows his own share
**Given**: `m-reunion` with bill 850000 equal saved (Khanh's share 213000); Khanh's device holds Khanh's edit token; nobody ticked.
**When**: `/join/<code>/pay` is opened on Khanh's device, where `<code>` is `m-reunion`'s invite code.
**Then**: The page shows the eyebrow `Your share`, the `h1` `What you owe`, the lede `Scan to pay, or transfer by hand. Mai ticks you off when it arrives.`, the name `Khanh`, the amount `213.000 ₫`, the line `To Mai for Reunion`, and the pill `Waiting for Mai to confirm`; the step `Pay` is filled.
Traces: SC-32 (BILL-004 AC-1)
Check: interact_page

**Scenario**: G-2 — After the organizer ticks Khanh the pill reads Paid
**Given**: As G-1, with the organizer having ticked `Khanh`.
**When**: Khanh's share page is loaded.
**Then**: The status pill reads `Paid` with a tick.
Traces: SC-33 (BILL-004 AC-2)
Check: interact_page

**Scenario**: G-3 — With no bill entered the panel says the share comes from the drinks
**Given**: `m-reunion` with no bill saved; Khanh's device holds his token.
**When**: Khanh's share page is loaded.
**Then**: The text `The bill is not entered yet, so this is worked out from the drinks.` is shown.
Traces: SC-34 (BILL-004 AC-3)
Check: interact_page

**Scenario**: G-4 — The payer sees nothing to transfer
**Given**: The organizer Mai is signed in on the guest page, choosing her own name `Mai`.
**When**: `/join/<code>/pay` is opened and `Mai` is chosen.
**Then**: The text `You paid the bill, so there is nothing to transfer.` and the status `Paid` are shown.
Traces: SC-35 (BILL-004 AC-4)
Check: interact_page

**Scenario**: G-5 — Your drinks lists each drink with its price
**Given**: Khanh ordered 1 coffee at 35.000 ₫ and 1 tea at 45.000 ₫ (`m-reunion`).
**When**: Khanh's share page is loaded.
**Then**: The list headed `Your drinks` shows both drinks with their prices `35.000 ₫` and `45.000 ₫`.
Traces: SC-36 (BILL-004 AC-5)
Check: interact_page

**Scenario**: G-6 — Your drinks is hidden when the guest ordered nothing
**Given**: Lan's device holds Lan's token; Lan's order lines are removed for this case.
**When**: Lan's share page is loaded.
**Then**: No heading `Your drinks` is shown and the share amount is still shown.
Traces: SC-36 (BILL-004 pt 5 "Empty")
Check: interact_page

**Scenario**: G-7 — Choosing a name without its token shows no amount
**Given**: A device that holds no token for `Khanh` (it holds Lan's token only).
**When**: The device chooses the name `Khanh` on the page.
**Then**: No amount for Khanh is shown and no `213.000 ₫` text appears on the page.
Traces: SC-37 (BILL-004 AC-6)
Check: interact_page

**Scenario**: G-8 — The API refuses another person's share
**Given**: `m-reunion`; Lan's edit token is sent.
**When**: `GET /v1/meetups/m-reunion/shares/Khanh` is requested with `X-Edit-Token` set to Lan's token; then again with no token.
**Then**: Both answers are `403` with `error.code` `PERMISSION_DENIED`; neither body contains an `amount`, `qr_payload` or `lines` field.
Traces: SC-37 (BILL-004 AC-8)
Check: fetch_url

**Scenario**: G-9 — An unknown device is asked who it is
**Given**: A device that holds no edit token for any name on `m-reunion`.
**When**: The invite link `/join/<code>/pay` is opened.
**Then**: The page shows `Who are you?` and the selector label `Choose your name`.
Traces: SC-38 (BILL-004 AC-7)
Check: interact_page

**Scenario**: G-10 — An unknown invite link shows the does-not-work page
**Given**: No meetup has the code `nope`.
**When**: `/join/nope/pay` is opened.
**Then**: The `h1` reads `This invite link does not work`.
Traces: SC-38 (BILL-004 AC-9)
Check: render_url

**Scenario**: G-11 — When the share cannot be read the pill still shows and no amount is invented
**Given**: Khanh's device holds his token; the share endpoint `GET /v1/meetups/m-reunion/shares/Khanh` is answered `500` by the server (held by the tester).
**When**: Khanh's share page is loaded.
**Then**: The page shows the pill `Waiting for Mai to confirm` and no amount text such as `213.000 ₫`.
Traces: SC-32 (BILL-004 story decision "Guest share failure")
Check: interact_page

### Transfer QR (BILL-005)

**Scenario**: Q-1 — Khanh's page shows the transfer card with amount and code
**Given**: The fixture of G-1 (bank saved, Khanh's share 213.000 ₫, unpaid).
**When**: Khanh's share page is loaded.
**Then**: The card reads `Transfer from Khanh`, shows `213.000 ₫`, shows the text `Open your banking app and scan. The amount and the note are filled in.`, and holds a QR image whose accessible name begins `Transfer QR`.
Traces: SC-39 (BILL-005 AC-1)
Check: interact_page

**Scenario**: Q-2 — The API returns a VietQR payload for the guest's own amount
**Given**: The fixture of G-1; Khanh's edit token is sent.
**When**: `GET /v1/meetups/m-reunion/shares/Khanh` is requested with `X-Edit-Token` set to Khanh's token.
**Then**: The response is `200`; `qr_state` is `READY`; `qr_payload` is a string that begins `000201`, contains `A000000727` and `QRIBFTTA`, contains the amount field `5406213000`, contains the account number `0123456789`, and ends with `6304` followed by four hexadecimal characters.
Traces: SC-39 (BILL-005 pt 2; contract GET /v1/meetups/{id}/shares/{name})
Check: fetch_url

**Scenario**: Q-3 — The transfer note is the title folded to ASCII and cut to 25 characters
**Given**: `m-reunion` title changed to `Cà phê cuối tuần thứ bảy hàng tháng`; bank saved; Khanh's share 213000.
**When**: `GET …/shares/Khanh` is requested with Khanh's token.
**Then**: `qr_payload` contains no byte outside ASCII, and the note value inside it is at most 25 characters long and begins `Ca phe`.
Traces: SC-39 (BILL-005 pt 2; contract §3.7 note rule)
Check: fetch_url

**Scenario**: Q-4 — With no bank account the card shows the missing state and a way to add one
**Given**: `m-reunion` with no bank saved (`bank_code` and `bank_account_number` empty); Khanh's device holds his token; Khanh's share 213000 unpaid.
**When**: Khanh's share page is loaded.
**Then**: The text `The organizer has not added a bank account yet. The code appears here once they do.` is shown, a button `Add a bank account` is shown, and no QR image is drawn.
Traces: SC-40 (BILL-005 AC-2)
Check: interact_page

**Scenario**: Q-5 — The API makes no payload when the bank account is missing
**Given**: As Q-4; Khanh's edit token is sent.
**When**: `GET …/shares/Khanh` is requested.
**Then**: The response is `200`; `qr_state` is `MISSING_ACCOUNT` and `qr_payload` is `null`.
Traces: SC-40 (BILL-005 AC-8; contract GET shares)
Check: fetch_url

**Scenario**: Q-6 — Pressing another row on the organizer's page switches the card
**Given**: `m-reunion` split page as organizer Mai; Khanh's row is the first non-payer.
**When**: The row for `Lan` is pressed.
**Then**: The card reads `Transfer from Lan` and shows Lan's amount `213.000 ₫`.
Traces: SC-41 (BILL-005 AC-3)
Check: interact_page

**Scenario**: Q-7 — The payer's card and a paid person's card show nothing to transfer
**Given**: `m-reunion` with bank saved, bill 850000 equal; Khanh ticked as paid.
**When**: The split page is opened and the row `Mai` is pressed, then the row `Khanh` is pressed.
**Then**: For Mai the card reads `Nothing to transfer for Mai.`; for Khanh it reads `Nothing to transfer for Khanh.`; neither shows a QR image nor the text `organizer has not added a bank account`.
Traces: SC-42 (BILL-005 AC-4, AC-7)
Check: interact_page

**Scenario**: Q-8 — The API returns nothing-to-transfer for the payer, a paid person and a zero share
**Given**: `m-reunion` with bank saved, bill 850000, mode `custom` with amounts Mai 424000, Khanh 213000, Lan 0, An 213000 (gap 0); Khanh ticked as paid.
**When**: `GET /v1/meetups/m-reunion/split` is requested by Mai's session, and `GET …/shares/Khanh` with Khanh's token, and `GET …/shares/Lan` with Lan's token.
**Then**: `qr_state` is `NOTHING_TO_TRANSFER` for Mai (payer), for Khanh (paid) and for Lan (share 0); each of those has `qr_payload` `null`.
Traces: SC-42 (BILL-005 AC-4, AC-5, AC-7)
Check: fetch_url

**Scenario**: Q-9 — The guest's answer holds a payload but no bank fields
**Given**: As Q-2 (bank saved); Khanh's edit token is sent.
**When**: `GET …/shares/Khanh` is requested.
**Then**: The JSON body contains `qr_payload` as a string and does not contain any of the keys `bank_code`, `bank_account_number`, `bank_account_holder`, `bank` or `account`.
Traces: SC-43 (BILL-005 AC-6)
Check: fetch_url

**Scenario**: Q-10 — The guest's page never prints the account number
**Given**: As Q-2; Khanh's device holds his token.
**When**: Khanh's share page is loaded.
**Then**: The visible text of the page does not contain `0123456789` and does not contain `MAI NGUYEN`.
Traces: SC-43 (BILL-005 AC-6; NFR Privacy)
Check: interact_page

**Scenario**: Q-11 — A device without the name's token gets no amount and no payload
**Given**: `m-reunion` with bank saved; no token is sent.
**When**: `GET /v1/meetups/m-reunion/shares/Khanh` is requested with no `X-Edit-Token`, and again with Lan's token.
**Then**: Both are `403` with `error.code` `PERMISSION_DENIED`; neither body contains `qr_payload` or `amount`.
Traces: SC-43 (BILL-005 AC-9)
Check: fetch_url

**Scenario**: Q-12 — The QR is 176 px square and centred at 390 px
**Given**: `m-reunion` bank saved; Khanh's share page with the QR card drawn; viewport 390 px wide.
**When**: The page is measured.
**Then**: The element `[role="img"][aria-label^="Transfer QR"]` measures 176 px wide and 176 px high, and its horizontal centre is within 1 px of the viewport centre.
Traces: SC-44 (BILL-005 AC-10)
Check: measure_styles

**Scenario**: Q-13 — The guest page has no horizontal scroll at 390 px
**Given**: As Q-12.
**When**: The document is measured at 390 px.
**Then**: The document's scroll width equals its client width (no horizontal page scroll).
Traces: SC-44 (BILL-005 AC-10; NFR Responsive 320 px)
Check: measure_styles

## Contract cases (services §3.7)

**Scenario**: C-1 — The organizer's split read has the documented shape
**Given**: `m-reunion` with bill 850000 equal saved; Mai's session.
**When**: `GET /v1/meetups/m-reunion/split` is requested.
**Then**: The response is `200`; `bill_total`, `ship`, `discount`, `tip`, `to_pay`, `collected` are JSON numbers, not strings; `payer` is `Mai`; `shares` is a list in people order, each with `name`, `is_payer`, `ordered_amount`, `custom_share`, `share`, `is_paid`, `qr_state`, `qr_payload`; no bank, account or holder field appears anywhere.
Traces: contract (GET /v1/meetups/{id}/split)
Check: fetch_url

**Scenario**: C-2 — The split read needs a session
**Given**: No session cookie.
**When**: `GET /v1/meetups/m-reunion/split` is requested.
**Then**: The response is `401` with `error.code` `UNAUTHENTICATED`.
Traces: contract (GET /v1/meetups/{id}/split)
Check: fetch_url

**Scenario**: C-3 — A guest edit token cannot open the organizer's split read
**Given**: No session; Khanh's edit token is sent.
**When**: `GET /v1/meetups/m-reunion/split` is requested with `X-Edit-Token` set.
**Then**: The response is `403` with `error.code` `PERMISSION_DENIED`.
Traces: contract (GET /v1/meetups/{id}/split, status rules §2.2)
Check: fetch_url

**Scenario**: C-4 — Saving another organizer's split is refused as not found
**Given**: `m-other` owned by Ha; Mai's session.
**When**: `PUT /v1/meetups/m-other/split` is sent with a valid body.
**Then**: The response is `404` with `error.code` `NOT_FOUND`; the bill of `m-other` is unchanged.
Traces: contract (PUT /v1/meetups/{id}/split)
Check: fetch_url

**Scenario**: C-5 — A field the contract does not define is refused with 400
**Given**: `m-reunion`; Mai's session.
**When**: `PUT /v1/meetups/m-reunion/split` is sent with a valid body plus `"payer": "Lan"`.
**Then**: The response is `400` with `error.code` `MALFORMED_REQUEST` and `details[0].code` `UNKNOWN_FIELD`; the payer stays `Mai` and nothing is saved.
Traces: contract (PUT /v1/meetups/{id}/split; §2.5 unknown field rule)
Check: fetch_url

**Scenario**: C-6 — A money field of the wrong JSON type is refused with 400
**Given**: `m-reunion`; Mai's session.
**When**: `PUT …/m-reunion/split` is sent with `"bill_total": "850000"` (a string).
**Then**: The response is `400` with `error.code` `MALFORMED_REQUEST`.
Traces: contract (PUT /v1/meetups/{id}/split; §2.5 wrong type)
Check: fetch_url

**Scenario**: C-7 — A write without a JSON content type is refused with 400
**Given**: `m-reunion`; Mai's session.
**When**: `PUT …/m-reunion/split` is sent with `Content-Type: text/plain` and a valid JSON body.
**Then**: The response is `400` with `error.code` `MALFORMED_REQUEST`; nothing is saved.
Traces: contract (§2.1 content type)
Check: fetch_url

**Scenario**: C-8 — Custom shares naming someone not on the meetup, or repeated, are refused
**Given**: `m-reunion`; Mai's session.
**When**: `PUT` is sent with `split_mode` `custom` and `custom_shares` `[{"name":"Nobody","amount":1000}]`; then with the same name `Lan` twice.
**Then**: The first answers `422` with `details[0].field` `custom_shares[0].name` and `details[0].code` `NOT_IN_MEETUP`; the second answers `422` with `details[0].code` `NOT_UNIQUE`; nothing is saved.
Traces: contract (PUT /v1/meetups/{id}/split, validation)
Check: fetch_url

**Scenario**: C-9 — More than 60 custom shares is refused
**Given**: `m-reunion`; Mai's session.
**When**: `PUT` is sent with `split_mode` `custom` and 61 entries in `custom_shares`.
**Then**: The response is `422` with `error.code` `VALIDATION_FAILED` and `details[0].field` `custom_shares`.
Traces: contract (§2.8 payload caps; PUT split)
Check: fetch_url

**Scenario**: C-10 — Saving a split needs the organizer, and a guest token is refused
**Given**: `m-reunion`.
**When**: `PUT /v1/meetups/m-reunion/split` is sent with no session; then with only Khanh's `X-Edit-Token`.
**Then**: The first is `401` with `UNAUTHENTICATED`; the second is `403` with `PERMISSION_DENIED`.
Traces: contract (PUT /v1/meetups/{id}/split, §2.2)
Check: fetch_url

**Scenario**: C-11 — Ticking requires the organizer; a guest token and another organizer are refused
**Given**: `m-reunion`; `m-other`.
**When**: `PUT /v1/meetups/m-reunion/payments/Lan` is sent with no session; then with Khanh's `X-Edit-Token`; then `PUT /v1/meetups/m-other/payments/Ha` with Mai's session.
**Then**: The three responses are `401` `UNAUTHENTICATED`, `403` `PERMISSION_DENIED`, and `404` `NOT_FOUND`.
Traces: contract (PUT /v1/meetups/{id}/payments/{name}); SC-30 (BILL-003 AC-7 "403 or 404 for another organizer")
Check: fetch_url

**Scenario**: C-12 — A tick body whose is_paid is not a boolean is refused
**Given**: `m-reunion`; Mai's session.
**When**: `PUT /v1/meetups/m-reunion/payments/Lan` is sent with `{"is_paid":"yes"}`; then with `{}`.
**Then**: Both answer `422` with `error.code` `VALIDATION_FAILED` and `details[0].field` `is_paid`; nothing changes.
Traces: contract (PUT /v1/meetups/{id}/payments/{name}, validation)
Check: fetch_url

**Scenario**: C-13 — A repeated tick is idempotent
**Given**: `m-reunion`; Mai's session; Lan unticked.
**When**: `PUT …/payments/Lan` `{"is_paid":true}` is sent twice.
**Then**: Both answer `200` with the same body; `unpaid_count` is the same both times.
Traces: contract (PUT payments, "Idempotent")
Check: fetch_url

**Scenario**: C-14 — Ticking the payer changes nothing
**Given**: `m-reunion` with bill 850000 equal; collected 211000.
**When**: `PUT …/payments/Mai` is sent with `{"is_paid":false}`.
**Then**: The response is `200`; `collected` stays 211000 and `unpaid_count` is unchanged.
Traces: SC-25 (BILL-003 pt 2 "payer always counts"); contract (PUT payments)
Check: fetch_url

**Scenario**: C-15 — A guest's share read refuses a wrong token, an unknown name and a polling meetup
**Given**: `m-reunion` (orders-locked); `m-polling` (polling); Lan's token.
**When**: `GET /v1/meetups/m-reunion/shares/Khanh` with Lan's token; `GET /v1/meetups/m-reunion/shares/Nobody` with Lan's token; `GET /v1/meetups/m-polling/shares/Khanh` with Khanh's token.
**Then**: The first is `403` `PERMISSION_DENIED`; the second is `404` `NOT_FOUND`; the third is `409` `CONFLICT` with `details[0].code` `NOT_LOCKED_YET`.
Traces: contract (GET /v1/meetups/{id}/shares/{name}); SC-37 (BILL-004 AC-6)
Check: fetch_url

**Scenario**: C-16 — The organizer's session reads the payer's share but not a guest's
**Given**: `m-reunion`; Mai's session; no edit token.
**When**: `GET /v1/meetups/m-reunion/shares/Mai` and then `GET /v1/meetups/m-reunion/shares/Khanh`.
**Then**: The first is `200` with `qr_state` `NOTHING_TO_TRANSFER` and `is_payer` true; the second is `403` `PERMISSION_DENIED` with no amount.
Traces: contract (GET /v1/meetups/{id}/shares/{name}, auth); SC-35 (BILL-004 AC-4)
Check: fetch_url

**Scenario**: C-17 — The guest share read has the documented shape and an empty drinks list when nothing was ordered
**Given**: `m-reunion`; Lan (no order lines in this case) with Lan's token.
**When**: `GET /v1/meetups/m-reunion/shares/Lan` is requested.
**Then**: The response is `200` with keys `meetup`, `title`, `payer`, `name`, `amount`, `is_paid`, `is_payer`, `is_bill_saved`, `lines`, `qr_state`, `qr_payload`; `lines` is `[]`; `amount` is a JSON number.
Traces: contract (GET /v1/meetups/{id}/shares/{name}); SC-36 (BILL-004 AC-5)
Check: fetch_url

**Scenario**: C-18 — A failed query is INTERNAL, not UNAVAILABLE
**Given**: A store failure arranged by the tester (a column the split read needs is renamed for this run, and restored after); Mai's session.
**When**: `GET /v1/meetups/m-reunion/split` is requested.
**Then**: The response is `500` with `error.code` `INTERNAL`; the body contains no SQL text, table or column name.
Traces: contract (§2.3 error catalog; INTERNAL for a failed query)
Check: fetch_url

**Scenario**: C-19 — A refused database connection is UNAVAILABLE and retryable
**Given**: The database is taken away with `set_db_available` (the service keeps running); Mai's session.
**When**: `GET /v1/meetups/m-reunion/split` is requested.
**Then**: The response is `503` with `error.code` `UNAVAILABLE`; the database is restored afterwards.
Traces: contract (§2.3 UNAVAILABLE; §8 dependency failure)
Check: fetch_url

**Scenario**: C-20 — A settled meetup accepts a bill change and moves back
**Given**: `m-reunion` settled (bill 850000 equal, all non-payers ticked, `orders_locked_at` set).
**When**: `PUT …/m-reunion/split` is sent with `bill_total` 850000, `split_mode` `custom`, `custom_shares` `[{"name":"Khanh","amount":213000},{"name":"Lan","amount":100000}]` (a gap of 213000 remains, so the settle condition no longer holds).
**Then**: The response is `200`; `gap` is 213000; `status` is `orders-locked`; `unpaid_count` is 0 (the ticks are kept).
Traces: contract (PUT split: allowed in settled; §3.0 status machine); SC-29 (BILL-003 AC-6)
Check: fetch_url

## Not checked here

- **BILL-006 `/split` calculator** — client-side and already built; the story puts it out of scope and reuses only its panel and rules, which M-1 to M-15 exercise through the server. Its own screen criteria belong to the design review, not to this story.
- **The VietQR CRC16 value and the byte-for-byte match with the shared test vector in `src/lib/vietqr.ts`** — no instrument here recomputes a CRC. Q-2 and Q-3 check the payload's structure and content; the CRC is checked by the backend's unit test against the committed vector (`run_tests`, backend).
- **SC-19 across every bill and every headcount** — the case M-7 checks three vectors (1 and 30 people, 999.999.999.999, 1 and 123.457 ₫). An exhaustive sweep is a unit-test matter for the rounding function.
- **Payer chooser** — the design draws no control for another payer (SRS open question 1); there is nothing to press, so no case.
- **Reminders to pay by email or Zalo** — AFTER LAUNCH; drawn in `<AfterLaunch>` only.

## Ambiguities raised for TL and PM

1. The failure message wording for a bill that was not saved, and for a tick that was not saved, is not fixed by the design. O-15 and P-14 check for the words `not saved` and nothing more.
2. The 60-entry cap on `custom_shares` (contract §2.8) and the `422` detail code for it are not in the SRS. C-9 expects `VALIDATION_FAILED` on `custom_shares` without a detail code.
3. The guest-share failure state (story decision) is traced to SC-32 because the story lists it under the guest criteria; G-11 checks it.
4. The transfer note rule (ASCII, at most 25 characters) is in the contract, not the SRS. Q-3 follows the contract.

## Coverage ledger

Every criterion of the story plan has at least one case whose `Traces:` line names it.

| Criterion | Cases |
|---|---|
| SC-1 | O-1 |
| SC-2 | O-2 |
| SC-3 | O-3 |
| SC-4 | O-4 |
| SC-5 | O-5 |
| SC-6 | O-6 |
| SC-7 | O-7 |
| SC-8 | O-8, O-9, O-10 |
| SC-9 | O-11 |
| SC-10 | O-12, O-13 |
| SC-11 | O-14 |
| SC-12 | O-15 |
| SC-13 | M-1 |
| SC-14 | M-2 |
| SC-15 | M-3 |
| SC-16 | M-4 |
| SC-17 | M-5 |
| SC-18 | M-6 |
| SC-19 | M-7 |
| SC-20 | M-8 |
| SC-21 | M-9, M-10 |
| SC-22 | M-11 |
| SC-23 | M-12, M-13 |
| SC-24 | M-14, M-15 |
| SC-25 | P-1, C-14 |
| SC-26 | P-2, P-3 |
| SC-27 | P-4, P-5, P-6 |
| SC-28 | P-7, P-8 |
| SC-29 | P-9, P-10, C-20 |
| SC-30 | P-11, P-12, C-11 |
| SC-31 | P-13, P-14 |
| SC-32 | G-1, G-11 |
| SC-33 | G-2 |
| SC-34 | G-3 |
| SC-35 | G-4, C-16 |
| SC-36 | G-5, G-6, C-17 |
| SC-37 | G-7, G-8, C-15 |
| SC-38 | G-9, G-10 |
| SC-39 | Q-1, Q-2, Q-3 |
| SC-40 | Q-4, Q-5 |
| SC-41 | Q-6 |
| SC-42 | Q-7, Q-8 |
| SC-43 | Q-9, Q-10, Q-11 |
| SC-44 | Q-12, Q-13 |

Contract endpoints of §3.7 with their success shape, error envelope and bad-request rule: `GET …/split` (C-1 to C-3, O-9), `PUT …/split` (C-4 to C-9, C-10, C-20), `PUT …/payments/{name}` (C-11 to C-14), `GET …/shares/{name}` (C-15 to C-17, G-8, Q-2, Q-5, Q-11). Store failure and refused database: C-18, C-19.

## Roles

- Organizer (allowed): O-1 to O-7, O-11 to O-15, M-1 to M-15, P-1 to P-10, P-12, Q-6, Q-7, C-1, C-4, C-12, C-13, C-14, C-16, C-20.
- Guest (allowed only for own name): G-1, G-3, G-5, G-6, G-7, Q-1, Q-4, Q-9, Q-10, C-17.
- Guest (denied): P-11, C-3, C-10, C-11, C-15, G-7, G-8, Q-11.
- Other organizer (denied as not found): O-8, O-9, C-4, C-11.
- Visitor (signed out, denied): O-10, C-2.
