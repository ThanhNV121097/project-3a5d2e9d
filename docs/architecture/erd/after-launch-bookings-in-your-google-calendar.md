# ERD extension — After launch: Bookings in your Google Calendar (module `integrations`)

Story: `docs/integrations/stories/after-launch-bookings-in-your-google-calendar.md` · Requirement: MTG-013 (revised: connected, no longer "drawn only") · Engine: PostgreSQL 16

This file **extends** the project ERD. `meetups` (§4.6), `accounts` (§4.1) and `venues` (§4.3) already hold everything the event is built from (`title`, `description`, `code`, `final_slot`, `status`, `venue_id`, `account_id`; the venue's `name` and `area`); their columns, `CHECK`s and `ON DELETE` rules are **not restated**. This story adds **three columns to `meetups` and one table**. It stores no Google credential of any kind.

**The mock was read and judged.** `src/lib/mock/after-launch-bookings-in-your-google-calendar.ts` keeps one number per meetup in `sessionStorage` (`invited`) and always answers `available: true`. Two things it implies are real requirements: the page shows "{n} guests invited" on every later visit (so the **count** must be stored, which the story's column list does not include — decision E2), and the event link is a plain url. The mock never stores an email, and neither does the design (E4).

## 1. Decisions and conflicts

| # | Question | Decision | Rejected alternative and its cost |
|---|---|---|---|
| E1 | **Where the event id and link live.** The story says "columns on `meetups`" | Three columns on `meetups`, because there is exactly one event per meetup (story decision 5) and the page reads them with the meetup it already has. No `google_events` table | A child table: a join and a unique key to express "at most one" that a nullable column already says |
| E2 | **"n guests invited" needs a stored number** (SC-23 after any later visit). The story names only `google_event_id` and `google_event_url` | Add `meetups.google_invited smallint NOT NULL DEFAULT 0`: how many attendees Google was asked to invite. A count, **not** the addresses (SC-28) | Counting from Google on every read: a token we deliberately do not keep. Storing the addresses: SC-28 forbids it |
| E3 | **Event and invite must be all-or-nothing** | One `CHECK` ties the three columns together: either none is set (`NULL, NULL, 0`) or the id and the url are both set. A half-written event cannot exist | Application-only rule: a failed code path could leave an id with no link, and the page would show "Event created" with a dead link |
| E4 | **Guest emails between "start" and "callback"** (the browser leaves for Google and comes back; nothing may be kept in a cookie or in `localStorage`, SC-28) | A pending row, `google_calendar_requests`, holds the emails as `text[]` until the callback consumes it or it expires (10 minutes). They are never copied to `meetup_people`, never returned by any endpoint, never logged | Putting the emails in the OAuth `state` value: they would travel through Google's URL and the browser history |
| E5 | **How many pending rows per meetup.** The story says "single-use" and "expires" but not what a second press does | **One pending row per meetup** (`UNIQUE (meetup_id)`); a second press replaces the first by an upsert. The older `state` value then finds no row and is refused (a stale Google tab cannot create an event with another tab's emails). It also bounds the table to the number of meetups: no purge job is needed, expired rows are swept on every start | Many rows per meetup with a sweeper job: an unbounded table and a background task for no gain |
| E6 | **Who owns the pending row.** The story stores "account id" | `account_id` is the organizer that pressed the button, compared in the callback with the session's account (SC-19). The admin session is **not** accepted on these routes (the event goes into the signed-in person's own Google calendar; the admin has no organizer account of the meetup) | Letting the admin start it: the event would be created for whichever Google account the admin picks, on someone else's meetup |
| E7 | **State is stored hashed** (SC-14) | `state_hash bytea` = sha256 of the 32-byte random value, with `octet_length = 32`. The raw value exists only in the URL sent to Google and the one returned to the callback. Same pattern as `sessions.token_hash` | Storing the value: a database read would let anyone finish somebody's flow |
| E8 | **No Google token column, no refresh token** (story decision 2, SC-18) | None added. `access_type=online` is asked; the access token lives in a local variable of the callback and is dropped when it returns | A token table: long-lived secrets to protect for one API call per meetup |

## 2. Diagram (this story only)

```mermaid
erDiagram
    MEETUPS ||--o| GOOGLE_CALENDAR_REQUESTS : "may have one pending flow"
    ACCOUNTS ||--o{ GOOGLE_CALENDAR_REQUESTS : "started by"
    MEETUPS {
        text id PK
        text google_event_id "NULL = no event"
        text google_event_url "NULL = no event"
        smallint google_invited "0 when no event"
    }
    GOOGLE_CALENDAR_REQUESTS {
        uuid id PK
        bytea state_hash UK
        text meetup_id FK_UK
        uuid account_id FK
        text_array guest_emails
        timestamptz expires_at
        timestamptz created_at
    }
```

## 3. Deltas to the merged tables

### 3.1 `meetups` — three columns

| Column | Type | Null | Default | Description |
|---|---|---|---|---|
| `google_event_id` | `text` | yes | none | Google's id of the event created on the organizer's primary calendar. `NULL` = none created. Absence is meaningful (it is the "ready" state of the block), so no `''` sentinel; this is the one nullable-with-reason case of this table's block, like `final_slot` |
| `google_event_url` | `text` | yes | none | The event's `htmlLink`, opened by "Open in Google Calendar". `NULL` exactly when `google_event_id` is |
| `google_invited` | `smallint` | no | `0` | Number of guest emails Google was asked to invite (0–20). `0` when there is no event, and also when an event was made with no guests |

**Constraints** (names follow the file's `ck_<table>_<rule>`):
- `ck_meetups_google_event` — `(google_event_id IS NULL AND google_event_url IS NULL AND google_invited = 0) OR (google_event_id IS NOT NULL AND google_event_url IS NOT NULL AND google_invited BETWEEN 0 AND 20)` (E3).
- `ck_meetups_google_event_len` — `char_length(google_event_id) <= 1024 AND char_length(google_event_url) <= 2048` (Google's own limit for the id; a sane bound for the link).

The columns are **not** in the `collections.go` allow-list and **not** in `schema.json`, so no generic `GET/PUT /v1/meetups…` route reads or writes them; the module `integrations` is their only writer (table ownership below). Writing them does **not** touch `meetups.updated_at` (the link is not part of the public record, and a bump would reorder nothing).

**Foreign keys / indexes** — none added. The columns are read with the row by primary key.

### 3.2 `google_calendar_requests` — new

**Purpose** — the pending OAuth step between "Create event and invite" and Google's return. **Traces to** — MTG-013 pt 1.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | |
| `state_hash` | `bytea` | no | | UK | sha256 of the `state` value (E7); `CHECK (octet_length(state_hash) = 32)` |
| `meetup_id` | `text` | no | | UK | The meetup the event is for (E5) |
| `account_id` | `uuid` | no | | | The organizer that started it (E6) |
| `guest_emails` | `text[]` | no | `'{}'` | | Trimmed, lower-cased, de-duplicated addresses, `CHECK (cardinality(guest_emails) <= 20)`; each already validated by the handler. `'{}'` = no guests (SC-10), not NULL |
| `expires_at` | `timestamptz` | no | | | `bizclock.Now() + 10 minutes`, set by the application (SC-14) |
| `created_at` | `timestamptz` | no | `now()` | | Application sets it from `bizclock.Now()`; the default is a fallback only |

**Nullable columns** — none. No `updated_at`: a row is inserted (or replaced by the upsert of E5, which rewrites every column) and deleted, never edited.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup_id` | `meetups(id)` | CASCADE | NO ACTION | A pending flow has no meaning without its meetup; an admin deleting a meetup must not be blocked by a ten-minute-old row |
| `account_id` | `accounts(id)` | CASCADE | NO ACTION | Same: the row is a transient credential of that account. (`meetups.account_id` is `RESTRICT`, so an account with meetups is never deleted; the cascade only matters for an account with no meetup left) |

**Constraints** — `uq_google_calendar_requests_state_hash`, `uq_google_calendar_requests_meetup_id`, `ck_google_calendar_requests_state_hash_len`, `ck_google_calendar_requests_emails_max`.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_google_calendar_requests_state_hash` | `state_hash` | unique | The callback: `DELETE … WHERE state_hash = $1 RETURNING …` (one probe) |
| `uq_google_calendar_requests_meetup_id` | `meetup_id` | unique | The upsert of E5 (`ON CONFLICT (meetup_id)`); also the FK check on a meetup delete |
| `idx_google_calendar_requests_account_id` | `account_id` | btree | The FK cascade lookup on an account delete (a correctness index) |
| `idx_google_calendar_requests_expires_at` | `expires_at` | btree | The sweep on every start: `DELETE … WHERE expires_at < $1` |

**Lifecycle** — inserted by `POST …/calendar-event`; deleted by the callback the moment it reads the row (valid or expired, success or failure, SC-14/SC-20), by the sweep when expired, or by the cascades above. A row never outlives 10 minutes plus the next start of any meetup's flow. Hard delete, like the rest of the schema.

## 4. Ownership and queries

**Table ownership.** `integrations` (new package) is the only writer of `meetups.google_event_id/google_event_url/google_invited` and of `google_calendar_requests`. It reads `meetups`, `venues` and the session's account through the same exported credential interface as `meetups`. `data`, `meetups`, `billing`, `habits` and `admin` neither read nor write the new columns.

All statements run under the request context and the 5 s statement timeout. `now` is `bizclock.Now()`; `now()` appears in no query's logic.

| # | Query | Serves | Index |
|---|---|---|---|
| Q1 | `SELECT status, final_slot, google_event_id, google_event_url, google_invited FROM meetups WHERE id = $1 AND account_id = $2::uuid` | The status read and the start's ownership/state checks | PK `meetups(id)` |
| Q2 | `DELETE FROM google_calendar_requests WHERE expires_at < $1` | The sweep before an insert | `idx_google_calendar_requests_expires_at` |
| Q3 | `INSERT INTO google_calendar_requests (state_hash, meetup_id, account_id, guest_emails, expires_at, created_at) VALUES (…) ON CONFLICT (meetup_id) DO UPDATE SET state_hash = EXCLUDED.state_hash, account_id = EXCLUDED.account_id, guest_emails = EXCLUDED.guest_emails, expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at` | The start (E5) | `uq_google_calendar_requests_meetup_id` |
| Q4 | `DELETE FROM google_calendar_requests WHERE state_hash = $1 RETURNING meetup_id, account_id, guest_emails, expires_at` | The callback consumes the state, atomically: of two callbacks with the same value only one gets a row (SC-14) | `uq_google_calendar_requests_state_hash` |
| Q5 | `SELECT m.id, m.code, m.title, m.description, m.status, m.final_slot, m.account_id, m.google_event_id, v.name, v.area FROM meetups m LEFT JOIN venues v ON v.id = m.venue_id WHERE m.id = $1` | The callback builds the event | PKs |
| Q6 | `UPDATE meetups SET google_event_id = $2, google_event_url = $3, google_invited = $4 WHERE id = $1 AND google_event_id IS NULL` | Stores the result; zero rows affected means another callback already stored one (SC-22) | PK |

Each runs against one meetup. No list, no N+1, nothing unbounded.

## 5. Concurrency (SC-22)

Two callbacks for one meetup (a double click on Google's "Allow", or two tabs) are serialised by a **transaction-scoped advisory lock** on the meetup, `pg_advisory_xact_lock(hashtextextended('google-calendar:' || meetup_id, 0))`, taken after the state is consumed and held across the Google calls. Inside it: read Q5; if `google_event_id` is set, answer `calendar=created` without calling Google; otherwise call Google, run Q6, commit.

**This departs from the story's wording ("row locked `FOR UPDATE`").** Same guarantee (one Google call, the second sees the stored id), a different lock: a `FOR UPDATE` on the meetup row held for up to 10 s of Google latency would block every guest write on that meetup (survey answers, RSVPs, orders and the lock buttons all take the row lock) for as long as Google is slow. The advisory lock blocks only another calendar callback for the same meetup; Q6's own row lock lasts one statement. Tests assert the behaviour (one call to the stub), not the lock kind.

Google's own idempotency closes the remaining gap (the event was created, then Q6 failed): the event is inserted with a **client-chosen id** derived from the meetup (services §4), so a retry's insert answers `409`, and the callback reads that event back instead of creating a second one.

## 6. Privacy and integrity notes

- No Google access token, refresh token, authorization code or client secret is stored or logged. The only Google-side fact kept is the event id and link.
- Guest emails exist in exactly one place, `google_calendar_requests.guest_emails`, for at most ten minutes; after the callback only their **count** survives (`google_invited`). They are not shown to any other caller and not added to `meetup_people` (SC-28).
- The state is random (32 bytes, `crypto/rand`), single-use, bound to one meetup and one account, and stored as a hash (SC-14, SC-19).
- The new columns are never part of any API shape except the one answer of `GET /v1/meetups/{id}/calendar-event` (`created`, `event_url`, `invited`).

## 7. Migration plan

One file pair, applied on boot by `internal/db.Migrate`: `20260108000000_meetups_google_calendar` (the next version after `20260107000000`).

| Direction | Statements | Safe on a populated table? |
|---|---|---|
| **Forward** (`.up.sql`) | 1. `ALTER TABLE meetups ADD COLUMN google_event_id text NULL, ADD COLUMN google_event_url text NULL, ADD COLUMN google_invited smallint NOT NULL DEFAULT 0;` 2. `ALTER TABLE meetups ADD CONSTRAINT ck_meetups_google_event CHECK (…), ADD CONSTRAINT ck_meetups_google_event_len CHECK (…);` 3. `CREATE TABLE google_calendar_requests (…)` with its constraints, then the four indexes of §3.2 | **Yes.** Step 1: nullable columns add no rewrite, and a constant `DEFAULT` on `NOT NULL` is catalogue-only in PostgreSQL 11+ (16 here); lock is brief. Step 2: every existing row satisfies both `CHECK`s (`NULL, NULL, 0` by default), so validation only scans the table once (the meetups table holds tens to low thousands of rows, milliseconds); no row is changed. Step 3 touches no existing table. No data migration: no existing meetup has an event |
| **Backward** (`.down.sql`) | `DROP TABLE IF EXISTS google_calendar_requests;` then `ALTER TABLE meetups DROP CONSTRAINT IF EXISTS ck_meetups_google_event_len, DROP CONSTRAINT IF EXISTS ck_meetups_google_event, DROP COLUMN IF EXISTS google_invited, DROP COLUMN IF EXISTS google_event_url, DROP COLUMN IF EXISTS google_event_id;` | **Yes, with a stated loss.** Dropping the columns forgets which meetups have a Google event (the events themselves stay in the organizers' calendars; the id and link are gone, and "Event created" would reappear as "ready" and let a second event be made). The pending rows are ten-minute-old and disposable. No other story reads these columns, so nothing else breaks. If that loss is not acceptable on a given rollback, leave the columns (the up statements are not `IF NOT EXISTS`, so re-applying needs the down first) |

## 8. Requirement coverage

| Requirement | Where it lands |
|---|---|
| MTG-013 pt 1, SC-8, SC-14 | `google_calendar_requests`, Q2–Q4, E4–E7 |
| SC-15, SC-16, SC-17 | Q5 reads everything the event holds; Q6 stores the result |
| SC-22 | §5 |
| SC-23, SC-24, SC-27 | `meetups.google_event_id` is the single truth for `created` (E1, E3) |
| SC-18, SC-28 | E4, E8, §6 |
| SC-4, SC-5 | No column: `available` is the two env keys, never stored |
