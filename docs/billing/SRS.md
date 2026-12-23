# SRS — Billing (split the bill, QR transfer, mark paid)

Module: `billing`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers only the function "Split the bill, QR transfer and mark paid". Money moves outside the app, by bank transfer; the app computes shares, draws the QR and records what the organizer ticks off.

## 1. Purpose

After the meetup the organizer types the bill, delivery, discount and tip, chooses how to share it, and every person gets an exact amount and a VietQR code to transfer to the person who paid. The organizer ticks who has paid until the bill is settled. Without it the group argues about who owes what in a chat, and nothing connects the orders to the money.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Signed-in owner of the meetup; the person who paid the bill | Enter the bill, choose the mode, see every share, tick who has paid |
| Guest | A person on the meetup who joined by invite link | See only their own share, own drinks, the QR and whether they are marked paid |
| Visitor | Anyone | Use the stand-alone `/split` calculator; nothing is saved |
| Other organizer | Another signed-in organizer | Nothing on this meetup (refused as not found) |

## 3. Scope

**In scope**

- Split the bill, QR transfer and mark paid (including the stand-alone `/split` calculator, already built client-side)

**Out of scope**

- Taking or confirming payment in the app, a payment gateway, bank-API matching — deliberately not built. The money moves by transfer and the organizer ticks it. Nothing is ever shown as paid until the organizer marks it.
- Entering the bank account — `auth` (Account page, AUTH-004); this module reads it.
- Order totals — `orders`. Debt statistics across meetups — `habits`.
- Choosing a different payer than the organizer — the design draws no control for it (open question 1).

## 4. Functional requirements

### 4.1 Split the bill, QR transfer and mark paid

**Requirement BILL-001 — The organizer's split page and the money entered**

*As an* organizer, *I want to* enter the bill, delivery, discount and tip, *so that* the app can work out what everyone owes.

Behaviour:

1. `/meetups/:id/split` (signed-in, own meetup) shows the eyebrow "Split and pay", the title "Who owes what" (`h1`), the line "For {title}, paid by {payer}", the lede "Enter the bill, choose how to split it, and tick people off as they pay.", and a button "Back to the meetup" to `/meetups/:id`.
2. A panel has four money fields — "Bill", "Delivery", "Discount", "Tip" — each right-aligned in VND with the typed figure echoed formatted under it (e.g. typing 850000 echoes `850.000 ₫`). Only digits count; the other characters typed are ignored.
3. Each field accepts a whole number of VND from 0 up to 999.999.999.999; a field left empty counts as 0.
4. What the group has to pay is bill + delivery − discount + tip, never below 0.
5. When no bill has been saved the bill field starts at the sum of the order lines (price × cups) and the guests' pages say the share is worked out from the drinks (BILL-004); once the organizer types a bill it is saved and used.
6. Every change is saved on the meetup by the server, which recomputes and stores every share; a reload shows the same figures.
7. The payer is the meetup's organizer.
8. A meetup that does not exist or is not the organizer's shows "We could not find this meetup" (`h1`).
9. Saving a bill is refused with 409 while the meetup is still collecting answers (no time and venue locked).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Meetup `m-reunion` of the organizer | `/meetups/m-reunion/split` loads | The eyebrow, `h1`, "For {title}, paid by {payer}", lede, "Back to the meetup" and the four labelled fields show |
| AC-2 | The Bill field | `850000` is typed | The field shows 850000 and `850.000 ₫` is echoed under it |
| AC-3 | The Bill field | "85abc0" is typed | Only 850 counts |
| AC-4 | Bill 850.000, Delivery 20.000, Discount 50.000, Tip 30.000 | The page computes | "Total to collect" shows `850.000 ₫` (the sum of the shares equals 850.000 + 20.000 − 50.000 + 30.000) |
| AC-5 | Discount larger than bill + delivery + tip | The page computes | What is to pay is `0 ₫`, never negative |
| AC-6 | A bill typed | The page is reloaded | The same bill and shares show |
| AC-7 | No bill saved, orders total 115.000 ₫ | The page loads | The Bill field starts at 115.000 |
| AC-8 | Another organizer's meetup | The page loads | "We could not find this meetup" and the API answers 404 |
| AC-9 | Status collecting answers | A bill is sent | 409 |
| AC-10 | A negative or fractional amount | It is sent | 422 naming the field |
| AC-11 | "Back to the meetup" | It is pressed | The route is `/meetups/<id>` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed out | Sent to `/sign-in?next=…` |
| Not found | Unknown or not own meetup | "We could not find this meetup" |
| Invalid input | Negative, fractional or above 999.999.999.999 | 422 naming the field; nothing saved |
| Too early | Time and venue not locked | 409 |
| Upstream failure | The save fails | The previous figures stay and a message says the bill was not saved |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| bill_total, ship, discount, tip | VND, whole number | yes (default 0) | 0 to 999.999.999.999 |
| split_mode | text | yes | `orders`, `equal`, `custom` |
| shares | list of person and VND | system | worked out and stored by the server |

