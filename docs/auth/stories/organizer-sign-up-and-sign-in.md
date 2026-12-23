# Story — Organizer sign-up and sign-in

Module: `auth` · SRS: `docs/auth/SRS.md` (AUTH-001 … AUTH-004) · Plan item 3

## User story

As an **organizer**, I want to create my own account, sign in, stay signed in across reloads and keep my bank account and reminder choices on one Account page, so that I see only my meetups and every transfer QR and reminder uses my details. Guests who join by invite link never need an account.

## In scope

- `/sign-up` and `/sign-in` pages (AuthPage), real account creation and credential check on the server.
- Server session (opaque id in HttpOnly cookie, hash stored, 30 days idle expiry), sign-out, 401 on guarded API calls without a session.
- `RequireSignIn` guard on `/meetups`, `/meetups/new`, `/meetups/:id`, `/meetups/:id/orders`, `/meetups/:id/split`, `/habits`, `/account`, redirecting to `/sign-in?next=<address>` and back after sign-in.
- `useSession()`, `signIn`, `signOut` in `src/lib/session.ts` keep their names; the localStorage mock is replaced by the real session.
- Account page (`/account`): "Signed in as", "Sign out", the "Bank account for QR codes" panel (bank, number, holder, preview QR) and the "Reminders" panel (channel, 1 day / 1 hour toggles), stored on the server per account.
- Password stored as a salted bcrypt hash; email unique case-insensitively; sign-in failures limited to 10 per email per 15 minutes; sign-up limited to 10/hour per IP.
- Tables `accounts` and `sessions`, endpoints under `/v1` (sign-up, sign-in, sign-out, session read, account read/update).

## Out of scope

- Admin sign-in and admin routes (`admin` module); an admin's credentials are refused at `/sign-in`.
- Google/Facebook sign-in, password reset, email verification: not in the brief.
- Sending reminders and the Google Calendar event: AFTER LAUNCH; only the choices are saved.
- Building the guest transfer QR payload (`billing`, BILL-005); this story only stores bank details and draws the organizer's own preview.
- Editing the name on the Account page (no field drawn; name is the one given at sign-up).
- Using the saved reminder default when creating a meetup (`meetups` module).

## UI scope

