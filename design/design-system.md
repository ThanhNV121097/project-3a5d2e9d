# Design System — Chốt

> Source of truth: the approved design in `code/frontend/src`. Every value below is extracted from it.
> Tokens live in `src/theme.css`; this file names them and says what each is for. Until the owner approves,
> the owner may change the four palette colours and the words in the Studio, so a hex below is what it reads
> today — the token name is the rule. Words are addressed by their `content.json` key.
> Changing a value here without changing the design is a defect.

Last updated: 2026-12-23

Styling is Tailwind utilities that name these tokens (`bg-ground`, `bg-surface`, `text-ink`, `text-ink-soft`, `bg-accent`, `text-accent-ink`, `border-line`, `border-field`, `bg-wash`, `font-display`, `font-body`, `max-w-page`). No raw hex, no arbitrary-value colour classes, no palette colours from outside the theme, no CSS modules. `theme.css` and `index.css` are not edited by a story.

## 1. Foundations

### 1.1 Color

The public site is one dark violet palette, one mode (`color-scheme: dark`). The management area (`/admin`) sets `data-dashboard` and swaps in its own neutral light palette by redefining the same token names; it is reached only by signing in and is not a second site mode.

| Token (`theme.css`) | Value today | Used for |
|---|---|---|
| `--ground` | `#230B69` | Page background, sunken wells inside panels (fields, option groups) |
| `--surface` | `#4425B2` | Panels, cards, bars' track, select list |
| `--ink` | `#FFFFFF` | Body and heading text, QR code backing |
| `--ink-soft` | `#C9C0F0` | Secondary text, labels, captions |
| `--accent` | `#FF5A2A` | Primary action fill, active nav link, selected chip, best-slot bar, orange rule |
| `--accent-ink` | `#230B69` | Text and icons on `--accent` |
| `--line` | `#4425B2` | Dividers and default borders (same value as surface today: a separator on the ground, invisible on a panel) |
| `--field-line` (`border-field`) | `#9C89EE` | Edge of every input, chip and select — 3:1 against surface |
| `--wash` | 8% ink mixed into surface | Empty heat-grid cell, quiet fills |
| `--danger` | `#FF8A8A` | Error text and borders |
| `--danger-ink` | `#230B69` | Text on a danger fill |
| `--tile` | `#6C4FD8` | Lighter violet tile, soft-button hover, non-best slot bar |
| `--accent-soft` | `#351365` | The one band of colour |
| `--glow-gold`, `--glow-magenta` | `#F6C453`, `#E23D9A` | The hero swoosh only (decorative) |
| `--product-ground`, `--product-ground-ink` | `#6C4FD8`, `#EDE9FF` | Placeholder behind a product/venue picture and its text |
| `--picture-ground`, `--picture-ink` | surface, ink-soft | Picture placeholder in the site (the dashboard overrides) |

Dashboard overrides (`[data-dashboard]`): ground `#F8FAFC`, surface `#FFFFFF`, ink `#0F172A`, ink-soft `#64748B`, accent `#2563EB`, accent-ink `#FFFFFF`, line `#E2E8F0`, field-line `#CBD5E1`, danger `#DC2626`, danger-ink `#FFFFFF`, wash `#F1F5F9`, radius 6px / 4px, flatter shadows.

#### Contrast audit

Computed from the values above (WCAG relative luminance). Body ≥ 4.5:1, large ≥ 3:1, UI edges ≥ 3:1.

| Foreground | Background | Ratio | Passes |
|---|---|---|---|
| `--ink` | `--ground` | 15.9:1 | AA |
| `--ink` | `--surface` | 9.7:1 | AA |
| `--ink` | `--tile` | 5.6:1 | AA |
| `--ink-soft` | `--ground` | 9.3:1 | AA |
| `--ink-soft` | `--surface` | 5.7:1 | AA |
| `--accent-ink` | `--accent` | 5.1:1 | AA |
| `--accent` (text, active nav) | `--ground` | 5.1:1 | AA |
| `--danger` | `--ground` | 7.0:1 | AA |
| `--field-line` | `--ground` | 5.5:1 | AA (UI) |
| `--field-line` | `--surface` | 3.4:1 | AA (UI) |
| `--ink` | `--accent` | 3.1:1 | AA Large only — never body text on an orange fill; use `--accent-ink` |
| `--accent` (text) | `--surface` | 3.1:1 | AA Large only — do not set small text in orange on a panel |
| Dashboard `--ink-soft` | dashboard `--ground` | 4.6:1 | AA |
| Dashboard `--accent-ink` | dashboard `--accent` | 5.2:1 | AA |

### 1.2 Spacing

