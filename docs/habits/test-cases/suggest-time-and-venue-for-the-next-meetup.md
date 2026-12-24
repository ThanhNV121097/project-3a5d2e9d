# Test cases — Suggest time and venue for the next meetup

Module: `habits` · Requirement: HAB-007 (with the access rules of HAB-001, the grid rules of HAB-003, and the budget and venue data of `billing`/`data`) · Story: `docs/habits/stories/suggest-time-and-venue-for-the-next-meetup.md` · Priority: P3

**Risk level: medium.** The suggestion is read-only and writes nothing, but it is personal data (a person's answers and the bill they paid) and it is the only place a figure is computed across a group. Access (SC-18, SC-19, SC-20) and the arithmetic (SC-1 to SC-11) carry the most weight.

**Instruments.** Page text is read with `render_url`. Response status and body with `fetch_url`. Sign-in, navigation, the requests a page sends and its panel's controls with `interact_page`. Widths and computed sizes with `measure_styles`.

**Fixtures.** Every case names the people, meetups, answers and venues it uses. Times are written with `+07:00`. The venues named Hem 24 and Cafe A are the seeded venues; the tester confirms their names and size-M prices in `code/frontend/src/data/*.json` before running. The suggestion request is the one the technical design defines for this endpoint; a case names it only as "the suggestion request".

**Day of the week.** 2026-12-26 is a Saturday. 2026-12-25 is a Friday.

## Cases

### Time suggestion

**Scenario**: The suggested time is the cell with the most free answers
**Given**: Organizer Lan is signed in and has two settled meetups, M1 and M2. The people on M1 and M2 gave 4 survey answers. Three of them tick a free time of `2026-12-26T15:00:00+07:00` (Saturday afternoon). One ticks `2026-12-25T19:00:00+07:00` (Friday evening).
**When**: Lan opens `/habits`.
**Then**: The suggestion panel shows the time part "Saturday afternoon".
Traces: SC-1 (HAB-007 AC-1)
Check: render_url

**Scenario**: A tie between two cells on different days goes to the earlier day of the week
**Given**: Lan has two settled meetups. The answers from their people give Saturday afternoon (`2026-12-26T15:00:00+07:00`) 2 ticks and Friday evening (`2026-12-25T19:00:00+07:00`) 2 ticks. No other cell has 2 or more.
**When**: Lan opens `/habits`.
**Then**: The time part shows "Friday evening", the earlier day (Friday comes before Saturday in Mon–Sun order).
Traces: SC-2 (HAB-007 AC-2)
Check: render_url

**Scenario**: A tie between two parts of the same day goes to the earlier part of the day
**Given**: Lan has two settled meetups. The answers give Saturday morning (`2026-12-26T09:00:00+07:00`) 2 ticks and Saturday afternoon (`2026-12-26T15:00:00+07:00`) 2 ticks. No other cell has 2 or more.
**When**: Lan opens `/habits`.
**Then**: The time part shows "Saturday morning", the earlier part of the day.
Traces: SC-3 (HAB-007 pt 2)
Check: render_url

**Scenario**: Free times are sorted into Morning, Afternoon and Evening at the boundaries 11:59, 12:00 and 17:00
**Given**: Lan has two settled meetups. Three fixtures, run one after another, each with 3 answers ticking the same single time and no other tick of 2 or more:
(a) the time `2026-12-26T11:59:00+07:00`, (b) the time `2026-12-26T12:00:00+07:00`, (c) the time `2026-12-26T17:00:00+07:00`.
**When**: Lan opens `/habits` after each fixture is set.
**Then**: (a) the time part shows "Saturday morning"; (b) "Saturday afternoon"; (c) "Saturday evening".
Traces: SC-4 (HAB-003 AC-2, HAB-003 AC-3, HAB-007 pt 2)
Check: render_url

**Scenario**: A free time of 23:30 on Saturday counts as Saturday evening in Vietnam time
**Given**: Lan has two settled meetups. Three answers tick `2026-12-26T23:30:00+07:00` and no other tick of 2 or more.
**When**: Lan opens `/habits`.
**Then**: The time part shows "Saturday evening", and does not show "Sunday" anywhere in the panel.
Traces: SC-5 (HAB-003 AC-4, HAB-007 pt 1)
Check: render_url

**Scenario**: Only answers from people on Lan's own settled meetups count toward the time
**Given**: Lan has two settled meetups, M1 and M2, whose people gave 3 answers ticking Saturday afternoon. A third organizer, Mai, has a settled meetup M3 whose people gave 5 answers ticking Friday evening. None of those people is on M1 or M2.
**When**: Lan opens `/habits`.
**Then**: The time part shows "Saturday afternoon", not "Friday evening".
Traces: SC-6 (HAB-007 pt 2)
Check: render_url

**Scenario**: Name matching ignores case and surrounding spaces when counting a person's meetups
**Given**: Lan's account name is "Lan". Two settled meetups list the person as "lan " (lower case, trailing space) and "LAN", and their answers tick Saturday afternoon 3 times.
**When**: Lan opens `/habits`.
**Then**: The time part shows "Saturday afternoon", so both meetups were counted as Lan's.
Traces: SC-21 (HAB-001 AC-5)
Check: render_url

**Scenario**: The time suggestion is shown in day and part-of-day words on the Vietnam clock
**Given**: Lan has two settled meetups. Three answers tick `2026-12-26T15:00:00+07:00`.
**When**: Lan opens `/habits`.
**Then**: The time part reads "Saturday afternoon" and contains no timestamp, no "UTC" and no "+07:00" text.
Traces: SC-22 (HAB-007 Behaviour 1)
Check: render_url

**Scenario**: With no free-time answers the time part says "Not enough answers yet." and the venue part still shows
**Given**: Lan has two settled meetups. The people on them gave answers with a budget and no free times. Hem 24 was visited 3 times and both venues are within budget.
**When**: Lan opens `/habits`.
**Then**: The time part reads "Not enough answers yet." and the venue part names "Hem 24".
Traces: SC-24 (HAB-007 pt 2, Empty)
Check: render_url

### Venue suggestion

**Scenario**: The most visited venue within budget is suggested
**Given**: Lan has settled meetups: 3 at Hem 24 and 2 at Cafe A. The most chosen budget band in the answers is "40.000 ₫ – 60.000 ₫". Hem 24's cheapest size-M drink is 50.000 ₫ and Cafe A's is 45.000 ₫.
**When**: Lan opens `/habits`.
**Then**: The venue part names "Hem 24".
Traces: SC-7 (HAB-007 AC-3)
Check: render_url

**Scenario**: A venue whose cheapest size-M drink is above the budget band's upper limit is skipped
**Given**: Lan has settled meetups: 3 at Hem 24 and 2 at Cafe A. The most chosen budget band is "40.000 ₫ – 60.000 ₫" (upper limit 60.000 ₫). Hem 24's cheapest size-M drink is 80.000 ₫. Cafe A's is 50.000 ₫.
**When**: Lan opens `/habits`.
**Then**: The venue part names "Cafe A", and does not name "Hem 24" anywhere in the panel.
Traces: SC-8 (HAB-007 AC-4, pt 3)
Check: render_url

**Scenario**: With the highest budget band as the most chosen, no venue is skipped for price
**Given**: Lan has settled meetups: 3 at Hem 24 and 2 at Cafe A. The most chosen budget band is the highest band the survey offers, which has no upper limit. Hem 24's cheapest size-M drink is 80.000 ₫.
**When**: Lan opens `/habits`.
**Then**: The venue part names "Hem 24".
Traces: SC-9 (HAB-007 pt 3)
Check: render_url

**Scenario**: With no budget answers the budget test is skipped
**Given**: Lan has settled meetups: 3 at Hem 24 and 2 at Cafe A. The answers have free times but no budget. Hem 24's cheapest size-M drink is 80.000 ₫.
**When**: Lan opens `/habits`.
**Then**: The venue part names "Hem 24", the most visited venue.
Traces: SC-10 (HAB-007 pt 3)
Check: render_url

**Scenario**: Two venues with equal visits are resolved by the earlier venue in the owner's order
**Given**: Lan has settled meetups: 2 at Hem 24 and 2 at Cafe A, both within budget. The venues collection lists Cafe A before Hem 24.
**When**: Lan opens `/habits`.
**Then**: The venue part names "Cafe A".
Traces: SC-11 (HAB-007 pt 3)
Check: render_url

**Scenario**: When no venue passes the budget test the venue part says so and names no venue
**Given**: Lan has settled meetups at Hem 24 and Cafe A. The most chosen budget band is "40.000 ₫ – 60.000 ₫". Every venue Lan visited has a cheapest size-M drink above 60.000 ₫. The people on those meetups gave free-time answers, so the time part has a suggestion.
**When**: Lan opens `/habits`.
**Then**: The time part shows its suggested day and part. The venue part reads exactly "No venue fits your usual budget yet." and names neither Hem 24 nor Cafe A.
Traces: SC-23 (HAB-007 pt 3, Empty)
Check: render_url

### Reasons

**Scenario**: The time reason states how many answers were free in the cell out of all answers
**Given**: Lan has two settled meetups. Nine survey answers were given by the people on them, and six tick a free time in Saturday afternoon.
**When**: Lan opens `/habits`.
**Then**: The time reason line reads "Free in 6 of 9 answers".
Traces: SC-12 (HAB-007 AC-5, pt 4)
Check: render_url

**Scenario**: The venue reason states the visit count and the budget band that applied
**Given**: Lan has 3 settled meetups at Hem 24 and the most chosen budget band is "40.000 ₫ – 60.000 ₫". Hem 24's cheapest size-M drink is 50.000 ₫.
**When**: Lan opens `/habits`.
**Then**: The venue reason line contains the number 3 and the text "40.000 ₫ – 60.000 ₫". The wording is Dev's; the case checks those two values are present.
Traces: SC-13 (HAB-007 AC-5, pt 4)
Check: render_url

**Scenario**: The venue reason says no budget applied when there are no budget answers
**Given**: Lan has 3 settled meetups at Hem 24. The answers have free times but no budget.
**When**: Lan opens `/habits`.
**Then**: The venue reason line states that no budget applied and contains no price band. The wording is Dev's; the case checks that it says no budget applied and names no band.
Traces: SC-13 (HAB-007 AC-5, pt 4)
Check: render_url

### Read-only

**Scenario**: Opening the panel sends only reads and offers no save or send control
**Given**: Lan is signed in and has a suggestion on `/habits`. The counts of Lan's meetups, responses and orders are recorded from the page.
**When**: Lan opens `/habits`, reads the suggestion panel, and presses no key or control other than the page's own navigation.
**Then**: Every request the page sent is a GET; no POST, PUT, PATCH or DELETE request is sent. The suggestion panel contains no button, link or form control labelled save, send or use. The counts of meetups, responses and orders are unchanged after reloading the page.
Traces: SC-14 (HAB-007 AC-6, pt 5)
Check: interact_page

### Panel visibility

**Scenario**: An organizer with exactly one settled meetup sees no suggestion panel
**Given**: Lan has exactly one settled meetup, with 4 survey answers and free times.
**When**: Lan opens `/habits`.
**Then**: The page contains no "Suggestion" eyebrow and no time or venue part. The four figures still show.
Traces: SC-15 (HAB-007 AC-7, pt 6)
Check: render_url

**Scenario**: An organizer with no settled meetups sees no suggestion panel and the rest of the page is unaffected
**Given**: Lan has no settled meetups.
**When**: Lan opens `/habits`.
**Then**: The page contains no "Suggestion" eyebrow. The four figures show "Meetups" 0, "Times you paid" 0, "You owe" `0 ₫` and "Owed to you" `0 ₫`, and the free-time panel shows its empty grid.
Traces: SC-16 (HAB-007 pt 6)
Check: render_url

**Scenario**: A meetup still collecting answers does not count toward the two settled meetups
**Given**: Lan has one settled meetup and one meetup that is still collecting answers, with answers already given on it.
**When**: Lan opens `/habits`.
**Then**: The page contains no "Suggestion" eyebrow and no time or venue part.
Traces: SC-17 (HAB-007 pt 6)
Check: render_url

### Access

**Scenario**: Requesting another person's suggestion is refused with 403 and the body holds nothing of theirs
**Given**: Lan is signed in as an organizer. Khanh is another account whose settled meetups have answers with dietary text, a bank account on the bill, and a share of 35.000 ₫.
**When**: Lan sends the suggestion request for Khanh's name.
**Then**: The response status is 403. The response body contains neither Khanh's dietary text, nor a bank detail, nor the amount 35.000, nor a suggestion for Khanh.
Traces: SC-18 (HAB-007 Not permitted, HAB-001 AC-3)
Check: fetch_url

**Scenario**: A signed-out visitor opening `/habits` lands on sign-in and no suggestion is requested
**Given**: No session cookie is held.
**When**: The visitor opens `/habits`.
**Then**: The browser ends on `/sign-in?next=/habits`, and the page sent no request to the suggestion endpoint.
Traces: SC-19 (HAB-001 AC-4)
Check: interact_page

**Scenario**: A signed-out request for a suggestion is refused with 401
**Given**: No session cookie is held.
**When**: The suggestion request is sent for Lan's name.
**Then**: The response status is 401 and the body holds no suggestion and no name of any person.
Traces: SC-19 (HAB-001 AC-4; convention.auth: no session on an organizer route = 401)
Check: fetch_url

**Scenario**: Two organizers each see only a suggestion from their own meetups
**Given**: Lan's settled meetups have answers ticking Saturday afternoon 3 times. Mai's settled meetups have answers ticking Friday evening 3 times. The two histories share no meetup.
**When**: Lan signs in and opens `/habits`, then signs out, and Mai signs in and opens `/habits`.
**Then**: Lan's time part reads "Saturday afternoon". Mai's time part reads "Friday evening". Neither page shows the other's suggestion.
Traces: SC-20 (HAB-001 AC-6)
Check: interact_page

### Layout and failure

**Scenario**: The panel fits a 320 px screen with no horizontal page scroll
**Given**: Lan has two settled meetups with a suggestion, and the viewport is 320 px wide.
**When**: Lan opens `/habits`.
**Then**: The width of `main` is no more than 320 px, and the document is not wider than the viewport.
Traces: SC-26 (HAB-007 Non-functional)
Check: measure_styles

**Scenario**: A failed suggestion request shows a one-line error and leaves the rest of `/habits` working
**Given**: Lan is signed in with two settled meetups. The next suggestion request is answered with 500 INTERNAL.
**When**: Lan opens `/habits`.
**Then**: The suggestion panel shows one line of error text and no time or venue. The four figures, the free-time panel and the history section still show their values.
Traces: SC-26 (HAB-007 Non-functional, failure)
Check: interact_page

**Scenario**: The suggestion is returned within 800 ms at p95 for 200 meetups on a database of 10,000 meetups
**Given**: A person with 200 meetups on a database of 10,000 meetups.
**When**: The suggestion request is sent 20 times.
**Then**: The 95th percentile response time is 800 ms or less.
Traces: SC-25 (HAB-007 Non-functional)
Check: manual
Reason: no instrument in this pipeline seeds 10,000 meetups and times repeated requests; `fetch_url` returns one response without its timing, so this stays UNVERIFIED until a load run is available.

## Coverage

| Criterion | Cases |
|---|---|
| SC-1 | Time suggestion is the cell with the most free answers |
| SC-2 | Tie between days goes to the earlier day |
| SC-3 | Tie within a day goes to the earlier part |
| SC-4 | Boundaries 11:59, 12:00, 17:00 |
| SC-5 | 23:30 Saturday counts as Saturday evening |
| SC-6 | Only own settled meetups' answers count |
| SC-7 | Most visited venue within budget |
| SC-8 | Venue above budget upper limit is skipped |
| SC-9 | Highest band: no venue skipped |
| SC-10 | No budget answers: budget test skipped |
| SC-11 | Equal visits: earlier in owner's order |
| SC-12 | Time reason "Free in N of M answers" |
| SC-13 | Venue reason: visits and budget band (or no budget) |
| SC-14 | Read-only: no write, no save/send control |
| SC-15 | One settled meetup: no panel |
| SC-16 | No settled meetup: no panel, rest unaffected |
| SC-17 | Meetup still collecting answers not counted |
| SC-18 | Another person's suggestion: 403, body holds nothing of theirs |
| SC-19 | Signed out: sent to sign-in (page) and 401 (API) |
| SC-20 | Two organizers each see their own |
| SC-21 | Name matching ignores case and surrounding spaces |
| SC-22 | Time in day and part words on the Vietnam clock |
| SC-23 | No venue fits budget: message, no venue named |
| SC-24 | No free-time answers: "Not enough answers yet." |
| SC-25 | 800 ms p95 at 200 meetups / 10,000 meetups (manual, see case) |
| SC-26 | 320 px no horizontal scroll (measure_styles); failed request shows one-line error (interact_page) |

Automated cases: 28 of 29. Manual: 1 (SC-25).

## Not checked here

- **SC-5, server time zone.** The server's own process time zone is set when the backend starts; this case checks the stored `+07:00` times only. Restarting the backend in another zone is not done for this story.
- **SC-5, device time zone.** A browser set to UTC cannot be changed by any instrument listed for this story. The Vietnam-time result is checked from the stored `+07:00` values.
- **Reason and error wording.** The approved design has no suggestion panel (SRS open question 2), so exact copy for the reasons and the error line is Dev's. Those cases check the figures and the required sentences, not the sentence shape.

## Open points for TL

- The design draws no suggestion panel. These cases are written against the story's stated behaviour; a design for the panel should confirm the labels "Suggestion" and "Not enough answers yet." before Dev finishes.
- The name of the highest budget band is not in the SRS. SC-9 names it by role ("the highest band the survey offers").
- SC-25 cannot be run with the instruments this pipeline has, so it reports UNVERIFIED until a load run exists.
