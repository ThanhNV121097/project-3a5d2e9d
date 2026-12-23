# Story — Split the bill, QR transfer and mark paid

Module: `billing` · SRS: `docs/billing/SRS.md` (BILL-001 to BILL-005; BILL-006 noted below)

## User story

As an **organizer** (the person who paid the bill), I want to enter the bill, delivery, discount and tip, choose how to split it, and tick people off as they transfer, so that the group knows exactly who owes what and the meetup closes when everyone has paid. As a **guest**, I want to see only my own amount and a transfer QR, so that I pay the right sum in seconds.

## Decisions made (assumptions)

- The payer is the organizer; no payer selector is drawn (SRS open question 1). The plan item's "choose who paid" is therefore not built.
- Custom per-person amounts are stored by the server with the shares (TL designs the storage).
- Guest share failure: the page shows the "Waiting for {payer} to confirm" pill without an amount.
- Missing-account card keeps "Add a bank account"; a "Nothing to transfer for {name}." card is shown for the payer, an already-paid person or a share of 0.
- Nothing is shown as paid unless the organizer ticked it. No payment gateway, no bank matching.

## In scope

- `/meetups/:id/split` (MeetupSplit, SplitTool, ShareRows, PaidProgress, QrCard): money fields, three split modes, server-computed and saved shares, paid ticks, progress, auto-settle.
- `/join/:code/pay` (JoinPay, MyShare, QrCard, WhoAmI): guest's own share through a token-gated endpoint, paid state, own drinks, VietQR payload built on the server.
- Backend `internal/billing`: bill save, shares with the BILL-002 rounding rule, paid toggle, settle/unsettle, guest share endpoint, VietQR payload.

## Out of scope

- The stand-alone `/split` calculator (BILL-006): already built client-side and not rebuilt here; the existing build is checked by the design review and its SRS criteria. This story only reuses its panel and rules.
- Payment gateway, confirming payment in the app, bank-API matching (deliberately never built).
- Entering the bank account (`auth`, AUTH-004); this story only reads it.
- Order totals and "Lock orders" (`orders`); debt statistics (`habits`).
- Choosing a payer other than the organizer; reminders to pay by email or Zalo (AFTER LAUNCH).

## UI scope

Organizer split page (By orders, Equally, Custom with gap line, everyone paid, QR ready, QR missing account, nothing to transfer, could not find) and guest My share (who are you, waiting, paid, estimate, payer, QR ready, QR missing, invite link does not work). Design tokens only; money as `850.000 ₫` in tabular figures; usable at 320 px.

## Acceptance criteria

**Organizer page and money (BILL-001)**

- SC-1 [BILL-001 AC-1]: `/meetups/m-reunion/split` shows eyebrow "Split and pay", `h1` "Who owes what", "For {title}, paid by {payer}", the lede, "Back to the meetup" and four labelled fields Bill, Delivery, Discount, Tip.
- SC-2 [BILL-001 AC-2]: Typing 850000 in Bill shows 850000 and echoes `850.000 ₫` under it.
- SC-3 [BILL-001 AC-3]: Typing "85abc0" counts only 850.
- SC-4 [BILL-001 AC-4]: Bill 850.000, Delivery 20.000, Discount 50.000, Tip 30.000 gives "Total to collect" `850.000 ₫`.
- SC-5 [BILL-001 AC-5]: A discount larger than bill + delivery + tip gives `0 ₫`, never negative.
- SC-6 [BILL-001 AC-6]: After a reload the same bill and shares show (saved by the server).
- SC-7 [BILL-001 AC-7]: With no bill saved and orders totalling 115.000 ₫ the Bill field starts at 115.000.
- SC-8 [BILL-001 AC-8]: Another organizer's or unknown meetup shows `h1` "We could not find this meetup" and the API answers 404; signed out goes to `/sign-in?next=…`.
- SC-9 [BILL-001 AC-9]: Saving a bill while the meetup is still collecting answers returns 409.
- SC-10 [BILL-001 AC-10]: A negative, fractional or above 999.999.999.999 amount returns 422 naming the field and nothing is saved.
- SC-11 [BILL-001 AC-11]: "Back to the meetup" goes to `/meetups/<id>`.
- SC-12 [BILL-001 failure]: When the save fails the previous figures stay and a message says the bill was not saved.

**Split modes (BILL-002)**

