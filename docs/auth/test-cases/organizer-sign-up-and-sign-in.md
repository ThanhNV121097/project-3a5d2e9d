# Test cases — Organizer sign-up and sign-in

Module: `auth` · Story: `docs/auth/stories/organizer-sign-up-and-sign-in.md` (SC-1 … SC-38) · SRS: `docs/auth/SRS.md` (AUTH-001 … AUTH-004) · Contract: `docs/architecture/services.md` §2.2, §2.3, §2.5, §2.7 and §3.3

**Risk level: high.** The function creates credentials, sessions and the bank details that receive money. Every failure path the story names has its own case, and each denial (signed-out visitor, wrong credentials, admin credentials at the organizer form, another organizer's account, duplicate email) is tested.

## Conventions

- `{{unique}}` is a token new on every run; the same value appears in every step of one case. Emails below are written with it.
- "Registered organizer" = an account made by `POST /v1/accounts` in the case's Given with email `lan.{{unique}}@example.com`, name `Lan`, password `Password-1`. Its wrong password is `Wrong-password-9`.
- "Signed-out browser" = a fresh browser context with no `chot_session` cookie.
- "Admin account" = the account the backend upserts at start from `ADMIN_EMAIL` / `ADMIN_PASSWORD`, used as `{{secret:ADMIN_EMAIL}}` and `{{secret:ADMIN_PASSWORD}}`.
- Arrangements: `set_db_state` (backdate `sessions.last_used_at`, delete a session row, rename the `accounts` table) and `set_db_available` (`false` makes the database refuse connections; the service answers 503 `UNAVAILABLE`; `true` restores it). Each case puts back what it changed.
- The business's clock reads `2026-12-23T09:00:00+07:00` in every case that depends on time.
- Sign-up requests (`POST /v1/accounts`) are limited to 10 per hour per client address. Each case that posts a sign-up over `fetch_url` sends its own `X-Forwarded-For` address; case AUTH-S-21 uses an address no other case uses and runs after every other sign-up of the run.
- Sign-in failures are limited per email, so each case uses its own email.
- Banks: `VCB` = Vietcombank, BIN `970436`, as listed by `GET /v1/banks`.

---

## Sign-up (AUTH-001)

**Scenario**: AUTH-S-01 — Sign-up page shows its copy and fields
**Given**: a signed-out browser.
**When**: the visitor opens `/sign-up`.
**Then**: the page shows the eyebrow "Start organizing"; the `h1` "Make an account to run meetups"; the lede "One account for everything you organize. The people you invite do not need one."; the three perks "One invite link for the whole group", "Lock the time and the venue from the survey" and "A transfer QR for every person's share"; the panel label "Drinks groups order most" with its drink tiles; the fields labelled "Email", "Your name" and "Password"; the button "Create account"; and the text "Already have an account?" with the link "Sign in".
Traces: SC-1 (AUTH-001 AC-1)
Check: render_url

**Scenario**: AUTH-S-02 — Sign-up form works from the keyboard and carries autocomplete hints
**Given**: a signed-out browser on `/sign-up`; `kb.{{unique}}@example.com` is not registered.
**When**: the visitor types the email into "Email" and `Password-1` into "Password", moves focus to "Create account" with Tab and presses Enter.
**Then**: the page moves to `/meetups` (the account is created and signed in). Before submitting, the "Email" input has `autocomplete="email"`, "Your name" has `autocomplete="name"`, "Password" has `autocomplete="new-password"`, and each input has a visible label associated with it.
Traces: SC-2 (AUTH-001 AC-2); SC-1 and SRS §6 Accessibility (autocomplete hints and labels)
Check: interact_page

**Scenario**: AUTH-S-03 — "Sign in" link on sign-up goes to sign-in
**Given**: a signed-out browser on `/sign-up`.
**When**: the visitor clicks the link "Sign in".
**Then**: the address becomes `/sign-in` and the `h1` reads "Sign in to your meetups".
Traces: SC-9 (AUTH-001 AC-8)
Check: interact_page

**Scenario**: AUTH-S-04 — A new organizer signs up and lands on /meetups
**Given**: a signed-out browser on `/sign-up`; `lan.{{unique}}@example.com` is not registered.
**When**: the visitor types `lan.{{unique}}@example.com` into "Email", "Lan" into "Your name", `Password-1` into "Password", and clicks "Create account".
**Then**: the address becomes `/meetups`; the page shows its own content and not the sign-in form; a reload of `/meetups` keeps the page (the visitor is signed in).
Traces: SC-2 (AUTH-001 AC-2)
Check: interact_page

**Scenario**: AUTH-S-05 — Sign-up after the guard's redirect lands on /meetups/new
**Given**: a signed-out browser opens `/meetups/new`, is sent to `/sign-in?next=/meetups/new`, and follows the link "Create one" from there; `kb2.{{unique}}@example.com` is not registered.
**When**: the visitor types the email, the name "Lan" and the password `Password-1`, and clicks "Create account".
**Then**: the address becomes `/meetups/new`. (If the link "Create one" drops the `next` address, this case fails, which is a finding against AUTH-001 pt 3.)
Traces: SC-3 (AUTH-001 AC-3)
Check: interact_page

**Scenario**: AUTH-S-06 — Empty name is made from the email's first part
**Given**: a signed-out browser on `/sign-up`; `lan.tran@{{unique}}.example.com` is not registered.
**When**: the visitor types the email, leaves "Your name" empty, types `Password-1` into "Password", clicks "Create account", then opens `/account`.
**Then**: the `/account` page shows "Signed in as Lan Tran".
Traces: SC-4 (AUTH-001 AC-4)
Check: interact_page

**Scenario**: AUTH-S-07 — Duplicate email typed in another letter case is refused on the page
**Given**: the registered organizer `lan.{{unique}}@example.com` exists; the visitor is on `/sign-up`, signed out.
**When**: the visitor types `  LAN.{{unique}}@Example.COM ` into "Email", `Password-1` into "Password", and clicks "Create account".
**Then**: the text "An account with this email already exists." shows above the "Create account" button; the message element carries `role="alert"` or `aria-live`; the address stays `/sign-up`; no second account is added (signing in as `lan.{{unique}}@example.com` with `Password-1` still reaches `/meetups`).
Traces: SC-5 (AUTH-001 AC-5)
Check: interact_page

**Scenario**: AUTH-S-08 — Duplicate email is refused with 409 EMAIL_TAKEN
**Given**: the registered organizer `lan.{{unique}}@example.com` exists.
**When**: `POST /v1/accounts` with body `{"email":"  LAN.{{unique}}@Example.COM ","name":"Other","password":"Password-2"}`.
**Then**: status `409`; body `{"error":{"code":"CONFLICT", "message", "details":[{"code":"EMAIL_TAKEN", …}], "request_id"}}`; no `Set-Cookie` header; `POST /v1/sessions` with the original email and `Password-1` still answers `200` with `name` "Lan".
Traces: SC-5 (AUTH-001 AC-5); contract (POST /v1/accounts, §2.3 CONFLICT)
Check: fetch_url

**Scenario**: AUTH-S-09 — The admin's email cannot be used to sign up
**Given**: the admin account exists.
**When**: `POST /v1/accounts` with `{"email":"{{secret:ADMIN_EMAIL}}","name":"Admin copy","password":"Password-1"}` (the admin's email typed in upper case with a trailing space).
**Then**: status `409`, code `CONFLICT`, detail code `EMAIL_TAKEN`; no account is created.
Traces: SC-5 (AUTH-001 AC-5); contract (POST /v1/accounts: "including the admin's")
Check: fetch_url

**Scenario**: AUTH-S-10 — The sign-up response never carries the password or its hash
**Given**: `pw.{{unique}}@example.com` is not registered; the request sends an `X-Forwarded-For` address no other case uses.
**When**: `POST /v1/accounts` with `{"email":"pw.{{unique}}@example.com","name":"Pw","password":"Password-1"}`.
**Then**: status `201`; the response body contains neither `Password-1` nor any string beginning `$2a$` or `$2b$` (a bcrypt hash), and no `password` or `password_hash` key.
Traces: SC-6 (AUTH-001 AC-6; AUTH-001 pt 4)
Check: fetch_url

**Scenario**: AUTH-S-11 — A 7-character password is refused and no account is created
**Given**: `short.{{unique}}@example.com` is not registered.
**When**: `POST /v1/accounts` with `{"email":"short.{{unique}}@example.com","name":"Short","password":"Passwo1"}` (7 characters), then `POST /v1/sessions` with the same email and password.
**Then**: the first answers `422` with code `VALIDATION_FAILED` and detail `{"field":"password","code":"TOO_SHORT"}`; the second answers `401` with `UNAUTHENTICATED` and detail `INVALID_CREDENTIALS`, so no account exists.
Traces: SC-7 (AUTH-001 AC-7)
Check: fetch_url

**Scenario**: AUTH-S-12 — Password of 8 and 60 characters is accepted, 61 is refused
**Given**: three unregistered emails `pw8.{{unique}}@example.com`, `pw60.{{unique}}@example.com` and `pw61.{{unique}}@example.com`.
**When**: `POST /v1/accounts` for each, with a password of exactly 8, exactly 60 and exactly 61 letters and digits.
**Then**: the first two answer `201`; the third answers `422` `VALIDATION_FAILED` with detail `{"field":"password","code":"TOO_LONG"}` and creates no account.
Traces: SC-7 (AUTH-001 AC-7 boundary)
Check: fetch_url

**Scenario**: AUTH-S-13 — Email of 120 characters is accepted, 121 is refused
**Given**: two unregistered, valid emails built with `{{unique}}` in the local part: one of exactly 120 characters, one of exactly 121 characters.
**When**: `POST /v1/accounts` for each with password `Password-1`.
**Then**: the 120-character email answers `201`; the 121-character email answers `422` `VALIDATION_FAILED` with detail `{"field":"email","code":"TOO_LONG"}`.
Traces: SC-8 (AUTH-001 data touched: email up to 120 characters)
Check: fetch_url

**Scenario**: AUTH-S-14 — Name of 60 characters is accepted, 61 is refused
**Given**: two unregistered emails `nm60.{{unique}}@example.com` and `nm61.{{unique}}@example.com`.
**When**: `POST /v1/accounts` with a 60-character name for the first and a 61-character name for the second, password `Password-1`.
**Then**: the first answers `201`; the second answers `422` `VALIDATION_FAILED` with detail `{"field":"name","code":"TOO_LONG"}` and creates no account.
Traces: SC-8 (AUTH-001 data touched: name up to 60 characters)
Check: fetch_url

**Scenario**: AUTH-S-15 — Sign-up while the database refuses connections shows the message and stores nothing
**Given**: a signed-out browser on `/sign-up`; `down.{{unique}}@example.com` is not registered; `set_db_available` is `false`.
**When**: the visitor types the email, the name "Lan" and `Password-1`, and clicks "Create account". Then `set_db_available` is set to `true` and `POST /v1/sessions` is sent with the same email and `Password-1`.
**Then**: the text "The account could not be created." shows above the button; the address stays `/sign-up`; the sign-in request answers `401` `INVALID_CREDENTIALS`, so nothing was stored.
Traces: SC-10 (AUTH-001 failure: upstream failure)
Check: interact_page

**Scenario**: AUTH-S-16 — Sign-up and sign-in answer 503 UNAVAILABLE while the database refuses connections
**Given**: `set_db_available` is `false`; `avail.{{unique}}@example.com` is not registered.
**When**: `POST /v1/accounts` with `{"email":"avail.{{unique}}@example.com","name":"Av","password":"Password-1"}`, then `POST /v1/sessions` with `{"email":"avail.{{unique}}@example.com","password":"Password-1"}`. Then `set_db_available` is set to `true` and the sign-up is sent again.
**Then**: both first requests answer `503` with code `UNAVAILABLE` in the error envelope (`message`, `request_id`; no SQL, host or path in it) and neither sets a `Set-Cookie` header; after the restore the sign-up answers `201`.
Traces: SC-10 and SC-19 (AUTH-001 and AUTH-002 failure: upstream failure); contract (§2.3 UNAVAILABLE)
Check: fetch_url

**Scenario**: AUTH-S-17 — A sign-up returns the account and sets the session cookie
**Given**: `shape.{{unique}}@example.com` is not registered; the request sends an `X-Forwarded-For` address no other case uses.
**When**: `POST /v1/accounts` with `{"email":"  Shape.{{unique}}@EXAMPLE.com ","name":"Lan","password":"Password-1"}`.
**Then**: status `201`; the body is exactly `{"account":{"email":"shape.{{unique}}@example.com","name":"Lan","role":"organizer"}}` (email trimmed and lower-cased); a `Set-Cookie` header sets `chot_session` with a value, `HttpOnly`, `SameSite=Lax` and `Path=/`.
Traces: SC-2 (AUTH-001 AC-2); contract (POST /v1/accounts success)
Check: fetch_url

**Scenario**: AUTH-S-18 — A sign-up that sends `role` is refused with 400
**Given**: `role.{{unique}}@example.com` is not registered.
**When**: `POST /v1/accounts` with `{"email":"role.{{unique}}@example.com","name":"Role","password":"Password-1","role":"admin"}`, then `POST /v1/sessions` with the same email and password.
**Then**: the sign-up answers `400`, code `MALFORMED_REQUEST`, detail `{"field":"role","code":"UNKNOWN_FIELD"}`; the sign-in answers `401` `INVALID_CREDENTIALS`, so no account was created.
Traces: SC-2 (AUTH-001 data touched: role is system-set); contract (§2.5 undefined field → 400)
Check: fetch_url

**Scenario**: AUTH-S-19 — A sign-up body that is not a JSON request is refused with 400
**Given**: `ct.{{unique}}@example.com` is not registered.
**When**: `POST /v1/accounts` twice: first with `Content-Type: text/plain` and a valid JSON body; second with `Content-Type: application/json` and the body `{"email": "ct.{{unique}}@example.com", "password": ` (cut off, invalid JSON).
**Then**: both answer `400` with code `MALFORMED_REQUEST`; no account is created.
Traces: SC-2 (AUTH-001 AC-2 failure path); contract (§2.1 wrong Content-Type and §2.5 malformed JSON → 400)
Check: fetch_url

**Scenario**: AUTH-S-20 — Empty, malformed or missing sign-up fields are refused with 422 naming the field
**Given**: no account is created by these requests.
**When**: `POST /v1/accounts` three times: (a) `{"email":"","name":"A","password":"Password-1"}`; (b) `{"email":"lan@","name":"A","password":"Password-1"}`; (c) `{"email":"nopw.{{unique}}@example.com","name":"A"}`.
**Then**: (a) `422` `VALIDATION_FAILED` with detail `{"field":"email","code":"REQUIRED"}`; (b) `422` with detail `{"field":"email","code":"INVALID_FORMAT"}`; (c) `422` with detail `{"field":"password","code":"REQUIRED"}`. Each names only its field and creates no account.
Traces: SC-7 and SC-8 (AUTH-001 failure: invalid input, email empty or malformed)
Check: fetch_url

**Scenario**: AUTH-S-21 — The 11th sign-up in an hour from one client address is refused with 429
**Given**: a client address `203.0.113.77` that no other case uses (set in `X-Forwarded-For`); ten sign-ups from it have answered `201`, with the unregistered emails `rl1.{{unique}}@example.com` … `rl10.{{unique}}@example.com`.
**When**: an eleventh `POST /v1/accounts` from the same address with `rl11.{{unique}}@example.com`.
**Then**: status `429`, code `RATE_LIMITED`, a `Retry-After` header with a positive number of seconds; no account is created for `rl11.{{unique}}@example.com`.
Traces: contract (POST /v1/accounts, §2.7: 10 sign-ups per hour per client address); story In scope (sign-up limited to 10/hour per IP)
Check: fetch_url

---

## Sign-in (AUTH-002)

**Scenario**: AUTH-S-22 — Sign-in page shows its copy and fields
**Given**: a signed-out browser.
**When**: the visitor opens `/sign-in`.
**Then**: the page shows the eyebrow "Welcome back"; the `h1` "Sign in to your meetups"; the lede "Organizers sign in. Friends who only answer a survey or order a drink never need an account."; the panel label "Drinks groups order most" with its tiles; the fields "Email", "Your name" and "Password"; the button "Sign in"; the text "No account yet?" with the link "Create one".
Traces: SC-11 (AUTH-002 AC-1)
Check: render_url

**Scenario**: AUTH-S-23 — A registered organizer signs in and lands on /meetups
**Given**: the registered organizer `lan.{{unique}}@example.com` exists; a signed-out browser on `/sign-in`.
**When**: the visitor types `lan.{{unique}}@example.com` into "Email", `Password-1` into "Password", and clicks "Sign in".
**Then**: the address becomes `/meetups`; the sign-in form is no longer shown.
Traces: SC-12 (AUTH-002 AC-2)
Check: interact_page

**Scenario**: AUTH-S-24 — Right email with a wrong password shows the generic message on the page
**Given**: the registered organizer `lan.{{unique}}@example.com` exists; a signed-out browser on `/sign-in`.
**When**: the visitor types the email into "Email", `Wrong-password-9` into "Password", and clicks "Sign in".
**Then**: the text "Email or password is not right." shows above the "Sign in" button with `role="alert"` or `aria-live`; the address stays `/sign-in`; the visitor is signed out (`GET /v1/sessions/current` returns `null`).
Traces: SC-13 (AUTH-002 AC-3)
Check: interact_page

**Scenario**: AUTH-S-25 — Wrong password is refused with 401 INVALID_CREDENTIALS and no cookie
**Given**: the registered organizer `lan.{{unique}}@example.com` exists.
**When**: `POST /v1/sessions` with `{"email":"lan.{{unique}}@example.com","password":"Wrong-password-9"}`.
**Then**: status `401`; code `UNAUTHENTICATED`; detail `INVALID_CREDENTIALS`; message "Email or password is not right."; no `Set-Cookie` header.
Traces: SC-13 (AUTH-002 AC-3); contract (POST /v1/sessions, §2.3)
Check: fetch_url

**Scenario**: AUTH-S-26 — An unknown email answers exactly as a wrong password does
**Given**: `nobody.{{unique}}@example.com` is not registered; the registered organizer `lan.{{unique}}@example.com` exists.
**When**: `POST /v1/sessions` with `{"email":"nobody.{{unique}}@example.com","password":"Wrong-password-9"}`, then the same request for `lan.{{unique}}@example.com` with `Wrong-password-9`.
**Then**: both answer `401` with code `UNAUTHENTICATED`, detail `INVALID_CREDENTIALS` and message "Email or password is not right."; the two bodies are identical apart from `request_id`; neither sets a cookie.
Traces: SC-14 (AUTH-002 AC-4); SRS §6 (identical responses)
Check: fetch_url

**Scenario**: AUTH-S-27 — An unknown email shows the same message on the page
**Given**: `nobody2.{{unique}}@example.com` is not registered; a signed-out browser on `/sign-in`.
**When**: the visitor types `nobody2.{{unique}}@example.com` into "Email", `Wrong-password-9` into "Password", and clicks "Sign in".
**Then**: the text "Email or password is not right." shows; the address stays `/sign-in`.
Traces: SC-14 (AUTH-002 AC-4)
Check: interact_page

**Scenario**: AUTH-S-28 — "Your name" on sign-in is ignored; the stored name is shown
**Given**: the registered organizer `lan.{{unique}}@example.com` exists with name "Lan"; a signed-out browser on `/sign-in`.
**When**: the visitor types "Somebody else" into "Your name", the email into "Email", `Password-1` into "Password", clicks "Sign in", then opens `/account`.
**Then**: `/account` shows "Signed in as Lan" and does not show "Somebody else".
Traces: SC-15 (AUTH-002 AC-5)
Check: interact_page

**Scenario**: AUTH-S-29 — A sign-in request that sends `name` is refused with 400
**Given**: the registered organizer `lan.{{unique}}@example.com` exists.
**When**: `POST /v1/sessions` with `{"email":"lan.{{unique}}@example.com","password":"Password-1","name":"Somebody else"}`.
**Then**: status `400`; code `MALFORMED_REQUEST`; detail `{"field":"name","code":"UNKNOWN_FIELD"}`; no `Set-Cookie` header; the stored name is still "Lan".
Traces: SC-15 (AUTH-002 AC-5); contract (§3.3 POST /v1/sessions takes `{"email","password"}`; §2.5)
Check: fetch_url

**Scenario**: AUTH-S-30 — Eleventh attempt with the right password is refused with 429
**Given**: the registered organizer `rl.{{unique}}@example.com` exists with password `Password-1`.
**When**: `POST /v1/sessions` ten times with `Wrong-password-9`, then once more with `Password-1`.
**Then**: the ten wrong attempts each answer `401` `INVALID_CREDENTIALS`; the eleventh answers `429` with code `RATE_LIMITED` and a `Retry-After` header; no `Set-Cookie` header is sent.
Traces: SC-16 (AUTH-002 AC-6); contract (§2.7: 10 failures in 15 minutes, even with the right password)
Check: fetch_url

**Scenario**: AUTH-S-31 — Nine failed attempts do not block the right password
**Given**: the registered organizer `rl9.{{unique}}@example.com` exists with password `Password-1`.
**When**: `POST /v1/sessions` nine times with `Wrong-password-9`, then once with `Password-1`.
**Then**: the nine wrong attempts answer `401`; the right password answers `200` with `{"account":{"email":"rl9.{{unique}}@example.com","name":"Lan","role":"organizer"}}` and a `Set-Cookie` header.
Traces: SC-16 (AUTH-002 AC-6 boundary: the limit starts after 10 failures)
Check: fetch_url

**Scenario**: AUTH-S-32 — Blocked sign-in shows the try-again message on the page
**Given**: the registered organizer `blk.{{unique}}@example.com` exists; ten failed attempts for it were made in the last 15 minutes; a signed-out browser on `/sign-in`.
**When**: the visitor types the email into "Email", `Password-1` into "Password", and clicks "Sign in".
**Then**: the text "Too many attempts. Try again later." shows above the button; the address stays `/sign-in`; the visitor is signed out.
Traces: SC-16 (AUTH-002 AC-6; AUTH-002 failure: rate limit)
Check: interact_page

**Scenario**: AUTH-S-33 — "Create one" goes to sign-up
**Given**: a signed-out browser on `/sign-in`.
**When**: the visitor clicks the link "Create one".
**Then**: the address becomes `/sign-up` and the `h1` reads "Make an account to run meetups".
Traces: SC-17 (AUTH-002 AC-7)
Check: interact_page

**Scenario**: AUTH-S-34 — Admin credentials are refused at the organizer sign-in with 401
**Given**: the admin account exists.
**When**: `POST /v1/sessions` with `{"email":"{{secret:ADMIN_EMAIL}}","password":"{{secret:ADMIN_PASSWORD}}"}`.
**Then**: status `401`; code `UNAUTHENTICATED`; detail `INVALID_CREDENTIALS`; message "Email or password is not right."; no `chot_session` cookie is set.
Traces: SC-18 (AUTH-002 failure: not permitted); contract (POST /v1/sessions: admin accounts refused like a wrong password)
Check: fetch_url

**Scenario**: AUTH-S-35 — Admin credentials typed on the organizer sign-in page show the generic message
**Given**: the admin account exists; a signed-out browser on `/sign-in`.
**When**: the visitor types `{{secret:ADMIN_EMAIL}}` into "Email", `{{secret:ADMIN_PASSWORD}}` into "Password", and clicks "Sign in".
**Then**: the text "Email or password is not right." shows; the address stays `/sign-in`; the visitor is not signed in (`GET /v1/sessions/current` returns `null`).
Traces: SC-18 (AUTH-002 failure: not permitted)
Check: interact_page

**Scenario**: AUTH-S-36 — Sign-in while the database refuses connections shows the message and keeps the visitor signed out
**Given**: the registered organizer `lan.{{unique}}@example.com` exists; a signed-out browser on `/sign-in`; `set_db_available` is `false`.
**When**: the visitor types the email and `Password-1`, and clicks "Sign in". Then `set_db_available` is set to `true` and the page is reloaded.
**Then**: the text "Sign-in could not be completed." shows above the button; the address stays `/sign-in`; after the reload `GET /v1/sessions/current` returns `{"account": null}`.
Traces: SC-19 (AUTH-002 failure: upstream failure)
Check: interact_page

**Scenario**: AUTH-S-37 — A sign-in with an empty email or password is refused with 422
**Given**: the registered organizer `lan.{{unique}}@example.com` exists.
**When**: `POST /v1/sessions` with `{"email":"","password":"Password-1"}`, then with `{"email":"lan.{{unique}}@example.com","password":""}`.
**Then**: both answer `422` with code `VALIDATION_FAILED` naming the empty field (`email` for the first, `password` for the second) with detail code `REQUIRED`; neither sets a cookie.
Traces: SC-13 (AUTH-002 failure: wrong credentials, empty form values); contract (POST /v1/sessions: 422 on empty)
Check: fetch_url

**Scenario**: AUTH-S-38 — A successful sign-in returns the account and replaces an earlier organizer cookie
**Given**: the registered organizer `lan.{{unique}}@example.com` exists; the browser holds an earlier organizer cookie A from a previous sign-in.
**When**: `POST /v1/sessions` with the email and `Password-1` (sent with cookie A), then `GET /v1/accounts/me` with cookie A, then with the new cookie from the response.
**Then**: the sign-in answers `200` with body `{"account":{"email":"lan.{{unique}}@example.com","name":"Lan","role":"organizer"}}` and a new `Set-Cookie` `chot_session`; `GET /v1/accounts/me` with cookie A answers `401`; with the new cookie it answers `200`.
Traces: SC-12 (AUTH-002 AC-2); contract (POST /v1/sessions success: earlier organizer cookie revoked)
Check: fetch_url

---

## Session, sign-out and the guard (AUTH-003)

**Scenario**: AUTH-S-39 — A signed-in organizer stays signed in on reload and in a new tab
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in on `/meetups` in the browser.
**When**: the visitor reloads the page; then opens `/meetups` in a second tab of the same browser.
**Then**: after the reload the address is still `/meetups` and the page shows its own content; the second tab also shows `/meetups` with its content and not the sign-in form.
Traces: SC-20 (AUTH-003 AC-1)
Check: interact_page

**Scenario**: AUTH-S-40 — A signed-out visitor opening /habits is sent to sign-in with the address kept
**Given**: a signed-out browser.
**When**: the visitor opens `/habits`.
**Then**: the address becomes `/sign-in?next=/habits`; the `h1` "Sign in to your meetups" shows; no habits content is rendered in the page, before or after the redirect.
Traces: SC-21 (AUTH-003 AC-2; AUTH-003 failure: no page content before the redirect)
Check: interact_page

**Scenario**: AUTH-S-41 — Signing in from the redirect lands on the address that was asked for
**Given**: a signed-out browser on `/sign-in?next=/habits` (reached by opening `/habits`); the registered organizer `lan.{{unique}}@example.com` exists.
**When**: the visitor types the email and `Password-1`, and clicks "Sign in".
**Then**: the address becomes `/habits`.
Traces: SC-22 (AUTH-003 AC-3); SC-12 (AUTH-002 pt 3, `next` address)
Check: interact_page

**Scenario**: AUTH-S-42 — Invite, venues and split pages are not guarded
**Given**: a signed-out browser; the seeded meetup whose invite code is `sat-4k7x` exists.
**When**: the visitor opens `/join/sat-4k7x`, then `/venues`, then `/split`.
**Then**: each page renders its own content; the address stays the page's own path after each load; the text "Sign in to your meetups" does not appear on any of the three.
Traces: SC-23 (AUTH-003 AC-4)
Check: render_url

**Scenario**: AUTH-S-43 — Sign-out on /account lands on / and a guarded page then sends the visitor to sign-in
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in and on `/account`.
**When**: the visitor clicks "Sign out"; then opens `/meetups`.
**Then**: after the click the address becomes `/` and the visitor is signed out; after opening `/meetups` the address becomes `/sign-in?next=/meetups`.
Traces: SC-24 (AUTH-003 AC-5); SC-36 (AUTH-004 AC-8)
Check: interact_page

**Scenario**: AUTH-S-44 — A guarded API call without a valid session cookie answers 401
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in; the session cookie is cleared, or is replaced by `chot_session=unknown-{{unique}}`.
**When**: `GET /v1/accounts/me` sent first with no cookie, then with the unknown cookie.
**Then**: both answer `401` with code `UNAUTHENTICATED` in the error envelope, with `request_id`.
Traces: SC-25 (AUTH-003 AC-6); contract (§2.2: no session on an organizer route → 401)
Check: fetch_url

**Scenario**: AUTH-S-45 — A session ended by sign-out is refused on a guarded call with 401
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in and holds cookie A.
**When**: `DELETE /v1/sessions/current` with cookie A, then `GET /v1/accounts/me` with cookie A.
**Then**: the delete answers `204` and expires the cookie (`Set-Cookie` with `Max-Age=0` or a past expiry); the `GET` answers `401` with code `UNAUTHENTICATED`.
Traces: SC-25 (AUTH-003 AC-6); contract (DELETE /v1/sessions/current)
Check: fetch_url

**Scenario**: AUTH-S-46 — A session unused for 31 days is refused
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A; `set_db_state` sets this session's `last_used_at` to `2026-11-22T09:00:00+07:00`, which is 31 days before the business's clock (`2026-12-23T09:00:00+07:00`).
**When**: `GET /v1/accounts/me` with cookie A; then `GET /v1/sessions/current` with cookie A.
**Then**: the first answers `401` with code `UNAUTHENTICATED`; the second answers `200` with `{"account": null}`.
Traces: SC-26 (AUTH-003 AC-7); contract (§2.2: 30 days idle)
Check: fetch_url

**Scenario**: AUTH-S-47 — An organizer whose session is 31 days idle is sent to sign-in on /meetups
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in; `set_db_state` sets its session's `last_used_at` to `2026-11-22T09:00:00+07:00` (31 days before the business's clock `2026-12-23T09:00:00+07:00`).
**When**: the visitor opens `/meetups`.
**Then**: the address becomes `/sign-in?next=/meetups`; no meetup content is shown.
Traces: SC-26 (AUTH-003 AC-7)
Check: interact_page

**Scenario**: AUTH-S-48 — A session that lapses while the page is open leads the next guarded call to 401 and sign-in
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in on `/meetups`; `set_db_state` removes this session's row.
**When**: the visitor reloads the page (the page's next guarded call).
**Then**: the guarded call answers 401 and the address becomes `/sign-in?next=/meetups`; the meetup content is no longer shown.
Traces: SC-27 (AUTH-003 failure: expired session)
Check: interact_page

**Scenario**: AUTH-S-49 — The session cookie is HttpOnly, SameSite=Lax, and Secure only over HTTPS
**Given**: the registered organizer `lan.{{unique}}@example.com` exists.
**When**: `POST /v1/sessions` twice: first with `X-Forwarded-Proto: http`, then with `X-Forwarded-Proto: https`.
**Then**: both `Set-Cookie` headers set `chot_session` with `HttpOnly`, `SameSite=Lax` and `Path=/`; the first has no `Secure` attribute, the second has `Secure`.
Traces: SC-28 (AUTH-003 NFR); SRS §6 Security; contract (§2.2 cookie attributes)
Check: fetch_url

**Scenario**: AUTH-S-50 — Page scripts cannot read the session cookie
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in on `/meetups`.
**When**: the page's own script reads `document.cookie` (interact_page evaluates it).
**Then**: the string does not contain `chot_session`.
Traces: SC-28 (AUTH-003 NFR: not readable by page scripts)
Check: interact_page

**Scenario**: AUTH-S-51 — The current session endpoint returns the account's three fields or null
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A.
**When**: `GET /v1/sessions/current` with cookie A; then the same request with no cookie.
**Then**: the first answers `200` with body `{"account":{"email":"lan.{{unique}}@example.com","name":"Lan","role":"organizer"}}` and no `id` key; the second answers `200` with `{"account":null}` (not 401).
Traces: SC-28 (AUTH-003 AC-2: `useSession()` returns `email`, `name`, `role` or `null`); contract (GET /v1/sessions/current)
Check: fetch_url

**Scenario**: AUTH-S-52 — Sign-out is idempotent
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A, which has just been ended by a sign-out.
**When**: `DELETE /v1/sessions/current` twice more, the second time with no cookie.
**Then**: each answers `204` with no body.
Traces: SC-24 (AUTH-003 AC-5); contract (DELETE /v1/sessions/current is idempotent)
Check: fetch_url

---

## Account page (AUTH-004)

**Scenario**: AUTH-S-53 — Account page shows its title, lede, signed-in line, panels and texts
**Given**: the registered organizer `lan.{{unique}}@example.com` (name "Lan") is signed in.
**When**: the visitor opens `/account`.
**Then**: the page shows the title "Your account"; the lede "Save the bank account that receives the money once. Every transfer QR code uses it."; the line "Signed in as Lan"; the button "Sign out"; the panel "Bank account for QR codes" with the text "Typed by you and used only to draw the QR codes on your bills. Codes follow the VietQR standard, so every Vietnamese banking app can scan them."; the panel "Reminders" with the text "How you and your guests are reminded before a meetup.".
Traces: SC-29 (AUTH-004 AC-1)
Check: render_url

**Scenario**: AUTH-S-54 — Preview QR shows the missing-account state when no bank is saved
**Given**: a newly registered organizer `new.{{unique}}@example.com` (name "New") with no bank saved is signed in.
**When**: the visitor opens `/account`.
**Then**: the preview QR shows its missing-account state with the text "Add a bank account"; no live QR code is shown.
Traces: SC-30 (AUTH-004 AC-2; AUTH-004 empty state)
Check: render_url

**Scenario**: AUTH-S-55 — A saved bank account stays after a reload
**Given**: a newly registered organizer `new2.{{unique}}@example.com` (name "New") with no bank saved is signed in on `/account`.
**When**: the visitor selects "Vietcombank" in "Bank", types `0123456789` into "Account number", types `LAN TRAN` into "Account holder", clicks "Save bank account", then reloads the page.
**Then**: the text "Saved" shows after the click; after the reload "Vietcombank", `0123456789` and `LAN TRAN` are still in their fields.
Traces: SC-31 (AUTH-004 AC-3)
Check: interact_page

**Scenario**: AUTH-S-56 — Saving the bank account through the API stores it, and an empty value clears it
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A and has no bank saved.
**When**: `PATCH /v1/accounts/me` with `{"bank_code":"VCB","bank_account_number":"0123456789","bank_account_holder":"LAN TRAN"}`; then `GET /v1/accounts/me`; then `PATCH /v1/accounts/me` with `{"bank_code":"","bank_account_number":""}`; then `GET /v1/accounts/me` again.
**Then**: the first `PATCH` answers `200` with the same body as `GET`; the first `GET` shows `bank_code` "VCB", `bank_account_number` "0123456789", `bank_account_holder` "LAN TRAN"; the second `PATCH` answers `200`; the last `GET` shows `bank_code` "" and `bank_account_number` "", with `bank_account_holder` still "LAN TRAN" (an omitted field keeps its value; `""` clears only the field sent).
Traces: SC-31 (AUTH-004 AC-3); contract (PATCH /v1/accounts/me: omitted field = unchanged)
Check: fetch_url

**Scenario**: AUTH-S-57 — Typing letters into the account number leaves only the digits
**Given**: a newly registered organizer `new3.{{unique}}@example.com` is signed in on `/account`, no bank saved.
**When**: the visitor types `12ab34` into "Account number".
**Then**: the field holds `1234`.
Traces: SC-32 (AUTH-004 AC-4)
Check: interact_page

**Scenario**: AUTH-S-58 — An account number with letters is refused by the API with 422
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A; no bank saved.
**When**: `PATCH /v1/accounts/me` with `{"bank_code":"VCB","bank_account_number":"12ab34","bank_account_holder":"LAN TRAN"}`; then `GET /v1/accounts/me`.
**Then**: the `PATCH` answers `422`; code `VALIDATION_FAILED`; detail `{"field":"bank_account_number","code":"INVALID_FORMAT"}`; the `GET` shows no bank saved.
Traces: SC-32 (AUTH-004 AC-4); contract (PATCH /v1/accounts/me: digits only, up to 20)
Check: fetch_url

**Scenario**: AUTH-S-59 — VietQR preview shows at 1280 px once a bank and number are saved
**Given**: the organizer `qr.{{unique}}@example.com` is signed in with bank "Vietcombank" and number `0123456789` saved; the viewport is 1280 px wide.
**When**: the visitor opens `/account`.
**Then**: the text "Your code, without an amount" shows with a VietQR preview beneath it; the text "Add a bank account" is not shown.
Traces: SC-33 (AUTH-004 AC-5)
Check: render_url

**Scenario**: AUTH-S-60 — Reminder choices save and survive a reload
**Given**: a newly registered organizer `rem.{{unique}}@example.com` is signed in on `/account`, with the default reminder choices (email, both toggles on).
**When**: the visitor chooses "Zalo" under "Send by", switches "1 hour before" off, clicks "Save reminders", then reloads the page.
**Then**: the text "Saved" shows after the click; after the reload "Zalo" is the chosen channel, "1 hour before" is off and "1 day before" is on.
Traces: SC-34 (AUTH-004 AC-6)
Check: interact_page

**Scenario**: AUTH-S-61 — A new account has default reminders, and the saved choice shows on another device
**Given**: a newly registered organizer `rm.{{unique}}@example.com` with password `Password-1` has never saved reminders; its first browser holds cookie A.
**When**: `GET /v1/accounts/me` with cookie A; then `PATCH /v1/accounts/me` with `{"reminder_channel":"zalo","remind_hour_before":false}` with cookie A; then `POST /v1/sessions` with the same email and `Password-1` from a second browser (no cookie shared), then `GET /v1/accounts/me` with that second cookie.
**Then**: the first `GET` shows `reminder_channel` "email", `remind_day_before` `true`, `remind_hour_before` `true`; the second `GET`, from the second browser, shows `reminder_channel` "zalo" and `remind_hour_before` `false`.
Traces: SC-34 (AUTH-004 AC-6 and pt 6 default; pt 4 "the same on another device")
Check: fetch_url

**Scenario**: AUTH-S-62 — Organizer B sees only B's own bank details
**Given**: organizer A `lan.{{unique}}@example.com` (name "Lan") has saved bank "VCB", number `0123456789` and holder "LAN A"; organizer B `bee.{{unique}}@example.com` (name "Bee") has saved nothing; both are signed in with their own cookies.
**When**: `GET /v1/accounts/me` with B's cookie.
**Then**: the body shows B's `email`, `name` "Bee" and `role` "organizer", and `bank_code`, `bank_account_number` and `bank_account_holder` all ""; no value of A (`0123456789`, "LAN A", "VCB") appears anywhere in the body.
Traces: SC-35 (AUTH-004 AC-7)
Check: fetch_url

**Scenario**: AUTH-S-63 — A 21-digit account number and a 61-character holder are refused with 422, and nothing is saved
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A and has saved bank "VCB", number `0123456789`, holder "LAN TRAN".
**When**: `PATCH /v1/accounts/me` with `{"bank_account_number":"123456789012345678901"}` (21 digits); then with `{"bank_account_holder":"<61 letters A>"}` (61 letters `A`); then `GET /v1/accounts/me`.
**Then**: the first answers `422` with code `VALIDATION_FAILED` and detail `{"field":"bank_account_number","code":"TOO_LONG"}`; the second answers `422` with detail `{"field":"bank_account_holder","code":"TOO_LONG"}`; the `GET` shows the saved values unchanged.
Traces: SC-37 (AUTH-004 failure: invalid input)
Check: fetch_url

**Scenario**: AUTH-S-64 — A save that fails shows the save-failed message and keeps the previous values
**Given**: the organizer `save.{{unique}}@example.com` is signed in on `/account` with bank "Vietcombank", number `0123456789`, holder "LAN TRAN" saved and shown.
**When**: the visitor changes "Account holder" to "NEW NAME"; then `set_db_available` is set to `false`; then the visitor clicks "Save bank account". Afterwards `set_db_available` is set to `true` and the page is reloaded.
**Then**: the text "Saved" does not show; the text "The save failed. Your previous values are kept." shows; after the reload "Account holder" holds "LAN TRAN" and not "NEW NAME".
Traces: SC-38 (AUTH-004 failure: upstream failure)
Check: interact_page

**Scenario**: AUTH-S-65 — The account read returns the account's own fields and refuses a visitor with 401
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A.
**When**: `GET /v1/accounts/me` with cookie A; then with no cookie.
**Then**: the first answers `200` with exactly the keys `email`, `name`, `role`, `bank_code`, `bank_account_number`, `bank_account_holder`, `reminder_channel`, `remind_day_before`, `remind_hour_before` (no `id`, no password or hash field); the second answers `401` with code `UNAUTHENTICATED`.
Traces: SC-29 (AUTH-004 AC-1); contract (GET /v1/accounts/me)
Check: fetch_url

**Scenario**: AUTH-S-66 — A PATCH that sends name or email is refused with 400
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A and name "Lan".
**When**: `PATCH /v1/accounts/me` with `{"name":"Other"}`, then with `{"email":"other.{{unique}}@example.com"}`; then `GET /v1/accounts/me`.
**Then**: each `PATCH` answers `400` with code `MALFORMED_REQUEST` and detail `UNKNOWN_FIELD` naming `name` or `email`; the `GET` shows name "Lan" and the original email.
Traces: SC-29 (AUTH-004 AC-1: the name is the one given at sign-up); contract (PATCH /v1/accounts/me: name and email not editable)
Check: fetch_url

**Scenario**: AUTH-S-67 — A PATCH with an empty body, a bad reminder channel or an unknown bank is refused with 422
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A.
**When**: `PATCH /v1/accounts/me` three times: with `{}`; with `{"reminder_channel":"sms"}`; with `{"bank_code":"XXX","bank_account_number":"0123456789"}`.
**Then**: the first answers `422` with detail code `REQUIRED`; the second answers `422` with detail `{"field":"reminder_channel","code":"NOT_ALLOWED"}`; the third answers `422` `VALIDATION_FAILED` naming `bank_code`. None of the three changes a saved value.
Traces: SC-29 and SC-31 (AUTH-004 failure: invalid input); contract (PATCH /v1/accounts/me: empty body 422 REQUIRED; closed sets; `bank_code` must be in `GET /v1/banks`)
Check: fetch_url

**Scenario**: AUTH-S-68 — A bank code without an account number, or a number without a bank, is refused with 422
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A and has no bank saved.
**When**: `PATCH /v1/accounts/me` with `{"bank_code":"VCB","bank_account_number":""}`; then with `{"bank_code":"","bank_account_number":"0123456789"}`; then `GET /v1/accounts/me`.
**Then**: each `PATCH` answers `422` with code `VALIDATION_FAILED` and a detail naming `bank_account_number`; the `GET` shows no bank saved.
Traces: SC-31 (AUTH-004 data touched: bank and number are saved together); contract (PATCH /v1/accounts/me: a half-set bank pair is 422 naming `bank_account_number`)
Check: fetch_url

**Scenario**: AUTH-S-69 — Saving account details without a session answers 401 and changes nothing
**Given**: the registered organizer `lan.{{unique}}@example.com` has saved bank "VCB", number `0123456789`, holder "LAN TRAN" with cookie A; the request in the When carries no cookie.
**When**: `PATCH /v1/accounts/me` with `{"bank_account_holder":"HACKER"}` and no cookie; then `GET /v1/accounts/me` with cookie A.
**Then**: the `PATCH` answers `401` with code `UNAUTHENTICATED`; the `GET` still shows holder "LAN TRAN", not "HACKER".
Traces: SC-31 (AUTH-004 failure: not permitted, signed-out visitor); contract (PATCH /v1/accounts/me auth: organizer)
Check: fetch_url

**Scenario**: AUTH-S-70 — The bank list is served with its codes, names and BIN numbers
**Given**: a visitor with no session cookie.
**When**: `GET /v1/banks`.
**Then**: status `200`; body `{"items":[…]}` with exactly ten items, each with `code`, `name` and `bin`; the item `{"code":"VCB","name":"Vietcombank","bin":"970436"}` is present.
Traces: SC-31 (AUTH-004 AC-2 bank selector list); contract (GET /v1/banks)
Check: fetch_url

**Scenario**: AUTH-S-71 — A failed query answers 500 INTERNAL without SQL or table names
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A; `set_db_state` renames the `accounts` table.
**When**: `GET /v1/accounts/me` with cookie A. Afterwards `set_db_state` restores the table name.
**Then**: status `500`; code `INTERNAL`; the body's `message` and `details` contain no SQL, no table name (`accounts`), no path and no host; `request_id` is present.
Traces: SC-29 (AUTH-004 failure: store failure); contract (§2.3 INTERNAL for a failed query)
Check: fetch_url

**Scenario**: AUTH-S-72 — Account number of 20 digits and holder of 60 characters are accepted
**Given**: the registered organizer `lan.{{unique}}@example.com` is signed in with cookie A.
**When**: `PATCH /v1/accounts/me` with `{"bank_code":"VCB","bank_account_number":"12345678901234567890","bank_account_holder":"<60 letter B>"}` (60 letters `B`); then `GET /v1/accounts/me`.
**Then**: the `PATCH` answers `200`; the `GET` shows the same 20-digit number and the 60-letter holder.
Traces: SC-37 (AUTH-004 data touched: number up to 20 digits, holder up to 60 characters; boundary)
Check: fetch_url

---

**Scenario**: AUTH-S-73 — Organizer B's Account page shows B's name and no value of A
**Given**: organizer A `lan.{{unique}}@example.com` (name "Lan") has saved bank "Vietcombank", number `0123456789` and holder "LAN A"; organizer B `bee.{{unique}}@example.com` (name "Bee") has saved nothing; the visitor is signed in as B in the browser.
**When**: the visitor opens `/account`.
**Then**: the page shows "Signed in as Bee"; the text "0123456789" and "LAN A" do not appear on the page; "Account number" and "Account holder" are empty.
Traces: SC-35 (AUTH-004 AC-7)
Check: interact_page

## Not checked here

Each line says why no listed instrument can answer it. None of these is a case; each is a fact the team must verify another way.

- **The stored value is a salted bcrypt hash that differs from the typed password** (SC-6, stored half; AUTH-001 pt 4): no listed instrument reads the `accounts` row. The response half is AUTH-S-10.
- **No log line contains the password or the hash** (SC-6; AUTH-001 pt 4): logs are not observable through `fetch_url`, `render_url`, `measure_styles` or `interact_page`.
- **Unknown email and wrong password take the same time** (contract §3.3, "same timing"): timing is not a value any listed instrument returns.
- **The session slides for 30 days and `last_used_at` is bumped at most once a minute** (contract §2.2): AUTH-S-46 proves the 31-day cut-off; the once-a-minute bump needs a clock the tester does not control.
- **An organizer cookie is refused on admin routes** (contract §2.2, separate `chot_admin_session`): the admin routes belong to the `admin` module, tested after this story; its cases own that denial.
- **A component redraws on a session change without navigation** (SC-28, "redraws its users on change"): no listed instrument signs out in a second tab while watching the first. The navigation paths that change the signed-in state are AUTH-S-39, AUTH-S-43 and AUTH-S-64.

## Ambiguities found in the requirements (reported, not resolved here)

1. **Sign-up link from the guard (AUTH-S-05).** AUTH-001 pt 3 keeps the `next` address when the sign-up page was opened with one; AUTH-002 does not say whether the "Create one" link keeps it. The case expects it kept, as SC-3 reads. If the link drops it, the story and the link need a decision.
2. **"Your name" on sign-in (AUTH-S-28, AUTH-S-29).** The story keeps the field drawn and ignored, but the contract refuses a `name` field on `POST /v1/sessions` with `400 UNKNOWN_FIELD`. A front end that sends the field will fail every sign-in. The UI must not send it; the cases check both halves.
3. **Wording of invalid-input errors on the forms (SRS open question 1).** No copy is written for a 422 on sign-up or sign-in, so AUTH-S-20 and AUTH-S-37 check the API only, not a visible message.
4. **Account name is not editable (SRS open question 2).** Decided in the story and the contract; AUTH-S-66 checks the API refusal, and no case expects an edit field.

## Coverage of the story's acceptance criteria (SC-n)

| SC | Criterion (short) | Cases |
|---|---|---|
| SC-1 | Sign-up page copy and fields | AUTH-S-01, AUTH-S-02 |
| SC-2 | New account, signed in, lands on /meetups | AUTH-S-02, AUTH-S-04, AUTH-S-17, AUTH-S-18, AUTH-S-19 |
| SC-3 | Guard's next → /meetups/new | AUTH-S-05 |
| SC-4 | Empty name → "Lan Tran" | AUTH-S-06 |
| SC-5 | Duplicate email (any case or spacing) refused, 409, message | AUTH-S-07, AUTH-S-08, AUTH-S-09 |
| SC-6 | Hash stored; no password in responses | AUTH-S-10 (stored half under Not checked here) |
| SC-7 | 7 characters refused; 8 and 60 accepted; 61 refused | AUTH-S-11, AUTH-S-12, AUTH-S-20 |
| SC-8 | Email 120 accepted, 121 refused; name over 60 refused | AUTH-S-13, AUTH-S-14, AUTH-S-20 |
| SC-9 | "Sign in" link on sign-up | AUTH-S-03 |
| SC-10 | Sign-up while unreachable: message, nothing stored | AUTH-S-15, AUTH-S-16 |
| SC-11 | Sign-in page copy and fields | AUTH-S-22 |
| SC-12 | Right credentials → /meetups or next | AUTH-S-23, AUTH-S-38, AUTH-S-41 |
| SC-13 | Wrong password: 401, message, stays on the page | AUTH-S-24, AUTH-S-25, AUTH-S-37 |
| SC-14 | Unknown email identical to wrong password | AUTH-S-26, AUTH-S-27 |
| SC-15 | "Somebody else" ignored | AUTH-S-28, AUTH-S-29 |
| SC-16 | 10 failures → 11th with right password 429; message | AUTH-S-30, AUTH-S-31, AUTH-S-32 |
| SC-17 | "Create one" → /sign-up | AUTH-S-33 |
| SC-18 | Admin credentials refused with the generic message | AUTH-S-34, AUTH-S-35 |
| SC-19 | Sign-in unreachable: message, stays signed out | AUTH-S-16, AUTH-S-36 |
| SC-20 | Reload and new tab stay signed in | AUTH-S-39 |
| SC-21 | /habits signed out → /sign-in?next=/habits, no content first | AUTH-S-40 |
| SC-22 | Sign-in from the redirect → /habits | AUTH-S-41 |
| SC-23 | /join, /venues, /split not guarded | AUTH-S-42 |
| SC-24 | Sign-out ends the session; /meetups → /sign-in | AUTH-S-43, AUTH-S-52 |
| SC-25 | Guarded API 401 for cleared, unknown or revoked cookie | AUTH-S-44, AUTH-S-45 |
| SC-26 | 31 days idle refused; sent to sign-in | AUTH-S-46, AUTH-S-47 |
| SC-27 | Session lapses while open → 401 and sign-in | AUTH-S-48 |
| SC-28 | Cookie HttpOnly, SameSite=Lax; useSession shape | AUTH-S-49, AUTH-S-50, AUTH-S-51 |
| SC-29 | Account page copy, "Signed in as Lan" | AUTH-S-53, AUTH-S-65, AUTH-S-66, AUTH-S-67, AUTH-S-71 |
| SC-30 | Missing-account preview state | AUTH-S-54 |
| SC-31 | Save bank; values remain after reload | AUTH-S-55, AUTH-S-56, AUTH-S-67, AUTH-S-68, AUTH-S-69, AUTH-S-70 |
| SC-32 | "12ab34" leaves "1234" | AUTH-S-57, AUTH-S-58 |
| SC-33 | VietQR preview at 1280 px | AUTH-S-59 |
| SC-34 | Zalo and 1-hour toggle saved; defaults; other device | AUTH-S-60, AUTH-S-61 |
| SC-35 | Organizer B sees only B's values | AUTH-S-62, AUTH-S-73 |
| SC-36 | Sign-out lands on / signed out | AUTH-S-43 |
| SC-37 | 21-digit number and 61-character holder refused; 20 and 60 accepted | AUTH-S-63, AUTH-S-72 |
| SC-38 | Save fails: no "Saved", message, previous values kept | AUTH-S-64 |

Read-back: 38 acceptance criteria (SC-1 … SC-38), each with at least one case; 73 cases in total (AUTH-S-01 … AUTH-S-73).
Contract cases: POST /v1/accounts (AUTH-S-08, S-09, S-16, S-17, S-18, S-19, S-20, S-21); POST /v1/sessions (S-16, S-25, S-29, S-34, S-37, S-38); GET /v1/sessions/current (S-36, S-46, S-51); DELETE /v1/sessions/current (S-45, S-52); GET /v1/accounts/me (S-44, S-65, S-71); PATCH /v1/accounts/me (S-56, S-58, S-63, S-66, S-67, S-68, S-69, S-72); GET /v1/banks (S-70).
Denial cases: signed-out visitor (S-40, S-44, S-45, S-69); wrong credentials (S-24, S-25, S-26); admin credentials (S-34, S-35); another organizer's account (S-62); duplicate email (S-07, S-08, S-09).
