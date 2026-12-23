# Service contract extension — Survey results by time slot and lock time and venue (module `meetups`)

Story: `docs/meetups/stories/survey-results-by-time-slot-and-lock-time-and-venu.md` · Requirements: MTG-008, MTG-009, MTG-010, MTG-011, MTG-012 (channel only), MTG-013 (drawn only) · Tables: `docs/architecture/erd/survey-results-by-time-slot-and-lock-time-and-venu.md`

This file **extends** `docs/architecture/services.md` §3.5. The lock (`POST /v1/meetups/{id}/lock`) and the channel change (`PUT /v1/meetups/{id}/reminder-channel`) are already fixed there with their fields and status codes; they are built as written and this file only closes what the merged text leaves open. It adds one read route and **withdraws one** (S1). It does not redefine the error envelope (§2.3), pagination (§2.4), the validation boundary (§2.5), credentials (§2.2) or the generic collection routes (`site-data-from-the-database.md`). Paths are written as the backend mounts them, **without `/api`**. A failed query is `500 INTERNAL`; `503 UNAVAILABLE` is only a refused connection (`apikit.Fail` already does this).

The mock (`src/lib/mock/survey-results-by-time-slot-and-lock-time-and-venu.ts`, PR #31) was read and judged: it holds only the two writes. Its reads go through the design's data layer. What it got right, what it did in the browser that belongs to the server, and every frontend change are in §1 and §5.

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| S1 | **Conflict with a merged contract.** Merged §3.5 defines `GET /v1/meetups/{id}/results` (server-side tallies: `slots[].free_count/free_names/is_best`, `areas`, `budgets`, `favourites`, `dietary`, `people`, `rsvp_summary`) as the source of MTG-008/009/011. The approved page already computes all of that in the browser from the raw answers with `src/lib/slots.ts` (`tallySlots`, `bestSlot`, `summariseSurvey`), and so do Home's survey band (SITE-005, merged §10: it tallies `GET /v1/responses?meetup=m-sat`) and the guest pages. The story's own assumption allows either side to tally | **`GET /v1/meetups/{id}/results` is not built; it is withdrawn from the contract.** The page reads the raw answers and tallies with the one existing function. No other story calls `/results` (checked: only §3.5 and the traceability table name it), so nothing merged depends on it. The traceability rows for MTG-008/009/011 are replaced by §6 of this file | **Build `/results` and swap the page to it.** Cost: a second tally written in Go that must agree with `slots.ts` on ties, ranking and "answered" (it would drift, the same trap create-story D4 refused), plus rewriting `SlotBars`, `SurveySummary` and `RsvpList` — approved components that Home and the guest page also use — to take pre-tallied props, for no behaviour the criteria ask for. If the habits or suggestion story later needs server-side tallies it adds its own endpoint with its own contract |
| S2 | SC-4 says the page's data call answers `401` signed out and SC-2 `404` for another organizer's or a missing id. The generic `GET /v1/meetups/{id}` answers **404 for no session** (`data` §3: an unreadable row is 404), so it cannot give SC-4, and it also returns the public projection to anyone holding the code, which is not "the organizer's page data" | **Add `GET /v1/my-meetups/{id}`** beside the existing `POST` / `GET /v1/my-meetups` of the create story (same module, same credential, same serialiser): organizer session required (`401` otherwise), the organizer's own meetup in the **Meetup — full** shape (`404` for another's or an unknown id). The page uses it instead of the generic read for the meetup record. The raw answers and the venue names stay on the generic reads (S3) | Keep the generic read and test 401 elsewhere: SC-4 would have no endpoint that satisfies it. Return answers inside the same call (the story's "one endpoint" wording): a second shape for responses next to the generic list that already applies the `dietary` rule — two implementations of the privacy rule |
| S3 | Where do the raw answers and venues come from? | **`GET /v1/responses?meetup=<id>&limit=100`** and **`GET /v1/venues`**, unchanged (`data` §4.1, §3). For the meetup's organizer a response carries `dietary`; for anyone else the key is omitted, and the list for another account is `200` with `items: []` (it never answers 403). People are capped at 60 per meetup (responses story E5), so one page of 100 holds every answer | A new organizer-only list of answers: duplicates the visibility rule (S2) |
| S4 | Credentials on the three organizer routes | Judged exactly as create-story §2: the **organizer session** (`chot_session`) resolves the account; the **admin** session is also accepted on lock and channel (merged text) and then no ownership filter applies; on `GET /v1/my-meetups/{id}` an admin cookie alone is `401` (the `my-` routes are the organizer's). **A guest `X-Edit-Token` is never read on these routes**: with no session the answer is `401`, with a session the header is ignored (create-story D4; it answers SC-18 and the story's "guests' edit tokens never apply") | Answering `403` for a token with no session (merged §2.2): a second status for the same "you are not signed in" meaning on routes of one module |
| S5 | Order of checks on the two writes | (1) credential → `401`; (2) `Content-Type: application/json`, strict decode, body ≤ 64 KiB → `400`; (3) the meetup by id (and `account_id` for an organizer) → `404`; (4) body validation, **all problems together** → `422`; (5) the write → `409` when the lock's conditional `UPDATE` matches nothing. So a request that is both unknown-meetup and invalid is `404` (nothing about another's meetup is revealed), and a second lock with a bad slot is `422`, with a good one `409` | `409` before `422`: a client could not tell whether its body is wrong while the meetup is already locked |
| S6 | Which instant counts as "one of the meetup's times" | The sent moment is parsed from RFC 3339 in any offset and compared **as an instant** with `meetup_slots.starts_at` (stored truncated to whole seconds). `2026-12-26T08:00:00Z` equals `2026-12-26T15:00:00+07:00`. Fractional seconds do not match a slot, so they are `NOT_IN_MEETUP`. Stored and returned with `+07:00` | Comparing strings: the mock compares instants already; a string compare would refuse a valid slot sent in another offset |
| S7 | Venue constraint | Any **existing** venue (ERD E4). The candidate list is not enforced server-side | Requiring a candidate: not in the merged contract, and SC-21 would need a server special case |
| S8 | No `Idempotency-Key`; retries | The lock is not idempotent by design: a retry after a lost `200` answers `409 ALREADY_LOCKED`. The client treats a `409` as "somebody (this device, a second tab) already locked it", refetches the meetup so the page moves to the locked card, and still rejects the call (S9). The channel change is idempotent | Making the lock return `200` for the same time and venue: hides the real second-organizer-tab case and contradicts SC-27 |

