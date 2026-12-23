# Brief coverage — Chốt

Every line of the owner's brief, quoted as written, with the requirement ids that meet it. Requirement ids are in `docs/{module}/SRS.md` (SITE, DATA, AUTH, ADM, MTG, ORD, BILL, HAB).

## WHAT IT MUST DO

| Brief line | Requirement ids |
|---|---|
| booking: pick a service, a time and a person or place, and book it | MTG-001, MTG-004, MTG-010, SITE-006, SITE-007 |
| a cart and online ordering | ORD-001, ORD-002, ORD-003, ORD-004 (the cart is the "Your order" panel; paying online is not built, payment is by transfer, BILL-003, BILL-005) |
| sign-up and sign-in, with each user's own account | AUTH-001, AUTH-002, AUTH-003, AUTH-004 |
| a dashboard: figures and charts at a glance | ADM-001, ADM-002, ADM-003 |
| an interactive tool or calculator that works something out for the visitor | BILL-006, BILL-002 |
| Invite link without sign-up (in the owner's words) | MTG-002, MTG-004 |
| Group preference survey (in the owner's words) | MTG-004 |
| Survey results by time slot (in the owner's words) | MTG-008, MTG-009 |
| Lock in final time and venue (in the owner's words) | MTG-010 |
| Google Calendar event and invites (in the owner's words) — AFTER LAUNCH: shown in its place, not connected (see AFTER LAUNCH) | MTG-013 (drawn in `AfterLaunch`, "Coming soon", not connected) |
| Add to my calendar button (in the owner's words) | MTG-007 |
| Reminders by email or Zalo (in the owner's words) | MTG-012, AUTH-004 (the channel is chosen and saved; sending is AFTER LAUNCH and the test-send button is drawn in `AfterLaunch`) |
| Going or not going RSVP (in the owner's words) | MTG-006, MTG-011 |
| Drink size, sugar, ice options (in the owner's words) | ORD-002 |
| Order totals by person and item (in the owner's words) | ORD-005 |
| Lock orders button (in the owner's words) | ORD-006 |
| QR transfer code per person (in the owner's words) | BILL-005, BILL-004 |
| Mark who has paid (in the owner's words) | BILL-003 |
| Meetup history (in the owner's words) | MTG-003, HAB-006 |
| Edit only own answers (in the owner's words) | MTG-005, ORD-004 |
| Organizer role (in the owner's words) | AUTH-001, AUTH-002, AUTH-003, MTG-001, MTG-003, MTG-010 |

## AFTER LAUNCH

| Brief line | Requirement ids |
|---|---|
| Bookings in your Google Calendar: Puts each booking into your Google Calendar, which needs an app registered in your Google Cloud. | MTG-013 — AFTER LAUNCH: drawn inside `AfterLaunch` with the label "Coming soon", inert; nothing connects, no key is asked for, no story is planned. The working alternative "Add to my calendar" is MTG-007 |

## WHAT THE FEATURES NEED and HOW CUSTOMERS GET IN TOUCH

This brief has no "WHAT THE FEATURES NEED" or "HOW CUSTOMERS GET IN TOUCH" section, and there is no `data/owner/` folder or owner README, so there are no further lines to cover. The shell's call and Zalo dock is specified in SITE-001 and shows only when a number is filled in (none is).

## From the owner's description (not under a heading above)

| Brief line | Requirement ids |
|---|---|
| Người tổ chức (tạo cuộc hẹn, chốt giờ và quán) | MTG-001, MTG-010 |
| Người tham gia (vào bằng link mời, không bắt buộc tạo tài khoản) | MTG-004, MTG-006, ORD-001, BILL-004 |
| Quản trị viên (xem số liệu chung) | ADM-001, ADM-002, ADM-003 |
| Thói quen: app lưu lịch sử các buổi hẹn và cho từng người xem thống kê (giờ hay rảnh, món hay gọi, quán hay đến, ai thường trả hoặc còn nợ) [MVP cho thống kê cơ bản] | HAB-001 … HAB-006 |
| phần gợi ý để sau | HAB-007 (P3, read-only, after the basic statistics) |
| Tiền hiển thị bằng VND | SITE-010, BILL-001, ORD-003 |
| Giờ hiển thị theo múi giờ Việt Nam | SITE-010, MTG-003, MTG-006, HAB-003 |