**Requirement BILL-002 — Split by orders, equally or custom**

*As an* organizer, *I want to* choose how the bill is shared, *so that* it is fair for this group.

Behaviour:

1. Under "Split it" three choices — "By orders", "Equally", "Custom" — one chosen at a time (the saved mode is chosen when the page opens), each with its hint: "Each person pays for what they ordered, plus a share of delivery and tip." / "Everyone pays the same." / "Type what each person pays. We show what is left."
2. By orders: each person's share is what to pay × (their ordered amount ÷ everyone's ordered amount). If nobody has ordered anything the mode behaves as "Equally".
3. Equally: each share is what to pay ÷ the number of people.
4. Custom: the organizer types an amount per person (whole VND, right-aligned, placeholder 0, up to 12 characters); the typed amounts are the shares.
5. In "By orders" and "Equally" the server works each person's exact share in whole VND with integer arithmetic and then applies one fixed rule, so the shares always add up exactly to what is to pay and none is negative:
   a. every person other than the payer is rounded up to the next 1.000 ₫ (a share already a multiple of 1.000 stays);
   b. the payer's share is what is left: what is to pay minus the others' shares;
   c. when that left-over would be negative, the payer's share is 0 and the excess is taken back from the others in steps of 1.000 ₫, one step per person, beginning with the person whose round-up was largest (ties: the one lower in the list first), until the others' shares no longer exceed what is to pay. What is then left over is the payer's share, and it is under 1.000 ₫.
6. The list shows, per person: their initial, name, the ordered amount in VND when the mode is "By orders" (from 640 px up), the share in VND and a paid tick. "Total to collect" shows the sum of the shares in VND.
7. In "Custom" the shares need not add up while the organizer types: a line "{n} still to assign (short)" or "(over)" shows the amount missing or in excess in VND, and disappears when the shares add up exactly.
8. Shares are computed and saved by the server; the screen's figures are what the server returns.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Bill 850.000, 4 people, "Equally" | The page computes | Every non-payer share is 212.500 → rounded to 213.000, the payer's is 211.000, total `850.000 ₫` |
| AC-2 | "By orders", Lan ordered 70.000 and Khanh 30.000, bill 100.000, no extras | The page computes | Lan's share is 70.000 and Khanh's is 30.000 |
| AC-3 | "By orders", nobody has ordered | The page computes | The shares are those of "Equally" |
| AC-4 | The payer is among the people | Shares are computed in "Equally" | The payer's share equals what is to pay minus the others' shares |
| AC-5 | Delivery 20.000 and Tip 30.000, "By orders" | Shares are computed | Each share includes its proportional part of delivery and tip and the shares sum to the total |
| AC-6 | "Custom", amounts typed 300.000 and 200.000 for what is 600.000 | The page computes | "100.000 ₫ still to assign (short)" shows |
| AC-7 | "Custom" with amounts adding to 650.000 for 600.000 | The page computes | "50.000 ₫ still to assign (over)" shows |
| AC-8 | "Custom" with amounts adding to the total | The page computes | The gap line is not shown |
| AC-9 | Any mode | A mode is chosen | The matching hint shows and the choice is saved; a reload opens on it |
| AC-10 | Mode "Equally", Bill typed 850000 | `mode-equal` is chosen | `share-total` shows `850.000 ₫` |
| AC-11 | For any bill from 0 to 999.999.999.999 and 1 to 30 people in "By orders" or "Equally" | Shares are computed | The sum of the shares is exactly what is to pay |
| AC-12 | A negative custom amount | It is sent | 422 naming the person's amount |
| AC-13 | To pay 5.000 ₫, 4 people in the order [payer, A, B, C], "Equally" | Shares are computed | A 2.000, B 2.000, C 1.000, payer 0; the sum is 5.000 ₫ and no share is negative |
| AC-14 | To pay 1.000 ₫, 3 people in the order [payer, A, B], "Equally" | Shares are computed | A 1.000, B 0, payer 0; the sum is 1.000 ₫ |
| AC-15 | To pay 100.500 ₫, 2 people [payer, A], "Equally" | Shares are computed | A 51.000, payer 49.500; the sum is 100.500 ₫ |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | A meetup with one person | The one person's share is the whole amount |
| Boundary | What is to pay is 0 | Every share is 0 and the QR is not shown |
| Invalid input | A mode other than the three | 422 naming `split_mode` |
| Custom gap | Shares do not add up | Allowed to save while typing; the gap line shows; the meetup cannot become settled (BILL-003) |