## 2. Endpoints

Universal: `500 INTERNAL` and `503 UNAVAILABLE` on every endpoint; `400 MALFORMED_REQUEST` on the two writes (not JSON, wrong `Content-Type`, body over 64 KiB, wrong JSON type, **any field not in the table** with `details[].code = UNKNOWN_FIELD`, e.g. `status`, `account_id`, `code`). Responses carry `Cache-Control: no-store` and `X-Request-Id`. Moments are RFC 3339 with `+07:00`; money is an integer of VND (all zero on a new meetup).

### 2.1 `GET /v1/my-meetups/{id}` — the organizer's page record

**Purpose** — the meetup behind `/meetups/:id`. **Traces to** — MTG-008 AC-1/AC-11, SC-1…5. **Auth** — organizer session.

| Name | In | Type | Required | Constraints |
|---|---|---|---|---|
| `id` | path | string | yes | a meetup id; no other query parameter is defined: any one → `422 UNKNOWN_PARAMETER` |

**Success** — `200`, **Meetup — full** serialised by the one meetup serialiser `data` exports (`final_slot` and `venue` omitted while the meetup is `polling`):

```json
{
  "id": "6f1c…", "code": "saturday-ca-4k7x", "title": "Saturday catch-up", "description": "",
  "organizer": "Linh", "payer": "Linh", "status": "polling",
  "slots": ["2026-12-26T15:00:00+07:00", "2026-12-27T10:00:00+07:00", "2026-12-28T19:00:00+07:00"],
  "candidate_venues": ["hem-24"], "people": ["Linh", "Lan", "Khanh", "Mai", "Tuan"],
  "bill_total": 0, "ship": 0, "discount": 0, "tip": 0,
  "split_mode": "orders", "paid": [], "reminder_channel": "email",
  "updated_at": "2026-12-23T10:19:32+07:00"
}
```

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no, unknown, expired or signed-out organizer session; only an admin cookie; only a guest token |
| `NOT_FOUND` | 404 | — | unknown id, or another organizer's meetup, or a meetup with no account (a sample): one answer, nothing tells them apart |
| `VALIDATION_FAILED` | 422 | `UNKNOWN_PARAMETER` | an undefined query parameter |

Read-only; answers a signed-in owner for a `settled` meetup too.

### 2.2 `POST /v1/meetups/{id}/lock` — lock the time and the venue

**Purpose** — fix one proposed time and one venue; `polling` → `scheduled`. **Traces to** — MTG-010 (SC-19…29). **Auth** — organizer of `{id}`, or admin (S4). Merged §3.5 is the base; this section adds every code.

