# SRS — Admin (sign-in and overview figures)

Module: `admin`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers only the function "Admin sign-in and overview figures dashboard". The six per-collection admin lists (meetups, responses, orders, venues, menu items, drinks) already exist as screens, read and write through the `data` module's endpoints, and are not rebuilt here.

## 1. Purpose

The people who run Chốt (the Quản trị viên, "admin") need one place to see how the product is used across every organizer's meetups, and a door to the management lists that is closed to organizers and guests. This module is that door and the overview dashboard: figures and charts at a glance, in VND and Vietnam time. Without it the owner cannot tell whether anyone uses the product, and nothing protects the management area.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Admin | The owner or an operator, with an admin account | Sign in at `/admin/sign-in`, read `/admin`, open the management lists, sign out |
| Organizer | Signed-in organizer account (`auth`) | Nothing here: admin routes refuse them |
| Guest / visitor | No session | Open `/admin/sign-in` only |

## 3. Scope

**In scope**

- Admin sign-in and overview figures dashboard

**Out of scope**

- The lists at `/admin/meetups`, `/admin/responses`, `/admin/orders`, `/admin/venues`, `/admin/menu-items`, `/admin/drinks` and their add, edit and delete behaviour — `data` module (DATA-004).
- Organizer sign-up and sign-in — `auth` module.
- Creating admin accounts from the site — deliberately not built: an admin account is set up with the deployment, not by sign-up.
- Exports, per-organizer drill-down, charts beyond those listed — deliberately not built; not in the brief.

## 4. Functional requirements

### 4.1 Admin sign-in and overview figures dashboard

**Requirement ADM-001 — Admin sign-in**

*As an* admin, *I want to* sign in at my own door, *so that* organizers' accounts never open the management area.

Behaviour:

1. `/admin/sign-in` is outside the public shell and uses the management palette. It shows a header with the logo; on the left a photograph (alt "A laptop and a mug of black coffee on a wooden desk") and a card with the title "Admin sign in" (`h1`), the text "For the people who run Chốt. Organizers and guests do not sign in here." and three points with icons — "Meetups and who answered", "Drink orders and bills", "Venues and their menus"; on the right the sign-in form (email and password and a submit button); in the foot a link "Back to the site" to `/`.
2. Correct admin credentials start an admin session and take the admin to `/admin`.
3. Organizer credentials typed here are refused with the same generic message as a wrong password; admin credentials typed at `/sign-in` are refused likewise (AUTH-002).
4. Wrong credentials give one generic message that does not say whether the email or the password was wrong; after 10 failures for an email within 15 minutes further attempts are refused with 429.
5. The admin session is separate from an organizer session: signing in as admin does not sign the browser in as an organizer, and an organizer's session never reaches `/admin`.
6. Signing out ends the admin session.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/admin/sign-in` | It loads | The logo, photograph with its alt text, the card title, text and three points, the form and the "Back to the site" link show |
| AC-2 | A valid admin account | The right email and password are submitted | The admin lands on `/admin` |
| AC-3 | A valid organizer account | Its credentials are submitted here | The generic refusal shows and the visitor stays on `/admin/sign-in` |
| AC-4 | Wrong password for the admin email | It is submitted | The same generic message as for an unknown email |
| AC-5 | 10 failed attempts for an email in 15 minutes | An 11th with the right password | 429 |
| AC-6 | A browser signed in as an organizer | It opens `/admin` | It is sent to `/admin/sign-in` |
| AC-7 | `/admin/sign-in` | The visitor clicks "Back to the site" | The route becomes `/` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Wrong credentials | Unknown email or wrong password | 401 and one generic message |
| Not permitted | Signed-out or organizer-only session on any `/admin` page | Redirect to `/admin/sign-in`; no figure of the page is shown first |
| Upstream failure | The server cannot be reached | A message says sign-in could not be completed |

(The design draws no error text for this form; see open question 1.)

**Data touched** — reads the admin account (email, password hash) and writes an admin session.

**Requirement ADM-002 — Admin routes refuse everyone else**

*As the* owner, *I want* every admin page and admin figure to answer only an admin, *so that* no organizer or guest can read the overall numbers.

Behaviour:

1. The overview endpoint, and every endpoint behind the management lists' writes, answer 401 with no session and 403 with an organizer session.
2. The pages `/admin`, `/admin/meetups`, `/admin/responses`, `/admin/orders`, `/admin/venues`, `/admin/menu-items`, `/admin/drinks` show their content only to an admin; to anyone else they send the visitor to `/admin/sign-in`.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | No session | `GET` the overview figures | 401 |
| AC-2 | An organizer session | `GET` the overview figures | 403 |
| AC-3 | An admin session | `GET` the overview figures | 200 with figures |
| AC-4 | No session | `/admin/orders` is opened | The visitor lands on `/admin/sign-in` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | No session | 401 |
| Not permitted | Organizer session | 403 |

**Data touched** — none beyond ADM-001 and ADM-003.

**Requirement ADM-003 — Overview figures and charts**

*As an* admin, *I want to* see the product's figures at a glance, *so that* I know how it is used.

Behaviour:

1. `/admin` (title "Overview", in the page title "Chốt admin") shows four figure cards, each with an icon and, where drawn, a link to its list:
   - "Meetups": the number of meetups ever created, with the note "{n} in progress" (n = meetups not settled), linking to `/admin/meetups`;
   - "Organizers": the number of distinct organizers who created a meetup;
   - "Cups ordered": the total of cups over all orders, with the note "across {n} orders", linking to `/admin/orders`;
   - "Bills fully paid": settled meetups on which every person other than the payer is marked paid, with the note "of {n} settled". A meetup becomes settled only when everyone has paid (BILL-003 pt 4), so the two figures are equal in normal use and differ only for a row the admin set to settled in the management list without the ticks.
2. Three charts as ranked bar lists: "Meetups by month" (by the month of the locked time, or of the first proposed time when not locked), "Cups by kind of drink", "Meetups by venue" (the locked venue; meetups without one are not counted). A chart with nothing to show reads "Nothing yet".
3. The plan also asks for these figures, shown with the same card and bar-list pieces under the four cards (open question 2): meetups by status (Collecting answers, Time and venue locked, Orders locked, Settled); answers collected (survey responses); going / not going / no answer counts; "Outstanding", the VND still unpaid on bills (the total of shares of people other than the payer not marked paid, over meetups with a saved split); and meetups created per week.
4. Every figure is computed by the server over all records, not over one page of a list; counts update when the underlying records change (a reload shows them).
5. Money is shown in VND (`1.250.000 ₫`); weeks and months follow the Vietnam calendar (UTC+7), a week starting on Monday.
6. The page has the management layout: sidebar navigation with the groups "Meetups" (Meetups, Survey answers, Drink orders) and "Catalogue" (Venues, Menu items, Featured drinks) plus "Overview", brand logo and a "Back to the site" link.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 7 meetups of which 3 are settled | `/admin` loads as admin | The "Meetups" card shows 7 and "4 in progress" |
| AC-2 | 12 orders totalling 30 cups | The page loads | "Cups ordered" shows 30 and "across 12 orders" |
| AC-3 | 3 settled meetups, 2 with every share paid (the third was set to settled in the admin meetups list without ticks) | The page loads | "Bills fully paid" shows 2 and "of 3 settled" |
| AC-4 | Two organizers have created meetups | The page loads | "Organizers" shows 2 |
| AC-5 | 250 meetups exist | The page loads | "Meetups" shows 250 (not capped at a page size) |
| AC-6 | Orders of 4 coffee cups and 2 tea cups | The page loads | "Cups by kind of drink" ranks coffee 4 above tea 2 |
| AC-7 | No meetup has a locked venue | The page loads | "Meetups by venue" reads "Nothing yet" |
| AC-8 | A meetup is created | The admin reloads | "Meetups" has risen by one |
| AC-9 | Shares unpaid of 40.000 ₫ and 55.000 ₫ on a saved split | The page loads | "Outstanding" shows `95.000 ₫` |
| AC-10 | A slot `2026-12-31T23:30:00+07:00` | Meetups per week and per month are drawn | It counts in December and in the week of Monday 2026-12-28, not in January |
| AC-11 | Cards with a link | The admin clicks "Cups ordered" | The route becomes `/admin/orders` |
| AC-12 | `/admin` | It loads | The sidebar groups, items and the "Back to the site" link show |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Empty | No data for a chart | "Nothing yet" in that panel |
| Empty | No meetups at all | Cards show 0; charts read "Nothing yet" |
| Not permitted | Not an admin | ADM-002 |
| Upstream failure | The figures cannot be read | Open question 3 |

**Data touched** — reads meetups (status, slots, final slot, venue, organizer, bill fields, paid), responses (rsvp), orders (qty, item), menu items (kind), venues (name). Writes nothing.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Admin sign-in | `/admin/sign-in` — AdminSignIn (management palette) | ADM-001, ADM-002 | default |
| Admin overview | `/admin` — AdminHome / OverviewPage with BarList | ADM-002, ADM-003 | default; chart "Nothing yet" |
| Admin lists (6) | `/admin/*` lists | Not in this function (`data` module) | default (unchanged) |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | `/admin` figures answer within 800 ms at p95 over 10,000 meetups and 100,000 orders |
| Security | Admin credentials are never in the browser bundle; passwords stored hashed |
| Localisation | Money in VND; weeks and months on UTC+7 |
| Accessibility | Form fields labelled; figure cards and charts readable at 320 px with no horizontal page scroll |
| Privacy | Figures are aggregates; the overview shows no guest's name, dietary text or bank detail |

## 7. Dependencies and assumptions

- **Depends on:** `data` for the stored records and the owner session (DATA-004); `meetups`, `orders`, `billing` for the fields counted.
- **Assumption:** at least one admin account is created with the deployment (configured outside the site).

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. The design draws no error text for the admin sign-in form | An inline message above the submit button in the error colour | Stakeholder |
| 2. The design draws four cards and three charts; the plan lists more figures (status, answers, going/not going, outstanding VND, per week) | Add them to the same page using the existing card and bar-list pieces, under the drawn ones; nothing drawn is removed | Stakeholder |
| 3. The design draws no failure state for the overview | If the figures cannot be read the cards and charts show the "Nothing yet" wording rather than a made-up zero | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Admin sign-in and overview figures dashboard | ADM-001, ADM-002, ADM-003 | `test-cases/admin-sign-in-and-overview-figures-dashboard.md` |