**Data touched** — reads orders (price × cups per person), meetups; writes mode, shares (including custom amounts per person; open question 2).

**Requirement BILL-003 — Mark who has paid, progress, settled**

*As an* organizer, *I want to* tick off people as their transfer arrives, *so that* I know who still owes and the meetup closes when everyone has paid.

Behaviour:

1. Each person's row has a round tick button labelled "Paid: {name}", pressed when the organizer has marked that person as paid. Pressing toggles it and saves it at once (the paid list on the meetup).
2. The payer's own share always counts as paid, whatever the tick shows.
3. Under the total a progress line shows "Collected {a} of {b}" (the sum of the paid shares and the total of all shares, in VND), a bar filled to a ÷ b and "{n} people still to pay" ("1 person still to pay" for one) or "Everyone has paid" when none is left.
4. When every person other than the payer is marked paid, the bill has been saved (what is to pay above 0) and the shares add up exactly, the server moves the meetup to `settled` and the meetup page shows "Settled". Removing a tick on a settled meetup moves it back to `orders-locked` if orders were locked, else to `scheduled`.
5. Only the meetup's organizer can tick; a guest cannot (403).
6. Nothing is shown as paid unless the organizer ticked it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 4 people, the payer included | The page loads | Three people are not paid; the progress shows "Collected {payer's share} of {total}" and "3 people still to pay" |
| AC-2 | Khanh's tick | It is pressed | It is pressed state, the collected amount rises by Khanh's share and the count drops by one |
| AC-3 | Khanh's tick pressed | It is pressed again | Unpaid again and the figures return |
| AC-4 | One person left unpaid | Their tick is pressed | "Everyone has paid" shows and the meetup's status is settled |
| AC-5 | Everyone paid but the mode is "Custom" with a gap | The last tick is pressed | The meetup is not settled |
| AC-6 | A settled meetup | A tick is removed | The status returns to orders-locked and "n person still to pay" shows |
| AC-7 | A guest | Sends a paid mark | 403 |
| AC-8 | One person left | The progress renders | "1 person still to pay" |
| AC-9 | No tick pressed | A guest's page loads | It says "Waiting for {payer} to confirm" (BILL-004) |
| AC-10 | A reload | The page loads | The ticks are as saved |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Not the organizer | 403 (or 404 for another organizer) |
| Invalid input | A name that is not on the meetup | 422 naming `paid` |
| Upstream failure | The save fails | The tick returns to its earlier state and a message says it was not saved |

**Data touched** — meetups.paid (list of names), meetups.status (`orders-locked`/`scheduled` ↔ `settled`).

**Requirement BILL-004 — My share (guest)**

*As a* guest, *I want to* see what I owe and whether it is marked paid, *so that* I transfer the right amount.

Behaviour:

1. `/join/:code/pay` needs no account. It shows the eyebrow "Your share", the title "What you owe" (`h1`), the lede "Scan to pay, or transfer by hand. {organizer} ticks you off when it arrives.", the drink tiles and the step pills "Answer", "Drinks", "Pay" with "Pay" filled.
2. A device the meetup does not know first shows "Who are you?" with a selector "Choose your name" of the meetup's people. A name is shown a share only when this device holds that name's edit token (MTG-005); otherwise the page shows the name chosen but no amount. The amount and paid state come from a token-gated share endpoint of this module, not from the generic meetup read: that read withholds the bill, shares and paid fields from guests (DATA-003 pt 4).
3. The share panel shows only the guest's own name, their amount large in VND, "To {payer} for {title}", a status pill — "Paid" with a tick when the organizer has marked them, else "Waiting for {payer} to confirm" with a clock — and the list "Your drinks" (name, choices, price × cups) when they ordered.
4. When the bill has not been entered the panel adds "The bill is not entered yet, so this is worked out from the drinks."
5. The payer sees "You paid the bill, so there is nothing to transfer." and the status "Paid".
6. A guest never sees another person's amount, drinks or paid state.
7. An invite link that matches no meetup shows `h1` "This invite link does not work".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Khanh's device, share 213.000 ₫ | `/join/<code>/pay` loads | The eyebrow, `h1`, lede with the organizer's name, steps, "Khanh", `213.000 ₫`, "To {payer} for {title}" and "Waiting for {payer} to confirm" show |
| AC-2 | The organizer ticked Khanh | The page loads | The pill reads "Paid" |
| AC-3 | No bill entered | The page loads | "The bill is not entered yet, so this is worked out from the drinks." shows |
| AC-4 | The organizer's name chosen via the organizer's own session | The page loads | "You paid the bill, so there is nothing to transfer." shows |
| AC-5 | Khanh ordered a 35.000 ₫ coffee and a 45.000 ₫ tea | The page loads | "Your drinks" lists both with prices |
| AC-6 | Device 2 picks "Khanh" without Khanh's token | The page loads | No amount for Khanh is shown and none is returned by the API |
| AC-7 | A device unknown to the meetup | The page loads | "Who are you?" and "Choose your name" show |
| AC-8 | Guest Khanh | The share is requested for "Lan" | 403 |
| AC-9 | `/join/nope/pay` | It loads | "This invite link does not work" |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Wrong or missing token for the name | 403; no amount |
| Not found | Unknown code | The "does not work" state |
| Empty | The guest ordered nothing | "Your drinks" is not shown; the share is still shown |

**Data touched** — reads the guest's own share, paid state, own order lines, meetup title, payer's name.

**Requirement BILL-005 — Transfer QR for each person**

*As a* guest or the organizer, *I want to* scan a transfer code with the right amount, *so that* paying takes seconds.

Behaviour:

1. The card shows "Transfer from {name}", the amount in VND, a white-backed QR (the VietQR standard, scannable by any Vietnamese banking app) and "Open your banking app and scan. The amount and the note are filled in."
2. The QR carries the organizer's saved bank, account number, the person's amount and the meetup's title as the note. The server builds the VietQR payload string and returns it with the guest's own share; the browser only draws it as a code. The API never returns the bank, the account number or the holder as separate fields to a guest, and a payload is returned only for a name whose edit token the request carries. No key is needed.
3. On the organizer's split page the card follows the person selected in the share list (the first by default); on a guest's page it is the guest's own.
4. The card shows one of three states, tested in this order:
   a. Nothing to transfer — the person is the payer, is already marked paid, or their share is 0: a text card "Nothing to transfer for {name}." with no code and none of the bank-account wording (the design draws no such card; open question 5);
   b. Missing account — the organizer has not saved a bank and account number: a blurred placeholder with a lock icon, the text "The organizer has not added a bank account yet. The code appears here once they do." and a button "Add a bank account" to `/account`;
   c. Ready — the code of pt 1 and 2.
   No account number is ever invented.
5. The account number is never printed as text to a guest and never returned to a guest as a field; only the QR payload carries it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The organizer saved a bank and number, Khanh owes 213.000 ₫ | Khanh's page loads | A QR whose payload holds the bank, the number, 213000 and the meetup title shows with "Open your banking app and scan…" |
| AC-2 | No bank account saved | The page loads | The missing state with its text and "Add a bank account" shows and no QR payload is made |
| AC-3 | The organizer's page | Another person's row is pressed | The card shows that person's name and amount |
| AC-4 | A person already marked paid, and the organizer has saved a bank account | Their card renders | "Nothing to transfer for {name}.", no scannable code and no "organizer has not added a bank account" text |
| AC-5 | A share of 0 | The card renders | "Nothing to transfer for {name}." and no scannable code |
| AC-6 | A guest's page | The text of the page and the API answer for the guest's share are read | The account number does not appear as text, and the answer holds a payload string but no account-number, bank or holder field |
| AC-7 | The payer's row selected on the organizer's page | The card renders | "Nothing to transfer for {name}." |
| AC-9 | An unpaid person with an amount above 0 and no bank account saved | The card renders | The missing state with "Add a bank account" |
| AC-10 | Device 2 asks for Khanh's share without his token | The API answers | 403 and no payload |
| AC-10 | The card | It renders at 390 px | It is 176 px square, centred, with no horizontal page scroll |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Missing account | The organizer has not saved bank details | Missing state of the design; the guest's amount is still shown |
| Upstream failure | The share cannot be read | Not applicable: the design draws no separate failure state; the page shows what the design shows without an amount (open question 3) |

**Data touched** — reads the organizer's bank, account number and holder (a guest receives only the QR payload string for their own amount, never these fields), the person's share, the meetup title.

