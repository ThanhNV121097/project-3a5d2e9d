# Story — Habits: basic personal statistics

Module: `habits` · Requirements: HAB-001 … HAB-006 (HAB-007 is a separate later story)

## User story

As a signed-in organizer, I want one page showing my own meetup pattern (free hours, drinks, venues, who owes whom, history), so that I can see how I meet and settle debts.

## In scope

- `/habits` page (signed-in only): header, "Showing" selector, four figures, heat grid, "What you order most", "Where you go", "Who owes whom", history table.
- A read-only backend endpoint `GET /v1/habits?person=<name>` (Go package `internal/habits`, `Register(mux, deps)`) that computes statistics for the signed-in account only.
- Matching by account name, ignoring case and surrounding spaces.
- All empty states. Times on Asia/Ho_Chi_Minh, money in VND (`75.000 ₫`).
- Frontend client `src/lib/habits-basic-personal-statistics.ts`, mock replaced by the API; one route line in `App.tsx`.

## Out of scope

- Suggested time and venue (HAB-007): its own later story; no panel is drawn.
- `/meetups` history list (MTG-003, `meetups` module).
- Other people's, group-wide or admin figures; guests without an account have no Habits page.
- Creating or changing meetups, bills, paid ticks (read-only; ticking is `billing`).
- Merging same-named people: accepted (SRS open question 3).

## UI scope

Screen `/habits` from the approved design (Habits, HeatGrid, BarList, HistoryTable). States: data; empty (zero cards, empty grid, "No orders yet.", "No venues yet.", "—" lists, no history section); signed-out redirect. Responsive from 320 px; history table scrolls inside its panel; grid has text labels and counts as text.

## Assumptions

- A settled meetup is one with status settled; debts come from meetups with a saved bill (>0) whose orders are locked or settled (SRS Q4).
- The server returns only the signed-in person's rows; no other person's dietary text, bank data or shares.

## Acceptance criteria

- SC-1 [HAB-001 AC-1]: Signed in as "Lan", `/habits` shows eyebrow "Habits", `h1` "Your pattern", the lede, the label "Showing" and a selector showing "Lan".
- SC-2 [HAB-001 AC-2]: Opening the selector offers only "Lan".
- SC-3 [HAB-001 AC-3]: A request for statistics of another name ("Khanh") by Lan's session returns 403.
- SC-4 [HAB-001 AC-4]: A signed-out visitor opening `/habits` lands on `/sign-in?next=/habits`; the API answers 401 without a session.
- SC-5 [HAB-001 AC-5]: A meetup whose people list holds "lan " counts as Lan's.
- SC-6 [HAB-001 AC-6]: Two organizers with different histories each see only their own figures.
- SC-7 [HAB-002 AC-1]: With 5 settled meetups, 2 paid by Lan, the cards "Meetups" 5 and "Times you paid" 2 show.
- SC-8 [HAB-002 AC-2]: Owing 40.000 ₫ and 35.000 ₫ on two meetups, "You owe" shows `75.000 ₫`.
- SC-9 [HAB-002 AC-3]: Others owing Lan 55.000 ₫ makes "Owed to you" show `55.000 ₫`.
- SC-10 [HAB-002 AC-4]: With no history the cards show 0, 0, `0 ₫`, `0 ₫`.
- SC-11 [HAB-002 AC-5]: A meetup still collecting answers is not counted in "Meetups".
- SC-12 [HAB-003 AC-1]: Saturday 15:00 ticked three times and Sunday 10:00 once: Saturday-Afternoon is the darkest cell, Sunday-Morning lighter, others empty.
- SC-13 [HAB-003 AC-2]: `11:59+07:00` counts as Morning and `12:00` as Afternoon.
- SC-14 [HAB-003 AC-3]: `17:00` counts as Evening.
- SC-15 [HAB-003 AC-4]: `2026-12-26T23:30:00+07:00` on a UTC device counts as Saturday-Evening.
- SC-16 [HAB-003 AC-5]: A settled meetup locked Friday 19:00 adds one count to Friday-Evening.
- SC-17 [HAB-003 AC-6]: With no answers and no meetups all 21 cells are empty with a dot.
- SC-18 [HAB-004 AC-1]: Orders of 4 coffee, 2 tea, 2 soda and 1 each of 4 others show five bars: coffee 4, soda 2, tea 2 (ties by name), then two singles; the sixth is hidden; unit "cups".
- SC-19 [HAB-004 AC-2]: The same drink in different sizes adds up under one name.
- SC-20 [HAB-004 AC-3]: Hem 24 three visits above Cafe A one visit, unit "visits".
- SC-21 [HAB-004 AC-4]: With no orders the panel reads "No orders yet."
- SC-22 [HAB-004 AC-5]: With no settled meetups the panel reads "No venues yet."
- SC-23 [HAB-005 AC-1]: Lan owing payer Mai 40.000 ₫ on "Friday drinks" lists "Mai · Friday drinks" `40.000 ₫` under "You owe".
- SC-24 [HAB-005 AC-2]: Lan paid and Khanh has not paid 35.000 ₫: "Owed to you" lists "Khanh · Friday drinks" `35.000 ₫`.
- SC-25 [HAB-005 AC-3]: After the organizer ticks Khanh paid, a reload no longer lists his row.
- SC-26 [HAB-005 AC-4]: With no debts both lists show "—".
- SC-27 [HAB-005 AC-5]: A meetup with no bill saved (bill 0) adds no row.
- SC-28 [HAB-005 AC-6]: The payer never appears as owing; debts are read from meetups with a saved bill whose orders are locked or settled.
- SC-29 [HAB-006 AC-1]: With 2 settled meetups the "Meetup history" section, title "Every meetup you were at", shows a 2-row table, newest first.
- SC-30 [HAB-006 AC-2]: A row shows Date, Meetup, Venue, People, Bill in VND and Status.
- SC-31 [HAB-006 AC-3]: With no settled meetup the history section is absent.
- SC-32 [HAB-006 AC-4]: A locked time `2026-12-26T23:30:00+07:00` on a UTC device shows 26 December.
- SC-33 [HAB-006 AC-5]: A settled meetup with every non-payer share ticked shows "All paid".
- SC-34 [HAB-006 AC-6]: A settled row set by the admin with 1 share unticked shows "1 still owes".
- SC-35 [NFR Security]: The response never includes another person's dietary text, bank details or shares of people outside the person's own meetups.

## Dependencies

- Must land first: `auth` (session and name), `data` (venues, menu items, meetups tables), `meetups`, `orders`, `billing` (saved shares, paid ticks).
- No external account or key is needed.
