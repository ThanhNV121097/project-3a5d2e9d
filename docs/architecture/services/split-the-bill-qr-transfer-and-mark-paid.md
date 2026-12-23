# Service contract extension — Split the bill, QR transfer and mark paid (module `billing`)

Story: `docs/billing/stories/split-the-bill-qr-transfer-and-mark-paid.md` · Requirements: BILL-001 … BILL-005 · Tables: `docs/architecture/erd/split-the-bill-qr-transfer-and-mark-paid.md`

This file **extends** `docs/architecture/services.md` §3.7, which already fixes the four billing routes (`GET`/`PUT /v1/meetups/{id}/split`, `PUT /v1/meetups/{id}/payments/{name}`, `GET /v1/meetups/{id}/shares/{name}`), their bodies and the share rule. It **adds no route**. It narrows the order of checks the merged text leaves open, **clarifies one ambiguous sentence of the share rule**, adds one validation rule (`to_pay` bound), fixes the exact VietQR algorithm for the Go side, and lists the frontend changes the swap needs. It does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5), credentials (§2.2), or the routes of other modules. Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | **Mock vs. contract.** PR #37 reads and writes the generic `meetups` record, builds the QR in the browser from `lib/mock/profile` and computes a guest's share from every order | All three go (ERD B1, B2). The pages call the story's own client (§5). **The merged shapes win everywhere: no response shape is changed to suit the mock**; the frontend changes are the list in §5 | Reshaping the API to the mock: needs generic write access for guests and a guest read of all orders |
| S2 | **Order of checks.** The merged text lists the errors of each route but not which one wins when several apply | §4: *credential → existence (404) → body shape (400) → no-database 422 → state gate (409) → people-dependent 422*. A guest or a stranger is refused **before** any state or name is revealed; a polling meetup answers `409 NOT_LOCKED_YET` before a name that is not on it answers `422 NOT_IN_MEETUP` (same reasoning as orders S2) | Name check before the state gate: a polling meetup would answer a misleading 422 to a tick that is simply too early |
| S3 | **"Ties: lower in `people` first"** (merged §3.7) can be read as "nearer the start of the list". BILL-002 AC-13 (5.000 ₫ over [payer, A, B, C] → A 2.000, B 2.000, C 1.000) and AC-14 (1.000 ₫ over [payer, A, B] → A 1.000, B 0) are only true if *lower* means *further down the list* (a higher `position`) | **Clarified, not changed:** among equal round-ups the person with the **larger `position`** gives back first. The two acceptance vectors are the normative statement; the sentence was ambiguous, the vectors are not | Reading it the other way: A would be asked for 1.000 and C for 2.000, contradicting AC-13 |
| S4 | **`to_pay` above 999.999.999.999** (each field may be at the cap, so the sum can be three times it) | `422 OUT_OF_RANGE` on `bill_total` with message "What is to pay must not be more than 999.999.999.999 ₫"; nothing saved (ERD B3). The page shows the message under the Bill field and keeps the previous figures (SC-12) | Raising the column cap: a `CHECK` rewrite on a populated table for a bill nobody splits |
| S5 | **Where does the "settled" decision live?** Merged §1.1 says billing moves status "through `meetups.SetStatus`"; no such function has been designed (the lock story writes status itself, with `canMove`), and billing must change the status **in the same transaction** as the ticks and shares | Billing issues the two guarded `UPDATE`s of ERD §2.1 step 8 itself, inside its transaction, with the status predicate in the `WHERE` (so a concurrent admin edit cannot be overwritten). The legal moves are those of merged §3.0 — `scheduled`/`orders-locked` → `settled`, `settled` → `orders-locked`/`scheduled` — and billing writes no other. If `meetups` exports a `SetStatus(ctx, tx, id, from, to)` by the time the BE is written, billing may call it instead **only if it takes the caller's `pgx.Tx`**; otherwise the two statements stay | A separate transaction for the status: a crash between the tick and the status leaves "everyone paid, not settled" |
| S6 | **Guest share when it cannot be read.** BILL-005's failure table says "not applicable"; the page must still draw | The page shows the person's name and the "Waiting for {payer} to confirm" pill **without an amount** for any answer that is not `200` (`403`, `404`, `409 NOT_LOCKED_YET`, `500`, offline). No separate error state is drawn (SRS open question 3) | A new error panel: a state the design did not draw |
| S7 | **A guest page that sends a request for every name** | `JoinPay` always requests `GET …/shares/{name}` for the chosen name with `X-Edit-Token` when the device has one and without it otherwise, and lets `403` render the no-amount state. One code path; SC-37 is then the API's refusal, not a branch in the browser. The organizer opening the page for their own name is the same request, authorised by the session cookie | Skipping the request when no token is stored: a second branch that SC-37 would not exercise against the real refusal |
| S8 | **Settle on a prefilled bill.** The Bill field starts at the sum of the orders when no bill is saved (SC-7); that figure is **not saved** until the organizer types | Unchanged and made explicit: `is_bill_saved` is `false` until a `PUT` with `bill_total > 0`; ticking everyone before that does **not** settle (SC-28). The page never auto-saves the prefilled figure | Saving the prefill on first tick: the organizer would "enter" a bill nobody typed |
| S9 | **Rapid typing** (every change is a `PUT` of the whole panel, merged §3.7) | The client **debounces 400 ms**, sends only the latest panel, and **ignores the answer of any request that is not the newest sent** (a sequence number in the client). The preview of §5 F3 keeps the screen live meanwhile. `PUT` is idempotent, so a repeat is harmless | One request per keystroke with no ordering: an older answer could overwrite a newer figure |
| S10 | **Response caching.** The bodies hold money and a QR payload | Every response of these four routes carries `Cache-Control: no-store`, `Vary: Cookie, X-Edit-Token` and `X-Request-Id` | Default caching: a shared proxy could replay one guest's payload to another |

