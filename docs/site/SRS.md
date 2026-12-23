# SRS — Site (the public pages as designed)

Module: `site`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. This one covers only the function "The site as designed". Behaviour that needs a backend (sign-in, saving a survey, orders, bills) lives in the module that owns it.

## 1. Purpose

Chốt is a web app that takes a group of friends or colleagues from "when can we meet" to "who owes whom" for a café or drink-shop meetup. This module is the public face of it: the shared shell (header, footer, mobile menu, contact dock), the home page, the venue list and venue detail pages with their menus, the four policy pages and the not-found page, all in the approved violet design with every word in `content.json`. Without it a visitor has no front door and no way to read what a venue's menu costs before planning.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Anyone, signed in or not, on a phone or desktop | Read every page of this module, filter venues by kind, open a venue, start a meetup from a venue |
| Owner | The person who runs the site | Change words and the four palette colours in the Studio (not a runtime role) |

## 3. Scope

**In scope** — the function specified below, by its plan title:

- The site as designed

**Out of scope**

- The records shown (venues, menu items, drinks, meetups) coming from a database and a paged API — belongs to the `data` module. Until it lands the pages read the records bundled with the design; the pages and what they show do not change.
- Sign-up, sign-in, account — belongs to the `auth` module.
- Creating a meetup, the invite page, survey, lock — belongs to the `meetups` module.
- Cart, drink ordering — belongs to the `orders` module. The header's cart icon link and its badge are specified there (ORD-003); no cart drawer is built (the scaffold's `CartDrawer` is unused).
- The quick bill splitter at `/split` and the split-and-pay pages — belong to the `billing` module (BILL-006 specifies `/split`).
- Admin screens — belong to the `admin` module.
- A contact form on any page — deliberately not built: the brief gives no phone, address or form requirement and the design mounts no contact form. The scaffold's `ContactDock` is part of the shell (SITE-001) and shows only when a number is in `content.json`.
- Google Calendar connection — AFTER LAUNCH; drawn in its place by the `meetups` module.

## 4. Functional requirements

### 4.1 The site as designed

**Requirement SITE-001 — Shared shell: header, mobile menu, footer, contact dock**

*As a* visitor, *I want to* find the same navigation and small print on every public page, *so that* I can always move around.

Behaviour:

1. Every public page (everything except `/admin*`) shows a sticky header with the Chốt logo, five links in this order — Home, Venues, Meetups, Habits, Split tool — an outline call-to-action "Start a meetup" linking to `/meetups/new`, a cart icon link labelled "Your drink order" and an account icon link labelled "Your account" (labelled "Sign in" when nobody is signed in). The cart link goes to `/join/<code>/order` of the invite the visitor last opened, or to `/venues` when there is none, and shows a round count badge of the cups in the order being made when that count is above zero. The account link goes to `/account` when signed in and to `/sign-in` otherwise.
2. The link of the page the visitor is on is shown in the accent colour.
3. Below 1024 px the five links and the call-to-action move into a full-screen menu opened by a toggle labelled "Open menu" and closed by one labelled "Close menu"; the menu closes on Escape and when the route changes, and the page behind does not scroll while it is open.
4. The footer shows the line "Plan the meetup, order the drinks, split the bill.", three link groups — "Plan" (New meetup, Venues, Split tool), "You" (Sign in, Create account, Habits), "Small print" (Privacy, Terms, Refunds, Delivery) — an "Admin" link to `/admin/sign-in`, and the photo-credits line ("Photos").
5. Below 1024 px a floating contact dock shows a call button and a Zalo button, each only when its number (`contact.phone`, `contact.zalo`) is filled in; with neither filled in nothing shows. In this project both are empty, so the dock is not visible.
6. The page sits on the starfield backdrop behind the header.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Any public page at 1280 px, signed in | The page loads | The header shows the logo, the links Home, Venues, Meetups, Habits, Split tool in that order, "Start a meetup", the "Your drink order" link and the "Your account" link |
| AC-1b | Signed out, no invite opened | The page loads | The account link is labelled "Sign in" and goes to `/sign-in`; the cart link goes to `/venues` and shows no badge |
| AC-1c | The visitor has 3 cups in the order being made after opening `/join/sat-4k7x` | A page loads | The cart link goes to `/join/sat-4k7x/order` and its badge reads 3 |
| AC-2 | The visitor is on `/venues` | The header renders | The "Venues" link is in the accent colour and no other link is |
| AC-3 | Width 390 px | The page loads | The five links are not visible inline; a button "Open menu" is |
| AC-4 | Width 390 px, menu closed | The visitor clicks "Open menu" | A full-screen panel lists the five links and "Start a meetup", the toggle reads "Close menu", and the page behind does not scroll |
| AC-5 | The menu is open | The visitor presses Escape | The menu closes |
| AC-6 | The menu is open | The visitor taps "Venues" | The route changes to `/venues` and the menu is closed |
| AC-7 | Any public page | The visitor scrolls to the foot | The footer shows the line "Plan the meetup, order the drinks, split the bill.", the groups "Plan", "You" and "Small print" with their links, an "Admin" link and the "Photos" credits line |
| AC-8 | `contact.phone` and `contact.zalo` are empty | The page loads at 390 px | No contact dock is on the page |
| AC-9 | `contact.phone` is filled in and `contact.zalo` is empty | The page loads at 390 px | One round call button is fixed at the lower corner and linked `tel:`; no Zalo button; at 1280 px the dock is hidden |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Permission | A signed-out visitor follows the account link | The visitor lands on `/sign-in`; the shell itself shows no error |
| — | Other cases | Not applicable: the shell reads no records and has no error state in the approved design |