Base unit 4px. Tailwind's spacing scale is this scale (`p-4` = `--space-4`).

| Token | Value |
|---|---|
| `--space-1` | 4px |
| `--space-2` | 8px |
| `--space-3` | 12px |
| `--space-4` | 16px |
| `--space-6` | 24px |
| `--space-8` | 32px |
| `--space-12` | 48px |
| `--space-16` | 64px |

Page rhythm tokens: `--gutter` `clamp(20px, 5.5vw, 72px)` (side padding of every section), `--header-h` 72px, `--dock-space` 88px + safe-area inset (page foot kept clear of the ContactDock below 1024px).

### 1.3 Typography

- Display and body: `Be Vietnam Pro` (`--font-display`, `--font-body`), falling back to `system-ui, sans-serif`. One family for both; it carries the full Vietnamese character set.
- Mono: none used. Figures use `tabular-nums`.

| Token | Size | Line height | Weight | Used for |
|---|---|---|---|---|
| `--size-h1` | `clamp(1.875rem, 3.2vw, 2.875rem)` (30–46px) | 1.2 (`h1` class) | 600 | Page title |
| `--size-h2` | `clamp(1.5rem, 2.36vw, 2.125rem)` (24–34px) | 1.2 (`h2` class) | 600 | Section title |
| `text-xl` | 20px | tight | 600 | Panel titles, h3 on cards, prices |
| `--size-body` | 0.9375rem (15px) | 1.6 | 400 | Body (set on the app root) |
| `text-sm` | 14px | | 400–600 | Labels, buttons, chips, field text |
| `--size-small` / `text-xs` | 12px | | 500 | Eyebrows, nav links, captions, helper text |

Heading levels are used in order. Figures that matter (money, counts, times) use `tabular-nums`.

| Token | Value | Used for |
|---|---|---|
| `--weight-display` | 600 | h1–h3 (Tailwind preflight resets headings to inherit; the base layer applies this token) |
| body weight | 400 | Running text |
| medium / semibold | 500 / 600 | Labels, nav links, buttons (`font-semibold`) |
| `--tracking-display` | 0em | Headings |

### 1.4 Radius, border, shadow, motion

| Token | Value | Used for |
|---|---|---|
| `--radius` (`rounded`) | 14px | Panels, cards, option groups, steppers |
| `--radius-sm` (`rounded-sm`) | 8px | Inputs, QR backing, heat-grid cells |
| `--radius-pill` | 999px | Buttons, chips, nav icon buttons, badges, progress and slot bars |
| border width | 1px | Fields, chips, outlined button, divider |
| `--shadow-sm` | `0 4px 12px rgba(0,0,0,.25)` | Light lift |
| `--shadow-md` | `0 12px 28px rgba(0,0,0,.3)` | Panels and cards (`panel`) |
| `--duration-fast` | 120ms | Chip hover |
| `--duration-base` | 220ms | Button transitions |
| `--ease-out` | `cubic-bezier(0.2, 0.7, 0.2, 1)` | Picture zoom |

The owner's motion level is `lively` (`<html data-motion>`): cards tilt (`data-tilt`), a record's picture scales to 1.05 over 0.6s and swaps to its second picture on pointer hover, slot bars fill in sequence (140ms stagger, 700ms) the first time they scroll into view. On "still" none of this happens and state changes remain.

### 1.5 Layout and breakpoints

Content is centred in `max-w-page` (`--page`, 1180px) with `--gutter` side padding. Tailwind's default breakpoints; the ones the design relies on:

| Name | Min width | Behaviour |
|---|---|---|
| (base) | 0 | Single column; full-screen menu; ContactDock fixed at the foot |
| `sm` | 640px | Two-column panel grids, larger heat-grid cells |
| `lg` | 1024px | Inline header nav replaces the menu; ContactDock hidden |

Z-index scale in use:

| Layer | Value |
|---|---|
| Base | auto |
| Select list | 20 |
| Mobile menu panel | 60 |
| Sticky header | 70 |

## 2. Components

Shared class strings live in `src/lib/ui.ts` (`btn*`, `panel`, `field`, `fieldLabel`, `chip`, `chipOn`, `rule`, `wrap`, `h1`, `h2`); use them, do not re-write them. Only the states below are drawn.

### 2.1 Button (`btnPrimary`, `btnOutline`, `btnSoft`, `btnSmall`)

**Purpose** — every action. Primary for the one main action of a view (lock, add to order, save); outline for navigation-like calls (header CTA, add bank account); soft for secondary (close).

**Anatomy** — `[icon?] [label]`, pill, 44px high (36px with `btnSmall`).

