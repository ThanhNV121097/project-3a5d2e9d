# Service contract extension — Organizer sign-up and sign-in (module `auth`)

Story: `docs/auth/stories/organizer-sign-up-and-sign-in.md` · Requirements: AUTH-001 … AUTH-004 · Tables: `docs/architecture/erd/organizer-sign-up-and-sign-in.md`

This file **extends** `docs/architecture/services.md` §3.3 (organizer accounts), which already fixes the seven routes, their bodies and their error codes. It does not redefine the error envelope (§2.3), the pagination scheme (§2.4, no list here), the validation boundary (§2.5) or the rate limits (§2.7). It records what the merged text leaves open: the judgement of the mock, behaviour details the backend and the frontend must agree on, the Go seams, and the frontend changes. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. The mock, read and judged

`src/lib/mock/organizer-sign-up-and-sign-in.ts` (PR #30) is unreviewed input. Result:

| Mock | Verdict |
|---|---|
| `createAccount` → `{ok:true, account:{email,name,role:"organizer"}}` or `{ok:false, code}` with `EMAIL_TAKEN`, `RATE_LIMITED`, `UNREACHABLE` | **Matches** §3.3 `POST /v1/accounts` (201 body `{"account":{…}}`, 409 `EMAIL_TAKEN`, 429). Kept as the client's result type |
| `checkCredentials` → same result type with `INVALID_CREDENTIALS`, `RATE_LIMITED` | **Matches** `POST /v1/sessions` (200, 401 `INVALID_CREDENTIALS`, 429). Same name kept |
| Failures as data, never thrown | Kept: the real client catches `fetch` rejection and every status it has no word for and returns `UNREACHABLE` (see §3) |
| Account name derivation `nameFrom` (split on `._-`, capitalise first letter, fall back to the email) | **Departs where unsound**: it throws on an empty word and cuts nothing at 60. The server's rule is §2.1 below. The client no longer derives anything |
| `saveAccountProfile(p: Profile): Promise<boolean>` saves the **whole** profile | **Departs.** Sending the whole profile makes "Save reminders" overwrite a bank saved from another device with this tab's stale copy. The real client sends only the panel's own fields (§3). Signature gains one argument |
| `Profile` = `{bank, account, holder, channel, dayBefore, hourBefore}` | Kept as the client type. The wire names are the merged snake_case names; mapping in §3 |
| Mock rate limit is in the browser | Replaced by the server's counter (§2.4) |

## 2. Decisions

### 2.1 Account rules the merged text leaves open

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| A1 | Email validity | Trim, lower-case, then `net/mail.ParseAddress` must succeed **and** return an address equal to the input (no `Lan <lan@x.com>` form, no spaces, no comments); 3–120 characters; the `@` must be followed by a dot-separated domain. Failure → `422` `email` `INVALID_FORMAT` (empty → `REQUIRED`, over 120 → `TOO_LONG`) | Accepting whatever contains `@`: stores addresses nobody can reach, and `ck_accounts_email_normal` would be the only guard |
| A2 | Name derivation (AUTH-001 pt 2) | Name trimmed; if empty, take the part before `@`, split on `.`, `_`, `-` and `+`, drop empty words, upper-case the first **rune** of each word (Unicode-aware), join with one space. `lan.tran@example.com` → `Lan Tran`. If nothing is left (`...@x.com`) use the local part as typed. The result is cut to 60 **characters**. A typed name over 60 → `422` `name` `TOO_LONG` (never silently cut) | Cutting a typed name: SC-8 requires a refusal |
| A3 | Password length vs bcrypt | `password.Hash` refuses over 72 **bytes** (`MaxBytes`), the SRS says 8–60 **characters**. Rule: length in characters 8–60 (`TOO_SHORT` / `TOO_LONG`), then, because 60 characters can be 240 bytes, more than 72 bytes is also `422` `password` `TOO_LONG`. 60 ASCII characters (SC-7) pass. The password is never trimmed or normalised | Pre-hashing with SHA-256 to lift the limit: a second scheme to maintain for no stated need; truncating at 72 bytes: two different long passwords would sign in the same account |
| A4 | Sign-in with a password the sign-up rules would refuse (61+ characters, 73+ bytes) | `401 INVALID_CREDENTIALS`, counted as a failure; never `422` (the response must not teach the policy to someone guessing). Empty `email` or `password` → `422 REQUIRED` | Validating length at sign-in: an extra, distinguishable answer |
| A5 | Sign-in email that is malformed or over 120 characters | `401 INVALID_CREDENTIALS`, **not counted** (no key is created, so a script cannot fill the limiter's memory with junk keys) | Counting it: bounded by `maxKeys` anyway, but a megabyte email would be a key |
| A6 | Does a sign-up leak that an email exists? | Yes, by design: SC-5 requires `409 EMAIL_TAKEN`. Mitigation is the 10/hour/address limit. Sign-in never leaks (A7) | Silent success for a taken email: contradicts SC-5 |
| A7 | Admin credentials at `/sign-in`; unknown email | Both run the same work as a wrong password: for an unknown email or a `role = 'admin'` row, `password.Check(dummyHash, plain)` runs against a **dummy bcrypt hash of the same cost, computed once at start**, so the response time does not tell which case it was. Status, `details[].code` and message are identical | Returning early: a timing oracle for which emails exist |

### 2.2 Sessions

| # | Decision |
|---|---|
| S1 | Token: 32 random bytes from `crypto/rand`, base64url without padding (43 characters). Cookie `chot_session`, `HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000`, plus `Secure` when `X-Forwarded-Proto` is `https`. `sessions.token_hash` = sha256 of the cookie value |
| S2 | **The cookie slides with the row.** Judged on read: a session is valid when `last_used_at > bizclock.Now() − 30 days` (31 days unused → invalid, SC-26). When `last_used_at` is more than a minute old it is bumped and the response re-sends `Set-Cookie` with a fresh `Max-Age`, so the browser does not drop an active session at day 30. At most one write a minute per session |
| S3 | A cookie that is present but unknown, expired or revoked: the response expires it (`Max-Age=0`), so the browser stops sending it |
| S4 | Sign-in and sign-up **revoke the session of the cookie that came with the request** (if any) in the same transaction as they create the new one: one live organizer session per browser, no fixation |
| S5 | Sign-out deletes the row of the cookie's hash and expires the cookie. Other devices keep their own sessions ("sign out everywhere" is not drawn) |
| S6 | An admin session never signs in an organizer route: organizer routes read **only** `chot_session`; a request carrying only `chot_admin_session` is anonymous there (`401`), as merged §2.2 states |
| S7 | Idle purge: `auth.StartPurge(ctx, pool)`, started from `cmd/api`, runs `DELETE FROM sessions WHERE kind = 'organizer' AND last_used_at < $cutoff` every hour and on shutdown returns with the context. Expiry is judged on read; the purge only reclaims space. A failed purge is logged and retried next tick |
| S8 | Every response of §3.3's seven routes carries `Cache-Control: no-store` |

### 2.3 Sign-up and sign-in work, in order

`POST /v1/accounts`: (1) `Content-Type: application/json` else `400 MALFORMED_REQUEST`; (2) `apikit.Decode` strict (unknown field → 400 `UNKNOWN_FIELD`); (3) validate every field, all problems together → `422`; (4) the 10/hour limiter by `ratelimit.ClientIP` → `429` with `Retry-After`; (5) hash (bcrypt cost 12, ~0.25 s); (6) one transaction: revoke the cookie's session, `INSERT` the account (`role = 'organizer'`, defaults for bank and reminders: `email`, both toggles `true`), `INSERT` the session; a `uq_accounts_email` violation → `409 CONFLICT` `EMAIL_TAKEN` and nothing is kept. **A request refused at (1)–(3) does not use the allowance** (the same ordering as the `data` story's S6): a typo is not a sign-up. Order (4) before (5) so a flood cannot spend CPU on bcrypt.

`POST /v1/sessions`: (1)–(2) as above; (3) empty fields → 422; (4) email normalised (A5); (5) `Failures.Begin(email)` → over the limit → `429` **before** any password work, so the right password is refused for the rest of the window; (6) load the account by email; a row of another role is treated as absent (A7); (7) `password.Check`, or the dummy check; (8) wrong → keep the counted attempt and answer `401`; right → `Failures.Succeeded(email)` (the attempt is refunded: "a success does not count") and one transaction revokes the cookie's old session, inserts the new one. Counting at (5), before the comparison, means ten parallel guesses cannot all slip under the limit.

### 2.4 The sign-in failure counter (new, in `internal/ratelimit`)

`ratelimit.Limiter` counts **every** `Allow`, has no way to ask "is this key blocked" without counting, and cannot take a count back, so it cannot express "failures only; a success does not count; blocked even with the right password". A new file `internal/ratelimit/failures.go` (no edit to `ratelimit.go`) adds:

```go
// Failures limits attempts that end badly: Begin counts an attempt up front, Succeeded takes it back.
type Failures struct{ /* limit, window, mutex, map[key][]time.Time, maxKeys 10000, now func */ }
func NewFailures(limit int, per time.Duration) *Failures      // honours RATELIMIT_TEST_WINDOW like New
func (f *Failures) Begin(key string) (ok bool, wait time.Duration) // false once limit attempts are within the window; a refused call is not counted
func (f *Failures) Succeeded(key string)                      // removes the most recent attempt of key
```

Sliding window of timestamps per key (matches the mock's behaviour); same sweep rule as `Limiter` when `maxKeys` is reached. **One instance, shared:** `server` creates `ratelimit.NewFailures(10, 15*time.Minute)` and passes it to both `auth` and `admin` (services §2.7 says the same limiter covers both sign-ins). If the `admin` story has already merged its own counter, `auth` adopts that type unchanged and this file is not added; whichever merges second reuses the first. Key = the normalised email (A5). The 429 is written with `apikit.Write(w, r, apikit.E(429, apikit.CodeRateLimited, "Too many attempts. Try again later."))` plus `Retry-After`, never `ratelimit.Refuse` (its body has no `request_id`; same reasoning as `data` S8).

**Accepted risk, stated:** anyone can lock a known email out of sign-in for 15 minutes by failing ten times (the SRS asks for exactly this). Per-address limiting of sign-in attempts is not added (merged §2.7 limits by email only), so a script rotating emails still costs the server one bcrypt comparison per attempt (the dummy check of A7 runs for unknown emails too). If this is abused the follow-up is a per-address failure counter, a new story.

### 2.5 Go seams (package `internal/auth`)

```go
func Register(mux *http.ServeMux, d Deps)      // mounts the seven routes below
type Deps struct {
    Pool     *pgxpool.Pool
    SignUps  *ratelimit.Limiter   // ratelimit.New(10, time.Hour)
    Failures *ratelimit.Failures  // shared with admin (§2.4)
}
func StartPurge(ctx context.Context, pool *pgxpool.Pool)            // S7
func Seed(ctx context.Context, pool *pgxpool.Pool) error            // optional starting organizer
type Sessions struct{ Pool *pgxpool.Pool }                           // implements data.Credentials' Account(r) for chot_session
func (s Sessions) Account(r *http.Request) (accountID string, ok bool, err error)
func Profile(ctx context.Context, pool *pgxpool.Pool, accountID string) (AccountProfile, error) // bank + reminder fields for billing and meetups
func BankByCode(code string) (Bank, bool)                           // the one BIN table, used here and by billing
```

`server.Handler` wires `data.Deps.Creds` to a small struct that answers `IsAdmin` from the `admin` module and `Account` from `auth.Sessions` (one line each, as the `data` story's S2 prepared); until `admin` lands it uses `NoCredentials` for the admin half. `Sessions.Account` applies S2/S3 (bump, slide, expire). `auth` is the **only** writer of `accounts` and of `sessions` rows of kind `organizer`; `billing` and `meetups` read bank and reminder fields only through `Profile`.

`Seed` (services §2.2): when `ORGANIZER_EMAIL` and `ORGANIZER_PASSWORD` are both set, insert an organizer (name derived by A2) if the email is absent; if it exists with role `organizer` and `password.Check` fails against the env value, replace the hash; if it exists with role `admin`, log and leave it (a role is never changed by a seed). Either variable empty → skipped. `code/backend/.env.example` gains both keys, empty, with a comment. The values are never logged.

### 2.6 Logging

No request body, header, cookie, email-with-password or hash is ever logged. Auth events log `request_id`, the event (`sign_up`, `sign_in_refused`, `sign_in_blocked`, `sign_out`), and the account id when one exists; a refused sign-in logs no email. Failures of queries are logged with `request_id` and the wrapped error, the client gets the envelope only.

## 3. Endpoints

Universal: `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint; `400 MALFORMED_REQUEST` on every endpoint that takes a body (including `UNKNOWN_FIELD` and a wrong `Content-Type`); `X-Request-Id` echoed; responses carry `Cache-Control: no-store`. The seven routes of merged §3.3 are the contract; the tables below add the detail codes and the status of every case, and nothing else changes.

### 3.1 `POST /v1/accounts` — sign up

**Auth** none · **Traces to** AUTH-001, SC-2…10 · body `{"email","name"?,"password"}` (all strings; `name` absent or `""` = derive, A2). Unknown field → `400`.

**Success** `201`, `Set-Cookie: chot_session=…`, body `{"account":{"email","name","role":"organizer"}}` (the email as stored: trimmed, lower-case).

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `VALIDATION_FAILED` | 422 | `email` `REQUIRED` / `INVALID_FORMAT` / `TOO_LONG` | empty; fails A1; over 120 characters (121 refused, 120 accepted) |
| `VALIDATION_FAILED` | 422 | `name` `TOO_LONG` | over 60 characters after trimming |
| `VALIDATION_FAILED` | 422 | `password` `REQUIRED` / `TOO_SHORT` / `TOO_LONG` | empty; 7 or fewer characters; 61 or more characters; more than 72 bytes (A3). 8 and 60 characters accepted |
| `CONFLICT` | 409 | `email` `EMAIL_TAKEN` | the normalised email has an account (any case or spacing, including the admin's) — nothing is added |
| `RATE_LIMITED` | 429 | — | the 11th accepted-for-processing sign-up from one address in an hour; `Retry-After` in seconds |

Not idempotent by design: a retry after a lost response answers `409 EMAIL_TAKEN` and the first account stands (merged §2.6); the client treats a network failure as `UNREACHABLE` and does not auto-retry.

### 3.2 `POST /v1/sessions` — sign in

**Auth** none · **Traces to** AUTH-002, SC-11…19 · body `{"email","password"}`; the form's "Your name" is never sent. **Success** `200`, `Set-Cookie: chot_session=…` (S4), body `{"account":{"email","name","role"}}` with the **stored** name (SC-15) and `role: "organizer"`.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `VALIDATION_FAILED` | 422 | `email` / `password` `REQUIRED` | empty after trimming the email |
| `UNAUTHENTICATED` | 401 | `INVALID_CREDENTIALS` (no field) | unknown email, wrong password, an admin account, a malformed or over-length email, a password the sign-up rules would refuse — one status, one code, one message, same timing (A4, A5, A7) |
| `RATE_LIMITED` | 429 | — | 10 attempts that did not succeed for this email within 15 minutes (§2.4); refused before the password is looked at, so the right password is refused too (SC-16); `Retry-After` |

### 3.3 `GET /v1/sessions/current` — who am I

**Auth** none. `200` `{"account":{"email","name","role"}}` or `{"account":null}` — never 401, so the app can probe on load without an error. Applies S2 (bump, sliding re-issue) and S3 (expire a dead cookie). A valid cookie of an account whose row was deleted answers `null`. Errors: none beyond the universal ones.

### 3.4 `DELETE /v1/sessions/current` — sign out

**Auth** none; idempotent: `204` with or without a session, always with an expiring `Set-Cookie`. **No body is sent and none is read; the `Content-Type` rule of merged §2.1 does not apply to a request without a body.** SC-24, SC-25: the same cookie sent again afterwards is `401` on a guarded route because its row is gone.

### 3.5 `GET /v1/accounts/me` and `PATCH /v1/accounts/me` — the Account page

**Auth** organizer session (`chot_session`). **Traces to** AUTH-004, SC-29…38.

`GET` → `200` `{"email","name","role","bank_code","bank_account_number","bank_account_holder","reminder_channel","remind_day_before","remind_hour_before"}`. A new account reads `""`, `""`, `""`, `"email"`, `true`, `true` (SC-34). Only the caller's own row: the id comes from the session, never from the URL or the body (SC-35).

`PATCH` — omitted field = unchanged; JSON `null` is treated as omitted; `""` clears a text field. In one transaction: `SELECT … WHERE id = $1 FOR UPDATE`, merge, validate the **merged** state, `UPDATE` (`updated_at = bizclock.Now()`), return the merged row — so two tabs saving two panels at once cannot lose each other's fields and the bank pair is judged on what will be stored.

| Field | Rule | On failure (`details[]`) |
|---|---|---|
| `bank_code` | `""` or a code of `BankByCode` (the ten banks of §3.7) | `bank_code` `NOT_ALLOWED` |
| `bank_account_number` | after trimming spaces: `^[0-9]*$` and at most 20 digits | `INVALID_FORMAT` for a non-digit, `TOO_LONG` over 20 (SC-37) |
| `bank_account_holder` | trimmed, at most 60 characters | `TOO_LONG` |
| bank pair (merged) | after the merge `bank_code` and `bank_account_number` are both empty or both set | `bank_account_number` `REQUIRED` (named in both directions, the merged text's field) |
| `reminder_channel` | `email` or `zalo` | `NOT_ALLOWED` |
| `remind_day_before`, `remind_hour_before` | JSON booleans | a non-boolean is `400 MALFORMED_REQUEST` (strict decode) |

An empty body `{}` (or only `null`s) → `422` `body` `REQUIRED`. `name` and `email` are not editable: sending either is `400 UNKNOWN_FIELD` (AUTH open question 2). Nothing is stored on any 4xx.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no, unknown, expired or signed-out organizer session; also a request carrying only an admin cookie (S6). The cookie, if sent, is expired (S3) |
| `VALIDATION_FAILED` | 422 | the rules above, all problems together |

### 3.6 `GET /v1/banks`

Unchanged from merged §3.3: `200` `{"items":[{"code","name","bin"}]}`, no auth, no errors. **The frontend does not call it in this story** (see §4, decision F5); it exists so billing's QR and the selector share one table, and a backend test pins the ten entries to `src/lib/vietqr.ts` (`VCB 970436`, `TCB 970407`, `MB 970422`, `ACB 970416`, `VPB 970432`, `BIDV 970418`, `CTG 970415`, `TPB 970423`, `STB 970403`, `VIB 970441`).

### 3.7 Guarded-route behaviour other stories rely on

Any organizer route answers `401 UNAUTHENTICATED` (no field) with no valid `chot_session`. The check lives in one function, `auth.Sessions.Account` (§2.5), so `meetups`, `orders`, `billing` and `habits` never read the cookie themselves.

## 4. What changes in the frontend

The swap is meant to be small: the pages keep their names, props and content keys. Every difference from the approved UI is listed; nothing else moves. Files are the story's own (`src/lib/…`, `AuthPage`, `Account`, `RequireSignIn`) except the two noted shared ones.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/organizer-sign-up-and-sign-in.ts` (the story's own, same basename as the mock) exports `createAccount`, `checkCredentials`, `AuthFailure`, `AuthResult`, `saveAccountProfile`, `useProfile`, `NO_PROFILE`, `Profile`. `AuthPage` and `Account` change **one import line each**; `src/lib/mock/organizer-sign-up-and-sign-in.ts` is deleted | the mock's names were chosen to make this one file |
| F2 | Result mapping in `createAccount`/`checkCredentials`: `201`/`200` → `{ok:true, account}`; `409` + `EMAIL_TAKEN` → `EMAIL_TAKEN`; `401` → `INVALID_CREDENTIALS`; `429` → `RATE_LIMITED`; **every other outcome** (a rejected `fetch`, `422`, `400`, `5xx`, an unreadable body) → `UNREACHABLE`. The form's native `required`, `maxLength` and `minLength` stop a 422 first, so the client has no message for one and `UNREACHABLE`'s text is true enough ("could not be completed"). Requests: `credentials: "include"`, `Content-Type: application/json`, base `import.meta.env.VITE_API_URL ?? "/api"` | one error vocabulary, the one the UI already draws |
| F3 | `src/lib/session.ts` keeps `Session`, `useSession`, `signIn`, `signOut`, `useRole`, `allowed` and their signatures, and **gains** `useSessionReady(): boolean` and `sessionLost(): void`. The store is an in-memory value (no `localStorage` for real sessions). On first use it probes `GET /v1/sessions/current`; when that answers `null` it probes `GET /v1/admin/sessions/current` (a `404` before the `admin` story lands counts as `null`). It re-probes when the window regains focus (at most once a minute), so a sign-out in another tab shows here. `signIn(email, name?, role?)` now only **records** what the server answered (the cookie is already set by the response the caller just received); `signOut()` clears the store immediately, then sends `DELETE /v1/sessions/current` (or the admin one when the cleared session was an admin) and does not wait for it to decide the page — a failed delete leaves a server row that expires by itself, and the next load would sign the visitor back in; accepted, the UI draws no failure state for sign-out. `sessionLost()` clears the store; every client that gets a `401` on a guarded call calls it, so `RequireSignIn` redirects without a reload (SC-27) | a `useSession()` that is `null` while the probe is in flight would redirect every reload of `/meetups` to `/sign-in` (SC-20) |
| F4 | Demo/Studio mode keeps working: when `demoMode()` is true and `localStorage["agentteam:session"]` holds a visitor (what `canvas-mode.ts` writes), `useSession()` returns it and `useSessionReady()` is `true`. This path is dead on the deployed site (the flag is never set there) and never writes the key | the Studio and the walk draw signed-in pages without a server |
| F5 | `RequireSignIn` renders **nothing** while `!useSessionReady()` (no content, no redirect, no spinner nobody drew), then redirects when the session is `null` **or its role is not `organizer`** (an admin session is not an organizer's; SC-18), keeping `next = pathname + search`. Demo mode bypasses as today | "no page content shows first" (SC-21) without flashing a redirect on reload |
| F6 | `src/lib/mock/profile.ts` is **not deleted by this story**: `useShare.ts` and `MeetupSplit.tsx` (the `billing` story, in flight) import `useProfile` from it. It becomes a one-line re-export of the real hook (`export { useProfile, NO_PROFILE, type Profile } from "../organizer-sign-up-and-sign-in"`) and its kv code is removed. The `billing` backend story deletes the shim and moves those two imports | deleting it breaks two other stories' imports; editing their files collides with their PRs |
| F7 | `useProfile()` returns `Profile` as before. It fetches `GET /v1/accounts/me` **only when `useSession()` has role `organizer`** (a guest on a billing page gets `NO_PROFILE` and sends nothing), caches the answer for the page, and a `401` calls `sessionLost()`. A second hook `useProfileStatus(): "loading" \| "ready" \| "failed"` is exported for `Account` | `Account` initialises its fields with `useState(profile.bank)` at mount: drawing them from `NO_PROFILE` and then receiving the real values would show an empty form that a save would then overwrite |
| F8 | `Account` draws the title, lede and "Signed in as" at once and the two panels only when `useProfileStatus() === "ready"` (a `key` on the panels re-initialises the fields). On `"failed"` it shows one line in the error colour, `role="alert"`: new content key `pages.account.loadFailed` = "Your account details could not be loaded." — the only new wording of this design, flagged as such. Page reload retries | no loading or load-failure state was drawn; the smallest true one |
| F9 | `saveAccountProfile(panel: "bank" \| "reminders", p: Profile): Promise<boolean>` sends **only that panel's fields**: bank → `bank_code`, `bank_account_number`, `bank_account_holder` (all three, so a cleared field clears); reminders → `reminder_channel`, `remind_day_before`, `remind_hour_before`. Mapping `bank→bank_code`, `account→bank_account_number`, `holder→bank_account_holder`, `channel→reminder_channel`, `dayBefore→remind_day_before`, `hourBefore→remind_hour_before`. Resolves `true` on `200` (and updates the cached profile from the response body), `false` on anything else; `401` also calls `sessionLost()`. `Account.save` passes its panel as the first argument | stale values from another device are not overwritten by an unrelated panel (§1) |
| F10 | The bank `Select`, `BANKS` and the preview QR keep using `src/lib/vietqr.ts`; `GET /v1/banks` is **not** called | a fetch would add a loading state for a list that changes only with a deploy; the backend test pins the two tables together (§3.6) |
| F11 | `Account`'s "Sign out" calls `signOut()` then `navigate("/")` (as drawn); `AuthPage` calls `signIn(account.email, account.name, account.role)` with the **server's** answer and navigates to the same-site `next` or `/meetups` (as the UI PR already does) | SC-2, SC-3, SC-12, SC-22, SC-24 |

Later stories' clients call `sessionLost()` on any `401` from an organizer route; they do not redirect themselves. Guest pages never call it.

## 5. Requirement and acceptance coverage

| Story criteria | Where it is decided |
|---|---|
| SC-1, SC-11, SC-29 (page texts) | already in `content.json`; unchanged |
| SC-2, SC-3, SC-12, SC-22 | §3.1/§3.2 success + F11; `next` is kept by `RequireSignIn` (F5) |
| SC-4 | A2 |
| SC-5 | §3.1 `409 EMAIL_TAKEN`; ERD `uq_accounts_email` + `ck_accounts_email_normal` |
| SC-6 | `password.Hash` (bcrypt cost 12, salted); `password_hash` never selected into a response; §2.6 |
| SC-7, SC-8 | §3.1 table (A1, A3) |
| SC-10, SC-19 | F2 (`UNREACHABLE`) |
| SC-13, SC-14, SC-18 | §3.2, A7 |
| SC-15 | §3.2 body returns the stored name; the form's name is never sent |
| SC-16 | §2.3 step (5), §2.4 |
| SC-20, SC-26, SC-27 | S2, F3, F5 |
| SC-21, SC-23 | F5; public routes are not wrapped in `RequireSignIn` |
| SC-24, SC-25, SC-36 | §3.4, S5, S3 |
| SC-28 | S1 (`HttpOnly`, `SameSite=Lax`); `useSession()` shape unchanged (F3) |
| SC-30…SC-34 | §3.5, F7–F9; defaults `""`, `""`, `""`, `email`, `true`, `true` |
| SC-35 | §3.5 (id from the session only) |
| SC-37 | §3.5 table |
| SC-38 | F9 (`false` → the existing failure line); the previous values stay because the cached profile is replaced only by a `200` body |

## 6. Open points left to the owner of the next step

| Point | Default in this design | Blocking |
|---|---|---|
| A sign-out whose `DELETE` fails leaves the server session alive (F3) | Accepted; it expires after 30 idle days and the visitor can sign out again | no |
| Per-address sign-in throttling (§2.4) | Not built; revisit if abused | no |
| `ORGANIZER_EMAIL` / `ORGANIZER_PASSWORD` for `Seed` | Optional; empty = skipped. The workspace supplies them for runs that need a starting organizer (services §2.2) | no |