**Requirement BILL-006 — Quick bill splitter (`/split`)**

*As a* visitor, *I want to* split any bill without an account, *so that* I can use the tool before planning a meetup.

Behaviour:

1. `/split` shows the eyebrow "Bill splitter", the title "Split the bill in a minute", the lede "Type the bill, the delivery fee, a discount and a tip. See what each person owes, by what they ordered, equally, or your own way." and the drink tiles.
2. It uses the same panel and rules as BILL-001 and BILL-002 and starts on a sample table (the people and order amounts of the sample meetup `m-reunion`, the first person as the payer, the bill the sum of their orders).
3. In this tool the people are editable: a name field per row (up to 40 characters), the "What they ordered" amount per person in "By orders", a remove button ("Remove: {name}") and a button "Add a person"; there are no paid ticks, no progress and no QR.
4. All of it is computed in the browser; nothing is sent or stored.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/split` | It loads | The eyebrow, title, lede, tiles, four fields, the three modes and a table of people show |
| AC-2 | `/split` | `600000` is typed in `#bill-total` and `mode-equal` is chosen | `share-total` shows `600.000 ₫` |
| AC-3 | A table of 4 | "Add a person" is pressed | A fifth empty row appears and the shares recompute |
| AC-4 | A row | Its remove button is pressed | The row leaves and the shares recompute |
| AC-5 | A row's name | It is edited | The new name shows |
| AC-6 | Any action on the page | It is performed | No request writes data and a reload restores the sample |
| AC-7 | `/split` | A signed-out visitor opens it | It shows with no sign-in |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | All people removed | "Total to collect" shows `0 ₫` and the gap line shows what is still to assign |
| Boundary | A name of 40 characters | Accepted; a 41st is not typed |

**Data touched** — none stored; reads the sample meetup's orders for the starting table.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Split and pay (organizer) | `/meetups/:id/split` — MeetupSplit, SplitTool, ShareRows, PaidProgress, QrCard | BILL-001, BILL-002, BILL-003, BILL-005 | default per mode (By orders, Equally, Custom with gap line); everyone paid; QR ready; QR missing account; could not find |
| My share (guest) | `/join/:code/pay` — JoinPay, MyShare, QrCard, WhoAmI | BILL-004, BILL-005 | who are you; share waiting; share paid; estimate; payer; QR ready; QR missing; invite link does not work |
| Bill splitter | `/split` — Splitter, SplitTool | BILL-006 | default |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Accuracy | For every amount from 0 to 999.999.999.999 ₫ and 1 to 30 people in "By orders" and "Equally", the rounding rule of BILL-002 pt 5 makes the shares add up exactly to what is to pay; no share is negative |
| Performance | Changing a money field updates the shares on screen within 700 ms at p95 on a 1 Mbps connection with a cold cache |
| Security | A guest's share, drinks and QR are returned only for the name whose edit token the request carries; bank details are never returned to a guest as fields; only the QR payload string for that guest's own amount is |
| Localisation | Money as `850.000 ₫` everywhere; no decimals |
| Accessibility | Modes are a radio group; paid ticks are buttons with `aria-pressed` and a label naming the person; the QR has an accessible name; keyboard operable |
| Responsive | Usable at 320 px with no horizontal page scroll |
| Privacy | The bank account number is stored for the organizer only and printed as text nowhere a guest can see |

## 7. Dependencies and assumptions

- **Depends on:** `auth` (bank details, session), `orders` (order lines and the lock), `meetups` (people, the edit token MTG-005, status), `data` (stored records).
- **Assumption:** the organizer is the person who paid the bill and receives the transfers.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. The plan says the organizer chooses who paid; the design only shows "paid by {payer}" | The payer is the organizer; draw no selector | Stakeholder |
| 2. Custom amounts per person have no field in the stored meetup | TL adds storage for per-person shares in the technical design | TL |
| 3. The design draws no failure state for a guest's share | Show the page without an amount and the "Waiting for {payer} to confirm" pill | Stakeholder |
| 4. A guest's missing-QR card offers "Add a bank account" although the guest is not the organizer | Keep the button as drawn | Stakeholder |
| 5. The design draws only the ready and missing QR states, not one for the payer, a person already paid or a share of 0 | Show a short text card "Nothing to transfer for {name}." with no code, in the card's own frame | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Split the bill, QR transfer and mark paid | BILL-001, BILL-002, BILL-003, BILL-004, BILL-005, BILL-006 | `test-cases/split-the-bill-qr-transfer-and-mark-paid.md` |
