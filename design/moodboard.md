# Chốt — moodboard

Name: **Chốt** (the owner gave none; "chốt" is the word the brief itself keeps using — chốt giờ, chốt quán, chốt order — to lock a thing in). Working title "Một web app giúp nhóm" is not shown on the site.

The look is the owner's chosen template, **Violet Monster**: deep violet starfield ground, orange accent, semibold geometric sans, pill buttons, a left headline beside a 3×3 tile grid. This file says how a café-meetup app sits inside it.

## How the business fills the template

| Template device | What carries it here | Built by |
|---|---|---|
| TILE GRID (3×3, 14px radius, lighter violet) | Nine drinks a group actually orders (cà phê sữa đá, trà sữa, matcha…), one photograph per tile. The brief has no collectibles, so the monsters become the things the group collects into an order. | `components/DrinkFeature.tsx` (hero: one large square photograph of the lead drink with four tiles under it), `components/DrinkGrid.tsx` (the full 3×3, on the sign-in and sign-up pages), `data/drinks.json` |
| ORANGE RULE (2×18) | The small label above every page heading | `components/Eyebrow.tsx` |
| OUTLINED PILL | "Start a meetup" in the header, 1px orange outline | `components/SiteHeader.tsx` |
| STAR GLOW | Four-point star flares and bokeh on the violet ground, still | `components/Backdrop.tsx` |
| GLOWING SWOOSH | Gold and magenta streak across the hero's lower right corner, still | `components/Swoosh.tsx` |

