# Story — Suggest time and venue for the next meetup

Module: `habits` · Requirement: HAB-007 (and the Habits page access rules of HAB-001) · Priority: P3 ("để sau")

## User story

As an **organizer** (signed-in account), I want to be shown a suggested day-and-part-of-day and a suggested venue for my next meetup, each with the reason, so that I can propose them to my group without starting from zero.

## In scope

- A read-only "Suggestion" panel on `/habits`, under the four figures, shown only to a signed-in organizer with at least two settled meetups of their own.
- One suggested day + part of day (Vietnam time) and one suggested venue, each with a reason line naming the figures used.
- A read-only endpoint in the `habits` Go package returning the signed-in account's suggestion (403 for anyone else's).
- Designing the panel: the approved design has none, so Dev draws it from existing tokens and pieces (`panel`, `Eyebrow`, `BarList`/text), no new tokens.
- Mock-first UI (`src/lib/mock/`), replaced by the API client `src/lib/{story-slug}.ts` when the backend lands.

## Out of scope

- Creating, saving, proposing or sending anything from a suggestion: read-only by design (HAB-007 pt 5).
- A "use this" button that pre-fills a new meetup (a later change if the owner wants it).
- Suggestions for guests without an account, other people, groups or all organizers.
- Any new table or write path; the suggestion is computed from existing meetups, responses, venues and menu items.
- Changing the basic statistics (HAB-001 to HAB-006), which are a separate story ("Habits: basic personal statistics").
- Email or Zalo delivery of suggestions (AFTER LAUNCH services).

## Assumptions (decided)

- Design (open question 2): a card under the four figures with eyebrow "Suggestion", the day-part, the venue and one reason line under each. Copy keys are added by Dev to the story's own components; `content.json` is not edited by the story, so the copy lives in the component.
- "Earlier in the owner's order" for venue ties means ascending venue position as returned by the venues collection (`data` module); if none exists, venue name.
- Budget bands are those used in the survey answers; the most chosen band wins, ties go to the lower band. The upper limit of a band is its stated maximum; the highest band has no limit. A venue with no size-M drink is not excluded by the budget test.
- Only answers from people on the organizer's own settled meetups count (not the whole database).
- If no venue passes the budget test, the panel shows the time suggestion and for the venue says "No venue fits your usual budget yet." with no venue named.
- If no free-time answers exist but there are two settled meetups, the time part says "Not enough answers yet." and the venue part still shows.

## UI scope

Screen: `/habits` only. States: (1) hidden (fewer than two settled meetups, or signed out which redirects as HAB-001); (2) default with time + venue + reasons; (3) time only / venue only variants from the assumptions above; (4) loading and error (a one-line message, rest of the page unaffected). Works at 320 px; text carries meaning (no fill-only signal).

## Acceptance criteria

SC-1 [HAB-007 AC-1]: An organizer whose past answers are free most often on Saturday afternoon sees "Saturday afternoon" as the suggested time on `/habits`.
SC-2 [HAB-007 AC-2]: When Saturday afternoon and Friday evening tie on count, Friday evening is suggested.
SC-3 [HAB-007 pt 2]: When two cells tie on the same day, the earlier part of the day is suggested.
SC-4 [HAB-003 AC-2, HAB-007 pt 2]: A free time at 11:59 (+07:00) counts as Morning and one at 12:00 as Afternoon; 17:00 counts as Evening.
SC-5 [HAB-003 AC-4, HAB-007 pt 1]: A free time of `2026-12-26T23:30:00+07:00` counts as Saturday evening whatever the server or device time zone.
SC-6 [HAB-007 pt 2]: Only answers from people on the organizer's own settled meetups are counted; answers on others' meetups do not change the suggestion.
SC-7 [HAB-007 AC-3]: With Hem 24 visited 3 times and Cafe A twice, both within budget, Hem 24 is suggested as the venue.
SC-8 [HAB-007 AC-4]: When the most visited venue's cheapest size-M drink is 80.000 ₫ and the most chosen budget band is "40.000 ₫ – 60.000 ₫", that venue is skipped and the next most visited venue that fits is suggested.
SC-9 [HAB-007 pt 3]: When the most chosen budget is the highest band, no venue is skipped for price.
SC-10 [HAB-007 pt 3]: With no budget answers, the budget test is skipped and the most visited venue is suggested.
SC-11 [HAB-007 pt 3]: Two venues with equal visits are resolved by the earlier in the owner's order.
SC-12 [HAB-007 AC-5, pt 4]: The time reason states how many answers were free in that cell out of all answers (for example "Free in 6 of 9 answers").
SC-13 [HAB-007 AC-5, pt 4]: The venue reason states how many times it was visited and the budget band applied (or that no budget applied).
SC-14 [HAB-007 AC-6, pt 5]: Viewing the panel creates or changes nothing: no meetup, response or order is written, and the panel has no button that saves or sends.
SC-15 [HAB-007 AC-7, pt 6]: An organizer with exactly one settled meetup sees no suggestion panel.
SC-16 [HAB-007 pt 6]: An organizer with no settled meetups sees no suggestion panel and the rest of the Habits page is unaffected.
SC-17 [HAB-007 pt 6]: A meetup still collecting answers is not counted toward the two settled meetups.
SC-18 [HAB-007 Not permitted, HAB-001 AC-3]: Requesting another person's suggestion returns 403; the response never contains another person's dietary text, bank details or shares.
SC-19 [HAB-001 AC-4]: A signed-out visitor opening `/habits` lands on `/sign-in?next=/habits` and no suggestion is requested.
SC-20 [HAB-001 AC-6]: Two organizers with different histories each see only a suggestion computed from their own meetups.
SC-21 [HAB-001 AC-5]: Meetups on which the person's name appears with different case or surrounding spaces ("lan ") count as theirs.
SC-22 [HAB-007 Behaviour 1]: The suggested time is shown on the Vietnam clock using the design's day and part-of-day names, and the venue by its name.
SC-23 [HAB-007 pt 3, Empty]: When no venue passes the budget test, the panel shows the time suggestion and "No venue fits your usual budget yet." in the venue part.
SC-24 [HAB-007 pt 2, Empty]: With two settled meetups but no free-time answers, the time part reads "Not enough answers yet." and the venue part still shows.
SC-25 [HAB-007 Non-functional]: The suggestion is returned within 800 ms at p95 for a person with 200 meetups on a database of 10,000 meetups.
SC-26 [HAB-007 Non-functional]: The panel works at 320 px with no horizontal page scroll, labels are text, and a failed request shows a one-line error without breaking the rest of `/habits`.

## Dependencies

- Lands after "Habits: basic personal statistics" (the `/habits` page, `habits` Go package, settled-meetup and name-matching logic).
- `auth` (session and account name), `meetups` (settled meetups, responses with `free_slots` and `budget`), `data` (venues, menu items with size-M prices, venue order), `billing` (settled status).
- No external account, key or third-party service.

## Risk notes

- Two people sharing one name merge in the statistics (HAB open question 3), so a suggestion could draw on another person's meetups with the same name. Accepted for the first release.