- SC-13 [BILL-002 AC-1]: Bill 850.000, 4 people, "Equally": each non-payer 213.000, payer 211.000, total `850.000 ₫`.
- SC-14 [BILL-002 AC-2]: "By orders", Lan 70.000 and Khanh 30.000, bill 100.000: shares 70.000 and 30.000.
- SC-15 [BILL-002 AC-3]: "By orders" with nobody having ordered behaves as "Equally".
- SC-16 [BILL-002 AC-5]: In "By orders" delivery and tip are shared proportionally and shares sum to the total.
- SC-17 [BILL-002 AC-9]: Choosing a mode shows its hint, saves it, and a reload opens on it; modes are a radio group.
- SC-18 [BILL-002 AC-10]: Bill 850000 and `mode-equal` make `share-total` show `850.000 ₫`.
- SC-19 [BILL-002 AC-11]: For any bill 0 to 999.999.999.999 and 1 to 30 people in "By orders"/"Equally" the shares sum exactly to what is to pay, none negative.
- SC-20 [BILL-002 AC-13, AC-14, AC-15]: The rounding rule holds: 5.000 ₫ over [payer, A, B, C] gives A 2.000, B 2.000, C 1.000, payer 0; 1.000 ₫ over [payer, A, B] gives A 1.000, B 0, payer 0; 100.500 ₫ over [payer, A] gives A 51.000, payer 49.500.
- SC-21 [BILL-002 AC-6, AC-7]: "Custom" amounts short or over show "{n} ₫ still to assign (short)" or "(over)".
- SC-22 [BILL-002 AC-8]: "Custom" amounts that add to the total hide the gap line.
- SC-23 [BILL-002 AC-12]: A negative custom amount, or a mode other than the three, returns 422 naming the person's amount or `split_mode`.
- SC-24 [BILL-002 boundary]: What to pay 0 gives every share 0 and no QR; a one-person meetup gives that person the whole amount.

**Paid ticks and settling (BILL-003)**

- SC-25 [BILL-003 AC-1]: With 4 people the page shows "Collected {payer's share} of {total}" and "3 people still to pay"; the payer always counts as paid.
- SC-26 [BILL-003 AC-2, AC-3]: Pressing "Paid: Khanh" sets `aria-pressed`, raises collected by his share and lowers the count; pressing again restores both.
- SC-27 [BILL-003 AC-4, AC-8]: One person left shows "1 person still to pay"; ticking them shows "Everyone has paid" and the meetup becomes settled ("Settled" on the meetup page).
- SC-28 [BILL-003 AC-5]: Everyone paid but "Custom" with a gap, or no bill saved, does not settle.
- SC-29 [BILL-003 AC-6]: Removing a tick on a settled meetup returns it to `orders-locked` (or `scheduled` if orders were not locked).
- SC-30 [BILL-003 AC-7]: A guest sending a paid mark gets 403 (404 for another organizer); a name not on the meetup gets 422 naming `paid`.
- SC-31 [BILL-003 AC-10]: Ticks are as saved after a reload; a failed save returns the tick to its earlier state with a message.

**Guest share (BILL-004)**

- SC-32 [BILL-004 AC-1]: Khanh's device at `/join/<code>/pay` shows eyebrow "Your share", `h1` "What you owe", the lede with the organizer's name, steps with "Pay" filled, "Khanh", `213.000 ₫`, "To {payer} for {title}" and "Waiting for {payer} to confirm".
- SC-33 [BILL-004 AC-2]: Once ticked by the organizer the pill reads "Paid".
- SC-34 [BILL-004 AC-3]: With no bill entered the panel adds "The bill is not entered yet, so this is worked out from the drinks."
- SC-35 [BILL-004 AC-4]: The organizer's own name shows "You paid the bill, so there is nothing to transfer." and "Paid".
- SC-36 [BILL-004 AC-5]: "Your drinks" lists each drink with price × cups; it is hidden when the guest ordered nothing.
- SC-37 [BILL-004 AC-6, AC-8]: Choosing a name without its edit token shows no amount and the API returns none (403); requesting another person's share returns 403.
- SC-38 [BILL-004 AC-7, AC-9]: An unknown device shows "Who are you?" with "Choose your name"; `/join/nope/pay` shows "This invite link does not work".

**QR transfer (BILL-005)**

- SC-39 [BILL-005 AC-1]: With a saved bank account, Khanh's page shows "Transfer from Khanh", the amount and a QR whose server-built payload holds bank, number, 213000 and the meetup title, with "Open your banking app and scan. The amount and the note are filled in."
- SC-40 [BILL-005 AC-2, AC-8]: With no bank account an unpaid person with an amount sees the blurred placeholder, the missing text and "Add a bank account" to `/account`; no payload is made.
- SC-41 [BILL-005 AC-3]: On the organizer's page pressing another row switches the card to that person.
- SC-42 [BILL-005 AC-4, AC-5, AC-7]: Payer, already-paid or 0 share shows "Nothing to transfer for {name}." with no code and no bank wording.
- SC-43 [BILL-005 AC-6, AC-9]: The guest's page text never contains the account number and the API answer has a payload string but no bank, account or holder field; no token gives 403 and no payload.
- SC-44 [BILL-005 AC-10]: At 390 px the QR is 176 px square, centred, with no horizontal scroll.

## Dependencies

- Depends on `auth` (organizer session, saved bank account), `meetups` (people, edit tokens, status, lock of time and venue), `orders` (order lines and lock), `data` (stored meetup records).
- No external account or key: VietQR is built from the saved bank details with no key.