| Variant | Tokens | When |
|---|---|---|
| Primary | `bg-accent text-accent-ink` | Main action |
| Outline | 1px `border-accent`, `text-ink`; hover fills accent | Secondary call |
| Soft | `bg-surface text-ink`; hover `--tile` | Dismiss, tertiary |

| State | Visual change |
|---|---|
| Default | As variant |
| Hover | Primary brightens; outline fills with accent and takes `accent-ink`; soft goes to `--tile` |
| Focus | 2px `ink` outline, 2px offset (`focus-visible`) |
| Disabled | 50% opacity, `not-allowed`, native `disabled` |

**Accessibility** — native `<button>`/`<Link>`; icon-only buttons carry `aria-label`. Hit target 44px (36px small is a known deviation).

### 2.2 Field and Select (`field`, `fieldLabel`, `Select`, `MoneyInput`)

**Purpose** — all text, number and note entry; every choice from a list is `Select`, never a native `<select>`.

**Anatomy** — `[label above] [control] [helper/echo?]`. Field: 44px high, `bg-ground`, 1px `border-field`, `rounded-sm`, placeholder `ink-soft`. Select: button with chevron plus a listbox (`bg-surface`, `border-field`, shadow, z 20). MoneyInput: right-aligned digits with the formatted VND figure echoed under it.

| State | Visual change |
|---|---|
| Default | As above |
| Focus (field) | 2px `accent` outline |
| Open (select) | Listbox shown; active option `bg-accent text-accent-ink` |
| Disabled (field) | 60% opacity |

**Accessibility** — labels via `htmlFor`; Select is `role="combobox"` with `listbox`/`option`, arrows, Home/End, Enter, Escape, type-ahead.

### 2.3 Chip (`chip`, `chipOn`)

**Purpose** — pick one value from a short set: drink size, sugar %, ice level.

**Anatomy** — `[label]`, 36px pill, 1px `border-field`.

| State | Visual change |
|---|---|
| Default | `border-field`, `text-ink` |
| Hover | `border-accent` |
| Selected | `bg-accent text-accent-ink`, `aria-pressed="true"` |

### 2.4 Panel and card (`panel`, `VenueCard`, `LockPanel`, `QrCard`)

**Purpose** — a bounded group of content. `panel` = `rounded bg-surface` with `--shadow-md`, padding 20–32px (`p-5` cards, `p-6 sm:p-8` forms).

`VenueCard`: picture 4:3 (`ProductImage`), kind with orange dot, name (h3), area in `ink-soft`, "from" price in `tabular-nums`. Default state; on pointer hover the picture zooms/swaps (see 1.4); the whole card is a link.

`QrCard`: centred column — "for {name}", amount in 30px semibold, white-backed QR (176px, `rounded-sm`), scan hint. Two drawn states: **ready** (real VietQR) and **missing account** (blurred 15% placeholder with a lock icon, explanatory text and an outline "add bank account" button). An account number is never invented.

### 2.5 Site header and mobile menu (`SiteHeader`, `MobileMenu`, `MenuToggle`)

**Purpose** — global navigation. Sticky, 72px, `bg-ground/85` with blur, z 70. Logo, five links (12px medium; active link in `accent`), outline CTA pill, cart and account icon buttons (40px circles, hover `bg-surface`; cart count badge in accent). Below 1024px the links move to a full-screen solid panel (`bg-ground`, links 24px semibold with `border-line` rules, z 60) that locks page scroll and closes on Escape or route change.

| State | Visual change |
|---|---|
| Default | As above |
| Link active | `text-accent` |
| Link hover | `text-accent` |
| Menu open (below `lg`) | Panel shown under header |

### 2.6 Eyebrow (`Eyebrow`)

A 12px medium label with a 2×18px `accent` bar under it. One state, `default`.

### 2.7 Quantity stepper (`QuantityStepper`)

Minus, count (`tabular-nums`, `aria-live="polite"`), plus; 1px `border-line`, `rounded`. States: default; disabled button (`text-ink-soft`) at min or max. Buttons are labelled "One fewer"/"One more".

### 2.8 Slot bars (`SlotBars`)

**Purpose** — survey results by time slot. One row per slot: time label, optional "best" badge (accent pill), "n of total free" in `ink-soft`, a 12px pill track (`bg-surface`) with fill (`bg-accent` for the best slot, `--tile` otherwise), optional names. With `onSelect` each row is a button for locking a time.

| State | Visual change |
|---|---|
| Default | Rows as above; fills animate in once on first view (`lively`), shown full at once on "still" |
| Selectable hover | `border-field` |
| Selected | `border-accent`, `bg-ground`, `aria-pressed="true"` |

### 2.9 Heat grid (`HeatGrid`)