## 2. The share rule, as the Go side implements it

The merged text (§3.7) is normative; this section adds only precision. All arithmetic is `math/big` (a product of two 10¹²-scale numbers overflows `int64`; `float64` is wrong above 2⁵³, so the browser's `Math.ceil(pool * w / total / unit)` is wrong in the upper range — §5 F9).

```
to_pay   = max(0, bill_total + ship − discount + tip)           // bill_total is order_sum when no bill is saved
W        = Σ w_i   where w_i = ordered_i in "orders" mode (all w_i = 0 → every w_i = 1), else w_i = 1
exact_i  = to_pay × w_i / W                                      // a rational, never rounded early
round_i  = ceilDiv(to_pay × w_i, W × 1000) × 1000                // every person except the payer
payer    = to_pay − Σ round_i
```

If `payer` is negative: set the payer's share to `0`, `excess = Σ round_i − to_pay`, and order the non-payers by `key_i = round_i × W − to_pay × w_i` **descending** (an exact integer comparison, never a float), ties by **larger `position` first** (S3). Take `1.000` off each in that order, one step per person, until `Σ round_i ≤ to_pay`; the payer's share is `to_pay − Σ round_i` (`0 ≤ it < 1.000`). Because every `round_i − exact_i < 1.000` and `payer_exact ≥ 0`, `excess < 1.000 × (number of non-payers whose round-up is not 0)`, so one step per such person is always enough and no share goes below `0` (a person with `key_i = 0` has `round_i = exact_i` and is never reached before one with a larger key). The result **always sums to `to_pay`** and is never negative.

| Vector (normative, BILL-002) | Result |
|---|---|
| 850.000 over [payer, A, B, C], equal | A, B, C 213.000, payer 211.000 |
| 100.000, orders Lan 70.000 / Khanh 30.000 | Lan 70.000, Khanh 30.000 |
| 5.000 over [payer, A, B, C], equal | A 2.000, B 2.000, C 1.000, payer 0 |
| 1.000 over [payer, A, B], equal | A 1.000, B 0, payer 0 |
| 100.500 over [payer, A], equal | A 51.000, payer 49.500 |
| `to_pay` 0 | every share 0 |
| one person (the payer) | the whole amount |

`custom` mode: `share_i = custom_share_i` as typed, nothing adjusted; `gap = to_pay − Σ share_i` (positive = short, negative = over). Outside `custom`, `gap` is always `0`.

**The payer** is the person whose `name_key` equals `lower(btrim(meetups.payer))`, else the person at `position = 1` (ERD B5). A person with `has_paid` and the payer both count as paid; `collected = Σ share_i` over paid people (the payer included); `unpaid_count` = non-payers not paid.

**Settle decision** (evaluated after every `PUT …/split` and `PUT …/payments/{name}`):
`settled = (to_pay > 0) ∧ (bill_total > 0) ∧ (gap = 0) ∧ (every non-payer has has_paid)`. Moves: `settled` true and `status ∈ {scheduled, orders-locked}` → `settled`; `settled` false and `status = settled` → `orders-locked` when `meetups.orders_locked_at IS NOT NULL`, else `scheduled`. Nothing else changes status.

**VietQR payload** — the same algorithm as `src/lib/vietqr.ts` (EMVCo, NAPAS `A000000727`, service `QRIBFTTA`, CRC-16/CCITT-FALSE). With `f(id, v) = id + two-digit decimal len(v) + v` (length in bytes; every character is ASCII):

```
account  = digits of bank_account_number                  // stored digits only (ERD accounts CHECK)
bin      = auth.BankByCode(bank_code).BIN
merchant = f("38", f("00","A000000727") + f("01", f("00", bin) + f("01", account)) + f("02","QRIBFTTA"))
amount   = f("54", decimal(share))                         // share > 0 always when a payload is made
note     = fold(meetup title)                              // below
extra    = note == "" ? "" : f("62", f("08", note))
body     = "000201" + f("01","12") + merchant + "5303704" + amount + "5802VN" + extra + "6304"
payload  = body + CRC16(body)                              // 4 upper-case hex digits, zero-padded
```

`fold(title)`: Unicode NFD, drop every combining mark (`unicode.Mn`), `đ → d`, `Đ → D`, drop every rune that is not `[A-Za-z0-9 ]`, trim spaces, keep the first 25 characters (cut **after** trimming, as the browser does; a trailing space left by the cut stays). Use `golang.org/x/text/unicode/norm` (already an indirect dependency of `pgx`; `run_go_mod_tidy` records it). **One shared test vector is committed on both sides:** the expected string is produced once by the browser's `vietQrPayload` from fixed inputs (bank `VCB`, BIN `970436`, account `0123456789`, amount `213000`, title `Cà phê sáng thứ Bảy`) and pasted into a Go test and a Vitest test; a second pair pins `CRC16("123456789") = "29B1"`.

## 3. Endpoints

Universal: `500 INTERNAL`, `503 UNAVAILABLE`; `400 MALFORMED_REQUEST` on `PUT` routes (not JSON, wrong `Content-Type`, over 64 KiB, a field of the wrong JSON type — `"bill_total": "5"` —, an undefined field with `UNKNOWN_FIELD`; a `GET` with a body or any query parameter is `422 UNKNOWN_PARAMETER`). Not repeated per route. The routes keep the bodies of merged §3.7; this section states what the merged text left open.

### 3.1 `GET /v1/meetups/{id}/split`

**Auth** — organizer of `{id}` or admin. No lock; computed live (ERD §2.3). **Success** `200` — the body of merged §3.7, field for field. Added precision:

| Field | Rule |
|---|---|
| `meetup`, `title`, `payer`, `status` | as stored; `payer` is the display name in `meetups.payer` |
| `bill_total`, `ship`, `discount`, `tip`, `split_mode` | as stored |
| `is_bill_saved` | `bill_total > 0` |
| `order_sum` | Σ `price × qty` of every line of the meetup — what the **Bill** field starts at when `is_bill_saved` is `false` (SC-7) |
| `to_pay`, `shares_total`, `gap`, `collected`, `unpaid_count` | §2 |
| `shares[]` | in `position` order; `name` is the name as stored; `is_payer`, `ordered_amount`, `custom_share` (what was typed, `0` if nothing), `share`, `is_paid` (the payer is always `true`), `qr_state`, `qr_payload` (`string` or `null`) |
| `qr_state` | `NOTHING_TO_TRANSFER` (payer, `is_paid`, or `share = 0`) → `MISSING_ACCOUNT` (no `bank_code`/number, or a `bank_code` `BankByCode` no longer knows) → `READY`, tested in that order (BILL-005 pt 4). `qr_payload` is non-`null` only for `READY` |

The organizer's `status` is shown by the page ("Settled"). The bank, account number and holder are **not** fields of this body. A `polling` meetup answers `200` with the estimate (the page is reachable, the `PUT` is not).

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no organizer or admin session and no edit token |
| `PERMISSION_DENIED` | 403 | a well-formed `X-Edit-Token` and no session (a guest) |
| `NOT_FOUND` | 404 | unknown meetup, or another organizer's (`We could not find this meetup`, SC-8); also a meetup with no `account_id` for a non-admin |

### 3.2 `PUT /v1/meetups/{id}/split`

**Auth** — as `GET`. Body and success as merged §3.7 (whole panel replaced; success body = the `GET` body). Field rules, all problems of one stage returned together in `details`:

| Field | Rule | Detail code |
|---|---|---|
| `bill_total`, `ship`, `discount`, `tip` | required (missing or `null`); a JSON integer token `0 … 999999999999`; a negative, a fraction (`12.5`), an exponent form (`1e3`) or a value above the cap | `REQUIRED` / `OUT_OF_RANGE` |
| `split_mode` | required; `orders` \| `equal` \| `custom` | `REQUIRED` / `NOT_ALLOWED` |
| `custom_shares` | required (may be `[]`); at most 60 items | `REQUIRED` / `TOO_MANY` |
| `custom_shares[i].amount` | required; integer `0 … 999999999999` (SC-23: a negative is `OUT_OF_RANGE` on this field) | `REQUIRED` / `OUT_OF_RANGE` |
| `custom_shares[i].name` | required; trimmed, ≤ 60 chars; a name on the meetup (matched by `name_key`); not repeated | `REQUIRED` / `TOO_LONG` / `NOT_IN_MEETUP` / `NOT_UNIQUE` (people-dependent stage) |
| `bill_total` (second rule) | `to_pay` above 999999999999 after the extras (S4) | `OUT_OF_RANGE` (message names the sum, not a field the user typed alone) |

People **not listed** in `custom_shares` get `custom_share = 0`. `custom_shares` of names in `orders`/`equal` mode are validated and stored the same way (so switching mode loses nothing). Allowed in `scheduled`, `orders-locked`, `settled`; `polling` → `409`. After saving, the status is re-evaluated (§2); the answer carries the new `status`. **Idempotent.**

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session and no token |
| `PERMISSION_DENIED` | 403 | a guest edit token and no session |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `VALIDATION_FAILED` | 422 | any row of the table above, `details[].field` = `bill_total`, `ship`, `discount`, `tip`, `split_mode`, `custom_shares`, `custom_shares[i].amount`, `custom_shares[i].name` |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` (SC-9) |

### 3.3 `PUT /v1/meetups/{id}/payments/{name}`

**Auth** — organizer of `{id}` or admin; a guest token without a session answers `403` (SC-30), another organizer `404`. **Request** `{"is_paid": true | false}`; nothing else is accepted. `{name}` is URL-encoded, matched by `name_key`, longer than 60 characters is simply not on the meetup. **Success** `200` — the `GET …/split` body after the change, so the progress line and the status are the server's (SC-26, SC-27). Re-evaluates settled / unsettled (§2). **Idempotent** (the same tick twice changes nothing and answers `200`). The payer's own tick is stored and changes nothing.

| Code | HTTP | Trigger |
|---|---|---|
| `UNAUTHENTICATED` | 401 | no session and no token |
| `PERMISSION_DENIED` | 403 | a guest edit token and no session (SC-30) |
| `NOT_FOUND` | 404 | unknown meetup or another organizer's |
| `VALIDATION_FAILED` | 422 | `is_paid` missing or `null` (`REQUIRED`); `{name}` not on the meetup — field **`paid`**, `NOT_IN_MEETUP` (SC-30) |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` |

A wrong JSON type for `is_paid` (`"yes"`) is `400 MALFORMED_REQUEST`.

### 3.4 `GET /v1/meetups/{id}/shares/{name}` — "My share"

**Auth** — one of, judged in this order: the admin session; the organizer's session **when `{name}` is the payer** (the payer's own card); `X-Edit-Token` whose sha256 equals the stored `edit_token_hash` of `{name}` (constant-time). Anything else on a meetup that has that name is `403`. **Success** `200` — the body of merged §3.7 (`meetup`, `title`, `payer`, `name`, `amount`, `is_paid`, `is_payer`, `is_bill_saved`, `lines`, `qr_state`, `qr_payload`). Added precision:

| Field | Rule |
|---|---|
| `name` | as stored (first spelling typed), not as requested |
| `amount` | this person's share by §2, computed live from the current orders (the estimate of SC-34 when `is_bill_saved` is `false`) |
| `is_paid`, `is_payer` | `is_paid` is `true` for the payer |
| `lines[]` | this person's order lines in sent order: `item_name`, `size`, `sugar`, `ice`, `note`, `qty`, `price` (per cup, VND, `size_up` included); `[]` when nothing was ordered. **`item_name` is a departure from the mock's `item` id** — the page then needs no `menu_items` read (§5 F6) |
| `qr_state`, `qr_payload` | as §3.1, for **this person's amount**; `NOTHING_TO_TRANSFER` for the payer, a paid person or an amount of `0`; `qr_payload` is `null` unless `READY` |

**No** bank, account number, holder, other person's name, amount or paid state, and no `status`, appears in this body (SC-43). Not rate-limited. A request whose credential does not own `{name}` is refused with `403` **before** the state gate, so a stranger learns nothing about whether the bill exists.

| Code | HTTP | Trigger |
|---|---|---|
| `PERMISSION_DENIED` | 403 | missing, malformed or wrong token for this name and no admin/payer session (SC-37, SC-43 — no amount, no payload) |
| `NOT_FOUND` | 404 | unknown meetup, or `{name}` is not on it |
| `CONFLICT` | 409 | `NOT_LOCKED_YET` — still `polling` |