| Field | Type | Required | Rule | Failure `details[]` |
|---|---|---|---|---|
| `final_slot` | string, RFC 3339 moment, any offset | yes | valid; equal as an instant to one of the meetup's `slots` (S6) | `final_slot` `REQUIRED` (absent, `null` or blank); `INVALID_FORMAT`; `NOT_IN_MEETUP` |
| `venue` | string, venue id | yes | an existing venue (S7) | `venue` `REQUIRED`; `UNKNOWN_REFERENCE` |

**Success** — `200`, **Meetup — full** as the lock left it: `status: "scheduled"`, `final_slot` (with `+07:00`), `venue`, everything else unchanged. The lock writes only the three columns and `updated_at` (ERD §2.1). Everyone who holds the invite code sees the locked plan on their next read of `GET /v1/meetups?code=` (SC-29), and any guest write after it answers `409 SURVEY_CLOSED`.

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no organizer or admin session |
| `NOT_FOUND` | 404 | — | unknown meetup or another organizer's; **nothing is changed** (SC-24) |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` where applicable | above |
| `VALIDATION_FAILED` | 422 | the table above; `field` is `final_slot` or `venue` | one or more rules broken; the meetup stays `polling` (SC-25, SC-26) |
| `CONFLICT` | 409 | `ALREADY_LOCKED` | the status is not `polling`; of two simultaneous locks the first commits and the second is refused (ERD E2, SC-27). Nothing is changed |
| `INTERNAL` | 500 | — | a query failed (SC-28: the client shows "could not be locked", no locked card) |

Concurrency and safety: validation reads (Q1, Q3, Q4) are advisory; the conditional `UPDATE` is the only decision about state (ERD E2). It waits for any guest write that holds the row's `FOR SHARE` lock (ERD E1), so the locked tally contains every answer committed before the lock. A `23503` raised at commit (a slot or venue removed by the admin between the check and the write) is mapped to `422` on its field, never `500`. The legal-move table of merged §3.0 is the one place `polling → scheduled` is defined: the lock calls the same `canMove` the status machine uses, but writes the status together with `final_slot` and `venue_id` in one statement, which `SetStatus` (status only) cannot, so it does not go through `SetStatus`.

### 2.3 `PUT /v1/meetups/{id}/reminder-channel` — how reminders will go out

**Purpose** — save the channel on the meetup. Nothing is sent and no address is collected (AFTER LAUNCH). **Traces to** — MTG-012 pt 1, pt 2 (SC-38, SC-40). **Auth** — organizer of `{id}`, or admin (S4).

| Field | Type | Required | Rule | Failure `details[]` |
|---|---|---|---|---|
| `reminder_channel` | string | yes | `email` or `zalo`, exactly (no trimming or case folding) | `reminder_channel` `REQUIRED` (absent or `""`); `NOT_ALLOWED` (any other value, e.g. `sms`) |

**Success** — `200`, **Meetup — full** with the new `reminder_channel`. Any status accepts it. Idempotent (same value → `200`).

| Code | HTTP | `details[]` | Trigger |
|---|---|---|---|
| `UNAUTHENTICATED` | 401 | — | no organizer or admin session |
| `NOT_FOUND` | 404 | — | unknown meetup or another organizer's; nothing changes |
| `MALFORMED_REQUEST` | 400 | `UNKNOWN_FIELD` where applicable | above; a non-string `reminder_channel` is a wrong JSON type → `400` |
| `VALIDATION_FAILED` | 422 | `reminder_channel` `REQUIRED` / `NOT_ALLOWED` | above; the stored value is unchanged (SC-40) |

## 3. Package seams (`internal/meetups`)

```go
// Register already mounts POST and GET /v1/my-meetups (create story). This story adds three routes to it.
// The literal /v1/my-meetups/{id} and /v1/meetups/{id}/lock are more specific than /v1/{collection}/{id}
// and /v1/{collection}, so ServeMux selects them; there is no pattern conflict. Nothing is mounted under /api.
//   GET /v1/my-meetups/{id}
//   POST /v1/meetups/{id}/lock
//   PUT  /v1/meetups/{id}/reminder-channel
type Deps struct {
    Pool     *pgxpool.Pool
    Sessions interface{ Account(r *http.Request) (accountID string, ok bool, err error) } // auth.Sessions
    Admin    interface{ IsAdmin(r *http.Request) (bool, error) }                          // the same adapter data.Credentials uses
}
```

