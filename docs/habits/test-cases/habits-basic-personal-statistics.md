# Test cases — Habits: basic personal statistics

Module: `habits` · Story: `docs/habits/stories/habits-basic-personal-statistics.md` · Requirements: HAB-001 … HAB-006
Contract: `docs/architecture/services.md` §3.8 `GET /v1/habits` (the endpoint this story builds; its shape and error table are already in the contract).
Risk level: **high** — the page shows one person's money owed and paid, and the endpoint must never return another person's data. Every permission and privacy rule has a case.

Covers all 35 story criteria (SC-1 … SC-35) plus the contract's rules for `GET /v1/habits`.

## Fixtures

Each case names the fixture it uses. The tester creates a fixture with `set_db_state` (or the meetup, answer, order, billing and admin endpoints) before the case, and restores the database after it. Names are the account names; every meetup has a title, a final slot, a venue and a saved bill unless stated.

- **F0 — empty**: one organizer account "Lan" (signed in). No meetups, answers or orders.
- **F1 — five settled**: F0 plus five settled meetups "Fri-1" … "Fri-5" that Lan is on. Lan is the payer of two of them; Mai is the payer of the other three. Every share is ticked. No debts.
- **F2 — debts**: F0 plus organizers "Mai" and "Khanh". Settled-or-locked meetup "Friday drinks" (`2026-12-25T19:00:00+07:00`, venue Hem 24) paid by Mai, bill saved, Lan's share 40.000 ₫ unticked; a second meetup "Saturday coffee" paid by Mai, Lan's share 35.000 ₫ unticked. Khanh is on "Friday drinks" with a share 35.000 ₫ unticked and Lan paid nothing there. Lan is the payer of "Lunch check" (bill saved, Khanh's share 55.000 ₫ unticked, status settled).
- **F3 — two organizers**: F1 for Lan, plus organizer "Mai" with one settled meetup of her own that Lan is not on.

Prices: `40.000 ₫` is written with a dot group separator and the ₫ sign, as the design formats VND.

## Acceptance criteria covered

HAB-001: SC-1 … SC-6 · HAB-002: SC-7 … SC-11 · HAB-003: SC-12 … SC-17 · HAB-004: SC-18 … SC-22 · HAB-005: SC-23 … SC-28 · HAB-006: SC-29 … SC-34 · NFR Security: SC-35

---

## HAB-001 — The Habits page and who it is about

**Scenario**: The Habits page shows its header, the label and the signed-in name in the selector
**Given**: F0; Lan is signed in in the browser
**When**: The visitor opens `/habits`
**Then**: The page shows the eyebrow `Habits`, an `h1` reading `Your pattern`, the lede `When you are free, what you drink, where you go and who owes whom, read from your meetup history.`, the label `Showing`, and the selector `#habits-person` shows `Lan`.
Traces: SC-1 (HAB-001 AC-1)
Check: render_url

**Scenario**: The selector offers only the signed-in person
**Given**: F3; Lan is signed in; Mai is an organizer with her own meetup
**When**: The visitor opens the selector `#habits-person`
**Then**: The options list is exactly `Lan`. `Mai` and every other name are not offered.
Traces: SC-2 (HAB-001 AC-2)
Check: interact_page

**Scenario**: A request for another person's statistics is refused
**Given**: F1; Lan's session cookie is held by the tester
**When**: `GET /v1/habits?person=Khanh` is sent with Lan's session
**Then**: `403` with `error.code` `PERMISSION_DENIED`; the body contains no `figures`, `free_grid`, `history` or any other statistic.
Traces: SC-3 (HAB-001 AC-3), contract (GET /v1/habits, 403)
Check: fetch_url

**Scenario**: A signed-out visitor opening `/habits` is sent to sign-in
**Given**: F0; no session cookie in the browser
**When**: The visitor opens `/habits`
**Then**: The browser ends on the path `/sign-in?next=/habits`. The Habits heading `Your pattern` is not shown.
Traces: SC-4 (HAB-001 AC-4)
Check: interact_page

**Scenario**: The statistics endpoint answers 401 without a session
**Given**: F0; no session cookie is sent
**When**: `GET /v1/habits` is sent with no session
**Then**: `401` with `error.code` `UNAUTHENTICATED`; the body contains no statistic.
Traces: SC-4 (HAB-001 AC-4), contract (GET /v1/habits, 401)
Check: fetch_url

**Scenario**: A meetup listing "lan " counts as Lan's
**Given**: F0; one settled meetup "Trailing" whose people list holds the name `lan ` (lower case, trailing space); Lan is signed in
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; `figures.meetups` is `1`; `history` holds one row whose `meetup` is the id of "Trailing".
Traces: SC-5 (HAB-001 AC-5)
Check: fetch_url

**Scenario**: Two organizers each see only their own figures
**Given**: F3; Lan and Mai are both signed in on two browsers, each with their own history
**When**: Lan's session sends `GET /v1/habits`, then Mai's session sends `GET /v1/habits`
**Then**: Lan's answer has `figures.meetups` `5` and no row whose `meetup` is Mai's meetup id. Mai's answer has `figures.meetups` `1` and no row whose `meetup` is one of Lan's five meetup ids.
Traces: SC-6 (HAB-001 AC-6)
Check: fetch_url

---

## HAB-002 — Four figures

**Scenario**: The meetup and paid cards show the counts of settled meetups
**Given**: F1 (Lan is on five settled meetups, pays two)
**When**: The visitor opens `/habits` as Lan
**Then**: The card labelled `Meetups` shows `5`, and the card labelled `Times you paid` shows `2`. Both are whole numbers without a unit.
Traces: SC-7 (HAB-002 AC-1)
Check: render_url

**Scenario**: "You owe" adds the two debts
**Given**: F2 (Lan's shares 40.000 ₫ on "Friday drinks" and 35.000 ₫ on "Saturday coffee", both unticked)
**When**: The visitor opens `/habits` as Lan
**Then**: The card labelled `You owe` shows `75.000 ₫`.
Traces: SC-8 (HAB-002 AC-2)
Check: render_url

**Scenario**: "Owed to you" shows what others still owe Lan
**Given**: F2 (Lan paid "Lunch check"; Khanh's share 55.000 ₫ is unticked)
**When**: The visitor opens `/habits` as Lan
**Then**: The card labelled `Owed to you` shows `55.000 ₫`.
Traces: SC-9 (HAB-002 AC-3)
Check: render_url

**Scenario**: No history shows zeros in all four cards
**Given**: F0
**When**: The visitor opens `/habits` as Lan
**Then**: The cards read, in order, `0`, `0`, `0 ₫`, `0 ₫` under the labels `Meetups`, `Times you paid`, `You owe`, `Owed to you`.
Traces: SC-10 (HAB-002 AC-4)
Check: render_url

**Scenario**: A meetup still collecting answers is not counted as a meetup
**Given**: F0; Lan is on one meetup "Collecting" whose status is still collecting answers (no settled meetup)
**When**: The visitor opens `/habits` as Lan
**Then**: The card `Meetups` shows `0`. The text `Collecting` does not appear in the history section.
Traces: SC-11 (HAB-002 AC-5)
Check: render_url

---

## HAB-003 — When you are usually free

**Scenario**: The darkest free-time cell is Saturday afternoon and Sunday morning is lighter
**Given**: F0 plus three answers of Lan's (on three meetups) each ticking `2026-12-26T15:00:00+07:00` (Saturday 15:00), and one answer ticking `2026-12-27T10:00:00+07:00` (Sunday 10:00); no other ticks
**When**: The visitor opens `/habits` as Lan
**Then**: The cell whose accessible name holds `Saturday` and `Afternoon` has the highest fill of all cells; the cell with `Sunday` and `Morning` has a fill lower than it and higher than the empty cells; every other cell has no fill and shows the dot.
Traces: SC-12 (HAB-003 AC-1)
Check: measure_styles (background colour of each cell; the cell is named by its accessible label)

**Scenario**: The free-time counts for Saturday and Sunday are read from the API
**Given**: The same answers as the previous case
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; `free_grid` holds 21 entries; the entry `day` 5, `part` `AFTERNOON` has `count` 3; the entry `day` 6, `part` `MORNING` has `count` 1; every other entry has `count` 0.
Traces: SC-12 (HAB-003 AC-1), contract (GET /v1/habits free_grid)
Check: fetch_url

**Scenario**: 11:59 counts as Morning and 12:00 as Afternoon
**Given**: F0 plus one answer of Lan's ticking `2026-12-26T11:59:00+07:00` and one ticking `2026-12-26T12:00:00+07:00`
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; `free_grid` entry `day` 5, `part` `MORNING` has `count` 1; entry `day` 5, `part` `AFTERNOON` has `count` 1.
Traces: SC-13 (HAB-003 AC-2)
Check: fetch_url

**Scenario**: 17:00 counts as Evening
**Given**: F0 plus one answer of Lan's ticking `2026-12-26T17:00:00+07:00`
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; `free_grid` entry `day` 5, `part` `EVENING` has `count` 1 and entry `day` 5, `part` `AFTERNOON` has `count` 0.
Traces: SC-14 (HAB-003 AC-3)
Check: fetch_url

**Scenario**: 23:30 on 26 December is Saturday evening even when the browser clock is UTC
**Given**: F0 plus one answer of Lan's ticking `2026-12-26T23:30:00+07:00`; the browser makes the request with its clock and time zone set to UTC (the tester cannot set the device zone, so the server's Vietnam-clock computation is what is read)
**When**: `GET /v1/habits` is sent with Lan's session from that browser
**Then**: `200`; `free_grid` entry `day` 5, `part` `EVENING` has `count` 1; entry `day` 6, `part` `EVENING` has `count` 0.
Traces: SC-15 (HAB-003 AC-4)
Check: fetch_url

**Scenario**: A settled meetup locked on Friday 19:00 adds one count to Friday evening
**Given**: F0 plus one settled meetup of Lan's locked at `2026-12-25T19:00:00+07:00` and no answers
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; `free_grid` entry `day` 4, `part` `EVENING` has `count` 1; every other entry has `count` 0.
Traces: SC-16 (HAB-003 AC-5)
Check: fetch_url

**Scenario**: With no answers and no meetups all 21 cells are empty with a dot
**Given**: F0
**When**: The visitor opens `/habits` as Lan
**Then**: The grid labelled `When you are usually free` shows 21 cells (Mon to Sun by Morning, Afternoon, Evening); every cell has no fill colour (the wash tone of the design's empty cell) and shows the dot.
Traces: SC-17 (HAB-003 AC-6)
Check: measure_styles (the grid labelled `When you are usually free` and its cells)

---

## HAB-004 — What you order most and where you go

**Scenario**: The top drinks are five bars ranked by cups, ties by name, unit "cups"
**Given**: F0 plus Lan's orders: Coffee 4 cups, Tea 2, Soda 2, Juice 1, Milk 1, Smoothie 1, Water 1
**When**: The visitor opens `/habits` as Lan
**Then**: The panel `What you order most` shows exactly five bars in this order: `Coffee` 4, `Soda` 2, `Tea` 2, `Juice` 1, `Milk` 1, each with the unit `cups`. `Smoothie` and `Water` are not shown.
Traces: SC-18 (HAB-004 AC-1)
Check: render_url

**Scenario**: The same drink in different sizes adds up under one name
**Given**: F0 plus Lan's orders: Coffee size M quantity 2 and Coffee size L quantity 2
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; `top_drinks` holds one entry `{"name": "Coffee", "cups": 4}`; no second entry named Coffee appears.
Traces: SC-19 (HAB-004 AC-2), contract (GET /v1/habits top_drinks)
Check: fetch_url

**Scenario**: Hem 24 three visits ranks above Cafe A one visit
**Given**: F0 plus three settled meetups of Lan's at venue Hem 24 and one settled meetup at venue Cafe A
**When**: The visitor opens `/habits` as Lan
**Then**: The panel `Where you go` shows `Hem 24` with `3` `visits` above `Cafe A` with `1` `visits`.
Traces: SC-20 (HAB-004 AC-3)
Check: render_url

**Scenario**: With no orders the drinks panel reads "No orders yet."
**Given**: F1 (Lan has settled meetups but no orders)
**When**: The visitor opens `/habits` as Lan
**Then**: The panel `What you order most` shows the sentence `No orders yet.` and no bar.
Traces: SC-21 (HAB-004 AC-4)
Check: render_url

**Scenario**: With no settled meetups the venues panel reads "No venues yet."
**Given**: F0 plus one meetup of Lan's still collecting answers (not settled)
**When**: The visitor opens `/habits` as Lan
**Then**: The panel `Where you go` shows the sentence `No venues yet.` and no bar.
Traces: SC-22 (HAB-004 AC-5)
Check: render_url

---

## HAB-005 — Who owes whom

**Scenario**: "You owe" lists the payer, the meetup title and the share
**Given**: F2
**When**: The visitor opens `/habits` as Lan
**Then**: The list `You owe` has a row reading `Mai · Friday drinks` with the amount `40.000 ₫`.
Traces: SC-23 (HAB-005 AC-1)
Check: render_url

**Scenario**: "Owed to you" lists the person who has not paid and the share
**Given**: F2 with Lan as payer of "Friday drinks" and Khanh's share 35.000 ₫ unticked (Lan paid the bill)
**When**: The visitor opens `/habits` as Lan
**Then**: The list `Owed to you` has a row reading `Khanh · Friday drinks` with the amount `35.000 ₫`.
Traces: SC-24 (HAB-005 AC-2)
Check: render_url

**Scenario**: A debt disappears from the list once the organizer ticks it as paid
**Given**: F2 with Lan as payer of "Friday drinks"; Lan's page shows the row `Khanh · Friday drinks` `35.000 ₫` under `Owed to you`
**When**: Lan ticks Khanh as paid on "Friday drinks" through the billing page, then the visitor reloads `/habits`
**Then**: After the reload the list `Owed to you` no longer holds a row for Khanh.
Traces: SC-25 (HAB-005 AC-3)
Check: interact_page

**Scenario**: With no debts both lists show a dash
**Given**: F1
**When**: The visitor opens `/habits` as Lan
**Then**: The list `You owe` shows `—` and the list `Owed to you` shows `—`.
Traces: SC-26 (HAB-005 AC-4)
Check: render_url

**Scenario**: A meetup with no bill saved adds no row
**Given**: F2 plus a meetup "No bill yet" that Lan is on, status orders-locked, with no bill saved (bill 0), and Lan's share not set
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; no entry of `you_owe` or `owed_to_you` has `title` `No bill yet`.
Traces: SC-27 (HAB-005 AC-5)
Check: fetch_url

**Scenario**: The payer never owes their own share, and only saved-bill meetups count
**Given**: F2 plus a meetup "Locked bill" in status orders-locked, with a saved bill, paid by Lan, with Khanh's share unticked
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; no entry of `you_owe` has `payer` `Lan`; `owed_to_you` contains an entry `{"title": "Locked bill", "person": "Khanh"}` with its amount; `figures.owed_to_you` equals the sum of `owed_to_you` amounts.
Traces: SC-28 (HAB-005 AC-6), contract (GET /v1/habits you_owe/owed_to_you)
Check: fetch_url

---

## HAB-006 — Meetup history on the Habits page

**Scenario**: The history section shows a two-row table newest first
**Given**: F0 plus two settled meetups of Lan's: "Older" locked `2026-12-19T19:00:00+07:00` and "Newer" locked `2026-12-26T15:00:00+07:00`
**When**: The visitor opens `/habits` as Lan
**Then**: The section with the eyebrow `Meetup history` and the title `Every meetup you were at` shows a table with two body rows; the first row is `Newer`, the second is `Older`.
Traces: SC-29 (HAB-006 AC-1)
Check: render_url

**Scenario**: A history row shows date, meetup, venue, people, bill and status
**Given**: F0 plus one settled meetup "Friday drinks" at venue Hem 24, four people, bill 850.000 ₫, every share ticked
**When**: The visitor opens `/habits` as Lan
**Then**: The table header reads, in order, `Date`, `Meetup`, `Venue`, `People`, `Bill`, `Status`; the row reads a date, `Friday drinks`, `Hem 24`, `4`, `850.000 ₫`, `All paid`.
Traces: SC-30 (HAB-006 AC-2)
Check: render_url

**Scenario**: With no settled meetup the history section is absent
**Given**: F0 plus one meetup "Collecting" that is not settled
**When**: The visitor opens `/habits` as Lan
**Then**: The text `Every meetup you were at` and the eyebrow `Meetup history` do not appear on the page; the API's `history` is an empty list.
Traces: SC-31 (HAB-006 AC-3)
Check: render_url

**Scenario**: A locked time late on 26 December in Vietnam shows the 26th
**Given**: F0 plus one settled meetup "Late" locked at `2026-12-26T23:30:00+07:00`; the browser's clock and time zone are UTC
**When**: The visitor opens `/habits` as Lan
**Then**: The history row for `Late` shows the date `26 Dec 2026` (the medium date format of the design) and no `27 Dec` appears.
Traces: SC-32 (HAB-006 AC-4)
Check: render_url

**Scenario**: A settled row with every non-payer share ticked reads "All paid"
**Given**: F1
**When**: The visitor opens `/habits` as Lan
**Then**: Every history row's status cell reads `All paid`.
Traces: SC-33 (HAB-006 AC-5)
Check: render_url

**Scenario**: A settled row with one share unticked reads "1 still owes"
**Given**: F0 plus one meetup "Admin settled" of Lan's with two non-payers; the admin sets its status to settled in the management list while one non-payer share stays unticked
**When**: The visitor opens `/habits` as Lan
**Then**: The history row for `Admin settled` reads `1 still owes` in its status cell.
Traces: SC-34 (HAB-006 AC-6)
Check: render_url

---

## NFR — Security: no other person's data in the answer

**Scenario**: The API answer carries no other person's dietary text, bank details or shares
**Given**: F2 plus Khanh's dietary note `peanut-allergy-HAB` on his answer to "Friday drinks", Khanh's bank account number `0123456789` saved on his account, and a meetup "Private" that Lan is not on with Mai's share `77.000` unticked
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200`; the body does not contain the text `peanut-allergy-HAB`, the number `0123456789`, the text `Private`, or the amount `77000`. The only amount for Khanh is his share on "Friday drinks" and "Lunch check" in `owed_to_you`.
Traces: SC-35 (NFR Security), contract (GET /v1/habits)
Check: fetch_url

**Scenario**: The Habits page never shows another person's dietary text or bank details
**Given**: The same fixture as the previous case; Lan is signed in
**When**: The visitor opens `/habits` as Lan
**Then**: The page's visible text does not contain `peanut-allergy-HAB`, `0123456789` or `Private`.
Traces: SC-35 (NFR Security)
Check: render_url

## Contract — `GET /v1/habits`

**Scenario**: A signed-in organizer gets the full answer shape
**Given**: F2; Lan is signed in
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `200` with JSON keys `person` (`Lan`), `figures` (`meetups`, `times_paid`, `you_owe`, `owed_to_you`), `free_grid` (21 entries, each with `day` 0–6, `part` one of `MORNING`, `AFTERNOON`, `EVENING`, and `count`), `top_drinks` (at most 5 entries, each `name` and `cups`), `top_venues` (at most 10 entries, each `venue`, `name`, `visits`), `you_owe` and `owed_to_you` (each entry with `meetup`, `title`, `amount` and `payer` or `person`), and `history` (each entry with `meetup`, `date`, `title`, `venue`, `venue_name`, `people_count`, `bill_total`, `still_owe_count`). `figures.you_owe` is `75000`.
Traces: contract (GET /v1/habits success shape)
Check: fetch_url

**Scenario**: Omitting `person` returns the caller's own statistics
**Given**: F1; Lan is signed in
**When**: `GET /v1/habits` is sent with Lan's session and no `person` parameter
**Then**: `200`; `person` is `Lan`; `figures.meetups` is `5`.
Traces: contract (GET /v1/habits, person omitted = caller), SC-7 (HAB-002 AC-1)
Check: fetch_url

**Scenario**: A `person` value that matches the caller by name key is accepted
**Given**: F1; Lan is signed in
**When**: `GET /v1/habits?person=%20LAN%20` (upper case with surrounding spaces) is sent with Lan's session
**Then**: `200`; `person` is `Lan`; `figures.meetups` is `5`, the same as without the parameter.
Traces: contract (GET /v1/habits, person matched by name key), SC-5 (HAB-001 AC-5)
Check: fetch_url

**Scenario**: An undefined query parameter is rejected
**Given**: F1; Lan is signed in
**When**: `GET /v1/habits?sort=asc` is sent with Lan's session
**Then**: `422` with `error.code` `VALIDATION_FAILED` and a `details` entry with `code` `UNKNOWN_PARAMETER` and `field` `sort`; no statistic is returned.
Traces: contract (GET /v1/habits 422, undefined query parameter; §2.5)
Check: fetch_url

**Scenario**: A `person` longer than 60 characters is rejected
**Given**: F1; Lan is signed in
**When**: `GET /v1/habits?person=` followed by 61 `a` characters is sent with Lan's session
**Then**: `422` with `error.code` `VALIDATION_FAILED` and a `details` entry with `field` `person` and `code` `TOO_LONG`.
Traces: contract (GET /v1/habits 422, person over 60 chars)
Check: fetch_url

**Scenario**: A `person` of exactly 60 characters that is not the caller is refused, not rejected as too long
**Given**: F1; Lan is signed in
**When**: `GET /v1/habits?person=` followed by 60 `b` characters is sent with Lan's session
**Then**: `403` with `error.code` `PERMISSION_DENIED`; no statistic is returned.
Traces: contract (GET /v1/habits 403 at the 60-character boundary), SC-3 (HAB-001 AC-3)
Check: fetch_url

**Scenario**: A guest's edit token does not open the organizer statistics
**Given**: F1; no session cookie; the tester holds a valid guest edit token `X-Edit-Token` for a guest on one of Lan's meetups
**When**: `GET /v1/habits` is sent with that `X-Edit-Token` header and no session
**Then**: `403` with `error.code` `PERMISSION_DENIED` (a guest token on an organizer route); no statistic is returned.
Traces: contract (GET /v1/habits; §2.2 guest token on an organizer route → 403), SC-4 (HAB-001 AC-4)
Check: fetch_url

**Scenario**: A refused database connection answers 503 UNAVAILABLE
**Given**: F1; Lan is signed in; the tester uses `set_db_available` to take the database away while the backend keeps running
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `503` with `error.code` `UNAVAILABLE`; the body contains no statistic and no database name or host. After the database is restored the same request answers `200`.
Traces: contract (GET /v1/habits; §2.3 universal 503)
Check: fetch_url

**Scenario**: A failed query answers 500 INTERNAL without internal detail
**Given**: F1; Lan is signed in; the tester renames the table `meetup_people` with `set_db_state` so the statistics query fails; the table is renamed back after the case
**When**: `GET /v1/habits` is sent with Lan's session
**Then**: `500` with `error.code` `INTERNAL` and a `request_id`; the body's `message` contains no SQL, no table name and no host name.
Traces: contract (GET /v1/habits; §2.3 universal 500, the backend rule for a failed query)
Check: fetch_url

---

## Not checked here

- **Response time (NFR Performance: p95 800 ms for 200 meetups on 10,000):** needs a seeded database of 10,000 meetups and a load instrument; none is available to Test in this pipeline.
- **Layout at 320 px and the history table scrolling inside its panel (story UI scope):** not an acceptance criterion of this story; it is walked by `test_design_ui` at the design step, not by these cases.
- **Admin session calling `GET /v1/habits`:** the contract's precedence rule (§2.2) lets an admin call organizer endpoints, but an admin has no name to look up, so the answer for an admin is undefined. Open question for TL; no case is written until it is answered.
- **Same-name people merging (SRS open question 3):** accepted for the first release; no case expects a split.

## Ambiguities found

- The contract does not say which check runs first when `person` is both over 60 characters and another person's name. The two cases above use a value that is over 60 characters (422) and a value of exactly 60 characters (403), which avoids the overlap.
- SRS HAB-004 says "ties by drink name" and the contract says "ties by name"; the cases use the drink names' alphabetical order, which is the same rule.

## Coverage check

| Criteria | Cases |
|---|---|
| SC-1 … SC-6 (HAB-001) | 1 page, 2 selector, 3 API 403, 4 page redirect, 5 API 401, 6 "lan " matching, 7 two organizers |
| SC-7 … SC-11 (HAB-002) | 8 meetups and paid, 9 you owe, 10 owed to you, 11 zeros, 12 collecting not counted |
| SC-12 … SC-17 (HAB-003) | 13 darkest cell, 14 API counts, 15 11:59/12:00, 16 17:00, 17 23:30 UTC device, 18 Friday 19:00, 19 empty grid |
| SC-18 … SC-22 (HAB-004) | 20 five bars, 21 sizes add, 22 venues, 23 no orders, 24 no venues |
| SC-23 … SC-28 (HAB-005) | 25 you owe row, 26 owed to you row, 27 debt cleared after tick, 28 dashes, 29 no bill, 30 payer and saved-bill rule |
| SC-29 … SC-34 (HAB-006) | 31 two rows newest first, 32 columns, 33 section absent, 34 late 26 Dec, 35 All paid, 36 1 still owes |
| SC-35 (NFR Security) | 37 API answer, 38 page text |
| Contract | success shape, person omitted, person by name key, undefined parameter 422, 61-character 422, 60-character 403, guest token 403, 503 refused database, 500 failed query |

Criteria with no case: none. Roles covered: organizer (allowed), organizer asking for another person (denied), signed-out visitor (denied), guest with a token but no account (denied). Negative, boundary and recovery cases are included for the 60- and 61-character limit, the refused database and the failed query.