There is no `401` on this route: a guest has no sign-in to be asked for (merged §2.2).

## 4. Order of checks

For every route: (1) **credential** — a request with no session and no well-formed `X-Edit-Token` is `401` (not on `GET …/shares/{name}`, which has no `401`); a well-formed token without a session on an organizer route is `403`; (2) **existence and ownership** — unknown meetup, or another organizer's, is `404`; on `GET …/shares/{name}` the credential for `{name}` is checked here and a name not on the meetup is `404`, a name the caller does not own is `403`; (3) **body** — `400` (shape, unknown field), then the **no-database `422`s** (types and ranges, closed sets, counts, lengths); (4) **state gate** — `polling` → `409 NOT_LOCKED_YET`; (5) **people-dependent `422`s** (`custom_shares[i].name`, `paid`) and `to_pay` bound; (6) the write and the settle decision, one transaction. No billing route touches the add-limiter (it is not an add). A request refused at step 1–4 changes nothing and takes no row lock past the meetup read.

## 5. Frontend changes (the swap)

The mock is deleted when this lands, not merged with it. The story's own client **`src/lib/split-the-bill-qr-transfer-and-mark-paid.ts`** (same basename as the story slug) is the single swap point; every request goes to `${VITE_API_URL ?? "/api"}/v1/…` with `credentials: "include"`, `Content-Type: application/json` on writes and `X-Edit-Token` from `tokenFor(code, name)` (the responses story's token store, `src/lib/invite-page-survey-answers-rsvp-add-to-calendar-re.ts`; this story depends on that file and waits for it rather than writing a second token store).