- **Files:** `one.go` (the read), `lock.go`, `channel.go` and their tests. No change to `create.go` or `list.go`.
- **Ownership** is one helper `ownedMeetup(ctx, caller, id)` that runs Q1 and returns `ErrNotFound` for a missing row and for another account's row alike; the three handlers call it, nothing else decides who may touch a meetup.
- **Serialiser and batched child loader:** the exported ones of `internal/data` (S4 of the data design). These routes never build a meetup's JSON by hand, so the omitted-key rule (`final_slot`, `venue` absent while `polling`) and the `+07:00` output exist once.
- **Clock:** `bizclock.Now()` for `updated_at`; `now()` appears in no SQL. Random bytes are not needed.
- **Validation:** `apikit.Decode` (strict) for the bodies; a small allow-list for the one query check; every problem of one request is collected before answering.
- **Errors:** `apikit.E(...)` with the catalog codes only; no new code is added (`ALREADY_LOCKED`, `NOT_IN_MEETUP`, `UNKNOWN_REFERENCE`, `NOT_ALLOWED`, `REQUIRED`, `INVALID_FORMAT`, `UNKNOWN_PARAMETER`, `UNKNOWN_FIELD` exist). A failed query is `apikit.Fail` → `500 INTERNAL`.

## 4. What the page reads, call by call (no new contract)

| Call | Used for | Source |
|---|---|---|
| `GET /v1/my-meetups/{id}` | the meetup record, the `404` state, `401` signed out | §2.1 |
| `GET /v1/responses?meetup={id}&limit=100` | the answers behind the bars, the four tiles, the "answered" line and the who-is-coming list | `data` §4.1 (the organizer sees `dietary`) |
| `GET /v1/venues?limit=50` | the venue names for the selector, the locked card and the candidate list | `data` §4.1 |
| `POST /v1/meetups/{id}/lock`, `PUT /v1/meetups/{id}/reminder-channel` | the two writes | §2.2, §2.3 |

