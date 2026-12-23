# SRS — Habits (personal statistics and suggestions)

Module: `habits`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers two functions: "Habits: basic personal statistics" (MVP) and "Suggest time and venue for the next meetup" (P3, "để sau": offered after the basic statistics).

## 1. Purpose

Chốt keeps the history of every meetup, so each signed-in person can see their own pattern: the hours they are free, the drinks they order, the venues they go to, who usually pays and who still owes them or whom they owe, in VND. Later, an organizer gets a suggested time and venue for the next meetup based on the group's past. Without it the history is stored and never used, and every meetup starts from zero.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Signed-in account (`auth`) | Open `/habits`; read only their own statistics; read the suggestion (HAB-007) |
| Visitor / guest | Not signed in | Nothing: `/habits` sends them to sign-in. Guests who joined by link have no account and no Habits page |

## 3. Scope

**In scope**

- Habits: basic personal statistics
- Suggest time and venue for the next meetup

**Out of scope**

- Meetup history list on `/meetups` — `meetups` module (MTG-003); the Habits page shows its own history table of the same shape.
- Creating or changing any meetup from a suggestion — deliberately not built: suggestions are read-only.
- Statistics about other people, the whole group or all organizers — deliberately not built; the overall figures for the owner are in `admin`.
- Guests without an account seeing their own habits — deliberately not built: the brief gives accounts to organizers only (open question 1).

## 4. Functional requirements

### 4.1 Habits: basic personal statistics

**Requirement HAB-001 — The Habits page and who it is about**

*As an* organizer, *I want to* open one page about my own pattern, *so that* I can see how I meet.

Behaviour:

1. `/habits` (signed-in only) shows the eyebrow "Habits", the title "Your pattern" (`h1`), the lede "When you are free, what you drink, where you go and who owes whom, read from your meetup history." and the label "Showing" with a selector holding the signed-in person's name.
2. A person's statistics are those of the meetups whose people list holds their account name (compared ignoring case and surrounding spaces) and the responses and orders made under that name.
3. The selector offers only the signed-in person; the server computes and returns only the signed-in account's statistics and answers 403 to a request for anyone else's.
4. A signed-out visitor is sent to `/sign-in?next=/habits`.
5. Times are Vietnam time and money is VND.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A signed-in organizer "Lan" | `/habits` loads | The eyebrow, `h1`, lede, "Showing" and a selector with "Lan" show |
| AC-2 | The selector | It is opened | Only "Lan" is offered |
| AC-3 | Lan's account | The statistics are requested for "Khanh" | 403 |
| AC-4 | A signed-out visitor | `/habits` is opened | They land on `/sign-in?next=/habits` |
| AC-5 | A meetup on which "lan " is a person | Lan's statistics are computed | It counts as Lan's |
| AC-6 | Two organizers with different histories | Each opens `/habits` | Each sees only their own figures |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed out | Sent to `/sign-in?next=/habits` |
| Not permitted | Asking for another person | 403 |
| Empty | No history | Each part shows its empty state (HAB-003 to HAB-006) |

**Data touched** — reads the signed-in account's name, and the meetups, responses and orders that carry it.

**Requirement HAB-002 — Four figures**

*As an* organizer, *I want to* see the headline numbers, *so that* I get my pattern at a glance.

Behaviour:

1. Four cards: "Meetups" (the meetups of the person that are settled), "Times you paid" (those settled meetups whose payer is the person), "You owe" (the VND the person still owes, HAB-005) and "Owed to you" (the VND others still owe the person).
2. Counts are whole numbers; money in VND.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Lan is on 5 settled meetups and paid 2 | The page loads | "Meetups" 5 and "Times you paid" 2 |
| AC-2 | Lan owes 40.000 ₫ and 35.000 ₫ on two meetups | The page loads | "You owe" shows `75.000 ₫` |
| AC-3 | Others owe Lan 55.000 ₫ | The page loads | "Owed to you" shows `55.000 ₫` |
| AC-4 | No history | The page loads | The four cards show 0, 0, `0 ₫`, `0 ₫` |
| AC-5 | A meetup collecting answers that Lan is on | The page loads | It is not counted in "Meetups" |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No history | Zeros as above |

**Data touched** — reads the person's meetups (status, payer, people, paid, shares).

**Requirement HAB-003 — When you are usually free**

*As an* organizer, *I want to* see the hours I am free most often, *so that* I propose better times.

Behaviour:

1. A panel "When you are usually free" with the lede "Darker means more often." shows a grid of seven days (Mon to Sun) by three parts of the day (Morning before 12:00, Afternoon 12:00–16:59, Evening from 17:00, Vietnam time).
2. A cell's count is the number of times the person ticked a free time that falls in it in their survey answers, plus one for each settled meetup of theirs whose locked time falls in it. The darker the cell, the higher its count relative to the highest cell (15% to 70% fill); a cell with no count is empty with a dot.
3. A person with no answers and no meetups sees an all-empty grid.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Lan ticked Saturday 15:00 three times and Sunday 10:00 once | The grid renders | Saturday-Afternoon is the darkest cell, Sunday-Morning is lighter, others are empty |
| AC-2 | A free time `2026-12-26T11:59:00+07:00` and one at `12:00` | They are counted | The first goes to Morning, the second to Afternoon |
| AC-3 | A time `17:00` | It is counted | Evening |
| AC-4 | A free time `2026-12-26T23:30:00+07:00` read on a device set to UTC | It is counted | Saturday-Evening, not Sunday |
| AC-5 | A settled meetup locked on Friday 19:00 | It is counted | One count in Friday-Evening |
| AC-6 | No answers, no meetups | The grid renders | All 21 cells are empty with a dot |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No data | All cells empty (the design's empty cell) |

**Data touched** — reads the person's survey answers (free_slots) and settled meetups' locked times.

**Requirement HAB-004 — What you order most and where you go**

*As an* organizer, *I want to* see my top drinks and venues, *so that* I know my own habits.

Behaviour:

1. A panel "What you order most" lists up to five drinks as bars ranked by cups ordered by the person, with the cup count and the unit "cups"; ties by drink name. With none it reads "No orders yet."
2. A panel "Where you go" lists the venues of the person's settled meetups as bars ranked by visits, with the unit "visits"; ties by venue name. With none it reads "No venues yet."

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Lan ordered 4 cups of coffee, 2 of tea, 2 of soda, 1 each of 4 other drinks | The panel renders | Five bars: coffee 4, then soda 2, tea 2 (by name), then two of the single cups; the sixth is not shown |
| AC-2 | The person's orders of the same drink in different sizes | The panel renders | They add up under one drink name |
| AC-3 | Lan went to Hem 24 three times and Cafe A once | The panel renders | Hem 24 3 above Cafe A 1 |
| AC-4 | No orders | The panel renders | "No orders yet." |
| AC-5 | No settled meetups | The panel renders | "No venues yet." |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No orders or no venues | The sentences above |

**Data touched** — reads the person's orders (item, qty), menu item names, settled meetups' venue.

**Requirement HAB-005 — Who owes whom**

*As an* organizer, *I want to* see what I owe and what others owe me, *so that* nobody stays in debt.

Behaviour:

1. A panel "Who owes whom" has two lists. "You owe": one row per meetup where the person is on the meetup, is not the payer and is not marked paid, showing the payer's name and the meetup's title and the person's share in VND. "Owed to you": one row per person who is not the payer, is not marked paid, on a meetup the person paid for, showing that person, the title and their share. An empty list shows "—".
2. Shares are those saved by the bill split (`billing`); meetups with no bill saved (bill 0) have no debts.
3. Debts are read from every meetup whose bill is saved and whose orders are locked or settled, so a bill awaiting transfers is listed until its last tick.
4. The "You owe" and "Owed to you" figures of HAB-002 are the sums of these lists.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Lan owes the payer Mai 40.000 ₫ on "Friday drinks" | The page loads | "You owe" lists "Mai · Friday drinks" `40.000 ₫` |
| AC-2 | Lan paid the bill and Khanh has not paid his 35.000 ₫ | The page loads | "Owed to you" lists "Khanh · Friday drinks" `35.000 ₫` |
| AC-3 | The organizer ticks Khanh paid | The page is reloaded | Khanh's row is gone |
| AC-4 | No debts | The page loads | Both lists show "—" |
| AC-5 | A meetup with no bill saved | The page loads | It adds no row |
| AC-6 | The payer's own share | Lists are built | The payer never appears as owing |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No debts | "—" in each list |

**Data touched** — reads meetups (payer, people, paid, saved shares, status, title).

**Requirement HAB-006 — Meetup history on the Habits page**

*As an* organizer, *I want to* see the meetups I was at, *so that* I remember what happened.

Behaviour:

1. When the person has at least one settled meetup, a section with the eyebrow "Meetup history" and the title "Every meetup you were at" shows a table, newest first, with the columns Date, Meetup, Venue, People, Bill and Status as on `/meetups` (a status of "All paid" or "{n} still owe"/"1 still owes"). A meetup becomes settled only when every person other than the payer is marked paid (BILL-003 pt 4), so a settled row reads "All paid"; "{n} still owe" can show only on a settled row whose status the admin changed in the management list while shares stay unticked. Debts still open on meetups not yet settled are in HAB-005, not in this table.
2. With none the section is not shown.
3. Dates are Vietnam time (medium date format); the bill in VND.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Lan was on 2 settled meetups | The page loads | The section and a table of 2 rows, newest first, show |
| AC-2 | A row | It renders | Date, title, venue name, number of people, bill in VND and status show |
| AC-3 | No settled meetup | The page loads | No history section shows |
| AC-4 | A locked time `2026-12-26T23:30:00+07:00` on a device in UTC | The row renders | The date is 26 December |
| AC-5 | A settled meetup with every non-payer share ticked | The row renders | Status "All paid" |
| AC-6 | A settled row the admin set to settled with 1 share unticked | The row renders | Status "1 still owes" |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No settled meetups | The section is absent |

**Data touched** — reads settled meetups the person is on (final_slot, title, venue, people, bill_total, paid).

### 4.2 Suggest time and venue for the next meetup

**Requirement HAB-007 — Suggested time and venue (later, read-only)**

*As an* organizer, *I want to* be shown a suggested time and venue for my next meetup with the reason, *so that* I can propose them to the group.

> Status: P3, "để sau" — built only after the basic statistics. The approved design draws no suggestion panel. When this story starts, a panel on the Habits page is to be designed first (open question 2); the behaviour below is what it must show.

Behaviour:

1. On the Habits page only, an organizer with at least two settled meetups of their own sees one suggested day-and-part-of-day (for example "Saturday afternoon", Vietnam time) and one suggested venue, each with a reason line.
2. The time is the grid cell with the highest count over the survey answers of the people on the organizer's own settled meetups; a tie goes to the earlier day of the week, then the earlier part of the day.
3. The venue is the most visited among the organizer's settled meetups whose cheapest size-M drink does not exceed the upper limit of the budget most chosen in those answers (no limit for the highest band); a tie goes to the venue earlier in the owner's order. With no answer on budget the budget test is skipped.
4. The reason names the figures it used: how many answers were free in that cell out of all answers, how many times the venue was visited, and the budget band that applied.
5. Suggestions are read-only: nothing is created, saved or sent from them.
6. With fewer than two settled meetups the panel is not shown.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Past answers free most often on Saturday afternoon | The page loads | The suggested time is Saturday afternoon |
| AC-2 | Saturday afternoon and Friday evening tie | The page loads | Friday evening is suggested (earlier in the week) |
| AC-3 | Hem 24 visited 3 times, Cafe A twice, both within budget | The page loads | Hem 24 is suggested |
| AC-4 | The most visited venue's cheapest drink is 80.000 ₫ and the most chosen budget is "40.000 ₫ – 60.000 ₫" | The page loads | That venue is skipped for the next one that fits |
| AC-5 | The suggestion | It shows | A reason line states the counts it used |
| AC-6 | The suggestion | The page is used | No meetup is created or changed |
| AC-7 | One settled meetup | The page loads | No suggestion shows |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | Fewer than two settled meetups | No panel |
| Not permitted | Another person's suggestion requested | 403 |

**Data touched** — reads the organizer's settled meetups, their responses (free_slots, budget), venues and menu items.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Habits | `/habits` — Habits, HeatGrid, BarList, HistoryTable | HAB-001 … HAB-006 | default with data; empty (no orders, no venues, "—" in the money lists, empty grid); history section only when a settled meetup exists |
| Suggestion panel | Not in the approved design | HAB-007 | None until it is designed (open question 2) |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | The statistics are returned within 800 ms at p95 for a person with 200 meetups on a database of 10,000 meetups |
| Security | Statistics are returned only for the signed-in account; the answer never includes another person's dietary text, bank details or share |
| Localisation | Days and parts of day on Asia/Ho_Chi_Minh; Mon–Sun and Morning/Afternoon/Evening from the design; money as `75.000 ₫` |
| Accessibility | The heat grid has text labels for days and parts; fills do not carry meaning alone (counts available as text); keyboard operable selector |
| Responsive | Works at 320 px and up; the history table scrolls inside its panel, the page does not |
| Privacy | The debts list shows names of people on the person's own meetups only |

## 7. Dependencies and assumptions

- **Depends on:** `auth` (session and name), `meetups` (history, answers), `orders` (cups), `billing` (saved shares and paid ticks), `data` (venues, menu items).
- **Assumption:** a person is recognised by the name on their account matching the name on meetups, answers and orders.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. Guests with no account have no Habits page | Deliberately none; the brief gives accounts to organizers only | Stakeholder |
| 2. The design has no suggestion panel (the brief says it comes later) | Design the panel when the story starts: a card under the four figures with the day-part, the venue and the reason | Stakeholder |
| 3. Two people with the same name merge in the statistics | Accept for the first release | Stakeholder |
| 4. The design counted debts only on settled meetups; the plan settles a meetup only when all have paid, so nothing would ever be owed | Count debts on every meetup with a saved bill whose orders are locked or settled (HAB-005) | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Habits: basic personal statistics | HAB-001, HAB-002, HAB-003, HAB-004, HAB-005, HAB-006 | `test-cases/habits-basic-personal-statistics.md` |
| Suggest time and venue for the next meetup | HAB-007 | `test-cases/suggest-time-and-venue-for-the-next-meetup.md` |