Template order kept on the home page: header → hero → about (large tile + heading) → collections row (venues) → footer, with one extra band of the plum `#351365` between the row and the footer (the survey tally by time slot — the product's one real picture of itself).

What the template cannot make: the animated swoosh and twinkling stars (kept still, as briefed) and the wallet button (the hero button is a plain link to "Start a meetup").

## What moved from the template, and why

- **Face: Poppins → Be Vietnam Pro.** Same family of semibold geometric sans, but Poppins has no Vietnamese subset: every venue ("Hẻm 24"), drink ("Bạc xỉu") and the name itself ("Chốt") carries diacritics, and a fallback face would break the headline. Be Vietnam Pro (OFL, Google Fonts) is drawn for Vietnamese. Weights 400/500/600/700.
- **`--accent-ink` white → `#230B69`.** White on `#FF5A2A` is 3.1:1, below AA for a 15px button. Deep violet on the same orange is 5.1:1. The orange, the pill, its size and position are unchanged.
- **`--field-line` `#9C89EE`** (a field edge has to be 3:1 against the surface it sits on; the template gave none).
- Added tokens: `--accent-soft #351365`, `--tile #6C4FD8` (the lighter violet of the tiles), `--glow-gold`, `--glow-magenta` (the swoosh), `--size-body 15px`, `--size-small 12px`.
- Everything else is the template's: ground `#230B69`, surface `#4425B2`, ink white, ink-soft `#C9C0F0`, accent `#FF5A2A`, radius 14/8/pill, page 1180px, h1 46px / h2 34px / h3 20px / body 15px, weight 600, leading 1.2, tracking 0, card shadow `0 12px 28px rgba(0,0,0,.3)`.

## Motion (lively, chosen by the owner)

Load: the nine tiles pop in one after another (framer-motion, 0.5s each, 60ms apart, under a second in all) while the headline's words rise (SplitHeading). Reveals: every section arrives (scaffold). Hover: tiles and venue cards tilt under the pointer (`data-tilt`), the primary button leans to the pointer (`data-magnetic`), a venue's second picture shows on hover. Figures that are true counts of records count up (`data-count`). The about picture drifts a few percent (parallax). The one thing nothing else does: **the slot bars fill left to right, one after another, when the tally scrolls into view** — motion that says "votes arriving". Reduced motion: all of it stands still and whole. Stars and swoosh never move.

## THE PAGES NOBODY DREW

`/venues` — WHO: an organizer or a guest choosing where five to ten friends meet. FIRST SCREEN: the heading, a row of kind chips with the total count, and the first venue as a wide row (photograph left at half the width, name, area, three figures, two buttons); five venues are shown one to a row with their figures, never a grid for sixty. LOOK: ORANGE RULE over the heading; TILE GRID's rounded `--tile` frame holds each venue photograph; OUTLINED PILL is the "Plan a meetup here" button. FROM WHAT YOU LOOKED AT: https://baymard.com/mcommerce-usability/benchmark/mobile-page-types/product-list — opened; the gallery is behind a paywall and only its scope (581 mobile list pages) was visible, so nothing is taken from it beyond "a list is its own page type with its own card"; https://doodle.com/ — a plain left-aligned page with one dark pill action top right, copied as the single action per page.

`/venues/:id` — WHO: someone who picked a venue and wants to see what is on its menu and what it costs before inviting people. FIRST SCREEN: a large photograph gallery (about half the width, two pictures) beside the name, area, kind, three figures (cups from, group size, seats) and one orange button "Plan a meetup here". LOOK: ORANGE RULE under the kind label; TILE GRID frame (14px, `--tile`) around the gallery; STAR GLOW behind. Below: the menu as a ruled table (name, note, M, L — right-aligned tabular prices) grouped by kind, a SpecList of what the venue is good for, and the other four venues. FROM WHAT YOU LOOKED AT: https://baymard.com/mcommerce-usability/benchmark/mobile-page-types/product-page — opened, gated (616 mobile product pages is all the page shows), nothing taken; https://www.splitwise.com/ — a plain list with the label left and the figure right on one line, used for the menu rows.

`/split` — WHO: anyone at a table with a receipt, no account. FIRST SCREEN: the heading and the whole tool at once — bill, delivery, discount, tip inputs on the left, the three modes as pills, and the per-person amounts on the right with the group total — pre-filled with a sample table of five so it already shows numbers. LOOK: TILE GRID's rounded tiles hold the inputs and results; ORANGE RULE labels each group; OUTLINED PILL marks the chosen mode. FROM WHAT YOU LOOKED AT: https://www.splitwise.com/ — its "Add an expense" screen: one very large amount, a one-line "paid by you and split equally" and "($9.37/person)" under it, taken as the big per-person figure; its balances list with amounts right-aligned.

`/sign-in` — WHO: an organizer coming back. FIRST SCREEN: split in two — the form card on the left (email, name, button, a line that guests never need an account), and on the right the nine-tile drink grid at the same size as on the home page. LOOK: TILE GRID and STAR GLOW; ORANGE RULE over the heading. FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page — the split layout of the best shots: form on one half, a large picture on the other, one short line of what the account gives.

`/sign-up` — WHO: someone who wants to organize meetups. FIRST SCREEN: the same split as sign-in with a three-line list of what an organizer gets (invite link, lock time and venue, split the bill) beside the form. LOOK: ORANGE RULE, TILE GRID; OUTLINED PILL for "Sign in" instead. FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page — same; a reason to be there beside the two inputs.

`/meetups/new` — WHO: an organizer with a rough idea (a name, a few possible times, a few possible places). FIRST SCREEN: the form on the left in three ruled groups (what, when, where) and, on the right, the invite card the group will see, updating as they type. LOOK: TILE GRID's rounded tile is the invite card; ORANGE RULE labels the groups; ORANGE button. FROM WHAT YOU LOOKED AT: https://dribbble.com/search/checkout-page — the summary kept in view beside the form while it is filled in; https://doodle.com/ — a poll is made of date options added one at a time.

`/meetups` — WHO: an organizer with a meetup under way and a few in the past. FIRST SCREEN: the heading, the New meetup button, and the open meetups as large cards each showing its four steps with where it is now; history underneath as a table. LOOK: ORANGE RULE; STEP chips are OUTLINED PILLs, the current one filled orange. FROM WHAT YOU LOOKED AT: https://www.splitwise.com/ — the "you owe / owes you" status words set right-aligned on each row of a list.

`/meetups/:id` — WHO: the organizer reading the survey to choose a time. FIRST SCREEN: the invite link as one outlined pill with a copy button, and the slot tally as bars in a plum band, best slot first, with a "Lock this time" button. LOOK: the plum `#351365` band holds the bars; ORANGE RULE labels; OUTLINED PILL is the invite link. Then who is coming, reminders, calendar. FROM WHAT YOU LOOKED AT: https://doodle.com/ — a poll's options shown as rows with a count of yes per option; https://www.splitwise.com/ — the figure at the right of each row.

`/meetups/:id/orders` — WHO: the organizer who has to read out the order at the counter. FIRST SCREEN: a big cup count and total, a by-person / by-drink switch, and the Lock orders button. LOOK: TILE GRID's tiles hold each person's drinks; ORANGE RULE; the lock button is the orange pill. FROM WHAT YOU LOOKED AT: https://dribbble.com/search/checkout-page — an order summary as lines with quantity and right-aligned price and one total.

`/meetups/:id/split` — WHO: the organizer after the meetup with a receipt. FIRST SCREEN: inputs (bill, ship, discount, tip), three modes, each person's amount with a paid mark, and a QR card for the person selected. LOOK: TILE GRID tiles; OUTLINED PILL for the mode; ORANGE button for Mark as paid. FROM WHAT YOU LOOKED AT: https://www.splitwise.com/ — the settle-up screen: who pays whom, with one large amount and a clear mark when it is settled.

`/join/:code` — WHO: a friend who opened a link on a phone. No account. FIRST SCREEN: who invited them and to what, the proposed times as large tick tiles, and the name field; one orange button. LOOK: ORANGE RULE; tick tiles use the TILE GRID's rounded `--tile` squares; STAR GLOW. FROM WHAT YOU LOOKED AT: https://doodle.com/ — a poll answered by ticking options with your name above them.

`/join/:code/order` — WHO: a guest choosing a drink. FIRST SCREEN: the venue's menu as rows on the left; "Your order" on the right with lines, quantity, total and Send. LOOK: TILE GRID's tile is the order panel; ORANGE RULE labels the kinds. FROM WHAT YOU LOOKED AT: https://dribbble.com/search/checkout-page — persistent order summary with lines beside the choosing.

`/join/:code/pay` — WHO: a guest who owes a share. FIRST SCREEN: one very large amount, the line "to Linh for Old class reunion", the QR card and its status. LOOK: TILE GRID tile for the QR; ORANGE RULE. FROM WHAT YOU LOOKED AT: https://www.splitwise.com/ — the "You paid Earl E." screen with one large amount between two names.

`/habits` — WHO: a regular who wants to know their pattern. FIRST SCREEN: a person switch, four figures, and the free-time heat grid. LOOK: TILE GRID's tiles for each chart; ORANGE RULE; accent is the one fill colour of every bar. FROM WHAT YOU LOOKED AT: https://www.splitwise.com/ — "Spending by category" as plain bars with the amount at the right.

`/account` — WHO: an organizer saving a bank account once. FIRST SCREEN: bank form and reminder choice in two tiles. LOOK: TILE GRID tiles, ORANGE RULE. FROM WHAT YOU LOOKED AT: https://dribbble.com/search/login-page — one short form per tile and one clear button.

`/policies/returns`, `/policies/delivery`, `/policies/privacy`, `/policies/terms` — WHO: someone checking what the app does with money and data. FIRST SCREEN: the orange-rule label ("Policy · …"), the title at `--size-h1` on the page's own left edge, the "Last updated" day, then ruled rows — the heading of each section at the left, its words at a 60-character measure at the right, so the right half of the screen carries text, and at the right of the heading the other three policies as a ruled list of links; no photograph. LOOK: ORANGE RULE and the display type. FROM WHAT YOU LOOKED AT: https://doodle.com/ — a plain text page under the same header.

## COMMITMENTS

1. The first screen at 1440×790 is the template's: left column with an orange-rule label, a three-line 46px semibold white headline ("Plan the meetup. Order the drinks. Split the bill."), two lines of text and an orange pill button; right column a 3×3 grid of nine drink photographs in 14px-radius `#6C4FD8` tiles with 20px gaps.
2. The header is the template's: orange three-bar mark and "Chốt" at the left, five links with the current one orange, and a 1px orange outlined pill ("Start a meetup") at the right, at 1440 and 1920.
3. A 2×18 orange rule sits under a small label above every page heading (home, venues, split, meetups, join, habits, account, policies).
4. The violet ground carries faint four-point star flares and soft bokeh circles on every page, and a gold-and-magenta swoosh crosses the lower right of the home hero — all still.
5. One band of the plum `#351365` on the home page holds the survey tally by time slot, and the same plum holds the slot bars on the meetup page.
6. Cards and panels are 14px radius with the `0 12px 28px rgba(0,0,0,.3)` shadow; every button, chip and the nav pill is a full pill; inputs are 8px radius.
7. Motion: tiles pop in one after another on load; the headline's words rise; tiles and venue cards tilt under the pointer; the primary button leans to the pointer; the slot bars fill one after another when scrolled into view; counts count up. Nothing runs by itself; reduced motion stops all of it.
8. Money is VND through `formatPrice`, right-aligned with tabular figures; times are written on the Vietnam clock.
9. The TILE GRID comes back small on the inner pages: six drink photographs in 88px, 14px-radius tiles at the right of the heading on `/venues`, `/meetups`, `/split`, `/join/:code/order` and `/join/:code/pay` from 1024px up (`components/TileCluster.tsx`, used by `PageHead` and the two guest pages).

## What changed after the walk

- Hero tiles: `Sinh tố dâu` and `Soda chanh` had white backdrops that read as white boxes on the `#6C4FD8` tiles; both are now photographs on a red studio sweep and a dark bokeh ground, all nine in portrait.
- Dead corners: the venue row leads with its price set large at the top right; a meetup card carries its answered count at the right; the habits heat grid is larger and sits on the right beside the bars; the share panel splits into amount and drinks; `/meetups/new` shows what happens next under the invite card.
- `/venues/:id`: the gallery is square so both columns end together.

## What changed after TL's review

- `/meetups`: each open meetup is a two-column card (title, place and the step chips at the left; the answered count at 48px with a fill bar and the Open button in a column of its own at the right), so the right third of the first screen is used. The tile cluster and the step chips stay.
- `/habits`: the heat grid (left, 3fr) and "Who owes whom" (right, 2fr, names with amounts right-aligned) share the first screen; the drinks and venues bars sit side by side below. An empty heat-grid cell is a `--wash` square with a dot, so the grid shows its structure before anything is counted; on a phone the panel padding, gap and day labels are smaller and each label stays on one line.
- `/policies/*`: the label with the orange rule, the title at `--size-h1`, the left page edge, ruled rows of heading and words.
- One date style, through `lib/format.ts`: the weekday and the medium date (`Fri 25 Dec 2026`, `lib/when.ts` `dayLabel` / `slotLabel`) on the meetup page, the guest page, the reminders, the invite preview and the survey; a policy's `updated` is a day and is written with `formatDate(…, "medium")`; the management area's lists and forms use the same medium style.
- No `line-clamp` on a name or a note a visitor reads to decide (venue, meetup, history, invite preview, drink tiles, order sheet): the text wraps in full.