| # | Change | Why |
|---|---|---|
| F1 | **Client.** Exports `useSplit(id)` (the `GET …/split` read with `reload()`), `saveSplit(id, panel)` (the `PUT`), `setPaid(id, name, isPaid)` (the tick) and `useMyShare(meetupId, code, name)` (the guest read). Each write returns the server's body and replaces the page's state with it | The page renders what the server returns (BILL-002 pt 8) |
| F2 | **`MeetupSplit`** stops reading `useRecord("meetups")`, `useCollection("orders")` and `useProfile()`, and no longer imports `BANKS` or `vietQrPayload`. Title and payer come from `useSplit`. `401` → the existing `RequireSignIn` redirect with `next`; `404` → the "We could not find this meetup" `h1`; the page is mounted behind `RequireSignIn` already | One read replaces three (B2) |
| F3 | **`SplitTool`** takes the server's `shares` as its figures and keeps its own `computeSplit` **only as a preview** between a keystroke and the answer (and as the whole engine of `/split`, which has no server). When an answer arrives it replaces the preview; a later answer than the newest sent is ignored (S9). The preview takes as payer the person the server flags `is_payer`. `custom` amounts come from `shares[].custom_share` so a reload shows what was typed (SC-6) | The browser's *last person* fallback differs from the server's (B5) |
| F4 | **`togglePaid`** calls `setPaid`, shows the tick at once, **returns it to its earlier state and shows a message when the call fails** (SC-31), and takes `status`, `collected` and `unpaid_count` from the answer. **The "everyone paid → settled" code that PR #37 added to the page is deleted**; the server decides (S5) | B1 |
| F5 | **Save failure** (SC-12): a failed `saveSplit` leaves the previous figures and shows a message that the bill was not saved; `422` on `bill_total` shows the server message under the Bill field. Two new words in `content.json`: `pages.msplit.saveFailed` ("The bill was not saved. Check your connection and try again.") and `pages.msplit.tickFailed` ("That tick was not saved. Try again."), rendered with `role="alert"` and the existing danger token. PR #37 did not build these (the mock cannot fail) | SC-12, SC-31 |
| F6 | **`JoinPay` / `MyShare`.** `useShare.ts` is **deleted**. `JoinPay` reads `useMyShare(meetup.id, code, name)` and no longer reads `orders` or `menu_items`; `MyShare` takes `{amount, is_paid, is_payer, is_bill_saved, lines}`; `MyDrinks` renders `lines` (`item_name`, the choices through `useChoiceText`, `price × qty`). Any non-`200` answer renders the name with no amount and the "Waiting for {payer} to confirm" pill (S6, S7) | B2 |
| F7 | **`QrCard`** keeps its props. Both pages map `qr_state`: `NOTHING_TO_TRANSFER` → `nothing`, `MISSING_ACCOUNT` → `payload = null`, `READY` → `payload = qr_payload`. The page never builds a payload and `QrCard` never shows a number as text (SC-43) | The server decides which of the three cards, so the three tests of BILL-005 pt 4 run in one place |
| F8 | `src/lib/mock/profile.ts` stays for the Account page until the auth swap removes it; **billing no longer imports it** | Import boundary |
| F9 | **`src/lib/split.ts`** is made to follow §2 so `/split` and the preview agree with the server: (a) amounts are computed with `BigInt` (inputs up to 12 digits make `pool × weight` exceed 2⁵³); (b) the give-back step for a negative payer share is added (the current code gives the payer `max(0, …)` and leaves the others' shares **above** `to_pay`, which breaks BILL-002 AC-13/14); (c) among equal round-ups the person lower in the list (larger index) gives back first (S3). The existing `src/test/split.test.ts` gains the AC-13/14/15 vectors and a property run of SC-19 | BILL-006 uses "the same rules" |

## 6. Go seams (module `billing`)

Package `internal/billing`, one `Register(mux, deps)` mounted by `internal/server` with one added line. Files: `rules.go` (the share rule and the settle decision — **pure functions, no database, no `net/http`**, so the SC-19 property test runs thousands of cases quickly), `vietqr.go` (§2), `store.go` (the four queries of ERD §4 and the two guarded status updates), `handlers.go` (the four routes), `refresh.go`. Dependencies are narrow interfaces so tests use fakes:

```go
// auth's exported functions (merged auth contract); billing never reads accounts directly.
type Bank struct{ Code, Name, BIN string }
type Profile struct{ BankCode, Number, Holder string }
type Accounts interface {
    Profile(ctx context.Context, accountID string) (Profile, error)
    BankByCode(code string) (Bank, bool)
}

// Refresh is the seam the lock story calls inside its own transaction after it sets orders-locked.
func Refresh(ctx context.Context, tx pgx.Tx, meetupID string, now time.Time) error
```

- **Credentials.** Resolved with the project's `data.Caller` and `Credentials` (the data story). `PersonIDs` is resolved from `X-Edit-Token` for the shares route only; the comparison is `subtle.ConstantTimeCompare` on the two sha256 digests; a header that is not 43 base64url characters counts as no token (never a `400`).
- **Transactions.** One `inTx(ctx, pool, fn)` with the 5 s statement timeout, as in the orders story; a `pgconn` `23514` (a `CHECK`) is `apikit.Fail` → `422`, `23505` → `409`, the rest `500 INTERNAL`. The `to_pay` bound is checked **before** the `UPDATE`, so `ck_meetup_people_money_range` is never the first line of defence.
- **Logging.** Per request: `request_id`, route pattern, status, duration, caller kind. **Never** a name, an amount, the bank number, the holder, a payload, a token or a body (merged §7).
- **Rounding functions take and return `*big.Int`** and convert to `int64` only at the edge, where the bound of S4 makes it safe.

## 7. Test obligations

| Level | What |
|---|---|
| Unit, pure (`rules.go`) | Every vector of §2; a **property test** (SC-19): for random `to_pay` in `0 … 999.999.999.999`, 1 to 30 people, random orders, both modes, a random payer position — Σ shares = `to_pay`, no share < 0, the payer's share < 1.000 when anyone else was rounded up; the S3 tie-break; `W = 0` falls back to equal; `custom` gap sign |
| Unit, `vietqr.go` | The shared vector and `CRC16("123456789") = "29B1"` of §2; a title with `Đ`, tone marks and punctuation; a 40-character title is cut at 25; an empty note leaves out tag 62 |
| Integration (real Postgres, `TEST_DATABASE_URL`) | SC-1…SC-12 (404 not-own, 409 polling, 422 naming each field incl. `bill_total` over the `to_pay` bound), SC-25…SC-31 (settle, unsettle to `orders-locked` and to `scheduled`, guest 403 / other organizer 404, name not on meetup → 422 `paid`), SC-32…SC-44 server half (token required, 403 for another name, payload present but **no `bank`, `account` or `holder` key** in the JSON — assert on the decoded key set —, `MISSING_ACCOUNT` makes no payload, `NOTHING_TO_TRANSFER` for payer, paid and 0 share). A concurrency test: two simultaneous ticks of the last two people settle the meetup exactly once and leave a consistent `share_amount` |
| Contract | The four routes' response key sets match §3 exactly; every error `details[].field` named in §3 is produced by at least one case |
| Frontend (Vitest) | `split.ts` vectors and the property run (F9); `useMyShare` renders the no-amount state on `403`; the tick returns on a failed `setPaid` |

## 8. Traceability

| Requirement | Route(s) |
|---|---|
| BILL-001 | `GET`, `PUT /v1/meetups/{id}/split` |
| BILL-002 | `PUT /v1/meetups/{id}/split` (mode, custom shares), §2 |
| BILL-003 | `PUT /v1/meetups/{id}/payments/{name}`, the settle decision of §2 |
| BILL-004 | `GET /v1/meetups/{id}/shares/{name}` |
| BILL-005 | `qr_state` / `qr_payload` of `GET …/split` and `GET …/shares/{name}` |
| BILL-006 | none (browser only, `src/lib/split.ts`) |
