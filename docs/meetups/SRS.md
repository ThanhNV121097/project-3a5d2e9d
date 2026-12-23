# SRS — Meetups (create, invite, survey, lock)

Module: `meetups`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers three functions: "Create a meetup and invite link: meetups", "Invite page: survey answers, RSVP, add to calendar: responses" and "Survey results by time slot and lock time and venue". Drink orders are in `orders`, bills in `billing`, personal statistics in `habits`.

## 1. Purpose

This module is the heart of Chốt: an organizer opens a meetup with proposed times and candidate venues and gets one invite link; friends open the link without an account and answer a short survey; the organizer reads the answers tallied per time slot, locks the best time and a venue, and everyone sees where and when, says "going" or "not going", and adds the event to their calendar. Without it there is no meetup for orders and bills to hang on.

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Organizer | Signed-in account (`auth`) who created the meetup | Create meetups; see and edit only their own; read the survey results; lock time and venue; choose the reminder channel |
| Guest | Anyone with the invite link, no account | Answer the survey once per name; change only their own answer; after the lock, say going or not going and add the event to a calendar |
| Other organizer | A signed-in organizer who did not create the meetup | Nothing on it: refused as if it did not exist |
| Admin | Operator (`admin`) | Reads and edits records through the management lists (`data`) |

## 3. Scope

**In scope**

- Create a meetup and invite link: meetups
- Invite page: survey answers, RSVP, add to calendar: responses
- Survey results by time slot and lock time and venue

**Out of scope**

- Creating the event in the organizer's Google Calendar and emailing guests an invite — AFTER LAUNCH: it needs an app registered in the owner's Google Cloud. The design draws it inside `AfterLaunch` ("Coming soon"); nothing connects (MTG-013).
- Sending the reminders (1 day and 1 hour before) by email or Zalo, and the "Send a test reminder" button — AFTER LAUNCH: it needs the owner's email and Zalo accounts. Only the choice of channel is saved here (MTG-012).
- Ordering drinks and locking orders — `orders` module. Bill and QR — `billing`. Habit statistics — `habits`.
- Sign-in — `auth`. The generic list/record API and its rate limit — `data`.
- Suggestions for a next time or venue — `habits` (HAB-007).
- Remembering a guest's drink and free times at the next meetup from the optional contact on another device — deliberately not built (open question 3).

## 4. Functional requirements

### 4.1 Create a meetup and invite link: meetups

**Requirement MTG-001 — Open a meetup**

*As an* organizer, *I want to* name a meetup, propose times and pick candidate venues, *so that* my group can answer.

Behaviour:

1. `/meetups/new` (signed-in only) shows the eyebrow "New meetup", the title "Open a meetup", the lede "Name it, propose a few times and pick the places you like. You get one link for the whole group.", and a form with "Name" (required, up to 80 characters), "What is it for?" (up to 300 characters), the section "When could it work?" with the lede "Add two or more. Your friends tick the ones they can make.", and the section "Where would you like to go?" with the lede "Pick up to three. You choose the final one after the survey.", and a primary button "Create the meetup".
2. Proposed times are rows of "Date" and "Time" with a remove button each ("Remove time") and a button "Add a time". The form starts with two rows: three days and four days from today at 15:00 and 10:00 Vietnam time. The last remaining row cannot be removed. At least 1 and at most 10 times are allowed; each must be unique and in the future on the Vietnam clock. The lede "Add two or more." is the approved wording and is kept as drawn; it invites two or more, but a meetup with one time is valid (open question 6).
3. Venues are chips, one per venue in the venues collection, in the owner's order. Up to three can be pressed; a fourth press does nothing. When the address has `?venue=<id>` that venue starts pressed. Zero candidate venues is allowed; the organizer then picks from all venues when locking.
4. Beside the form (below it on a phone) a live preview "What your friends will see" shows "{organizer} invited you to" followed by the typed name (placeholder "Your meetup's name"), the description, "Possible times" and "Possible places" as typed and picked, and a button-like "Answer in one minute". At 1024 px and up a panel "What happens next" lists: "You get one invite link to send to the group.", "Friends tick the times they can make. No account.", "You lock the time and venue, then everyone orders."
5. Pressing "Create the meetup" creates the meetup with status `polling`, the signed-in organizer as organizer, payer and first person, no bill, the split mode `orders` (labelled "By orders" on the split page, BILL-002), the organizer's saved reminder channel (`email` if none) and shows the invite-link screen of MTG-002.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A signed-in organizer | `/meetups/new` loads | The eyebrow, title, lede, fields, both section headings with ledes, the button, the preview and the "What happens next" panel show |
| AC-2 | The form | It loads on 2026-12-23 | Two time rows exist: 2026-12-26 15:00 and 2026-12-27 10:00 |
| AC-3 | One time row left | The organizer looks at its remove button | It is disabled |
| AC-4 | Two venue chips pressed | A third and a fourth are pressed | The third becomes pressed; the fourth does not |
| AC-5 | `/meetups/new?venue=hem-24` | It loads | The chip "Hem 24" (the venue's name) is pressed and appears under "Possible places" in the preview |
| AC-6 | The name field | "Friday drinks" is typed | The preview shows "Friday drinks" in place of the placeholder |
| AC-7 | A valid form | "Create the meetup" is pressed | A meetup exists with status polling, organizer = the signed-in name, people = [organizer], and the slots entered, each stored with the Vietnam offset (e.g. `2026-12-26T15:00:00+07:00`) |
| AC-8 | Name left empty | The form is submitted | Nothing is created and the browser asks for the name |
| AC-9 | Name of 81 characters, or description of 301 | It is submitted | Refused with 422 naming the field |
| AC-10 | A signed-out visitor | `/meetups/new` is opened | They are sent to `/sign-in?next=/meetups/new` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Invalid input | A time in the past, a repeated time, more than 10 times, more than 3 venues, a venue id that does not exist | Refused with 422 naming the field; nothing created |
| Boundary | Name of 80 characters; 10 times; 3 venues | Accepted |
| Not permitted | No organizer session | 401 |
| Upstream failure | The create call fails | The form stays filled in and a message says the meetup could not be created |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| title | text | yes | up to 80 |
| description | text | no | up to 300 |
| slots | list of times | yes | 1–10, unique, future, Vietnam offset |
| candidate_venues | list of venue ids | no | up to 3, each an existing venue |
| organizer, payer, people | text | system | the organizer's name |
| status | text | system | `polling` |
| reminder_channel | `email`/`zalo` | system | the organizer's saved choice |

**Requirement MTG-002 — Invite code and link**

*As an* organizer, *I want* a unique invite link to copy and send, *so that* friends can join without an account.

Behaviour:

1. On creation the server makes a unique invite code (the meetup's `code`, up to 20 characters): the title folded to lowercase letters and digits and cut to 12 characters, a hyphen and four random letters or digits, for example `sat-4k7x`; a title with no usable character uses `meetup`. A collision is retried with new random characters.
2. The page then shows the eyebrow "Ready", the title "Your invite link", the lede "Send it to the group chat. Friends open it on their phone, with no account.", the link as `/join/<code>` in a pill with a copy button "Copy link" that reads "Copied" for about two seconds after pressing, and two buttons "Open the meetup" (to `/meetups/:id`) and "Make another" (back to an empty form).
3. The code cannot be changed after creation.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A meetup titled "Saturday catch-up" | It is created | Its code matches `^[a-z0-9-]{1,12}-[a-z0-9]{4}$` and is at most 20 characters |
| AC-2 | A code already in use | A new meetup would get it | A different code is stored; no two meetups share a code |
| AC-3 | The invite screen | It shows | The eyebrow, title, lede, the link `/join/<code>`, "Copy link", "Open the meetup", "Make another" are present |
| AC-4 | The invite screen | "Copy link" is pressed | The full address (host plus `/join/<code>`) is on the clipboard and the button reads "Copied" |
| AC-5 | The invite screen | "Open the meetup" is pressed | The route becomes `/meetups/<id>` |
| AC-6 | The invite screen | "Make another" is pressed | An empty form shows |
| AC-7 | A meetup | Its code is sent in an edit | The code is unchanged |
| AC-8 | The invite link | A signed-out visitor opens `/join/<code>` | The invite page of MTG-004 shows |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Clipboard refused | The browser denies clipboard access | The button still reads "Copied" and the link stays visible to select |
| Title of only symbols | e.g. "☕☕" | The code starts with `meetup-` |

**Data touched** — meetups.code (system, unique, readonly).

**Requirement MTG-003 — My meetups and meetup history**

*As an* organizer, *I want to* see my meetups with the step each is on and my past ones, *so that* I can pick up where I left off.

Behaviour:

1. `/meetups` (signed-in) shows the eyebrow "Your meetups", the title "What is coming up", the lede "Every meetup you organize and the ones you took part in, with the step each one is on." (open question 1), the drink tiles "Drinks groups order most" and a primary button "New meetup".
2. It lists only meetups the signed-in organizer created and not yet settled, soonest first (by locked time, else first proposed time). Each card shows: the time in Vietnam time or "Time not locked yet", the title, the venue when locked, the four steps "Survey", "Time and venue", "Drinks", "Settle up" as a row with finished steps ticked and the current one filled (status polling → Survey, scheduled → Time and venue, orders-locked → Drinks, settled → Settle up), the number who answered the survey as `n / total` with "answered the survey" and a progress bar, and a button "Open" to `/meetups/:id`.
3. With none in progress the page shows the panel "Nothing in progress", "Start a meetup and send the link to the group." and a button "Start a meetup".
4. Settled meetups appear below, only when there is at least one, under the eyebrow "History" and the title "Past meetups", as a table (the history list) newest first, with the columns Date, Meetup, Venue, People, Bill and Status of the drawn history table. A meetup becomes settled only when every person other than the payer is marked paid (BILL-003 pt 4), so the Status of a settled row is "All paid"; the drawn "{n} still owe" / "1 still owes" can appear only on a settled row whose status or ticks the admin edited in the management lists.
5. An organizer never sees another organizer's meetup in either list, and cannot open it: `/meetups/:id` of another organizer's meetup shows "We could not find this meetup" and the API answers 404.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Organizer A has 2 open meetups, B has 1 | A opens `/meetups` | Two cards, none of B's |
| AC-2 | A meetup in status scheduled | Its card renders | "Time and venue" is the filled step and "Survey" is ticked |
| AC-3 | 3 of 5 people answered | The card renders | It shows `3 / 5`, "answered the survey" and a bar filled to 60% |
| AC-4 | A meetup with no locked time | The card renders | It shows "Time not locked yet" |
| AC-5 | A locked time `2026-12-26T15:00:00+07:00` | The card renders | The time is shown as 15:00 on the Vietnam clock |
| AC-6 | A has no open meetup | `/meetups` loads | "Nothing in progress" and a "Start a meetup" button show |
| AC-7 | A has one settled meetup | `/meetups` loads | "History" / "Past meetups" and a table row for it show |
| AC-8 | A has no settled meetup | `/meetups` loads | No history section shows |
| AC-9 | B's meetup id | A opens `/meetups/<that id>` | "We could not find this meetup" and a "Back to my meetups" button show |
| AC-10 | B's meetup id (a real meetup, not a sample) | A's session calls `GET /v1/meetups/<that id>` | 404 (DATA-003 pt 4); only a request that also carries B's invite code gets the public fields |
| AC-11 | A card | "Open" is pressed | The route becomes `/meetups/<id>` |
| AC-12 | Organizers A and B each have a meetup | A's session calls `GET /v1/meetups` | The list holds A's meetup and no meetup of B's |
| AC-13 | A settled meetup with every non-payer share ticked | The history table renders | Its Status reads "All paid" |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed out | Sent to `/sign-in?next=/meetups` |
| Not found | An id that does not exist or is another organizer's | The same "We could not find this meetup" state |
| Empty | No meetups at all | The "Nothing in progress" panel; no history |

**Data touched** — reads the organizer's own meetups (title, status, slots, final_slot, venue, people, bill_total) and the count of responses per meetup.

### 4.2 Invite page: survey answers, RSVP, add to calendar: responses

**Requirement MTG-004 — Invite page and survey**

*As a* guest, *I want to* open the invite link and answer a few short questions, *so that* the group can find a time.

Behaviour:

1. `/join/:code` needs no account. It shows the eyebrow "You are invited", the line "{organizer} invited you to", the meetup's title as `h1`, its description, and a row of three step pills "Answer", "Drinks", "Pay" (labelled "Your steps") linking to `/join/:code`, `/join/:code/order`, `/join/:code/pay`; the current one is filled.
2. While the meetup is collecting answers the survey form shows: "Your name" (required, up to 30), "Email or phone (optional)" (up to 80) with the hint "Leave one and your usual drink and free times are remembered at the next meetup.", the group "When are you free?" with the hint "Tick every time you can make." and one toggle per proposed time, shown as day and time on the Vietnam clock, "Which area suits you?" as chips (District 1, District 3, District 7, Bình Thạnh, Phú Nhuận, Anywhere), "Budget per drink" as chips (≤ 40.000 ₫, 40.000 ₫ – 60.000 ₫, 60.000 ₫ – 90.000 ₫, ≥ 90.000 ₫), "What do you usually drink?" (up to 80), "Allergies or things you avoid" (up to 120) and a primary button "Send my answers".
3. Sending stores the answer against the meetup, adds the name to the meetup's people if absent, and replaces the form by the confirmation: "Thanks, {name}", "Your answers are saved. We tell you when the time is locked.", "You are free" with the chosen times, "Only you can change your answers." and a button "Change my answers", which reopens the form filled with the saved values.
4. An invite link whose code matches no meetup shows `h1` "This invite link does not work" and "Ask the organizer for a new one."
5. The answers of one person are stored once per name per meetup: names are compared ignoring case and surrounding spaces. A name already answered from another device is refused (MTG-005).
6. Adding an answer without a session is rate limited as in DATA-005: one survey answer is one add request; changing it afterwards with the edit token is not an add. A time that is not one of the meetup's proposed times is refused.
7. Once the time is locked the survey is closed: the form is not shown and a write of survey fields is refused with 409 (the page shows MTG-006).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Meetup with code `sat-4k7x` collecting answers | A signed-out visitor opens `/join/sat-4k7x` | The eyebrow, "{organizer} invited you to", `h1`, steps and the form with every field label, hint and chip group show |
| AC-2 | The form | "Khanh" is typed, the first time is toggled, "Send my answers" is pressed | The confirmation "Thanks, Khanh" shows with the first time under "You are free" |
| AC-3 | The confirmation | "Change my answers" is pressed | The form shows with Khanh's saved values |
| AC-4 | Name left empty | The form is submitted | Nothing is stored and the browser asks for the name |
| AC-5 | A name of 31 characters | It is submitted | It is refused with 422 naming `name` |
| AC-6 | A time not in the meetup's slots | It is sent | 422 naming `free_slots` |
| AC-7 | `/join/nope` | It loads | "This invite link does not work" and "Ask the organizer for a new one." show |
| AC-8 | A guest answered | The meetup's people are read | The guest's name is in the list once, even after editing the answer twice |
| AC-9 | 20 add requests (answers, RSVP presses for new names or order sends) from one caller within an hour | A 21st add request is sent | 429 |
| AC-10 | The meetup is locked | A survey write is sent | 409 |
| AC-11 | The three steps | The guest presses "Drinks" | The route becomes `/join/sat-4k7x/order` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not found | Unknown code | The "does not work" state; no form |
| Invalid input | Over-long field, unknown time, unknown area or budget value | 422 naming the field; the form keeps what was typed |
| Rate limit | More than 20 adds an hour from one caller | 429 and a message to try later |
| Closed | The time is locked | 409; the page shows the locked plan |
| Upstream failure | The save fails | The confirmation is not shown and a message says the answers were not saved; the form keeps its values |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| meetup | reference | yes | the meetup of the code |
| name | text | yes | up to 30, unique per meetup ignoring case |
| free_slots | list of times | no | each one of the meetup's slots |
| area | text | no | one of the six areas, up to 60 |
| budget | text | no | `under-40`, `40-60`, `60-90`, `over-90` |
| favourite | text | no | up to 80 |
| dietary | text | no | up to 120; private (MTG-009) |
| rsvp | text | system | `pending` at first |
| contact | text | no | kept on the guest's device only (open question 3) |

**Requirement MTG-005 — Edit only your own answers**

*As a* guest, *I want* nobody else to be able to change my answers, *so that* the group's picture is true.

Behaviour:

1. The first time a name is used on a meetup the server gives the device a private edit token; it is kept on the guest's device and sent with every later write of that name's answer, RSVP or order (the same token serves the answer and the order of one person on one meetup).
2. A write that changes an existing answer without its token is refused with 403, whatever name is typed.
3. A guest never reads another guest's answer: following the read-visibility rule of DATA-003 pt 4, a guest's reading of responses returns only their own (by token) and the full set of answers is readable only by the meetup's organizer and the admin. A meetup's public fields, including `people`, stay readable with its invite code, so the "Who are you?" lists still work.
4. A name already answered on a meetup by a device with another token cannot be used to send a new answer: it is refused with 409 and the form shows a message saying someone with this name has already answered and to use a different name.
5. Deleting an answer is not offered to guests.
6. Guests write through the answer endpoint of this module, never the generic `PUT` (DATA-004 pt 4): a missing or wrong token on an existing answer answers 403, not 401 (a guest has no sign-in to be asked for).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Khanh answered on device 1 | Device 1 changes the answer | Saved |
| AC-2 | Khanh answered on device 1 | Device 2 sends a change for "Khanh" without the token | 403 and the stored answer is unchanged |
| AC-3 | Khanh answered on device 1 | Device 2 submits a new answer with the name " khanh " | 409 and a message asks for a different name |
| AC-4 | Two guests answered | Guest 1's device reads `GET /v1/responses?meetup=<id>` | Only guest 1's own answer is returned, `total` 1 |
| AC-5 | A guest's device | A generic `DELETE /v1/responses/<id>`, with or without the token | 401; the answer endpoint offers no delete |
| AC-6 | A guest | A write carries `rsvp` of another name's response | 403 |
| AC-7 | Khanh answered on device 1 | Device 1 sends its change as a generic `PUT /v1/responses/<id>` with the right token | 401 (the guest endpoint is the one that accepts the token) |
| AC-8 | A device with no token and no session | It reads `GET /v1/responses?meetup=<id>` of a real meetup | 200 with no items |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Missing or wrong token on an existing answer | 403, nothing changed |
| Lost token | The guest cleared their browser data | They cannot change the old answer; the organizer can see it; the guest uses a different name (open question 4) |
| Conflict | Two devices claim a free name at once | The first write wins; the second gets 409 |

**Data touched** — responses (all fields), edit token (kept hashed).

**Requirement MTG-006 — Locked invite page and Going / Not going**

*As a* guest, *I want to* see when and where it is on and say whether I am coming, *so that* the organizer knows.

Behaviour:

1. When the meetup's status is not `polling`, `/join/:code` shows, instead of the form, a panel with a lock icon and "It is on", the locked time large (HH:mm on the Vietnam clock) with the day name beneath (Mon … Sun), the venue name as a link to `/venues/:id` followed by its area, the calendar buttons (MTG-007), the question "Are you coming?" with two options "I am going" and "I cannot make it" (one pressed at a time), and two buttons "Order my drinks" to `/join/:code/order` and "See my share" to `/join/:code/pay`.
2. If this device is not yet known for the meetup, the panel is replaced by "Who are you?" with a selector "Choose your name" listing the meetup's people; choosing a name opens the locked panel for that name.
3. Pressing an option stores `going` or `not-going` on the guest's response; the guest may change it at any time while the meetup is not settled. A guest with no answer yet gets a response made by pressing an option (name only, other fields empty); that creation counts as one add request toward the rate limit (DATA-005 pt 2).
4. A guest who chose a name already answered from another device sees the plan and the buttons, but an RSVP press is refused with 403 (MTG-005) and the page says the name was answered on another device.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A locked meetup, Khanh's device | `/join/<code>` loads | "It is on", the time, day name, venue link and area, both RSVP options and both next-step buttons show; no survey form shows |
| AC-2 | The same page | "I am going" is pressed | Khanh's response has rsvp `going` and the option is shown pressed |
| AC-3 | Going | "I cannot make it" is pressed | rsvp becomes `not-going` |
| AC-4 | A device the meetup does not know | `/join/<code>` loads | "Who are you?" and "Choose your name" show |
| AC-5 | The selector | A name is chosen | The locked panel shows |
| AC-6 | An organizer reads the meetup | Khanh pressed going | The RSVP list shows Khanh as going (MTG-011) |
| AC-7 | The panel | "Order my drinks" is pressed | The route is `/join/<code>/order` |
| AC-8 | The panel | "See my share" is pressed | The route is `/join/<code>/pay` |
| AC-9 | Device 2 picks "Khanh" (answered on device 1) | It presses "I am going" | 403 and the stored RSVP is unchanged |
| AC-10 | A locked time `2026-12-26T15:00:00+07:00` and a device in UTC | The page renders | It shows 15:00 and "Sat" |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Wrong or missing token on an existing response | 403 |
| Settled | The meetup is settled | RSVP is read-only (409) |
| Not found | Unknown code | The "does not work" state (MTG-004) |

**Data touched** — responses.rsvp (`going`, `not-going`, `pending`).

**Requirement MTG-007 — Add to my calendar**

*As a* guest or the organizer, *I want to* put the locked event in my own calendar, *so that* I do not forget it.

Behaviour:

1. Wherever a locked time is shown (the guest's locked panel and the organizer's locked card) two buttons appear: "Download .ics" and "Google Calendar". They appear only when a time is locked.
2. "Download .ics" downloads `<code>.ics`: an event titled with the meetup's title, starting at the locked time, located at the venue's name, with the description as details.
3. "Google Calendar" opens Google Calendar's new-event page in a new tab, prefilled with the same title, time, place and details.
4. Neither button needs any key or account of the owner and each works for anyone; times are the same instant whatever the viewer's time zone.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A locked meetup | The guest's panel renders | Both buttons are present |
| AC-2 | A meetup still collecting answers | Its pages render | No calendar button shows |
| AC-3 | "Download .ics" | It is pressed | A file `<code>.ics` downloads whose summary equals the title, location equals the venue name and start equals 15:00 +07:00 for a slot at 15:00 +07:00 |
| AC-4 | "Google Calendar" | It is pressed | A new tab opens on a Google Calendar address carrying the title, the date and the place |
| AC-5 | A signed-out guest | Either button is pressed | It works with no sign-in |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not locked | No final time | Not applicable: the buttons are not shown |
| — | Other cases | Not applicable: the buttons are links built in the browser |

**Data touched** — reads title, description, code, final_slot, venue name.

### 4.3 Survey results by time slot and lock time and venue

**Requirement MTG-008 — The organizer's meetup page and results per time slot**

*As an* organizer, *I want to* read the answers tallied per proposed time, *so that* I can pick the best time.

Behaviour:

1. `/meetups/:id` (signed-in, own meetups only) shows the eyebrow "Meetup", the title as `h1`, the status line (Collecting answers, Time and venue locked, Orders locked or Settled), the description, and a panel with the invite link `/join/<code>` and its copy button ("Copy link" / "Copied") and two buttons "Drink orders" (to `/meetups/:id/orders`) and "Split and pay" (to `/meetups/:id/split`).
2. A panel "Who is free when" shows "{n} of {total} answered" (n = answers received, total = people on the meetup) and, while collecting answers, " · Choose a row to pick the time.", then one row per proposed time, in the order proposed: the time (Vietnam time), a "Best" badge on the best time(s), "{k} of {n} free" (k = answers whose free times include it, n = answers), a bar filled to k/n and the names of who is free.
3. The best time is the one most people can make; ties are all marked "Best" and the earliest of them is preselected. With nobody answered nothing is marked "Best".
4. While collecting answers a row can be chosen (pressed) to pick the time to lock; the chosen row is outlined. After the lock rows are read-only and the locked time is the selected one.
5. Four tiles summarise the answers: "Where people are" (areas ranked, top four, with counts), "Budget per drink" (budget ranges ranked, top four), "What people want" (favourite drinks ranked, top four) and "Allergies and diets" (MTG-009).
6. A meetup that does not exist or is not the signed-in organizer's shows `h1` "We could not find this meetup" and a button "Back to my meetups".
7. Meetup pages read live: an answer sent by a guest shows after a reload.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A meetup `m-sat` with 3 proposed times and 4 answers | The organizer opens it | The eyebrow, title, status "Collecting answers", copy link panel, two buttons and 3 rows show |
| AC-2 | Slot A free for 3 of 4, slot B for 1 of 4, slot C for 0 | The panel renders | A: "3 of 4 free" with "Best"; B: "1 of 4 free"; C: "0 of 4 free"; bars filled 75%, 25%, 0% |
| AC-3 | A and B both free for 3 of 4 | The panel renders | Both show "Best" and the earlier is preselected |
| AC-4 | No answers | The panel renders | No "Best" badge; the preselected time is none |
| AC-5 | 4 answers, 5 people | The panel renders | "4 of 5 answered" |
| AC-6 | Status polling | The panel renders | " · Choose a row to pick the time." follows the count |
| AC-7 | A row | It is pressed | It is outlined and the lock panel shows that time |
| AC-8 | Areas: District 1 ×3, District 7 ×1 | The tile renders | "Where people are" lists District 1 3, District 7 1 |
| AC-9 | Budget `40-60` ×2 | The tile renders | It lists "40.000 ₫ – 60.000 ₫" with 2 |
| AC-10 | A guest sends a new answer | The organizer reloads | The counts and bars include it |
| AC-11 | Another organizer's meetup id | `/meetups/<id>` | "We could not find this meetup" and "Back to my meetups" |
| AC-12 | The copy button | It is pressed | The full invite address is on the clipboard |
| AC-13 | Status scheduled | The panel renders | Rows are not selectable and the locked time is highlighted |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed out | Sent to `/sign-in?next=…` |
| Not found | Unknown or not own | The "could not find" state; the API answers 404 |
| Empty | No answers | Rows show 0-of-0 counts with empty bars; summary tiles list nothing ranked |

**Data touched** — reads the meetup, its responses (free_slots, area, budget, favourite, dietary, name).

**Requirement MTG-009 — Allergies visible to the organizer only**

*As a* guest, *I want* my allergies and diet to be seen only by the organizer, *so that* nobody is served what I cannot eat and nobody else reads it.

Behaviour:

1. The tile "Allergies and diets" on the organizer's page lists each person who gave a note, name then text, or "Nobody has mentioned any." when none did.
2. A guest's own confirmation and every other guest-facing page never show another guest's dietary text; the API does not return `dietary` of a response to anyone but its author, the meetup's organizer and the admin — and, following DATA-003 pt 4, does not return another guest's response at all.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Linh wrote "no peanuts" | The organizer opens the meetup | The tile lists "Linh no peanuts" |
| AC-2 | Nobody wrote a note | The tile renders | "Nobody has mentioned any." shows |
| AC-3 | Linh's note exists on a real meetup | Another guest's device reads `GET /v1/responses?meetup=<id>` | Linh's response is not returned at all, so no `dietary` of hers |
| AC-4 | Linh's note exists | Another organizer calls `GET /v1/responses/<Linh's response id>` and `GET /v1/meetups/<id>` | 404 on both; a list of that meetup's responses has no items |
| AC-5 | A sample response with a note (`r-sat-3`) | Anyone reads it | The record is returned without `dietary` (sample rule, DATA-003 pt 4) |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Any caller other than author, own organizer, admin | The field is absent from the answer |

**Data touched** — responses.dietary.

**Requirement MTG-010 — Lock this time and venue**

*As an* organizer, *I want to* lock one of the proposed times and a venue, *so that* everyone knows where to be.

Behaviour:

1. While collecting answers a panel "Lock the time and the venue" shows "Time" (the row picked in the results, or "—"), "Venue" as a selector with the placeholder "Choose a venue" listing the meetup's candidate venues (or all venues when none were proposed; the first is preselected), and a primary button "Lock time and venue". Until both a time and a venue are chosen the button is disabled and the hint "Pick a time in the results and a venue." shows.
2. Pressing the button sets the meetup's status to scheduled, saves the locked time and the venue, and replaces the panel by the locked card: a lock icon and "Locked in", the time large, the day name, the venue name linked to `/venues/:id` with its area, the line "Everyone who answered can see this. Drinks can be ordered now.", the calendar buttons (MTG-007) and the Google Calendar block of MTG-013.
3. Only the meetup's own organizer can lock. The server refuses a time that is not one of the proposed times (422 naming `final_slot`), a venue that does not exist (422 naming `venue`), and a lock of a meetup that is not collecting answers (409).
4. The lock cannot be undone from the screens.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | Collecting answers, one time picked | The panel renders | The title, "Time" shows the picked time, the selector shows the first candidate venue, and the button is enabled |
| AC-2 | No time picked and no best time | The panel renders | The button is disabled and "Pick a time in the results and a venue." shows |
| AC-3 | Slot B picked and venue "Hem 24" chosen | The button is pressed | Status is scheduled, `final_slot` is B and `venue` is Hem 24's id |
| AC-4 | After the lock | The page renders | The locked card shows "Locked in", the time, the day, the venue link and area, the line and the calendar buttons; no lock panel |
| AC-5 | Another organizer | Calls the lock | 404 |
| AC-6 | A time not among the proposed times | It is sent as `final_slot` | 422 naming `final_slot` |
| AC-7 | A meetup already scheduled | A second lock is sent | 409 |
| AC-8 | The guest page | It is opened after the lock | It shows the locked plan of MTG-006 |
| AC-9 | A venue id that does not exist | It is sent | 422 naming `venue` |
| AC-10 | A meetup with no candidate venues | The selector renders | It lists all venues |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Not the owner of the meetup | 404 (no sign it exists) |
| Invalid input | A time or a venue that is not allowed | 422 naming the field; the meetup stays collecting answers |
| Conflict | Two locks at once | The first wins; the second gets 409 |
| Upstream failure | The save fails | The locked card is not shown; a message says it could not be locked |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| final_slot | time | on lock | one of `slots` |
| venue | venue id | on lock | an existing venue |
| status | text | system | `polling` → `scheduled` |

**Requirement MTG-011 — Who is coming**

*As an* organizer, *I want to* see each person's Going / Not going, *so that* I know the head count.

Behaviour:

1. A panel "Who is coming" shows the summary "{going} going · {not} not going · {pending} waiting" and one row per person on the meetup (initial, name, state): "Going" with a tick, "Not going" with a cross, "No answer yet" with a clock. People without a response count as "No answer yet".
2. The list is read-only for the organizer; only each person changes their own answer (MTG-006).

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | 5 people: 2 going, 1 not going, 2 silent | The panel renders | "2 going · 1 not going · 2 waiting" and five rows with the right states |
| AC-2 | A person on the meetup with no response | The panel renders | "No answer yet" |
| AC-3 | A guest changes to "I cannot make it" | The organizer reloads | The person's row shows "Not going" and the summary updates |
| AC-4 | The organizer | Presses a row | Nothing changes; no control edits another's answer |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | The organizer tries to write another person's RSVP | 403 |
| Empty | No people | Not applicable: the organizer is always a person on the meetup |

**Data touched** — reads people and responses.rsvp.

**Requirement MTG-012 — Reminder channel**

*As an* organizer, *I want to* choose whether reminders go by email or Zalo, *so that* they reach my group in the way we use.

Behaviour:

1. A panel "Reminders" with the lede "Everyone gets a reminder before the meetup." shows: when the time is locked, two rows "1 day before" and "1 hour before" with the moments (the locked time minus 24 hours and minus one hour, on the Vietnam clock); before the lock, "Reminders are scheduled once the time is locked."
2. "Send by" offers two options, "Email" and "Zalo" (one selected, initially the organizer's account default); choosing one saves it on the meetup at once.
3. Sending reminders is AFTER LAUNCH: the design draws the button "Send a test reminder" inside `AfterLaunch` ("Coming soon"), disabled; no reminder is sent and nothing says one was.
4. Only the meetup's organizer can change the channel; a value other than `email` or `zalo` is refused with 422.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A meetup locked at `2026-12-26T15:00:00+07:00` | The panel renders | "1 day before" shows Fri 25 15:00 and "1 hour before" shows Sat 26 14:00 on the Vietnam clock |
| AC-2 | A meetup collecting answers | The panel renders | "Reminders are scheduled once the time is locked." shows and no times |
| AC-3 | Channel email | "Zalo" is pressed | It is pressed and a reload shows Zalo |
| AC-4 | The panel | It renders | "Send a test reminder" is inside a "Coming soon" label and cannot be pressed |
| AC-5 | A value `sms` | It is sent | 422 naming `reminder_channel` |
| AC-6 | Another organizer | Sends a channel change | 404 |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Upstream failure | The save fails | The previous option stays selected and a message says it was not saved |
| Sending | Reminders are due | Not applicable: AFTER LAUNCH, nothing is sent |

**Data touched** — meetups.reminder_channel (`email`, `zalo`).

**Requirement MTG-013 — Google Calendar event (shown, not connected)**

*As an* organizer, *I want to* see where the Google Calendar event and email invites will be, *so that* I know it is coming.

Behaviour:

1. In the locked card a block "Create the Google Calendar event" with the text "Puts the meetup in your Google Calendar and emails an invite to every guest." and a button "Create event and invite" is drawn inside `AfterLaunch`: shown at reduced strength, labelled "Coming soon", inert.
2. Nothing connects to Google, no key is asked for, nothing is created and nothing pretends it worked. The "Add to my calendar" buttons (MTG-007) are the working alternative.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A locked meetup | The locked card renders | The block, its title, text and button are shown with the label "Coming soon" |
| AC-2 | The block | The button is pressed | Nothing happens and no request is sent |
| AC-3 | A meetup collecting answers | The page renders | The block is not shown |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| — | — | Not applicable: nothing is connected; the block is inert |

**Data touched** — none.

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| New meetup | `/meetups/new` — NewMeetup, SlotFields, InvitePreview, NextSteps | MTG-001 | default |
| Invite link | NewMeetup `Done` ("Your invite link") | MTG-002 | default; "Copied" after pressing copy |
| My meetups | `/meetups` — Meetups, MeetupSummary, HistoryTable | MTG-003 | default; none in progress ("Nothing in progress"); history shown only when a settled meetup exists |
| Invite page | `/join/:code` — Join, GuestSteps, GuestSurvey | MTG-004, MTG-005 | survey form; saved confirmation; invite link does not work |
| Locked invite page | `/join/:code` — GuestLocked, WhoAmI | MTG-006, MTG-007 | who are you; locked plan |
| Meetup (organizer) | `/meetups/:id` — Meetup, SlotBars, SurveySummary, LockPanel, LockedCard, RsvpList, ReminderPanel | MTG-008 … MTG-013 | collecting answers (results and lock panel); locked (locked card); could not find |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | The organizer's meetup page shows its tally within 1 s at p95 for 200 answers on a 1 Mbps connection with a cold cache |
| Security | The invite code carries 4 random letters or digits beyond the title slug; edit tokens are stored hashed; every write checks the caller's ownership on the server |
| Privacy | A guest's name, free times, area, budget, favourite drink, allergies and RSVP are stored to find a time and serve drinks; allergies are visible only to the organizer; the optional email or phone stays on the guest's device |
| Localisation | All times on Asia/Ho_Chi_Minh; budgets in VND; day names Mon–Sun from the design |
| Accessibility | Time toggles and chips are buttons with `aria-pressed`; RSVP options are a radio group; every field labelled; keyboard operable |
| Responsive | Works at 320 px and up; no horizontal page scroll |

## 7. Dependencies and assumptions

- **Depends on:** `auth` (organizer session), `data` (records, rate limit, venues), `orders` and `billing` for the pages the guest's buttons lead to.
- **Assumption:** the guest's device keeps its edit token; clearing browser data loses the ability to edit the old answer.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. The My meetups lede says the list includes "the ones you took part in"; the plan says only the organizer's own | List only own meetups; the owner may reword the lede in the Studio | Stakeholder |
| 2. A guest claims a name by writing first; the organizer's own name can be claimed by a guest who has not signed in | Accept; the organizer can still see everything and the first claim wins | Stakeholder |
| 3. The optional contact on the survey promises memory at the next meetup, but no field stores it | Keep it on the device only; storing it on the server needs a schema change | TL / Stakeholder |
| 4. A guest who lost their device cannot edit their old answer | They use a different name; the organizer can edit nothing on their behalf | Stakeholder |
| 5. The design draws no error wording for a refused name, closed survey or failed save | A short inline message in the error colour near the control | Stakeholder |
| 6. The lede on the new-meetup form says "Add two or more." but one proposed time is allowed | Keep the approved wording; accept one to ten times; the owner may reword the lede in the Studio | Stakeholder |
| 7. The brief marks only the Google Calendar event AFTER LAUNCH, but sending the reminders by email or Zalo also needs the owner's email and Zalo accounts | Treat sending reminders as AFTER LAUNCH too: the channel is chosen and saved now (MTG-012), the "Send a test reminder" button is drawn inside `AfterLaunch`, nothing is sent and nothing says it was. The owner is asked for the keys once the site is online | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Create a meetup and invite link: meetups | MTG-001, MTG-002, MTG-003 | `test-cases/create-a-meetup-and-invite-link-meetups.md` |
| Invite page: survey answers, RSVP, add to calendar: responses | MTG-004, MTG-005, MTG-006, MTG-007 | `test-cases/invite-page-survey-answers-rsvp-add-to-calendar-responses.md` |
| Survey results by time slot and lock time and venue | MTG-008, MTG-009, MTG-010, MTG-011, MTG-012, MTG-013 | `test-cases/survey-results-by-time-slot-and-lock-time-and-venue.md` |