7 days × 3 day-parts. Cell height 48px (64px at `sm`), `rounded-sm`; fill is accent mixed into ground, 15–70% by frequency; an empty cell is `--wash` with a "·". Headers 12–14px `ink-soft`. One state, `default`.

### 2.10 Paid progress (`PaidProgress`)

"collected of total" and "n waiting" line above an 8px pill track (`bg-ground`) with `bg-accent` fill that animates width over 500ms. One state, `default` (copy changes to the all-paid line when complete).

### 2.11 AfterLaunch (`AfterLaunch`)

**Purpose** — draws a feature that connects after launch (Google Calendar event and invites). Children shown at 55% opacity, greyscale, inert and disabled; a pill label from `site.soon` ("Coming soon" fallback) top right, `bg-ink text-ground`. One state, `default`; nothing inside it is usable.

### 2.12 Drink options (`DrinkOptions`)

Expands under the picked menu row: a `bg-ground` bordered well (`rounded`, `p-5`) with chip groups for size (L adds the price difference), sugar, ice, a 50-character note field, the unit price in 20px semibold, a soft "close" and a primary "add". Default state only; its controls take the states of Chip, Field and Button.

### 2.13 Other composed pieces

`LockPanel` (panel with the picked slot, a venue Select and a primary lock button, disabled with a hint until both are chosen), `GuestSteps`, `GuestSurvey`, `OrderPanel`, `OrderSheet`, `CartDrawer`, `ShareRows`, `SplitTool`, `MyShare`, `ReminderPanel`, `RsvpList`, `HistoryTable`, `Habits` statistics, `ContactDock`, `SiteFooter`, `Icon`, `Initial`, `Logo` and the dashboard kit under `components/ui` (shadcn/ui) and `components/admin` are built from the tokens and pieces above; they add no tokens of their own. Dashboard screens use the `[data-dashboard]` palette.

## 3. Content and formatting

- Voice: short, friendly, direct Vietnamese-first product copy; every word comes from `content.json` by key and is editable in the Studio. Buttons and labels are sentence case.
- Money: always VND via `formatPrice` (`lib/format.ts`), figures in `tabular-nums`; money inputs are right-aligned.
- Time: always Vietnam time (Asia/Ho_Chi_Minh); slots are shown through `slotLabel` with the day names from `time.days` and day-parts from `time.parts`.
- Empty, locked and missing states say what is missing and the next action (for example the QR "missing" text with an "add bank account" button, `qr.missing` / `qr.add`).
- A person edits only their own answers and order; a locked order is shown read-only (`LockedCard`, `GuestLocked`).

## 4. Known deviations

| Where | Deviation | Why it stands | Follow-up |
|---|---|---|---|
| Palette | Violet/indigo ground and surface (the Violet Monster template) — the `ai-defaults` "purple everything" pattern | Chosen palette, owner-editable in the Studio | None unless the owner recolours |
| Hero swoosh | `--glow-gold` / `--glow-magenta` are decorative glow colours (a gradient-like effect) | Part of the approved template | Decorative only; never on controls |
| Radius | Pill (999px) on every button, chip and nav icon button | The template's look; structural panels stay at 14px | Keep pills to controls and badges |
| Shadow | `--shadow-md` on every resting panel and card | Template look | Do not add heavier shadows |
| `--line` equals `--surface` | Dividers vanish on a panel | Divider is for the ground only | Use `border-field` where an edge must show on a surface |
| Orange text | `--accent` as text on `--surface` is 3.1:1; `--ink` on `--accent` is 3.1:1 | Used for large or non-text elements only | Keep small text on orange to `--accent-ink` |
| Focus | Only Button, Field and Chip define a visible focus style; QuantityStepper, Select button, VenueCard link and header icon buttons rely on the browser default | Not drawn in the design | Add a focus ring when those components are next touched |
| Hit targets | `btnSmall` is 36px, chips 36px, stepper buttons ~36px (< 44px) | Template density | Keep surrounding spacing generous |
| Hover-only | The second venue picture and card tilt appear only on pointer hover | Decorative; nothing essential depends on it | None |
| Body size | Base layer sets 17px; the app root sets `--size-body` 15px | Root wins in practice | Use `text-sm`/`text-base` tokens, not raw sizes |
| Small text | Cart badge uses `0.6875rem` (11px), below the 12px floor | Count badge only | None |
| Layers | A native-looking `rounded-full` is used on bars/badges instead of `--radius-pill` | Same 999px result | Prefer the token |

## 5. Change log

| Date | Change | Design PR |
|---|---|---|
| 2026-12-23 | First version, extracted from the design awaiting approval | #1 |
