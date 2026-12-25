# Architecture overview — Chốt

Shape: **fullstack** (frontend + Go backend + PostgreSQL). Chốt helps a group of friends or colleagues agree a time and a café, order drinks and split the bill. Organizers have accounts, guests join by invite link with no account, an admin reads overall figures.

## Stack

| Part | Choice | Notes |
|---|---|---|
| Frontend | Vite 6 + React 19 + TypeScript + Tailwind 4, react-router 6 | The approved design in `code/frontend/`. Tokens live in `src/theme.css`; no CSS modules. Never edit `theme.css`, `index.css`, `content.json`, `package.json`, `eslint.config.js`. |
| Backend | Go 1.26, `net/http` ServeMux, `pgx/v5` | One `main` package at `cmd/api`. No web framework: ServeMux's method+path patterns cover every route. |
| Database | PostgreSQL 16 | Migrations embedded in the binary and applied on boot. |
| Run | `docker compose --profile local up` | Postgres, backend (`:8080`), frontend nginx (`:3000`). Container and CI files are committed and read-only to stories. |

## Layout

```
code/backend/
  cmd/api/main.go           env -> pool -> Migrate -> listen ($PORT, $APP_PORT, 8080)
  internal/db/              Open (waits for the DB), Migrate (schema_migrations, advisory lock)
  internal/server/          Handler(ping): the mux wrapped in apikit.RequestID(apikit.PathGuard(...))
  internal/apikit|bizclock|password|ratelimit|upload/   scaffold, shared by every story - do not rewrite
  migrations/               <timestamp>_<name>.up.sql / .down.sql, embedded by migrations/embed.go
code/frontend/src/          pages/ components/ lib/ data/ (see the design); App.tsx is the router
docs/{module}/              SRS.md, stories/, test-cases/;   docs/architecture/ overview, erd, services
```

Stories add Go packages as `internal/<module>/` (`auth`, `admin`, `meetups`, `orders`, `billing`, `habits`, `data`), each exposing `Register(mux, deps)` that `internal/server` calls. A story edits `internal/server/server.go` only to add that one line.

## Decisions

| Decision | Why | Rejected |
|---|---|---|
| Plain ServeMux + `apikit` | The envelope, health, request id, path guard and strict JSON decode are already written once in `apikit`. | chi/gin: a second router for no gain; each re-derives what `apikit` has. |
| Self-migrating server, files embedded | The runtime creates an empty DB and nothing else applies the schema; `/healthz` answers only after migrations. | golang-migrate CLI / init container: one more moving part that can be skipped. |
| Routes are `/v1/...` and `/healthz`, **no `/api` prefix** | The edge proxy strips `/api` (`handle_path`). The frontend calls `${VITE_API_URL ?? "/api"}/v1/...`. | Mounting under `/api` in Go: double prefix, 404 in production. |
| Money = `bigint` VND (whole numbers) | VND has no minor unit; shares are computed with integer arithmetic (BILL-002 rounding rule). | numeric/float: rounding drift breaks "shares add up exactly". |
| Moments = `timestamptz`, sent as RFC 3339 **with `+07:00`** | The server clock is UTC; the business is Vietnam. Day/week/part-of-day use `bizclock` and `AT TIME ZONE 'Asia/Ho_Chi_Minh'`; weeks start Monday. Never `now()`/`current_date` in SQL: pass `bizclock.Now()`. | Storing local strings: the design's mock did, and it broke on UTC devices (HAB-003 AC-4). |
| Three credentials, judged in this order: admin session, organizer session (owner of the meetup), guest edit token | Matches DATA-004 pt 4 write precedence. A missing/wrong token on an existing guest record is 403; no session on organizer/admin routes is 401. | One role table: guests have no account, so it cannot express the token. |
| Sessions = opaque random id in an HttpOnly, SameSite=Lax cookie; only its sha256 is stored in a `sessions` table; 30 days idle expiry; separate cookie and table kind for admin | AUTH-003, ADM-001 pt 5: an organizer session never reaches `/admin`. `Secure` is set when the request came over HTTPS (deployments are http for now). | JWT: cannot be revoked at sign-out. |
| Guest edit token = random value returned once at first write, stored hashed per (meetup, name); sent as header `X-Edit-Token` | MTG-005: only the author edits their answer/order; same token serves answer, RSVP and order of one name. | Cookie: the same guest may use several devices/browsers; also the token must be addressable per name. |
| Read visibility is one function per collection (DATA-003 pt 4), reused by lists, by-id reads and every module endpoint | Prevents a private field (`dietary`, bill, shares, account number) leaking through a second route. | Per-handler checks: that is how a field leaks. |
| Generic collection API (`/v1/<collection>`) is driven by `src/data/schema.json` semantics, served from typed tables | Paging/filter/sort/search with accent-insensitive `q` over six collections without six hand-written handlers. Columns are real columns, never one JSON blob. | A JSONB document table: loses `ref` integrity and CHECK length limits. |
| Rate limits: public adds 20/hour per IP, sign-up 10/hour, sign-in 10 failures / 15 min **per email**; never on an admin-session route | `ratelimit.New(n, window)` per route; limiter is in memory (one backend replica). A route a guest and the admin share asks for the admin session first. | A shared Redis: not worth it at one replica. |
| Passwords: `password.Hash/Check` (bcrypt 12); admin account created on boot from `ADMIN_EMAIL`/`ADMIN_PASSWORD` | ADM scope: admin accounts are set up with the deployment, not by sign-up. | Admin sign-up page: explicitly out of scope. |
| QR transfer: the **server** builds the VietQR payload string; the browser only draws it (`qrcode`) | BILL-005: the account number never reaches a guest as a field. | Sending bank fields to the client: leaks the account. |
| Pictures: `upload.FromEnv().FromRequest` only; served at `STORAGE_URL` or `/api/v1/files/` | Type sniffed from bytes, 5 MB cap, WebP. | Trusting the file name or content-type. |