Nothing for the invite link (the record's `code`, built into an address in the browser), the calendar buttons (`src/lib/calendar.ts`, responses story), the reminder moments (`reminderTimes(final_slot)` in the browser, SC-36), or the Google Calendar block and "Send a test reminder" (drawn inside `AfterLaunch`, no request, no key: SC-30, 31, 39).

## 5. What changes in the frontend

The swap is meant to be one file for the writes. Pages keep their names, props and content keys. Every difference from the approved UI is listed; nothing else moves.

| # | Change | Why |
|---|---|---|
| F1 | New client `src/lib/meetup-results.ts` (the story text's name) exports the mock's names and signatures: `lockMeetup(meetup, finalSlot, venue): Promise<void>` and `setReminderChannel(meetup, channel): Promise<void>`, plus the new hook `useMyMeetup(id)` returning `{ item?: Meetup, loading: boolean }`. `LockPanel` and `ReminderPanel` change **one import line each**; `src/lib/mock/survey-results-by-time-slot-and-lock-time-and-venu.ts` is deleted | the mock's names were chosen to make this one file |
| F2 | `lockMeetup` sends `POST {VITE_API_URL ?? "/api"}/v1/meetups/{id}/lock` with `Content-Type: application/json`, same-origin cookies and the body `{ final_slot, venue }` (the slot string exactly as in `meetup.slots`, which already carries `+07:00`). `setReminderChannel` sends `PUT …/reminder-channel` with `{ reminder_channel }`. **No retry.** On `2xx` they put the returned Meetup — full into the data layer's `meetups` record, using the write-through the data story's client provides (the one `saveRecord` used), so `useMyMeetup` and every page that reads the record re-render at once: the lock panel gives way to the locked card (SC-23). Any non-`2xx` or a rejected `fetch` **rejects**: `LockPanel` and `ReminderPanel` already turn a rejection into their "not locked" / "not saved" message and keep the previous option (SC-28, SC-40). A `409` also refetches the record first, so a lock made on another tab shows as locked; a `401` calls `sessionLost()` (create-story F3) | no new wording; the panels already do the rest |
| F3 | The mock's **client-side rules are deleted**: the `status !== "polling"` check and the `final_slot` membership check. One source of truth for the rules is the server (S5, S6). The mock sent the whole row; the real calls send only the fields in §2.2 and §2.3 (the strictness of §2.5 would refuse more) | the rules moved |
| F4 | `Meetup.tsx` replaces `useRecord("meetups", id)` with `useMyMeetup(id)`: `GET /v1/my-meetups/{id}` on mount, aborted on unmount, **no module-level cache** (a guest answer is counted after the organizer reloads, SC-5). `loading` is true until the first answer; `item` is undefined after a `404` (the existing "We could not find this meetup" state, which already waits for `loading`); a `401` calls `sessionLost()` and `RequireSignIn` redirects to `/sign-in?next=/meetups/<id>` (SC-4). The answers and venues reads stay `useCollection("responses" / "venues")` | SC-2, SC-4, SC-5 |
| F5 | Tally, ranking, "Best", preselection, "k of n" and the dietary tile keep running in `src/lib/slots.ts` on the raw answers. `SlotBars`, `SurveySummary`, `RsvpList`, `LockedCard`, `CopyLink`, `content.json` and `src/theme.css` do not change | S1 |
| F6 | Demo/Studio: when `useDemo()` is true (never set on the deployed site) `useMyMeetup` returns the sample meetup from the generic `meetups` collection and the two writes use the in-memory `saveRecord` exactly as the mock does; the same path create-story F6 and auth F4 keep. Dead on the deployed site | the Studio and the walk draw the page without a session |
| F7 | Tests: `src/test/` gains `meetup-results.test.ts` for the client with `fetch` stubbed — the `200` mapping, a `409` refetch, a `422` and a `500` rejecting, "no retry", the body sent. The rules themselves are tested on the backend (§6) | the rules moved |

## 6. Test obligations (backend) and traceability

Run against a real Postgres (`TEST_DATABASE_URL`), not a fake pool, with the organizer and admin credentials as fakes of the `Deps` interfaces until the real adapters are wired.

1. `GET /v1/my-meetups/{id}`: the owner gets the full record with `+07:00` slots and no `final_slot`/`venue` keys while `polling`; another organizer, an unknown id and a sample meetup are `404`; no cookie, only an admin cookie, only `X-Edit-Token` are `401`; an unknown query parameter is `422 UNKNOWN_PARAMETER` (SC-1, 2, 4).
2. Raw answers: with 4 answers the owner's `GET /v1/responses?meetup=` returns 4 rows with `dietary`; another organizer gets `items: []`, `total: 0`; a guest token returns only its own row (SC-5, 16, 18).
3. Lock happy path: slot B and venue "Hem 24" → `200`, `status` `scheduled`, `final_slot` B, `venue` its id, `updated_at` moved, other columns identical; the guest read `GET /v1/meetups?code=` then shows the locked plan; a later guest `POST /v1/responses` is `409 SURVEY_CLOSED` (SC-22, 29).
4. Lock validation: a slot that was not proposed, a slot with fractional seconds, an invalid string, a missing field, an unknown venue — each `422` naming `final_slot` or `venue`, **all problems together**, the meetup still `polling`; the same instant in another offset is accepted; an unknown field (`status`) is `400 UNKNOWN_FIELD` (SC-25, 26).
5. Lock access and state: another organizer `404` and the row unchanged; no session `401`; the admin session may lock any meetup; a second lock on a `scheduled` meetup `409 ALREADY_LOCKED` and the stored time and venue unchanged; **two simultaneous locks** (two goroutines, a barrier) — exactly one `200`, one `409`, one stored result; a lock racing a guest answer — the answer either is in the tally before the lock or is refused `SURVEY_CLOSED`, never lost between (SC-24, 27).
6. Lock with a failing store: a cancelled context / killed connection answers `500` or `503` and leaves `polling` (SC-28).
7. Channel: `zalo` → `200` and the next read shows `zalo`; `email` again → `200`; `sms`, `""`, absent → `422` naming `reminder_channel` and the stored value unchanged; a number → `400`; another organizer `404`; no session `401`; allowed on a `scheduled` and a `settled` meetup (SC-38, 40).
8. Contract: no route is mounted under `/api`; `GET /v1/meetups/{id}/results` answers `404` (withdrawn, S1).

| Story criteria | Where |
|---|---|
| SC-1, 2, 4, 5 (page, 404, 401, reload) | §2.1, F4 |
| SC-3, 10, 11, 30–32, 39 (copy link, selection, drawn blocks) | browser only: no endpoint |
| SC-6…9, 12…15, 33…35, 37 (tallies, who is coming, reminder moments) | §4 raw answers + `src/lib/slots.ts` (S1); no endpoint |
| SC-16…18 (dietary) | §4, test 2 |
| SC-19…29 (lock panel, lock, errors, guest page) | §2.2, F2, tests 3–6 |
| SC-36, 38, 40 (reminders, channel) | §2.3, test 7 |

This file's traceability **replaces** the rows of merged §10 for MTG-008, MTG-009 and MTG-011 (`GET /v1/meetups/{id}/results`), MTG-010 and MTG-012 are unchanged.
