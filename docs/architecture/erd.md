# Database Design (ERD) — Chốt

Engine: PostgreSQL 16
Last updated: 2026-12-23
Source requirements: `docs/data/SRS.md`, `docs/auth/SRS.md`, `docs/admin/SRS.md`, `docs/meetups/SRS.md`, `docs/orders/SRS.md`, `docs/billing/SRS.md`, `docs/habits/SRS.md`, `docs/site/SRS.md`; stack in `docs/architecture/overview.md`.

## 1. Overview

The schema stores what a meetup is (title, proposed times, candidate venues, people), what each person answered and ordered, what the bill is and who has paid, plus organizer/admin accounts and their sessions, and the venue catalogue (venues, menu items, featured drinks). The aggregate root is `meetups`; everything a guest does hangs off a `meetup_people` row (a name on one meetup), which is also where the guest's hashed edit token lives (MTG-005). Guests have **no** account row.

Kept out of the database: uploaded pictures (files under `UPLOAD_DIR`/`STORAGE_URL`, only the url is stored), the in-memory rate limiters (public adds 20/h per IP, sign-in 10 failures / 15 min per email), the VietQR payload (built on request from `accounts` bank fields and `meetup_people.share_amount`), the `.ics`/Google "Add to my calendar" links (built in the browser), reminders and the Google Calendar event (AFTER LAUNCH: no table, no job), guest contact (device-only, MTG open question 3), the six-collection `schema.json` (it stays in the frontend as the API contract).

**Shape of the six collections.** The generic API (`/v1/<collection>`) keeps the field names of `src/data/schema.json`. The database does **not** mirror the JSON blobs: list fields become child tables so references stay checked, and a person's name is stored once. The mapping is:

| API collection.field | Stored as |
|---|---|
| `meetups.slots` | rows of `meetup_slots` ordered by `position` |
| `meetups.candidate_venues` | rows of `meetup_candidate_venues` ordered by `position` |
| `meetups.people` | `meetup_people.name` ordered by `position` |
| `meetups.paid` | names of `meetup_people` where `has_paid` |
| `meetups.venue`, `menu_items.venue` | `venue_id` |
| `meetups.final_slot` | `final_slot` (timestamptz, must be one of the meetup's slots) |
| `responses.meetup`, `orders.meetup` | `meetup_id` |
| `responses.name`, `orders.person` | `meetup_people.name` through `person_id` |
| `responses.free_slots` | rows of `response_free_slots` |
| `orders.item` | `menu_item_id` |
| `*._source` | `source`; `drinks/venues._picture` | `picture_status` |
| `*.updated_at` | `updated_at` (serialised with `+07:00`) |

## 2. Diagram

```mermaid
erDiagram
    ACCOUNTS ||--o{ SESSIONS : "signs in with"
    ACCOUNTS |o--o{ MEETUPS : "organizes"
    VENUES ||--o{ MENU_ITEMS : "serves"
    VENUES |o--o{ MEETUPS : "locked as venue of"
    VENUES ||--o{ MEETUP_CANDIDATE_VENUES : "proposed in"
    MEETUPS ||--o{ MEETUP_CANDIDATE_VENUES : "proposes"
    MEETUPS ||--|{ MEETUP_SLOTS : "offers times"
    MEETUPS |o--o| MEETUP_SLOTS : "locked time"
    MEETUPS ||--|{ MEETUP_PEOPLE : "has people"
    MEETUP_PEOPLE ||--o| RESPONSES : "answers once"
    MEETUPS ||--o{ RESPONSES : "collects"
    RESPONSES ||--o{ RESPONSE_FREE_SLOTS : "is free at"
    MEETUP_SLOTS ||--o{ RESPONSE_FREE_SLOTS : "ticked in"
    MEETUP_PEOPLE ||--o{ ORDERS : "orders"
    MEETUPS ||--o{ ORDERS : "collects"
    MENU_ITEMS ||--o{ ORDERS : "ordered as"

    ACCOUNTS {
        uuid id PK
        text email UK
        text name
        text password_hash
        text role
        text bank_code
        text bank_account_number
        text bank_account_holder
        text reminder_channel
        boolean remind_day_before
        boolean remind_hour_before
        timestamptz created_at
        timestamptz updated_at
    }
    SESSIONS {
        uuid id PK
        uuid account_id FK
        text kind
        text token_hash UK
        timestamptz last_used_at
        timestamptz created_at
    }
    VENUES {
        text id PK
        text name
        text area
        text kind
        text tagline
        text blurb
        text_array good_for
        integer group_max
        integer seats
        text image
        text image_back
        text picture_status
        text source
        integer position
        timestamptz updated_at
    }
    MENU_ITEMS {
        text id PK
        text venue_id FK
        text name
        text note
        text kind
        bigint price
        bigint size_up
        text source
        integer position
        timestamptz updated_at
    }
    DRINKS {
        text id PK
        text name
        text note
        text kind
        bigint price
        text image
        text picture_status
        text source
        integer position
        timestamptz updated_at
    }
    MEETUPS {
        text id PK
        text code UK
        uuid account_id FK
        text title
        text description
        text organizer
        text payer
        text status
        timestamptz final_slot
        text venue_id FK
        bigint bill_total
        bigint ship
        bigint discount
        bigint tip
        text split_mode
        text reminder_channel
        text source
        integer position
        timestamptz updated_at
    }
    MEETUP_SLOTS {
        text meetup_id PK
        timestamptz starts_at PK
        smallint position
    }
    MEETUP_CANDIDATE_VENUES {
        text meetup_id PK
        text venue_id PK
        smallint position
    }
    MEETUP_PEOPLE {
        uuid id PK
        text meetup_id FK
        text name
        text name_key
        smallint position
        text edit_token_hash
        boolean has_paid
        bigint custom_share
        bigint share_amount
    }
    RESPONSES {
        text id PK
        text meetup_id FK
        uuid person_id FK
        text area
        text budget
        text favourite
        text dietary
        text rsvp
        text source
        integer position
        timestamptz updated_at
    }
    RESPONSE_FREE_SLOTS {
        text response_id PK
        timestamptz starts_at PK
        text meetup_id FK
    }
    ORDERS {
        text id PK
        text meetup_id FK
        uuid person_id FK
        text menu_item_id FK
        text size
        smallint sugar
        text ice
        text note
        smallint qty
        bigint price
        text source
        integer position
        timestamptz updated_at
    }
```

Cardinality: `||` exactly one, `o|` zero or one, `}o` zero or many, `}|` one or many, read left to right. Columns `created_at` (and `updated_at` where not drawn) exist on every table; see section 3.

## 3. Conventions used and the deviations from `references/conventions.md`

- **Keys.** The six catalogue/collection tables (`venues`, `menu_items`, `drinks`, `meetups`, `responses`, `orders`) use `id text PRIMARY KEY DEFAULT gen_random_uuid()::text`. **Deviation, forced by DATA-001:** the seed keeps the design's slug ids (`hem-24`, `m-sat`, `r-sat-3`) and URLs carry them (`/venues/hem-24`, `/meetups/:id`). Everything else (`accounts`, `sessions`, `meetup_people`) uses `uuid DEFAULT gen_random_uuid()`. `meetup_slots`, `meetup_candidate_venues`, `response_free_slots` are pure join/child tables with composite keys.
- **Money** is `bigint` whole VND with `CHECK (x BETWEEN 0 AND 999999999999)` (BILL-001 pt 3); never `numeric`/`float`.
- **Moments** are `timestamptz` (UTC in storage); the API sends them with `+07:00`. Day, week (Monday start) and part-of-day bucketing use `AT TIME ZONE 'Asia/Ho_Chi_Minh'` with the instant passed in by `bizclock`; `now()` is never used in a query's logic.
- **Timestamps.** Every table has `created_at timestamptz NOT NULL DEFAULT now()`; the six collections and `accounts` also `updated_at timestamptz NOT NULL DEFAULT now()`. The application sets both from `bizclock.Now()`; the default is a fallback only. Pure child/join tables carry no `updated_at` (rows are inserted or deleted, never edited) and the join tables no `created_at` either — stated per table.
- **Empty is not NULL.** Optional text fields are `NOT NULL DEFAULT ''` (absent and empty mean the same). Nullable columns are listed per table with their reason.
- **Enumerations** are `CHECK` constraints (values change only by deploy), never pg enums (section 4).
- **Text lengths** are `CHECK (char_length(col) <= n)` with `n` taken from `schema.json` and the SRS, so a longer value is a 422 from `apikit.Fail` (CHECK -> 422).
- **Name matching.** `name_key` is `lower(btrim(name))` stored as a generated column; every "same name" rule (once per name per meetup, MTG-004/005; habits matching, HAB-001) uses it. Accent folding is not applied to names.
- **Extensions.** `unaccent` (trusted) for accent-insensitive `q=` search (DATA-002 pt 4), wrapped in an `IMMUTABLE` SQL function `chot_unaccent(text)` so it can appear in expressions. No `citext`, no `pg_trgm`.
- **Hard delete everywhere** except where stated; there is no soft delete in this product.

## 4. Entities

### 4.1 `accounts`

**Purpose** — organizer accounts and the admin account(s). **Traces to** — AUTH-001..004, ADM-001/002.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | |
| `email` | `text` | no | | UK | Stored trimmed and lower-cased by the app; `CHECK (email = lower(btrim(email)))`, `char_length BETWEEN 3 AND 120` (AUTH-001 pt 5) |
| `name` | `text` | no | | | 1–60 chars; the app derives it from the email when the form leaves it empty (AUTH-001 pt 2) |
| `password_hash` | `text` | no | | | bcrypt (cost 12) via `password.Hash`; never returned, never logged |
| `role` | `text` | no | `'organizer'` | | `CHECK (role IN ('organizer','admin'))` |
| `bank_code` | `text` | no | `''` | | VietQR bank code; `''` = none saved. `char_length <= 20`; the allowed list is app-side (changes with a deploy) |
| `bank_account_number` | `text` | no | `''` | | `CHECK (bank_account_number ~ '^[0-9]{0,20}$')` (AUTH-004) |
| `bank_account_holder` | `text` | no | `''` | | `char_length <= 60` |
| `reminder_channel` | `text` | no | `'email'` | | `CHECK IN ('email','zalo')`; default for new meetups (AUTH-004 pt 6) |
| `remind_day_before` | `boolean` | no | `true` | | AUTH-004 pt 3 |
| `remind_hour_before` | `boolean` | no | `true` | | AUTH-004 pt 3 |
| `created_at` / `updated_at` | `timestamptz` | no | `now()` | | |

**Nullable columns** — none.

**Foreign keys** — none.

**Constraints**
- `uq_accounts_email` — unique email; case/space variants cannot coexist because the stored value is already normalised and the CHECK rejects anything else.
- `uq_accounts_id_role` — `UNIQUE (id, role)`; target of the composite FK from `sessions`, so a session's kind can never differ from its account's role.
- `ck_accounts_bank_pair` — `(bank_code = '') = (bank_account_number = '')`: a bank without a number (or the reverse) cannot produce a QR, so it is refused (422) rather than stored half-set.

**Indexes** — only the two unique indexes above (sign-in by email; PK lookups). No others: the table is read by email or id.

**Lifecycle** — hard delete; not offered by any screen. `meetups.account_id` is `RESTRICT`, so an account with meetups cannot be deleted (history is kept). The admin account is upserted on boot from `ADMIN_EMAIL`/`ADMIN_PASSWORD` (`role='admin'`); sign-up refuses its email because the unique index already holds it.

### 4.2 `sessions`

**Purpose** — server-side sessions for organizers and the admin; the cookie holds the opaque id, the table only its sha256. **Traces to** — AUTH-003, ADM-001 pt 5.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | |
| `account_id` | `uuid` | no | | | |
| `kind` | `text` | no | | | `CHECK IN ('organizer','admin')`; the cookie name differs per kind, so an organizer cookie never reaches `/admin` |
| `token_hash` | `bytea` | no | | UK | sha256 of the cookie value, 32 bytes |
| `last_used_at` | `timestamptz` | no | `now()` | | Bumped on use (sliding 30-day idle expiry) |
| `created_at` | `timestamptz` | no | `now()` | | |

**Nullable columns** — none.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `(account_id, kind)` | `accounts (id, role)` | CASCADE | NO ACTION | A session has no meaning without its account; the pair also forces `kind = role` |

**Constraints** — `uq_sessions_token_hash`; `ck_sessions_token_hash_len` (`octet_length = 32`).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_sessions_token_hash` | `token_hash` | unique | Every authenticated request: `WHERE token_hash = $1 AND last_used_at > $2` |
| `idx_sessions_account_id_kind` | `account_id, kind` | btree | The cascade/RESTRICT lookup of the composite FK; "sign out everywhere" |
| `idx_sessions_last_used_at` | `last_used_at` | btree | Purge job: `DELETE ... WHERE last_used_at < $1` (30 days idle) |

**Lifecycle** — hard delete at sign-out (`DELETE WHERE id=$1`) and by the idle purge. Expiry is judged on read; the purge only reclaims space.

### 4.3 `venues`

**Purpose** — the ready-made cafés the group can choose. **Traces to** — DATA-001..006, SITE-004/006/007, MTG-001/010.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | Slug in the seed (`hem-24`) |
| `name` | `text` | no | | | 1–28 chars |
| `area` | `text` | no | `''` | | ≤ 40 |
| `kind` | `text` | no | `''` | | `'' ` or one of Specialty coffee, Street stall, Rooftop, Tea house, Work café |
| `tagline` | `text` | no | `''` | | ≤ 80 |
| `blurb` | `text` | no | `''` | | ≤ 300 |
| `good_for` | `text[]` | no | `'{}'` | | The "Good for" tags; a list of free labels that no other table references, so an array, not a table |
| `group_max` | `integer` | no | `0` | | `>= 0` |
| `seats` | `integer` | no | `0` | | `>= 0` |
| `image` / `image_back` | `text` | no | `''` | | Url or `/images/...` path; `''` = no picture |
| `picture_status` | `text` | no | `''` | | Studio's `_picture`, ≤ 20 |
| `source` | `text` | no | `'app'` | | `_source`: `owner`, `web:<page>`, `assumed`, `app`; ≤ 60 |
| `position` | `integer` | no | | | Order the owner arranged; a new record takes `MAX+1` (computed in the INSERT; owner-only writes, so no sequence) |
| `created_at` / `updated_at` | `timestamptz` | no | `now()` | | |

**Nullable columns** — none.

**Foreign keys** — none (referenced by `menu_items.venue_id`, `meetups.venue_id`, `meetup_candidate_venues.venue_id`, all `RESTRICT`).

**Constraints** — `ck_venues_kind` (value set above, or `''`); length CHECKs from the table; `ck_venues_counts_nonneg`.

**Indexes** — none beyond the PK. The table holds tens of rows; list, filter (`kind`), sort and `q=` are sequential scans that cost less than an index lookup.

**Lifecycle** — hard delete, admin only; refused with 409 while a menu item, meetup or candidate row references it (`RESTRICT` -> `apikit.Fail` 409).

### 4.4 `menu_items`

**Purpose** — what a venue serves, with the size-M price and the extra for L. **Traces to** — DATA-001, SITE-004/007, ORD-001/002.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | |
| `venue_id` | `text` | no | | | API `venue` |
| `name` | `text` | no | | | 1–80 |
| `note` | `text` | no | `''` | | ≤ 120 |
| `kind` | `text` | no | `''` | | `''` or coffee, tea, milk tea, juice and smoothie, soda |
| `price` | `bigint` | no | `0` | | Size M, VND |
| `size_up` | `bigint` | no | `0` | | Extra for L; `0` = no size L offered (ORD-002 AC-2) |
| `source`, `position`, `created_at`, `updated_at` | as `venues` | | | | |

**Nullable columns** — none.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `venue_id` | `venues(id)` | RESTRICT | NO ACTION | A venue with a menu cannot silently lose it; DATA-004 says a referenced venue answers 409 |

**Constraints** — `ck_menu_items_kind`, `ck_menu_items_money_range` (`price`, `size_up` in 0..999999999999).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_menu_items_venue_id_position` | `venue_id, position` | btree | A venue's menu in the owner's order (SITE-007, ORD-001); the "Drinks from" `MIN(price)` per venue (SITE-004/006); the FK check on venue delete |

**Lifecycle** — hard delete, admin only; `RESTRICT` from `orders.menu_item_id` keeps the price history of orders.

### 4.5 `drinks`

**Purpose** — the featured drinks on the home page ("Drinks groups order most"). **Traces to** — DATA-001, SITE-002.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | |
| `name` | `text` | no | | | 1–24 (DATA-001 AC-4) |
| `note` | `text` | no | `''` | | ≤ 120 |
| `kind` | `text` | no | `''` | | as `menu_items.kind` |
| `price` | `bigint` | no | `0` | | Typical price, VND |
| `image` | `text` | no | `''` | | |
| `picture_status` | `text` | no | `''` | | ≤ 20 |
| `source`, `position`, `created_at`, `updated_at` | as `venues` | | | | |

**Nullable columns** — none. **Foreign keys** — none. **Constraints** — `ck_drinks_kind`, length and money CHECKs. **Indexes** — PK only (a handful of rows). **Lifecycle** — hard delete, admin only; nothing references it.

### 4.6 `meetups`

**Purpose** — one meetup: title, state, locked time and venue, bill, reminder choice. **Traces to** — MTG-001..013, ORD-006, BILL-001..003, DATA-001..005, ADM-003, HAB-001..007.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | Slug in the seed (`m-sat`) |
| `code` | `text` | no | | UK | Invite code, `CHECK (code ~ '^[a-z0-9-]{1,20}$')`; server-made, readonly (MTG-002) |
| `account_id` | `uuid` | yes | | | The organizer's account (DATA open question 4). Added by the `auth` migration |
| `title` | `text` | no | | | 1–80 |
| `description` | `text` | no | `''` | | ≤ 300 |
| `organizer` | `text` | no | `''` | | Display name, ≤ 60; what the pages show |
| `payer` | `text` | no | `''` | | Name of whoever paid, ≤ 60; equals the organizer unless the admin edits it |
| `status` | `text` | no | `'polling'` | | `CHECK IN ('polling','scheduled','orders-locked','settled')` |
| `final_slot` | `timestamptz` | yes | | | Locked time |
| `venue_id` | `text` | yes | | | Locked venue (API `venue`) |
| `bill_total`, `ship`, `discount`, `tip` | `bigint` | no | `0` | | VND, 0..999999999999. `bill_total = 0` means "no bill entered yet" (BILL-001 pt 5, HAB-005 pt 2) |
| `split_mode` | `text` | no | `'orders'` | | `CHECK IN ('orders','equal','custom')` |
| `reminder_channel` | `text` | no | `'email'` | | `CHECK IN ('email','zalo')` |
| `source` | `text` | no | `'app'` | | `assumed` marks the three readable sample meetups and the other seeded ones (DATA-003 pt 4) |
| `position` | `integer` | no | | | as `venues` |
| `created_at` / `updated_at` | `timestamptz` | no | `now()` | | |

**Nullable columns**
- `account_id` — seeded sample meetups and meetups an admin adds by hand have no organizer account; absent means "no account owns it" (only the admin may read it in full).
- `final_slot`, `venue_id` — null until the organizer locks time and venue; absence is the `polling` state. The CHECK below ties them to `status`.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `account_id` | `accounts(id)` | RESTRICT | NO ACTION | History of other people's meetups, bills and debts must not vanish with an account |
| `venue_id` | `venues(id)` | RESTRICT | NO ACTION | A locked venue cannot be deleted from under the meetup (409) |
| `(id, final_slot)` | `meetup_slots(meetup_id, starts_at)` | NO ACTION, `DEFERRABLE INITIALLY DEFERRED` | NO ACTION | The locked time must be one of the proposed times (MTG-010 pt 3). Matches only when `final_slot` is non-null (MATCH SIMPLE). Deferred so a meetup and its slots can be inserted in one transaction (create, seed); `NO ACTION` rather than `RESTRICT` because deleting the meetup cascades to its slots and must not trip this FK |

**Constraints**
- `uq_meetups_code`.
- `ck_meetups_locked_has_time_venue` — `status = 'polling' OR (final_slot IS NOT NULL AND venue_id IS NOT NULL)`: a meetup past polling always knows when and where (the order page and bill read both).
- `ck_meetups_money_range` for the four money columns; length CHECKs; `ck_meetups_code_format`.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_meetups_code` | `code` | unique | Every invite page: `WHERE code = $1` (`/join/:code`, `?code=` filter) |
| `idx_meetups_account_id_status` | `account_id, status` | btree | An organizer's lists: open `WHERE account_id=$1 AND status <> 'settled'`, history `... = 'settled'` (MTG-003); account FK |
| `idx_meetups_venue_id` | `venue_id` | btree | Venue-delete RESTRICT check; admin "Meetups by venue" |

Admin figures (ADM-003) are aggregates over the whole table (10 000 meetups target, 800 ms); they scan and need no further index.

**Lifecycle** — hard delete, admin only (DATA-004). Deleting a meetup cascades to its slots, candidate venues, people, responses and orders: they have no meaning without it, and only the admin can do it, deliberately. An organizer cannot delete a meetup.

### 4.7 `meetup_slots`

**Purpose** — the proposed times of a meetup (1–10). **Traces to** — MTG-001 pt 2, MTG-004, MTG-008, MTG-010.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `meetup_id` | `text` | no | | PK (part) | |
| `starts_at` | `timestamptz` | no | | PK (part) | The instant; one instant once per meetup |
| `position` | `smallint` | no | | | Order proposed, 1..10; `UNIQUE (meetup_id, position)` |

**Nullable columns** — none. No `created_at`/`updated_at`: rows are inserted with the meetup and never edited; changing a time means delete + insert by the admin.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup_id` | `meetups(id)` | CASCADE | NO ACTION | Slots are the meetup's own |

**Constraints** — `ck_meetup_slots_position_range` (1..10) caps the count at ten; "in the future" and "unique" are write-time rules of MTG-001 (the clock is not a CHECK-able constant).

**Indexes** — the PK `(meetup_id, starts_at)` serves "slots of a meetup" and the FKs below; `uq_meetup_slots_meetup_id_position` serves the ordered read.

**Lifecycle** — hard delete by cascade only.

### 4.8 `meetup_candidate_venues`

**Purpose** — the up-to-three venues the organizer proposes. M..N between `meetups` and `venues`. **Traces to** — MTG-001 pt 3, MTG-010.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `meetup_id` | `text` | no | | PK (part) | |
| `venue_id` | `text` | no | | PK (part) | |
| `position` | `smallint` | no | | | 1..3 (`ck_meetup_candidate_venues_position_range` = the "up to three" rule); `UNIQUE (meetup_id, position)` |

**Nullable columns** — none (no timestamps, same reason as `meetup_slots`).

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup_id` | `meetups(id)` | CASCADE | NO ACTION | Own rows of the meetup |
| `venue_id` | `venues(id)` | RESTRICT | NO ACTION | A proposed venue cannot be deleted (409), consistent with DATA-004 |

**Indexes** — PK serves the per-meetup read; `idx_meetup_candidate_venues_venue_id (venue_id)` serves the venue-delete RESTRICT check.

**Lifecycle** — hard delete by cascade only.

### 4.9 `meetup_people`

**Purpose** — a name on a meetup: the organizer, anyone who answered, ordered or pressed an RSVP, anyone the admin added. Holds the guest's hashed edit token, the paid tick and the stored share. **Traces to** — MTG-004/005/006/011, ORD-003/004, BILL-001..005, DATA-003 pt 4.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `uuid` | no | `gen_random_uuid()` | PK | |
| `meetup_id` | `text` | no | | | |
| `name` | `text` | no | | | 1–60 (the organizer's name may be 60; guest endpoints refuse a *new* name over 30, MTG-004 AC-5) |
| `name_key` | `text` | no | generated | | `GENERATED ALWAYS AS (lower(btrim(name))) STORED` |
| `position` | `smallint` | no | | | Order in the `people` list; the organizer is 1 |
| `edit_token_hash` | `bytea` | yes | | | sha256 of the guest's edit token (MTG-005) |
| `has_paid` | `boolean` | no | `false` | | The organizer's tick (API `paid` list) |
| `custom_share` | `bigint` | no | `0` | | What the organizer typed in "Custom" mode (billing open question 2) |
| `share_amount` | `bigint` | no | `0` | | The share the server last computed and stored (BILL-001 pt 6) |
| `created_at` | `timestamptz` | no | `now()` | | |

**Nullable columns** — `edit_token_hash`: null until a guest writes under this name; the organizer, seeded people and people the admin added have none (they can only be written through the organizer or admin credential). Empty and "none" are different here, so no `''` sentinel.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `meetup_id` | `meetups(id)` | CASCADE | NO ACTION | A person on a meetup has no meaning without it |

**Constraints**
- `uq_meetup_people_meetup_id_name_key` — `UNIQUE (meetup_id, name_key)`: one person per name per meetup ignoring case and spaces; also the answer to the "taken / free" name check and the 409 of MTG-004 pt 4, atomically (two devices claiming one name at once: the second insert fails).
- `uq_meetup_people_id_meetup_id` — `UNIQUE (id, meetup_id)`: target of the composite FKs from `responses` and `orders`.
- `uq_meetup_people_meetup_id_position`; `ck_meetup_people_edit_token_hash_len` (32 bytes when present); `ck_meetup_people_money_range` for the two amounts; `ck_meetup_people_name_len`.
- Not enforced here (application, inside the billing transaction): shares sum exactly to what is to pay; `has_paid` of the payer is ignored (always counts as paid, BILL-003 pt 2).

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_meetup_people_meetup_id_name_key` | `meetup_id, name_key` | unique | Resolve a name to a person on each guest write; name check; people list per meetup |
| `idx_meetup_people_name_key` | `name_key` | btree | Habits: meetups whose people include the account's name (HAB-001 pt 2); debts (HAB-005) |

**Lifecycle** — hard delete by cascade only; not offered by any screen (guests cannot delete, MTG-004 pt 5). Rows are never renamed by guests; the admin renaming a response's `name` is a rename of this row (the API layer maps it).

### 4.10 `responses`

**Purpose** — one person's survey answer and RSVP for a meetup (one per person). **Traces to** — MTG-004..006, MTG-008/009/011, DATA-003/005, HAB-003/007.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | Slug in the seed (`r-sat-3`) |
| `meetup_id` | `text` | no | | | |
| `person_id` | `uuid` | no | | UK | The name; API `name` |
| `area` | `text` | no | `''` | | ≤ 60; the six-area list is validated by the guest endpoint, not the DB (the admin form is free text) |
| `budget` | `text` | no | `''` | | `CHECK IN ('','under-40','40-60','60-90','over-90')` |
| `favourite` | `text` | no | `''` | | ≤ 80 |
| `dietary` | `text` | no | `''` | | ≤ 120; **private** (MTG-009) |
| `rsvp` | `text` | no | `'pending'` | | `CHECK IN ('going','not-going','pending')` |
| `source`, `position`, `created_at`, `updated_at` | as `venues` | | | | |

Free times are in `response_free_slots` (4.11).

**Nullable columns** — none.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `(person_id, meetup_id)` | `meetup_people(id, meetup_id)` | CASCADE | NO ACTION | The answer belongs to that person; the pair makes `meetup_id` impossible to contradict |
| `meetup_id` | `meetups(id)` | CASCADE | NO ACTION | Explicit for the cascade from a meetup delete |

**Constraints** — `uq_responses_person_id` (one answer per person per meetup, MTG-004 pt 5); `uq_responses_id_meetup_id` (target for `response_free_slots`); `ck_responses_budget`, `ck_responses_rsvp`, length CHECKs.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `uq_responses_person_id` | `person_id` | unique | A guest's own answer by name; RSVP-creation conflict |
| `idx_responses_meetup_id` | `meetup_id` | btree | `GET /v1/responses?meetup=`; per-slot tally and the summary tiles (MTG-008); "n / total answered" on `/meetups` |

**Lifecycle** — hard delete: the admin (generic route) or cascade only. Locking the time closes survey writes (MTG-004 pt 7) but keeps the row.

### 4.11 `response_free_slots`

**Purpose** — which proposed times a person ticked as free. M..N between `responses` and `meetup_slots`. **Traces to** — MTG-004 pt 2/6, MTG-008, HAB-003.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `response_id` | `text` | no | | PK (part) | |
| `starts_at` | `timestamptz` | no | | PK (part) | |
| `meetup_id` | `text` | no | | | Denormalised on purpose, so both FKs below can pin the slot to the response's own meetup |

**Nullable columns** — none (no timestamps: ticks are replaced wholesale with the answer).

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `(response_id, meetup_id)` | `responses(id, meetup_id)` | CASCADE | NO ACTION | Ticks die with the answer |
| `(meetup_id, starts_at)` | `meetup_slots(meetup_id, starts_at)` | CASCADE | NO ACTION | "A time that is not one of the meetup's proposed times is refused" (MTG-004 AC-6) is enforced by the database |

**Indexes** — PK `(response_id, starts_at)` serves an answer's ticks; `idx_response_free_slots_meetup_id_starts_at (meetup_id, starts_at)` serves the tally `GROUP BY starts_at` per meetup (MTG-008) and the second FK.

**Lifecycle** — replaced (delete + insert) when a guest changes the answer; cascade otherwise.

### 4.12 `orders`

**Purpose** — one drink line of one person's order. **Traces to** — ORD-001..006, DATA-005, BILL-002/004, HAB-004, ADM-003.

| Column | Type | Null | Default | Unique | Description |
|---|---|---|---|---|---|
| `id` | `text` | no | `gen_random_uuid()::text` | PK | |
| `meetup_id` | `text` | no | | | |
| `person_id` | `uuid` | no | | | API `person` |
| `menu_item_id` | `text` | no | | | API `item` |
| `size` | `text` | no | `'M'` | | `CHECK IN ('M','L')`; L only if the item's `size_up > 0` is an application check (cross-row) |
| `sugar` | `smallint` | no | `50` | | `CHECK IN (0,30,50,70,100)` |
| `ice` | `text` | no | `'regular'` | | `CHECK IN ('none','less','regular','hot')` |
| `note` | `text` | no | `''` | | ≤ 50 |
| `qty` | `smallint` | no | `1` | | `CHECK BETWEEN 1 AND 20` |
| `price` | `bigint` | no | | | Price per cup, VND, **set by the server** from the menu at send time (includes `size_up` for L); later menu changes never touch it (ORD-002) |
| `source`, `position`, `created_at`, `updated_at` | as `venues` | | | | |

**Nullable columns** — none.

**Foreign keys**

| Column | References | On delete | On update | Why |
|---|---|---|---|---|
| `(person_id, meetup_id)` | `meetup_people(id, meetup_id)` | CASCADE | NO ACTION | Lines belong to the person on that meetup |
| `meetup_id` | `meetups(id)` | CASCADE | NO ACTION | Cascade from a meetup delete |
| `menu_item_id` | `menu_items(id)` | RESTRICT | NO ACTION | An item that was ordered cannot be deleted (409) |

**Constraints** — `ck_orders_size`, `ck_orders_sugar`, `ck_orders_ice`, `ck_orders_qty_range`, `ck_orders_price_range`. Application-enforced, inside one transaction holding `SELECT ... FROM meetups WHERE id=$1 FOR UPDATE`: the item belongs to the meetup's locked venue; the meetup is `scheduled` (no order while `polling`, none once `orders-locked`/`settled`) — the row lock makes "Lock orders" and a concurrent order serialise (ORD-006 pt 3); identical lines (same person, item, size, sugar, ice, note) are merged into one line with more cups; at most 20 lines per send.

**Indexes**

| Name | Columns | Type | Query it serves |
|---|---|---|---|
| `idx_orders_meetup_id` | `meetup_id` | btree | Organizer totals by person/drink (ORD-005); `GET /v1/orders?meetup=`; bill "by orders" (BILL-002); meetup cascade |
| `idx_orders_person_id` | `person_id` | btree | A guest's own lines and their atomic replacement (ORD-004); Habits "what you order most" (HAB-004); person cascade |
| `idx_orders_menu_item_id` | `menu_item_id` | btree | RESTRICT check on menu-item delete; admin "Cups by kind of drink" join |

**Lifecycle** — hard delete: a guest's replacement deletes the person's old lines and inserts the new ones in one transaction (nothing half-saved, ORD-004 pt 2); the admin through the generic route; cascade from the meetup or person.

## 5. Enumerations

All are `CHECK` constraints: values change only by a deploy (the same lists are in `schema.json` and the design), and removing a pg-enum value needs a type rewrite.

| Name | Values | Mechanism | Why |
|---|---|---|---|
| `accounts.role`, `sessions.kind` | `organizer`, `admin` | check | Two fixed credentials (overview: separate cookie and kind) |
| `accounts.reminder_channel`, `meetups.reminder_channel` | `email`, `zalo` | check | MTG-012 pt 4: anything else is 422 |
| `meetups.status` | `polling`, `scheduled`, `orders-locked`, `settled` | check | The four steps of MTG-003; transitions are app logic (lock, lock orders, settle) |
| `meetups.split_mode` | `orders`, `equal`, `custom` | check | BILL-002 |
| `venues.kind` | Specialty coffee, Street stall, Rooftop, Tea house, Work café (or `''`) | check | `schema.json` options |
| `menu_items.kind`, `drinks.kind` | coffee, tea, milk tea, juice and smoothie, soda (or `''`) | check | `schema.json` options |
| `responses.budget` | `under-40`, `40-60`, `60-90`, `over-90` (or `''`) | check | MTG-004 |
| `responses.rsvp` | `going`, `not-going`, `pending` | check | MTG-006 |
| `orders.size` / `sugar` / `ice` | `M`,`L` / `0,30,50,70,100` / `none`,`less`,`regular`,`hot` | check | ORD-002 |
| `*.source` | free text ≤ 60 (`owner`, `web:<page>`, `assumed`, `app`) | length check only | `web:<page>` is open-ended; only `assumed` vs the rest matters to the read rule |

## 6. Access patterns

| # | Pattern | Frequency | Index used |
|---|---|---|---|
| 1 | Invite page by `code` | very high (every guest page) | `uq_meetups_code` |
| 2 | Resolve a name to a person, check edit token | every guest write | `uq_meetup_people_meetup_id_name_key` |
| 3 | An organizer's open/settled meetups | high | `idx_meetups_account_id_status` |
| 4 | Responses of a meetup + per-slot tally | high on `/meetups/:id` | `idx_responses_meetup_id`, `idx_response_free_slots_meetup_id_starts_at` |
| 5 | Orders of a meetup, totals by person/drink | high | `idx_orders_meetup_id` |
| 6 | A venue's menu; cheapest price per venue | high (home, venue pages) | `idx_menu_items_venue_id_position` |
| 7 | Replace a person's order lines | per order | `idx_orders_person_id` |
| 8 | Habits for an account: its name across all people | per `/habits` load | `idx_meetup_people_name_key`, then `idx_responses_meetup_id`, `idx_orders_meetup_id` |
| 9 | Session lookup | every authenticated request | `uq_sessions_token_hash` |
| 10 | Generic list: filter, `_from/_to`, sort, paging, `q=` (accent-insensitive via `chot_unaccent`) | medium | None beyond PK/FK indexes: venues, drinks and menu items are tens to hundreds of rows; meetups/responses/orders lists are scoped by the organizer or `meetup=` filter (patterns 3–5); an unscoped admin list over 10 000 rows is a sequential scan inside the 500 ms budget. Revisit with `pg_trgm` if measured otherwise |
| 11 | Admin overview aggregates (counts, cups by kind, by month/week, outstanding VND) | admin only, rare | Full scans; 800 ms at 10 000 meetups / 100 000 orders. If it is missed, add a materialised view, not more indexes |
| 12 | Purge idle sessions | daily | `idx_sessions_last_used_at` |

## 7. Data volume and growth

| Table | Rows at launch | Growth | Retention |
|---|---|---|---|
| `venues`, `menu_items`, `drinks` | tens / low hundreds / ~10 | owner edits only | forever |
| `meetups` + `meetup_slots`, `meetup_candidate_venues` | ~10 seeded | up to 10 000 in the first year; ~4 slots, ~2 venues each | forever (history is the product) |
| `meetup_people`, `responses`, `response_free_slots` | ~50 seeded | ~6 people per meetup, ~3 ticks per answer | forever |
| `orders` | ~100 seeded | up to 100 000 in the first year | forever |
| `accounts`, `sessions` | 1 admin | hundreds of accounts; sessions purged after 30 idle days | accounts forever; sessions 30 days |

No table is expected to pass ~10M rows within a year; no partitioning or archival is planned.

## 8. Integrity, privacy and security

- **Enforced by the database:** every reference (including "locked time is one of the slots", "free slot belongs to the same meetup", "session kind = account role"), name uniqueness per meetup, one answer per person, value sets, length limits, money range, `qty`/`sugar` ranges, code format and uniqueness, the "past polling means time and venue known" rule, the 3-venue and 10-slot caps.
- **Enforced by the application** (cross-row or clock-dependent, so not a CHECK): slots in the future and unique; the venue's menu contains the ordered item; size L only with an L extra; status transitions and the 409s; shares add up exactly (BILL-002 pt 5) and never negative; the payer counts as paid; rate limits; guest endpoints refuse a *new* name over 30 characters. Order writes and "Lock orders" lock the meetup row (`FOR UPDATE`) so a late order cannot slip past a lock.
- **Personal data:** `accounts.email`, `name`, bank fields (`bank_code`, `bank_account_number`, `bank_account_holder`); `meetup_people.name`; `responses.dietary` (private: author, own organizer and admin only), `area`, `favourite`. There is no deletion screen; the privacy policy page promises deletion on request, done by the admin removing the account's rows by hand (a later story if automated).
- **Secrets:** `accounts.password_hash` (bcrypt 12); `sessions.token_hash` and `meetup_people.edit_token_hash` hold only sha256 digests of random 32-byte values — the raw values exist only in the cookie / device. The bank account number is never returned to a guest as a field; the server builds the VietQR payload from it per request.
- **Row-level access** is one Go function per collection (DATA-003 pt 4), not Postgres RLS: the rule depends on the caller's session, the invite code, the edit token and `source = 'assumed'`, all request-scoped.
- **Visibility of money fields:** `meetups.bill_total/ship/discount/tip/split_mode`, `meetup_people.has_paid/custom_share/share_amount` are private columns (organizer and admin; a guest sees only their own share through the token-gated endpoint of BILL-004). The public meetup read selects an explicit column list, never `*`.

## 9. Migrations

Files are `code/backend/migrations/<timestamp>_<name>.{up,down}.sql`, applied on boot. The tables are created by the stories that own them, **in this order** (the timestamps fix the order even though stories are built on parallel branches; each file is one logical change and never edited once applied):

| # | Change | Forward | Backward | Safe on a non-empty table |
|---|---|---|---|---|
| 1 | Extension and function: `CREATE EXTENSION IF NOT EXISTS unaccent`, `chot_unaccent()` | `20260102000000_text_search.up.sql` | `.down.sql` drops the function (the extension is left) | n/a — no data |
| 2 | `venues`, `menu_items`, `drinks`, `meetups` (without `account_id`), `meetup_slots`, `meetup_candidate_venues`, `meetup_people`, `responses`, `response_free_slots`, `orders` with all constraints and the indexes of section 4 (all tables are empty, so plain `CREATE INDEX` in the same file) — **`data` story** | `20260102000100_collections.up.sql` | `.down.sql` drops in reverse FK order | n/a — new tables |
| 3 | Seed of the six collections from `src/data/*.json`, same ids/values/positions, with `position` = file order; also the people lists, the candidate venues, slots, ticks, `has_paid` from `paid`, and `share_amount` for seeded meetups that have a bill (computed with the BILL-002 rule and written as literals) — **`data` story**, a data migration in its own file | `20260102000200_seed_collections.up.sql` | `.down.sql` deletes rows with `source = 'assumed'` (cascade removes their dependants); irreversible only in that rows an admin edited since are removed too | Safe: inserts only; runs once (migrations are recorded in `schema_migrations`) |
| 4 | `accounts`, `sessions` — **`auth` story** | `20260103000000_accounts.up.sql` | `.down.sql` drops `sessions`, `accounts` (after #5 is down) | n/a — new tables |
| 5 | `ALTER TABLE meetups ADD COLUMN account_id uuid REFERENCES accounts(id) ON DELETE RESTRICT` (nullable, no default: a metadata-only change, existing rows get NULL) — **`auth` story** | `20260103000100_meetups_account.up.sql` | `.down.sql` drops the column | Safe: no rewrite, no backfill; `NOT VALID` + `VALIDATE` is unnecessary because every existing value is NULL |
| 6 | `CREATE INDEX CONCURRENTLY idx_meetups_account_id_status ON meetups (account_id, status)` and `idx_sessions_*` are not here: the sessions indexes ship in #4 (empty table); this file holds only the meetups index, alone in its file as CONCURRENTLY requires — **`auth` story** | `20260103000200_meetups_account_idx.up.sql` | `DROP INDEX CONCURRENTLY IF EXISTS` | Safe: no table lock; may be slow on a large table but meetups is small at this point |

`orders`, `billing`, `habits` and `admin` add **no** table: the share, paid tick and custom amount live in `meetup_people` from #2, and the admin account is a row in `accounts`. A story that finds it needs a column or index not listed here asks TL for an extension to this document; it never edits an applied migration.

Dependency rule: #4–#6 must carry timestamps later than #1–#3 (the `auth` story ALTERs a table the `data` story creates). The `data` story therefore merges before `auth`, as the plan orders them.

## 10. Open questions

| Question | Owner | Blocking |
|---|---|---|
| The seed must satisfy the new constraints (every `final_slot` is one of its `slots`; seeded `orders.person`/`responses.name` appear in `people`; seeded `size`/`sugar`/`ice` in range). If a seed row breaks one, the `data` story fixes the row minimally (add the missing slot or person) and reports it rather than loosening a constraint. | Dev (`data`) | no |
| Habits (HAB-001 pt 2) and the admin figures count every row, including the sample meetups (`source = 'assumed'`), so an organizer named "Linh" sees the sample history as her own. Should sample rows be excluded from Habits? Default in this design: not excluded (the SRS says so). | PM / stakeholder | no |
| A guest's new name is capped at 30 characters but an organizer's account name may be 60, so an organizer ordering through the invite link under a long name cannot be matched as a new guest. Default: the guest endpoints accept a name equal to a stored `meetup_people.name` regardless of length. | PM | no |
| Deleting an account is not specified anywhere; `RESTRICT` makes it impossible while the account has meetups. Default: no deletion screen, admin handles requests by hand. | PM / stakeholder | no |