## AFTER LAUNCH (what is still not connected)

**Built after launch:** the Google Calendar event and its email invites (`internal/integrations`, story "After launch: Bookings in your Google Calendar"). The organizer's own Google account is asked through OAuth, the event is created once per meetup, and no Google token is stored; only the event id, its link and the number of guests invited are kept. It needs `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `APP_PUBLIC_URL`; with a key empty the block says it is not available yet. Design: `docs/architecture/services/after-launch-bookings-in-your-google-calendar.md`.

Sending reminders by email or Zalo: the design draws it inside `<AfterLaunch>` as "Coming soon". No endpoint, table, job or secret exists for it. Only the *choice* is stored (`meetups.reminder_channel`, the organizer's reminder defaults). "Add to my calendar" is a client-side `.ics`/Google link built from the locked slot (`src/lib/calendar.ts`); it needs no key. Payment is bank transfer only; nothing shows as paid until the organizer ticks it.

## Conventions

- **Errors**: every failure goes through `apikit.Fail(w, r, err)` (404 no rows, 503 UNAVAILABLE DB down, 409 unique, 422 CHECK, else 500) or `apikit.E/Invalid`; envelope `{"error":{"code","message","details","request_id"}}`. Validation answers 422 `VALIDATION_FAILED` with `details[].field`. Never write a status by hand for these.
- **Bodies**: read with `apikit.Decode` (unknown field -> 400 `MALFORMED_REQUEST`, `UNKNOWN_FIELD`). Lists answer `{"items","total","page","limit"}`; limit defaults 12, capped 100.
- **SQL**: parameterised only; `golangci-lint` (gosec G201/G202) rejects built strings. A new index on a table with rows uses `CREATE INDEX CONCURRENTLY` in a file of its own.
- **Migrations**: `YYYYMMDDHHMMSS_<name>.up.sql` + `.down.sql`. Never edit an applied file; add a new one. The seed of the six collections (from `src/data/*.json`) is the data story's migration.
- **Go**: package per module under `internal/`, `context.Context` first, timeouts on all external I/O, tests beside code; DB tests read `TEST_DATABASE_URL` and skip when unset. CI runs `go build`, `go vet`, `golangci-lint`, `go test -race`.
- **Frontend**: a story owns its page/component files, its mock under `src/lib/mock/` (deleted when the API lands), its client `src/lib/{story-slug}.ts`, and one additive route line in `App.tsx`. Styling is Tailwind utilities naming theme tokens only (no raw hex, no arbitrary values). ESLint caps: 300 lines/file, complexity 20, no `any`, no unused vars. Money is shown `1.250.000 ₫`; times on the Vietnam clock whatever the device zone.
- **Names**: Go `lower` packages, `CamelCase` exported; JSON/DB `snake_case` (same field names as `schema.json`); React `PascalCase.tsx`; routes `kebab-case`; collection names plural (`menu_items`).
- **Frontend data layer**: `src/data/index.ts` reads the API base from `VITE_API_URL` else `/api`, credentials `include`. The data story deletes the JSON files and keeps `schema.json` + `index.ts`.

## Module ownership (one story = one Go package + its migration)

| Module | Owns |
|---|---|
| `data` | tables for drinks, venues, menu_items, meetups, responses, orders; seed; generic `/v1/<collection>` routes; `/v1/uploads` |
| `auth` | `accounts`, `sessions`, sign-up/in/out, `/v1/account` (bank, reminder prefs) |
| `admin` | admin sign-in, `/v1/admin/overview`, admin guard used by the generic writes |
| `meetups` | create + invite code, own-list, survey answers, RSVP, edit tokens, lock time and venue |
| `orders` | guest/organizer order endpoints, totals, "Lock orders" |
| `billing` | bill, split modes, paid ticks, token-gated share + VietQR payload, auto-settle |
| `habits` | read-only personal statistics (and later the suggestion) |

Cross-module reads go through the owning package's exported functions, not by re-querying its tables with different visibility rules.

## Environment variables

| Service | File | Keys |
|---|---|---|
| Compose | `.env.example` | `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `BACKEND_PORT`, `FRONTEND_PORT`, `*_MEM_LIMIT` |
| Backend | `code/backend/.env.example` | `DATABASE_URL`, `PORT`/`APP_PORT`, `UPLOAD_DIR`, `STORAGE_URL`, `BUSINESS_TIMEZONE`, `APP_ENV`, `ADMIN_EMAIL`, `ADMIN_PASSWORD` (admin story) |
| Frontend | `code/frontend/.env.example` | `VITE_API_URL`, `VITE_PICTURE_SIZES` |

No third-party credential is needed in this build (every service that would need one is AFTER LAUNCH). The admin password is the only secret; the admin story requests it with `request_secret`.

## How to run

```
cp .env.example .env
docker compose --profile local up --build     # postgres + backend :8080 + frontend :3000
curl localhost:8080/healthz                   # {"status":"ok"} once migrations ran
```

Backend alone: `cd code/backend && DATABASE_URL=... go run ./cmd/api`. Frontend alone: `cd code/frontend && npm ci && npm run dev`. In the deployment one host serves both: `/api/*` goes to the backend with the prefix stripped, everything else to nginx. The frontend container has no `/api` proxy of its own, so on a bare `docker compose up` the page at `:3000` shows the design but its API calls need the edge (the workspace runtime and the deployment provide it); CORS is deliberately not enabled, the browser only ever talks same-origin.

## Notes and risks

- `docker-compose.yml` still carries inert `NEXT_PUBLIC_API_URL`/`API_ORIGIN` lines from the shared template; the Vite frontend reads neither. Left untouched (committed file).
- `theme.css` was read, not changed. All six token categories used by the design exist; any missing token is raised to TL by the story that needs it.
- In-memory rate limiting resets on restart and is per replica; acceptable at one replica, revisit before scaling out.
- People are matched by account name (HAB assumption): two people with one name merge in statistics. Accepted for the first release.
- `go.mod` carries `go 1.26.0`, built by `golang:1.26-alpine` (Dockerfile).
- ERD (`erd.md`) and service contracts (`services.md`) are written by the next phases, one extension per story.