**Data touched** — none stored; reads `content.json` keys `nav.*`, `footer.*`, `contact.*`, `credits.label`.

**Requirement SITE-002 — Home: hero**

*As a* visitor, *I want to* understand in one screen what Chốt does and start a meetup, *so that* I know whether it is for me.

Behaviour:

1. The first section shows the eyebrow "Meetups for friends and colleagues", the headline "Plan the meetup. Order the drinks. Split the bill." as the page's single `h1`, the sub-line "One invite link for the whole group. Friends answer a few questions, you lock the time and the café, and the bill splits itself.", and a primary button "Start a meetup" linking to `/meetups/new`.
2. Under the button a facts row lists three items with icons: "Guests need no account", "Times on the Vietnam clock", "Every price in VND".
3. Beside the text a featured-drinks block (the drinks collection, labelled "Drinks groups order most", with each drink's name and typical price in VND) is shown; on desktop a decorative swoosh sits behind it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The home page | It loads | Exactly one `h1` reads "Plan the meetup. Order the drinks. Split the bill." and the eyebrow and sub-line above/below it read as in the behaviour |
| AC-2 | The home page | The visitor clicks "Start a meetup" | The route becomes `/meetups/new` (or `/sign-in?next=/meetups/new` when signed out) |
| AC-3 | The home page | It loads | The three facts "Guests need no account", "Times on the Vietnam clock", "Every price in VND" are listed |
| AC-4 | The drinks records contain a drink named N with price P | The home page loads | The featured block shows N and P formatted in VND with thousands separators and the ₫ sign |
| AC-5 | Width 390 px | The home page loads | No horizontal page scroll and the swoosh is not shown |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: the approved design draws the hero once, with no loading, empty or error variant |

**Data touched** — reads drinks (name, kind, price, image).

**Requirement SITE-003 — Home: "How it works" section**

*As a* visitor, *I want to* see the four steps from invite to settled bill, *so that* I trust the flow.

Behaviour:

1. A section with the eyebrow "How it works", the heading "One link in, one bill out", the paragraph "Your friends need no account. They open the link, tick the times they can make, pick a drink, and afterwards scan a QR code to pay their share." and a photo of coffee cups with its description text.
2. A list of four steps with icons: "Send one link", "Lock the time", "Order the drinks", "Split and settle", each with its sentence.
3. An outline button "Try the bill splitter" linking to `/split`.
4. Two live figures: the number of venues followed by "venues to start from" and the number of menu items followed by "drinks on their menus".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The home page | The section is scrolled into view | The eyebrow, heading, paragraph, photo (with alt text "Coffee cups and glasses on a café table, seen from above") and the four titled steps are present in that order |
| AC-2 | The home page | The visitor clicks "Try the bill splitter" | The route becomes `/split` |
| AC-3 | The data holds V venues and D menu items | The section renders | The figures read V "venues to start from" and D "drinks on their menus" |
| AC-4 | A venue is added to the data | The page is reloaded | The venue figure increases by one |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: no error or empty variant is drawn |

**Data touched** — reads venue total and menu-item total.

**Requirement SITE-004 — Home: venue row**

*As a* visitor, *I want to* see a few cafés to start from, *so that* I can pick one.

Behaviour:

1. A section with the eyebrow "Venues", the heading "Cafés to start from", the text "Ready-made venues with their full menus. Pick one, or let the group vote." and an outline link "See all venues" to `/venues`.
2. Four venue cards, in the order the owner arranged the venues. Each card shows the venue picture (4:3), its kind with an orange dot, its name, its area, "Drinks from" with the cheapest size-M price among the venue's menu items in VND, and links to `/venues/:id`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | At least four venues | The home page loads | Four cards appear in the owner's order, each with picture, kind, name, area and "Drinks from" price |
| AC-2 | A venue whose cheapest menu item costs 35.000 ₫ | Its card renders | The card shows "Drinks from" and "35.000 ₫" |
| AC-3 | A card | The visitor clicks it | The route becomes `/venues/<that venue's id>` |
| AC-4 | The home page | The visitor clicks "See all venues" | The route becomes `/venues` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: no error or empty variant is drawn |

**Data touched** — reads venues (name, area, kind, image) and menu items (venue, price).

**Requirement SITE-005 — Home: survey-results band**

*As a* visitor, *I want to* see what the organizer's results look like, *so that* I understand "the best time rises to the top".

Behaviour:

1. A full-width band (the one band of colour) with the eyebrow "Survey results", the heading "The best time rises to the top", the text "Every answer lands on a time slot. You see who is free when, and lock the winner with one press." and a primary button "See the guest's view" linking to `/join/sat-4k7x`.
2. Beside it a card titled with the sample meetup's name ("Saturday catch-up") listing its time slots as bars; each shows "n of total free" and the best slot is marked "Best".

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The sample meetup `m-sat` exists | The home page loads | The band shows the eyebrow, heading, text, button and a card titled by that meetup's title |
| AC-2 | The meetup's responses tally slot A highest | The card renders | Slot A's bar is accent-filled with a "Best" badge; the others are not |
| AC-3 | The band | The visitor clicks "See the guest's view" | The route becomes `/join/sat-4k7x` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: no error or empty variant is drawn |

**Data touched** — reads one meetup (title, slots) and its responses.

**Requirement SITE-006 — Venues list**

*As a* visitor, *I want to* browse and filter venues, *so that* I can choose where to meet.

Behaviour:

1. `/venues` shows a page head (eyebrow "Venues", title "Where should we meet?", the lede "Ready-made venues with their menus. Each shows what a drink costs and how big a group it holds.") and a filter group "Filter by kind" with an "All" chip and one chip per venue kind.
2. A venue count reads "n venues" ("1 venue" for one) and updates with the filter.
3. One feature row per venue shows its picture, name, area, tagline, "Drinks from" price, "Largest group", "Seats", "Good for" tags, a "See the menu" link to the venue and a "Plan a meetup here" link to `/meetups/new?venue=<id>`.
4. Choosing a kind chip filters the list and puts `?kind=` in the address; "All" clears it.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/venues` | It loads | The title, lede, the "All" chip (pressed) and one chip per kind appear, and the count equals the number of rows |
| AC-2 | `/venues` | The visitor presses the chip "Rooftop" | Only venues of kind Rooftop remain, the address has `?kind=Rooftop`, the chip is pressed and the count matches |
| AC-3 | A filter is active | The visitor presses "All" | All venues return and `?kind=` is gone |
| AC-4 | Exactly one venue matches | The list renders | The count reads "1 venue" |
| AC-5 | A venue row | The visitor clicks "Plan a meetup here" | The route is `/meetups/new?venue=<that venue's id>` |
| AC-6 | A venue row | The visitor clicks "See the menu" | The route is `/venues/<id>` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Unknown filter | The address has `?kind=` with a value no venue has | The count reads "0 venues" and no rows show; the page does not error |

**Data touched** — reads venues (name, area, kind, tagline, good_for, group_max, seats, image) and menu items (price, venue).

**Requirement SITE-007 — Venue detail and menu**

*As a* visitor, *I want to* read one venue's details and menu prices, *so that* I know what the group will pay.

Behaviour:

1. `/venues/:id` shows a back link "All venues", the venue picture gallery (first and second picture), kind, name (`h1`), area, the about text, three figures — "Drinks from" (cheapest size-M price), "Largest group", "Seats" — the "Good for" tags and a primary "Plan a meetup here" link to `/meetups/new?venue=<id>`.
2. A "Menu" band with heading "What the group can order" and the lede "Prices are for size M; L adds the amount shown. They are sample prices until the venue confirms its own." lists the venue's menu items grouped by kind in a table with columns "Drink", "M", "L": name, note, size-M price, and size-L price (price + extra for L) or "—" when there is no extra.
3. An "Other venues" row shows up to four other venues as cards, excluding this one.
4. For an id with no venue the page shows "We could not find this venue" and a link "See all venues" to `/venues`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/venues/hem-24` exists | It loads | The `h1` is the venue's name, the three figures and "Good for" tags show, and the back link "All venues" is present |
| AC-2 | A menu item priced 40.000 ₫ with size_up 10.000 ₫ | The menu renders | Its row shows 40.000 ₫ under M and 50.000 ₫ under L |
| AC-3 | A menu item with size_up 0 | The menu renders | Its L cell shows "—" |
| AC-4 | A venue with items of kinds coffee and tea | The menu renders | Two tables, one headed "coffee", one "tea", each with columns Drink, M, L |
| AC-5 | The venue page | It loads | "Other venues" shows at most four cards and none is the current venue |
| AC-6 | `/venues/nope` | It loads | "We could not find this venue" and a "See all venues" link to `/venues` show |
| AC-7 | The venue page | The visitor clicks "Plan a meetup here" | The route is `/meetups/new?venue=<id>` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not found | The id matches no venue | The not-found text and link above; no blank screen |
| Boundary | A venue with no menu items | "Drinks from" shows "—" instead of a price and the menu band shows no tables (open question 1) |

**Data touched** — reads one venue and its menu items.

**Requirement SITE-008 — Policy pages**

*As a* visitor, *I want to* read the privacy, terms, refunds and delivery notes, *so that* I know what the site does with my data and money.

Behaviour:

1. `/policies/privacy`, `/policies/terms`, `/policies/returns` (shown as "Refunds") and `/policies/delivery` each show an eyebrow ("Policy · Your data", "Policy · The rules", "Policy · Payments", "Policy · Fees and times"), a title (Privacy, Terms, Refunds and mix-ups, Delivery), a "Last updated" date (2026-12-23) and their sections, each heading with its body.
2. A "More small print" list links to the other three policies.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/policies/privacy` | It loads | Title "Privacy", the eyebrow, "Last updated" with the date and the five sections "What we keep", "Why", "Who sees what", "Bank details", "Deleting your data" show |
| AC-2 | `/policies/terms` | It loads | Title "Terms" and the five sections "Using Chốt", "Organizers and guests", "The bill", "Locked means locked", "Changes" show |
| AC-3 | `/policies/returns` | It loads | Title "Refunds and mix-ups" and its four sections show |
| AC-4 | `/policies/delivery` | It loads | Title "Delivery" and its four sections show, including "Times are Vietnam time" |
| AC-5 | Any policy page | The visitor looks at "More small print" | It links to the three other policies and not to itself |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: static text, no error or empty variant |

**Data touched** — none; reads `policies.*` words.

**Requirement SITE-009 — Not-found page**

*As a* visitor, *I want to* be told when an address does not exist, *so that* I can get back.

Behaviour:

1. Any address that matches no route shows the title "This page is not here", the lede "The address may be mistyped, or the page has moved. Everything else is where it was." and a button "Back to the home page" to `/`, inside the normal shell.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/no-such-page` | It loads | The title, lede and the "Back to the home page" button show, with the header and footer |
| AC-2 | The not-found page | The visitor clicks the button | The route becomes `/` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: this page is itself the failure state of routing |

**Data touched** — none.

**Requirement SITE-010 — Words, tokens, motion, language, time and money**

*As the* owner, *I want* every word and colour to come from one place and the site to follow the Vietnam conventions, *so that* I can edit it in the Studio and guests read the same thing.

Behaviour:

1. Every visible word comes from `content.json`; every colour, face, radius and width from `theme.css` tokens. No raw colour value or arbitrary-value class appears in a component.
2. Dates and times are shown on the Vietnam clock (Asia/Ho_Chi_Minh, UTC+7) whatever the device's zone; money is shown in VND as `35.000 ₫`.
3. The motion level is "lively": cards tilt on pointer hover, a record's picture scales and swaps to its second picture on hover, slot bars fill in sequence the first time they scroll into view. With the visitor's reduced-motion setting on, the same states show with no movement.
4. Every page sets a document title and description from its words.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | The owner changes `hero.headline` in the Studio and saves | The home page loads | The `h1` shows the new text |
| AC-2 | The lint gate | CI runs | No `#hex`, `rgb()`, `hsl()` or arbitrary-value colour class is found in `src/components` or `src/pages` |
| AC-3 | A slot `2026-12-26T15:00:00+07:00` and a device set to UTC | A page shows it | It reads 15:00 |
| AC-4 | A price of 1250000 | Any page shows it | It reads `1.250.000 ₫` |
| AC-5 | Reduced motion on | The slot bars come into view | They are shown at full width at once |
| AC-6 | Any public page | It loads | `document.title` is not "Site" |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: conventions, no user-facing failure state |

**Data touched** — none.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Shell (header, mobile menu, footer, contact dock) | SiteLayout / SiteHeader / MobileMenu / SiteFooter / ContactDock | SITE-001, SITE-010 | default; menu open below 1024 px |
| Home | `/` — Hero, About, VenueRow, Band | SITE-002, SITE-003, SITE-004, SITE-005 | default |
| Venues | `/venues` | SITE-006 | default (filter active is the same screen) |
| Venue | `/venues/:id` | SITE-007 | default; not found |
| Policies (4) | `/policies/*` | SITE-008 | default |
| Not found | `*` | SITE-009 | default |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Responsive | Works at 320 px and up; no horizontal page scroll at 320, 390, 768 and 1280 px |
| Accessibility | Keyboard reachable with visible focus on buttons, fields and chips; every control labelled; text contrast ≥ 4.5:1 (the design system's audit); icon-only buttons carry `aria-label` |
| Localisation | Copy as in `content.json`; times on Asia/Ho_Chi_Minh; money in VND with `vi-VN` grouping |
| First paint | On first load the content waits hidden until the first data requests end or 1.5 s pass, so nothing moves after the records land |

## 7. Dependencies and assumptions

- **Depends on:** the `data` module for venue, menu-item, drink and meetup records; the scaffold's `SiteLayout`, `theme.css`, `content.json`.
- **Assumption:** the sample meetup `m-sat` stays in the data for the home band. If it is deleted the band shows its text and button without the card.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. A venue with no menu items: what does "Drinks from" show? | Show "—" in place of a price and no menu tables | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| The site as designed | SITE-001 … SITE-010 | `test-cases/the-site-as-designed.md` |
