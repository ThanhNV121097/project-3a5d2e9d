# SRS — Auth (organizer accounts)

Module: `auth`
Design: [View the approved design](http://localhost:9402)
Design system: `design/design-system.md`

> One file per module. Covers only the function "Organizer sign-up and sign-in". Admin sign-in is separate and belongs to the `admin` module. Guests who join by invite link never need an account.

## 1. Purpose

Organizers own meetups, bank details for the transfer QR, and a personal history, so they need their own account. This module gives each organizer sign-up, sign-in, a session that survives a reload, sign-out, and the Account page where they keep the bank account that receives money and their reminder choices. It replaces the design's localStorage mock session with a real one behind the same three names (`useSession`, `signIn`, `signOut`).

## 2. Actors

| Actor | Who they are | What they may do in this module |
|---|---|---|
| Visitor | Not signed in | Open `/sign-up` and `/sign-in`; is sent from a guarded page to `/sign-in` |
| Organizer | Signed-in account owner (role `organizer`) | Everything a visitor may, plus open `/account`, edit their own details, sign out |
| Guest | Joins by invite link, no account | Nothing in this module; never asked to sign in |
| Admin | Operator | Not an organizer account; signs in at `/admin/sign-in` (`admin` module) |

## 3. Scope

**In scope**

- Organizer sign-up and sign-in

**Out of scope**

- Admin sign-in and admin routes — `admin` module.
- Sign-in with Google or Facebook — deliberately not built: not in the brief.
- Password reset by email, email verification — deliberately not built: not in the brief, and sending email is an AFTER LAUNCH service.
- Sending reminders — the choices are saved here; sending is AFTER LAUNCH (see `meetups` MTG-012).
- Building the transfer QR for a guest — `billing` module; this module only stores the bank details.

## 4. Functional requirements

### 4.1 Organizer sign-up and sign-in

**Requirement AUTH-001 — Sign up**

*As a* visitor, *I want to* create an organizer account, *so that* I can run meetups.

Behaviour:

1. `/sign-up` shows the eyebrow "Start organizing", the title "Make an account to run meetups" (page `h1`), the lede "One account for everything you organize. The people you invite do not need one.", three perks with icons ("One invite link for the whole group", "Lock the time and the venue from the survey", "A transfer QR for every person's share"), and a panel of drink tiles labelled "Drinks groups order most".
2. The form has "Email" (required, valid address, up to 120 characters), "Your name" (optional, up to 60 characters; when empty the name is made from the email's first part, so `lan.tran@example.com` becomes "Lan Tran") and "Password" (8 to 60 characters), a primary button "Create account", and the line "Already have an account?" with a link "Sign in" to `/sign-in`.
3. On success the account exists, the visitor is signed in as an organizer and is taken to the `next` address when the page was opened with one, else `/meetups`.
4. The password is stored only as a salted hash; it is never returned by any endpoint or written to a log.
5. An email is unique regardless of letter case and surrounding spaces; a second sign-up with the same email is refused and no second account is made.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/sign-up` | It loads | The eyebrow, `h1`, lede, the three perks, the drink tiles, the fields "Email", "Your name", "Password", the button "Create account" and the "Sign in" link show |
| AC-2 | No account for lan@example.com | The visitor submits email, name "Lan" and an 8-character password | An account exists, the visitor is signed in and lands on `/meetups` |
| AC-3 | The visitor came from `/meetups/new` via the guard | They sign up | They land on `/meetups/new` |
| AC-4 | The name field is empty | They sign up with `lan.tran@example.com` | The account's name is "Lan Tran" |
| AC-5 | An account for lan@example.com exists | Someone signs up with `LAN@example.com ` | The sign-up is refused, no account is added |
| AC-6 | Any sign-up | The database is read | The stored password value differs from the typed password and is a salted hash |
| AC-7 | A 7-character password | The form is submitted | It is refused and the account is not created |
| AC-8 | `/sign-up` | The visitor clicks "Sign in" | The route becomes `/sign-in` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Duplicate email | The email already has an account | Refused with 409; a message above the button says an account with this email already exists; nothing changes |
| Invalid input | Email empty or malformed; password under 8 or over 60 characters | Refused with 422 naming the field; the browser's own required/format check stops an empty or malformed email first |
| Boundary | Email 120 characters, password 60 characters | Accepted; one more character is refused |
| Upstream failure | The server cannot be reached | A message above the button says the account could not be created; nothing is stored |

(The design draws no error text for the sign-up and sign-in forms; see open question 1.)

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| email | text | yes | up to 120 chars, unique case-insensitively |
| name | text | no | up to 60 chars; defaults from the email |
| password | text (stored hashed) | yes | 8 to 60 chars as typed |
| role | text | system | always `organizer` |

**Requirement AUTH-002 — Sign in**

*As an* organizer, *I want to* sign in with my own email and password, *so that* I see only my meetups.

Behaviour:

1. `/sign-in` shows the eyebrow "Welcome back", the title "Sign in to your meetups" (`h1`), the lede "Organizers sign in. Friends who only answer a survey or order a drink never need an account.", the drink tiles "Drinks groups order most", and the form: "Email", "Your name", "Password", a primary button "Sign in" and "No account yet?" with a link "Create one" to `/sign-up`.
2. "Your name" is shown as drawn, is optional and is not used to find or check the account.
3. On success the visitor is signed in and taken to the `next` address when there is one, else `/meetups`.
4. Wrong email or wrong password gives the same generic message ("Email or password is not right.") and does not say which was wrong; a response for an unknown email takes the same form as for a wrong password.
5. After 10 failed attempts for one email within 15 minutes further attempts for it are refused with 429 for the rest of the window, even with the right password.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | `/sign-in` | It loads | The eyebrow, `h1`, lede, tiles, the fields "Email", "Your name", "Password", the button "Sign in" and the link "Create one" show |
| AC-2 | A registered organizer | They submit the right email and password | They are signed in and land on `/meetups` |
| AC-3 | A registered organizer | They submit the right email and a wrong password | The message "Email or password is not right." shows and they stay on `/sign-in` |
| AC-4 | No account for x@example.com | Someone submits it with any password | The identical message shows |
| AC-5 | The name field holds "Somebody else" | A registered organizer signs in with the right credentials | They are signed in under their stored name, not "Somebody else" |
| AC-6 | 10 failed attempts for an email in 15 minutes | An 11th attempt with the right password | It is refused with 429 |
| AC-7 | `/sign-in` | The visitor clicks "Create one" | The route becomes `/sign-up` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Wrong credentials | Email unknown or password wrong | 401 and the single generic message; no hint which |
| Rate limit | More than 10 failures in 15 minutes for an email | 429 and a message to try again later |
| Not permitted | An admin's credentials typed at `/sign-in` | Refused with the generic message: admin credentials do not sign in here |
| Upstream failure | The server cannot be reached | A message says sign-in could not be completed; the visitor stays signed out |

**Data touched** — reads email, password hash, name, role.

**Requirement AUTH-003 — Session, sign-out and the route guard**

*As an* organizer, *I want to* stay signed in across reloads and be sent to sign-in only when I am not, *so that* my work is protected and convenient.

Behaviour:

1. The session survives a page reload and a new tab; it ends at sign-out or after 30 days without use.
2. `useSession()` returns the signed-in organizer's `email`, `name` and `role`, or `null`; every component using it redraws when it changes.
3. `/meetups`, `/meetups/new`, `/meetups/:id`, `/meetups/:id/orders`, `/meetups/:id/split`, `/habits` and `/account` are guarded: a signed-out visitor is sent to `/sign-in?next=<the address>` and, after signing in, back to that address.
4. Pages of the guest flow (`/join/:code`, `/join/:code/order`, `/join/:code/pay`), `/venues`, `/split` and the policies are never guarded.
5. Signing out ends the session on the server and the browser; a guarded page opened afterwards sends the visitor to `/sign-in`.
6. A guarded API call without a valid session answers 401.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A signed-in organizer | They reload `/meetups` | They stay signed in and the page shows |
| AC-2 | A signed-out visitor | They open `/habits` | They land on `/sign-in?next=/habits` |
| AC-3 | The same visitor | They sign in there | They land on `/habits` |
| AC-4 | A signed-out visitor | They open `/join/sat-4k7x` | The invite page shows; no sign-in is asked |
| AC-5 | A signed-in organizer | They click "Sign out" on `/account` | They land on `/` and `/meetups` now sends them to `/sign-in` |
| AC-6 | A session cookie cleared by sign-out | A guarded API call is made with it | 401 |
| AC-7 | A session unused for 31 days | The organizer opens `/meetups` | They are sent to `/sign-in` |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed-out visitor on a guarded page | Redirect to `/sign-in?next=…`; no content of the page is shown first |
| Expired session | The session has lapsed while the page is open | The next guarded call answers 401 and the visitor is sent to `/sign-in` |

**Data touched** — session (account, issued, last used).

**Requirement AUTH-004 — Account page**

*As an* organizer, *I want to* keep my bank account and reminder choices in one place, *so that* every bill's transfer QR and every reminder uses them.

Behaviour:

1. `/account` shows the title "Your account", the lede "Save the bank account that receives the money once. Every transfer QR code uses it.", the line "Signed in as" followed by the organizer's name, and a button "Sign out".
2. Panel "Bank account for QR codes": the text "Typed by you and used only to draw the QR codes on your bills. Codes follow the VietQR standard, so every Vietnamese banking app can scan them."; a "Bank" selector ("Choose a bank"), "Account number" (digits only, up to 20), "Account holder" (up to 60), a button "Save bank account" and, at 640 px and up, a preview QR labelled "Your code, without an amount". Saving shows "Saved".
3. Panel "Reminders": the text "How you and your guests are reminded before a meetup."; "Send by" with the choices "Email" and "Zalo"; the toggles "1 day before" and "1 hour before"; a button "Save reminders"; saving shows "Saved".
4. Only the signed-in organizer can read or change these details; they are kept on the server for the account, so they are the same on another device.
5. The account number is never shown as text to anyone but its owner; the QR for guests is specified in BILL-005.
6. The saved reminder channel is the default for meetups the organizer creates afterwards.

**Acceptance criteria**

| # | Given | When | Then |
|---|---|---|---|
| AC-1 | A signed-in organizer "Lan" | `/account` loads | The title, lede, "Signed in as Lan", "Sign out", both panels and their texts show |
| AC-2 | No bank saved | `/account` loads | The preview QR shows its missing-account state with "Add a bank account" |
| AC-3 | A bank, number 0123456789 and holder entered | They press "Save bank account" | "Saved" shows and, after a reload, the three values are still there |
| AC-4 | The number field | The organizer types "12ab34" | The field holds "1234" |
| AC-5 | A bank and number saved | The page renders at 1280 px | A VietQR preview shows under "Your code, without an amount" |
| AC-6 | Channel "Zalo" chosen and "1 hour before" toggled off | They press "Save reminders" | "Saved" shows and a reload shows the same choice |
| AC-7 | Organizer A saved bank details | Organizer B opens `/account` | B sees only B's values |
| AC-8 | The organizer | They press "Sign out" | They land on `/` signed out |

**Failure, boundary and permission behaviour**

| Case | Condition | Expected behaviour |
|---|---|---|
| Not permitted | Signed-out visitor | Sent to `/sign-in?next=/account` (AUTH-003) |
| Invalid input | Account number over 20 digits or holder over 60 characters | Refused with 422 naming the field; nothing saved |
| Upstream failure | The save request fails | "Saved" is not shown; a message says the save failed and the previous values stay |
| Empty | No bank saved | The preview QR shows its drawn missing-account state |

**Data touched**

| Field | Type | Required | Rule |
|---|---|---|---|
| bank | text (bank code) | no | one of the banks in the list |
| account number | digits | no | up to 20 digits |
| account holder | text | no | up to 60 chars |
| reminder channel | `email` or `zalo` | yes | default `email` |
| remind 1 day before | yes/no | yes | default yes |
| remind 1 hour before | yes/no | yes | default yes |

## 5. Screens

| Screen | Section in the design | Functions it serves | States that must exist |
|---|---|---|---|
| Sign up | `/sign-up` — AuthPage (signup) | AUTH-001 | default |
| Sign in | `/sign-in` — AuthPage (signin) | AUTH-002 | default |
| Account | `/account` — Account, QrCard | AUTH-003, AUTH-004 | default; QR preview ready; QR preview missing account; "Saved" confirmation after each save |

## 6. Non-functional requirements

| Area | Requirement |
|---|---|
| Security | Passwords hashed with a salted, slow hash; session cookie is HttpOnly and not readable by page scripts |
| Security | Sign-in failure responses for an unknown email and a wrong password are indistinguishable in text and status |
| Accessibility | Every field has a visible label tied to it; the submit button is reachable and operable by keyboard; autocomplete hints (`email`, `name`, `current-password`, `new-password`) are set |
| Privacy | Stored about an organizer: email, name, password hash, bank, account number, account holder and reminder choices — needed to sign in, draw QR codes and send reminders |

## 7. Dependencies and assumptions

- **Depends on:** `data` module for the shared server and database conventions; `billing` for using the bank details; `meetups` for the reminder default.
- **Assumption:** one role of organizer account exists; every signed-in organizer may create meetups.

| Open question | Proposed default | Who decides |
|---|---|---|
| 1. The design draws no error text for a refused sign-up or sign-in | An inline message above the button in the error colour, announced to screen readers, worded as in AUTH-001/002 | Stakeholder |
| 2. The plan says the Account page edits the user's name; the design shows the name only as "Signed in as" | Draw no new field; the name is the one given at sign-up | Stakeholder |
| 3. "Your name" on the sign-in form has no use once passwords are checked | Keep it as drawn, ignored | Stakeholder |

## 8. Traceability

| Plan item | Requirement ids | Test cases |
|---|---|---|
| Organizer sign-up and sign-in | AUTH-001, AUTH-002, AUTH-003, AUTH-004 | `test-cases/organizer-sign-up-and-sign-in.md` |