Screens: Sign up, Sign in, Account (design's AuthPage and Account/QrCard). States: default; inline error message above the button (error colour, announced to screen readers) for duplicate email, wrong credentials, rate limit and unreachable server; QR preview ready and missing-account; "Saved" confirmation after each save; save-failed message. Guard shows no page content before redirecting. Tokens and shared classes only, no raw colours.

## Assumptions (decided)

- Error wording: sign-up duplicate "An account with this email already exists."; sign-up network failure "The account could not be created."; sign-in "Email or password is not right."; rate limit "Too many attempts. Try again later."; sign-in network failure "Sign-in could not be completed."; save failure "The save failed. Your previous values are kept."
- "Your name" on the sign-in form is kept as drawn and ignored.
- Password length is checked as typed (8–60); email trimmed and lowercased for uniqueness.
- Every signed-in organizer may create meetups.

## Acceptance criteria

**Sign-up (AUTH-001)**

- SC-1 [AUTH-001 AC-1]: `/sign-up` shows the eyebrow "Start organizing", `h1` "Make an account to run meetups", the lede, the three perks, the "Drinks groups order most" tiles, fields "Email", "Your name", "Password", the button "Create account" and the "Sign in" link.
- SC-2 [AUTH-001 AC-2]: Submitting a new email, name "Lan" and an 8-character password creates the account, signs the visitor in and lands on `/meetups`.
- SC-3 [AUTH-001 AC-3]: Signing up after being sent from `/meetups/new` by the guard lands on `/meetups/new`.
- SC-4 [AUTH-001 AC-4]: With an empty name, `lan.tran@example.com` produces the account name "Lan Tran".
- SC-5 [AUTH-001 AC-5]: Signing up with `LAN@example.com ` when lan@example.com exists is refused with 409, no account is added, and the message above the button says an account with this email already exists.
- SC-6 [AUTH-001 AC-6]: The stored password value differs from the typed one and is a salted hash; no endpoint response or log contains the password or hash.
- SC-7 [AUTH-001 AC-7]: A 7-character password is refused with 422 naming `password` and no account is created; 8 and 60 characters are accepted, 61 is refused.
- SC-8 [AUTH-001 AC-8]: Email of 120 characters is accepted and 121 refused with 422 naming `email`; a name over 60 characters is refused.
- SC-9 [AUTH-001 AC-8]: Clicking "Sign in" on `/sign-up` goes to `/sign-in`.
- SC-10 [AUTH-001 failure]: When the server cannot be reached the message "The account could not be created." shows and nothing is stored.

**Sign-in (AUTH-002)**

- SC-11 [AUTH-002 AC-1]: `/sign-in` shows the eyebrow "Welcome back", `h1` "Sign in to your meetups", the lede, the tiles, fields "Email", "Your name", "Password", button "Sign in" and the link "Create one".
- SC-12 [AUTH-002 AC-2]: A registered organizer with the right email and password is signed in and lands on `/meetups`, or on `next` when present.
- SC-13 [AUTH-002 AC-3]: Right email with a wrong password gives 401, shows "Email or password is not right." and stays on `/sign-in`.
- SC-14 [AUTH-002 AC-4]: An unknown email gives the identical status and message as a wrong password.
- SC-15 [AUTH-002 AC-5]: Typing "Somebody else" in "Your name" does not change the stored name; the session shows the stored name.
- SC-16 [AUTH-002 AC-6]: After 10 failed attempts for an email within 15 minutes, an 11th attempt with the right password gets 429 and the try-again-later message.
- SC-17 [AUTH-002 AC-7]: Clicking "Create one" goes to `/sign-up`.
- SC-18 [AUTH-002 failure]: An admin's credentials typed at `/sign-in` give the generic message.
- SC-19 [AUTH-002 failure]: When the server cannot be reached "Sign-in could not be completed." shows and the visitor stays signed out.

**Session, sign-out, guard (AUTH-003)**

- SC-20 [AUTH-003 AC-1]: A signed-in organizer reloading `/meetups` stays signed in and the page shows; the session is also present in a new tab.
- SC-21 [AUTH-003 AC-2]: A signed-out visitor opening `/habits` lands on `/sign-in?next=/habits` and no habits content shows first.
- SC-22 [AUTH-003 AC-3]: Signing in from that redirect lands on `/habits`.
- SC-23 [AUTH-003 AC-4]: A signed-out visitor opening `/join/sat-4k7x`, `/venues` or `/split` sees the page; no sign-in is asked.
- SC-24 [AUTH-003 AC-5]: "Sign out" on `/account` lands on `/`, and `/meetups` then redirects to `/sign-in`.
- SC-25 [AUTH-003 AC-6]: A guarded API call with a cleared, unknown or sign-out-revoked session cookie answers 401.
- SC-26 [AUTH-003 AC-7]: A session unused for 31 days is rejected; the organizer is sent to `/sign-in`.
- SC-27 [AUTH-003 failure]: A session that lapses while the page is open leads the next guarded call to 401 and a redirect to `/sign-in`.
- SC-28 [AUTH-003 NFR]: The session cookie is HttpOnly, SameSite=Lax, and not readable by page scripts; `useSession()` returns `email`, `name`, `role` or `null` and redraws its users on change.

**Account page (AUTH-004)**

- SC-29 [AUTH-004 AC-1]: For organizer "Lan", `/account` shows "Your account", the lede, "Signed in as Lan", "Sign out", and both panels with their texts.
- SC-30 [AUTH-004 AC-2]: With no bank saved the preview QR shows the missing-account state with "Add a bank account".
- SC-31 [AUTH-004 AC-3]: Bank, number 0123456789 and holder entered then "Save bank account" shows "Saved"; after a reload the three values remain.
- SC-32 [AUTH-004 AC-4]: Typing "12ab34" in "Account number" leaves "1234".
- SC-33 [AUTH-004 AC-5]: With a bank and number saved at 1280 px, a VietQR preview shows under "Your code, without an amount".
- SC-34 [AUTH-004 AC-6]: Choosing "Zalo", toggling off "1 hour before" and pressing "Save reminders" shows "Saved"; a reload (and another device) shows the same choice. Defaults for a new account are email, both toggles on.
- SC-35 [AUTH-004 AC-7]: Organizer B opening `/account` sees only B's values, never A's.
- SC-36 [AUTH-004 AC-8]: "Sign out" lands on `/` signed out.
- SC-37 [AUTH-004 failure]: An account number over 20 digits or holder over 60 characters is refused with 422 naming the field and nothing is saved.
- SC-38 [AUTH-004 failure]: If a save request fails "Saved" is not shown, the save-failed message shows and the previous values stay.

## Dependencies

- `data` story (plan item 2): shared server wiring, migrations convention and the data layer client; the `accounts`/`sessions` migration is this story's own.
- Scaffold packages `apikit`, `password`, `ratelimit`; no third-party account, key or dashboard step is needed.
- Later stories rely on this one: `meetups` (owner identity, reminder default), `billing` (stored bank details).
