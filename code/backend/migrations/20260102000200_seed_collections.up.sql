-- The records of src/data/*.json, as they were on main when the data story
-- started: same ids, names, prices, lists and pictures, position = place in
-- the file, source 'assumed' (the sample records of DATA-003 pt 4).

INSERT INTO venues (id, name, area, kind, tagline, blurb, good_for, group_max, seats, image, image_back, picture_status, source, position) VALUES
  ('hem-24', 'Hẻm 24', 'District 3, HCMC', 'Specialty coffee', 'A narrow alley café with a slow-drip bar. Easy for six.', 'A narrow alley café with a slow-drip bar and a cold brew that sells out by four. Easy for six, tight for twelve.', ARRAY['Small groups', 'Quiet catch-ups', 'Birthdays'], 8, 24, '/images/venues-hem-24.webp', '/images/venues-hem-24-back.webp', 'stand-in', 'assumed', 0),
  ('quan-cay-me', 'Quán Cây Me', 'District 1, HCMC', 'Street stall', 'Low stools under a tamarind tree, at street prices.', 'Low stools under a tamarind tree: iced coffee, sugarcane juice and lime soda at street prices, with room for a loud group.', ARRAY['Big groups', 'Tight budgets', 'Evenings'], 15, 40, '/images/venues-quan-cay-me.webp', '/images/venues-quan-cay-me-back.webp', 'stand-in', 'assumed', 1),
  ('san-thuong-chin', 'Sân Thượng Chín', 'Bình Thạnh, HCMC', 'Rooftop', 'A ninth-floor terrace over the river bend. Best at sunset.', 'A ninth-floor terrace with a view over the river bend. Ask for the long table at sunset; drinks take longer when it is full.', ARRAY['Sunset drinks', 'Celebrations', 'Groups up to ten'], 10, 60, '/images/venues-san-thuong-chin.webp', '/images/venues-san-thuong-chin-back.webp', 'stand-in', 'assumed', 2),
  ('tra-nha-may', 'Trà Nhà Mây', 'Phú Nhuận, HCMC', 'Tea house', 'A calm tea house with low tables. Sugar and ice set per cup.', 'A calm tea house with low tables and a menu built around jasmine, oolong and fruit teas. Sugar and ice are set per cup.', ARRAY['Conversation', 'Study groups', 'No loud music'], 8, 30, '/images/venues-tra-nha-may.webp', '/images/venues-tra-nha-may-back.webp', 'stand-in', 'assumed', 3),
  ('ban-dai', 'Bàn Dài', 'District 7, HCMC', 'Work café', 'One long table with sockets at every seat.', 'One twelve-metre table, sockets at every seat and a menu that survives a long afternoon. Good for a team catch-up.', ARRAY['Teams', 'Weekday afternoons', 'Laptops welcome'], 14, 36, '/images/venues-ban-dai.webp', '/images/venues-ban-dai-back.webp', 'stand-in', 'assumed', 4);
UPDATE venues SET updated_at = '2026-12-01T09:00:00+07:00', created_at = '2026-12-01T09:00:00+07:00' WHERE source = 'assumed';

INSERT INTO menu_items (id, venue_id, name, note, kind, price, size_up, source, position) VALUES
  ('h24-1', 'hem-24', 'Cà phê sữa đá', 'Dark roast, condensed milk, over ice', 'coffee', 35000, 10000, 'assumed', 0),
  ('h24-2', 'hem-24', 'Bạc xỉu', 'Mostly milk with a shot of coffee', 'coffee', 39000, 10000, 'assumed', 1),
  ('h24-3', 'hem-24', 'Cold brew cam', 'Cold brew with fresh orange', 'coffee', 55000, 10000, 'assumed', 2),
  ('h24-4', 'hem-24', 'Espresso tonic', 'Double espresso over tonic', 'coffee', 55000, 0, 'assumed', 3),
  ('h24-5', 'hem-24', 'Latte', 'One shot, hot or iced', 'coffee', 49000, 10000, 'assumed', 4),
  ('h24-6', 'hem-24', 'Trà đào cam sả', 'Peach tea, orange, lemongrass', 'tea', 52000, 10000, 'assumed', 5),
  ('qcm-1', 'quan-cay-me', 'Cà phê sữa đá', 'Phin coffee, condensed milk', 'coffee', 25000, 5000, 'assumed', 6),
  ('qcm-2', 'quan-cay-me', 'Cà phê đen đá', 'Black phin coffee over ice', 'coffee', 20000, 5000, 'assumed', 7),
  ('qcm-3', 'quan-cay-me', 'Trà tắc', 'Iced tea with kumquat', 'tea', 22000, 5000, 'assumed', 8),
  ('qcm-4', 'quan-cay-me', 'Nước mía', 'Pressed sugarcane juice', 'juice and smoothie', 20000, 5000, 'assumed', 9),
  ('qcm-5', 'quan-cay-me', 'Sâm bí đao', 'Winter melon and herbal drink', 'juice and smoothie', 18000, 5000, 'assumed', 10),
  ('qcm-6', 'quan-cay-me', 'Soda chanh', 'Lime soda, sweet or sour', 'soda', 25000, 5000, 'assumed', 11),
  ('stc-1', 'san-thuong-chin', 'Cà phê muối', 'Salted cream over iced coffee', 'coffee', 49000, 10000, 'assumed', 12),
  ('stc-2', 'san-thuong-chin', 'Matcha latte', 'Matcha with fresh or oat milk', 'tea', 59000, 10000, 'assumed', 13),
  ('stc-3', 'san-thuong-chin', 'Soda chanh dây', 'Passion fruit soda', 'soda', 55000, 10000, 'assumed', 14),
  ('stc-4', 'san-thuong-chin', 'Trà vải', 'Lychee black tea', 'tea', 55000, 10000, 'assumed', 15),
  ('stc-5', 'san-thuong-chin', 'Sinh tố bơ', 'Avocado smoothie with condensed milk', 'juice and smoothie', 59000, 10000, 'assumed', 16),
  ('stc-6', 'san-thuong-chin', 'Nước cam vắt', 'Fresh-pressed orange', 'juice and smoothie', 55000, 10000, 'assumed', 17),
  ('tnm-1', 'tra-nha-may', 'Trà sữa trân châu', 'Milk tea with tapioca pearls', 'milk tea', 45000, 10000, 'assumed', 18),
  ('tnm-2', 'tra-nha-may', 'Hồng trà sữa', 'Black tea with milk', 'milk tea', 42000, 10000, 'assumed', 19),
  ('tnm-3', 'tra-nha-may', 'Trà ô long nhài', 'Oolong scented with jasmine', 'tea', 40000, 8000, 'assumed', 20),
  ('tnm-4', 'tra-nha-may', 'Trà đào hồng', 'Peach black tea', 'tea', 48000, 10000, 'assumed', 21),
  ('tnm-5', 'tra-nha-may', 'Matcha sữa', 'Matcha with milk', 'milk tea', 52000, 10000, 'assumed', 22),
  ('tnm-6', 'tra-nha-may', 'Trà vải lài', 'Lychee jasmine tea', 'tea', 48000, 10000, 'assumed', 23),
  ('bd-1', 'ban-dai', 'Americano', 'Double shot, hot or iced', 'coffee', 39000, 10000, 'assumed', 24),
  ('bd-2', 'ban-dai', 'Cappuccino', 'Hot, with thick foam', 'coffee', 49000, 10000, 'assumed', 25),
  ('bd-3', 'ban-dai', 'Cà phê sữa đá', 'Phin coffee, condensed milk', 'coffee', 35000, 10000, 'assumed', 26),
  ('bd-4', 'ban-dai', 'Matcha latte', 'Matcha with cold milk', 'tea', 55000, 10000, 'assumed', 27),
  ('bd-5', 'ban-dai', 'Trà chanh', 'Iced black tea with lemon', 'tea', 39000, 8000, 'assumed', 28),
  ('bd-6', 'ban-dai', 'Nước ép cam', 'Orange juice, no added sugar', 'juice and smoothie', 49000, 10000, 'assumed', 29);
UPDATE menu_items SET updated_at = '2026-12-01T09:00:00+07:00', created_at = '2026-12-01T09:00:00+07:00' WHERE source = 'assumed';

INSERT INTO drinks (id, name, note, kind, price, image, picture_status, source, position) VALUES
  ('d-ca-phe-sua-da', 'Cà phê sữa đá', 'Iced coffee with condensed milk', 'coffee', 35000, '/images/drinks-ca-phe-sua-da.webp', 'stand-in', 'assumed', 0),
  ('d-tra-sua', 'Trà sữa trân châu', 'Milk tea with tapioca pearls', 'milk tea', 45000, '/images/drinks-tra-sua.webp', 'stand-in', 'assumed', 1),
  ('d-tra-dao', 'Trà đào cam sả', 'Peach tea, orange and lemongrass', 'tea', 52000, '/images/drinks-tra-dao.webp', 'stand-in', 'assumed', 2),
  ('d-matcha', 'Matcha latte', 'Matcha poured over cold milk', 'tea', 55000, '/images/drinks-matcha.webp', 'stand-in', 'assumed', 3),
  ('d-sinh-to-dau', 'Sinh tố dâu', 'Strawberry smoothie with cream', 'juice and smoothie', 45000, '/images/drinks-sinh-to-dau.webp', 'stand-in', 'assumed', 4),
  ('d-nuoc-cam', 'Nước cam vắt', 'Fresh-pressed orange juice', 'juice and smoothie', 49000, '/images/drinks-nuoc-cam.webp', 'stand-in', 'assumed', 5),
  ('d-tra-trai-cay', 'Trà trái cây', 'Iced fruit tea with fresh slices', 'tea', 48000, '/images/drinks-tra-chanh.webp', 'stand-in', 'assumed', 6),
  ('d-soda-chanh', 'Soda chanh', 'Lime soda with mint, sweet or sour', 'soda', 39000, '/images/drinks-soda-chanh.webp', 'stand-in', 'assumed', 7),
  ('d-cappuccino', 'Cappuccino', 'Espresso with thick milk foam', 'coffee', 49000, '/images/drinks-latte.webp', 'stand-in', 'assumed', 8);
UPDATE drinks SET updated_at = '2026-12-01T09:00:00+07:00', created_at = '2026-12-01T09:00:00+07:00' WHERE source = 'assumed';

-- The deferred foreign key on (id, final_slot) lets a meetup and its slots go in
-- together; account_id stays NULL: samples belong to no account.
INSERT INTO meetups (id, code, title, description, organizer, payer, status, final_slot, venue_id, bill_total, ship, discount, tip, split_mode, reminder_channel, source, position, updated_at) VALUES
  ('m-sat', 'sat-4k7x', 'Saturday catch-up', 'First weekend with everyone back in town. Pick a time and a place and we lock it on Thursday night.', 'Linh', 'Linh', 'polling', NULL, NULL, 0, 0, 0, 0, 'orders', 'email', 'assumed', 0, '2026-12-22T20:10:00+07:00'),
  ('m-fri', 'fri-9m2p', 'Team Friday drinks', 'End-of-year wrap with the product team. Order before 4 pm so the table is ready when we walk in.', 'Linh', 'Linh', 'scheduled', '2026-12-25T17:30:00+07:00', 'ban-dai', 0, 0, 0, 0, 'orders', 'zalo', 'assumed', 1, '2026-12-21T18:00:00+07:00'),
  ('m-reunion', 'reunion-2q8w', 'Old class reunion', 'Twelve years since graduation. One long table, a loud group and a very long bill.', 'Linh', 'Linh', 'orders-locked', '2026-12-20T18:00:00+07:00', 'quan-cay-me', 0, 0, 0, 0, 'orders', 'email', 'assumed', 2, '2026-12-20T21:30:00+07:00'),
  ('m-s1', 'birthday-5t6c', 'Hạnh''s birthday', 'Cake from outside, drinks from inside.', 'Linh', 'Linh', 'settled', '2026-11-28T16:00:00+07:00', 'hem-24', 412000, 0, 0, 0, 'equal', 'email', 'assumed', 3, '2026-11-29T10:00:00+07:00'),
  ('m-s2', 'retro-8d1n', 'Team retro', 'Retro with coffee instead of the meeting room.', 'Minh', 'Minh', 'settled', '2026-11-14T15:00:00+07:00', 'ban-dai', 245000, 0, 0, 0, 'orders', 'zalo', 'assumed', 4, '2026-11-15T09:00:00+07:00'),
  ('m-s3', 'sunset-3w9v', 'Rooftop sunset', 'Halloween eve on the ninth floor.', 'Quân', 'Quân', 'settled', '2026-10-31T17:30:00+07:00', 'san-thuong-chin', 355000, 0, 0, 0, 'equal', 'email', 'assumed', 5, '2026-11-01T09:00:00+07:00'),
  ('m-s4', 'study-2h5j', 'Study group', 'Two hours of quiet and one pot of oolong.', 'Linh', 'Linh', 'settled', '2026-10-17T14:00:00+07:00', 'tra-nha-may', 150000, 0, 0, 0, 'orders', 'email', 'assumed', 6, '2026-10-18T09:00:00+07:00'),
  ('m-s5', 'mixer-7r4s', 'Friday mixer', 'Whoever is free after work.', 'Trang', 'Trang', 'settled', '2026-10-02T18:30:00+07:00', 'quan-cay-me', 288000, 0, 0, 0, 'equal', 'zalo', 'assumed', 7, '2026-10-03T09:00:00+07:00'),
  ('m-s6', 'crawl-1b8m', 'Coffee crawl', 'Three cafés, one Saturday morning.', 'Linh', 'Linh', 'settled', '2026-09-19T09:30:00+07:00', 'hem-24', 175000, 0, 0, 0, 'orders', 'email', 'assumed', 8, '2026-09-20T09:00:00+07:00');
UPDATE meetups SET created_at = updated_at WHERE source = 'assumed';

INSERT INTO meetup_slots (meetup_id, starts_at, position) VALUES
  ('m-sat', '2026-12-26T10:00:00+07:00', 1), ('m-sat', '2026-12-26T15:00:00+07:00', 2), ('m-sat', '2026-12-27T09:30:00+07:00', 3), ('m-sat', '2026-12-27T16:00:00+07:00', 4),
  ('m-fri', '2026-12-24T17:30:00+07:00', 1), ('m-fri', '2026-12-25T17:30:00+07:00', 2), ('m-fri', '2026-12-26T10:00:00+07:00', 3),
  ('m-reunion', '2026-12-19T18:00:00+07:00', 1), ('m-reunion', '2026-12-20T18:00:00+07:00', 2),
  ('m-s1', '2026-11-28T16:00:00+07:00', 1),
  ('m-s2', '2026-11-14T15:00:00+07:00', 1),
  ('m-s3', '2026-10-31T17:30:00+07:00', 1),
  ('m-s4', '2026-10-17T14:00:00+07:00', 1),
  ('m-s5', '2026-10-02T18:30:00+07:00', 1),
  ('m-s6', '2026-09-19T09:30:00+07:00', 1);

INSERT INTO meetup_candidate_venues (meetup_id, venue_id, position) VALUES
  ('m-sat', 'hem-24', 1), ('m-sat', 'san-thuong-chin', 2), ('m-sat', 'tra-nha-may', 3),
  ('m-fri', 'ban-dai', 1), ('m-fri', 'hem-24', 2),
  ('m-reunion', 'quan-cay-me', 1),
  ('m-s1', 'hem-24', 1),
  ('m-s2', 'ban-dai', 1),
  ('m-s3', 'san-thuong-chin', 1),
  ('m-s4', 'tra-nha-may', 1),
  ('m-s5', 'quan-cay-me', 1),
  ('m-s6', 'hem-24', 1);

-- has_paid comes from the file's `paid` list. share_amount is the BILL-002 pt 5
-- share of the settled meetups' bills (non-payers rounded up to 1.000 ₫, the
-- payer takes the rest); a meetup with no bill keeps 0.
INSERT INTO meetup_people (meetup_id, name, position, has_paid, share_amount) VALUES
  ('m-sat', 'Linh', 1, false, 0), ('m-sat', 'Minh', 2, false, 0), ('m-sat', 'Hạnh', 3, false, 0), ('m-sat', 'Quân', 4, false, 0), ('m-sat', 'Trang', 5, false, 0), ('m-sat', 'Đức', 6, false, 0),
  ('m-fri', 'Linh', 1, false, 0), ('m-fri', 'Minh', 2, false, 0), ('m-fri', 'Hạnh', 3, false, 0), ('m-fri', 'Quân', 4, false, 0), ('m-fri', 'Trang', 5, false, 0), ('m-fri', 'Đức', 6, false, 0), ('m-fri', 'Vy', 7, false, 0),
  ('m-reunion', 'Linh', 1, false, 0), ('m-reunion', 'Minh', 2, false, 0), ('m-reunion', 'Hạnh', 3, false, 0), ('m-reunion', 'Quân', 4, false, 0), ('m-reunion', 'Đức', 5, false, 0),
  ('m-s1', 'Linh', 1, true, 67000), ('m-s1', 'Minh', 2, true, 69000), ('m-s1', 'Hạnh', 3, true, 69000), ('m-s1', 'Quân', 4, true, 69000), ('m-s1', 'Trang', 5, true, 69000), ('m-s1', 'Đức', 6, false, 69000),
  ('m-s2', 'Linh', 1, true, 116000), ('m-s2', 'Minh', 2, true, 129000), ('m-s2', 'Quân', 3, true, 0), ('m-s2', 'Trang', 4, true, 0), ('m-s2', 'Vy', 5, false, 0),
  ('m-s3', 'Linh', 1, true, 71000), ('m-s3', 'Hạnh', 2, true, 71000), ('m-s3', 'Quân', 3, true, 71000), ('m-s3', 'Trang', 4, true, 71000), ('m-s3', 'Đức', 5, true, 71000),
  ('m-s4', 'Linh', 1, true, 63000), ('m-s4', 'Hạnh', 2, true, 87000), ('m-s4', 'Trang', 3, true, 0),
  ('m-s5', 'Linh', 1, true, 48000), ('m-s5', 'Minh', 2, true, 48000), ('m-s5', 'Quân', 3, true, 48000), ('m-s5', 'Trang', 4, true, 48000), ('m-s5', 'Đức', 5, true, 48000), ('m-s5', 'Vy', 6, true, 48000),
  ('m-s6', 'Linh', 1, true, 82000), ('m-s6', 'Minh', 2, true, 93000), ('m-s6', 'Hạnh', 3, true, 0);

-- A response's or order's name is the meetup_people row of that meetup with that name.
INSERT INTO responses (id, meetup_id, person_id, area, budget, favourite, dietary, rsvp, source, position, updated_at)
SELECT v.id, v.meetup_id, p.id, v.area, v.budget, v.favourite, v.dietary, v.rsvp, 'assumed', v.position, v.updated_at::timestamptz
FROM (VALUES
  ('r-sat-1', 'm-sat', 'Linh', 'District 3', '40-60', 'Cà phê sữa đá', '', 'going', 0, '2026-12-22T20:10:00+07:00'),
  ('r-sat-2', 'm-sat', 'Minh', 'District 3', 'under-40', 'Bạc xỉu', '', 'pending', 1, '2026-12-22T21:00:00+07:00'),
  ('r-sat-3', 'm-sat', 'Hạnh', 'Bình Thạnh', '40-60', 'Matcha latte', 'Lactose intolerant', 'pending', 2, '2026-12-22T21:30:00+07:00'),
  ('r-sat-4', 'm-sat', 'Quân', 'District 3', '60-90', 'Cold brew', '', 'pending', 3, '2026-12-22T22:00:00+07:00'),
  ('r-sat-5', 'm-sat', 'Trang', 'Phú Nhuận', '40-60', 'Trà đào cam sả', 'No peanuts', 'pending', 4, '2026-12-22T22:30:00+07:00'),
  ('r-sat-6', 'm-sat', 'Đức', 'Anywhere', 'under-40', 'Nước mía', '', 'pending', 5, '2026-12-22T23:00:00+07:00'),
  ('r-fri-1', 'm-fri', 'Linh', 'District 7', '40-60', 'Cà phê sữa đá', '', 'going', 6, '2026-12-21T18:00:00+07:00'),
  ('r-fri-2', 'm-fri', 'Minh', 'District 7', 'under-40', 'Americano', '', 'going', 7, '2026-12-21T18:10:00+07:00'),
  ('r-fri-3', 'm-fri', 'Hạnh', 'District 7', '40-60', 'Matcha latte', 'Lactose intolerant', 'going', 8, '2026-12-21T18:20:00+07:00'),
  ('r-fri-4', 'm-fri', 'Quân', 'Anywhere', '40-60', 'Cappuccino', '', 'going', 9, '2026-12-21T18:30:00+07:00'),
  ('r-fri-5', 'm-fri', 'Trang', 'District 7', '40-60', 'Trà chanh', 'No peanuts', 'going', 10, '2026-12-21T18:40:00+07:00'),
  ('r-fri-6', 'm-fri', 'Đức', 'Anywhere', 'under-40', 'Nước ép cam', '', 'pending', 11, '2026-12-21T18:50:00+07:00'),
  ('r-fri-7', 'm-fri', 'Vy', 'District 1', '40-60', 'Americano', '', 'not-going', 12, '2026-12-21T19:00:00+07:00'),
  ('r-reu-1', 'm-reunion', 'Linh', 'District 1', 'under-40', 'Cà phê sữa đá', '', 'going', 13, '2026-12-15T18:00:00+07:00'),
  ('r-reu-2', 'm-reunion', 'Minh', 'District 1', 'under-40', 'Cà phê đen đá', '', 'going', 14, '2026-12-15T18:10:00+07:00'),
  ('r-reu-3', 'm-reunion', 'Hạnh', 'Anywhere', 'under-40', 'Nước mía', 'Lactose intolerant', 'going', 15, '2026-12-15T18:20:00+07:00'),
  ('r-reu-4', 'm-reunion', 'Quân', 'District 1', 'under-40', 'Trà tắc', '', 'going', 16, '2026-12-15T18:30:00+07:00'),
  ('r-reu-5', 'm-reunion', 'Đức', 'Anywhere', '40-60', 'Soda chanh', '', 'going', 17, '2026-12-15T18:40:00+07:00')
) AS v (id, meetup_id, name, area, budget, favourite, dietary, rsvp, position, updated_at)
JOIN meetup_people p ON p.meetup_id = v.meetup_id AND p.name_key = lower(btrim(v.name));
UPDATE responses SET created_at = updated_at WHERE source = 'assumed';

INSERT INTO response_free_slots (response_id, meetup_id, starts_at) VALUES
  ('r-sat-1', 'm-sat', '2026-12-26T15:00:00+07:00'), ('r-sat-1', 'm-sat', '2026-12-27T16:00:00+07:00'),
  ('r-sat-2', 'm-sat', '2026-12-26T10:00:00+07:00'), ('r-sat-2', 'm-sat', '2026-12-26T15:00:00+07:00'),
  ('r-sat-3', 'm-sat', '2026-12-26T15:00:00+07:00'), ('r-sat-3', 'm-sat', '2026-12-27T09:30:00+07:00'), ('r-sat-3', 'm-sat', '2026-12-27T16:00:00+07:00'),
  ('r-sat-4', 'm-sat', '2026-12-26T15:00:00+07:00'),
  ('r-sat-5', 'm-sat', '2026-12-26T10:00:00+07:00'), ('r-sat-5', 'm-sat', '2026-12-26T15:00:00+07:00'), ('r-sat-5', 'm-sat', '2026-12-27T16:00:00+07:00'),
  ('r-sat-6', 'm-sat', '2026-12-27T09:30:00+07:00'), ('r-sat-6', 'm-sat', '2026-12-27T16:00:00+07:00'),
  ('r-fri-1', 'm-fri', '2026-12-25T17:30:00+07:00'), ('r-fri-1', 'm-fri', '2026-12-26T10:00:00+07:00'),
  ('r-fri-2', 'm-fri', '2026-12-24T17:30:00+07:00'), ('r-fri-2', 'm-fri', '2026-12-25T17:30:00+07:00'),
  ('r-fri-3', 'm-fri', '2026-12-25T17:30:00+07:00'),
  ('r-fri-4', 'm-fri', '2026-12-25T17:30:00+07:00'), ('r-fri-4', 'm-fri', '2026-12-26T10:00:00+07:00'),
  ('r-fri-5', 'm-fri', '2026-12-25T17:30:00+07:00'),
  ('r-fri-6', 'm-fri', '2026-12-24T17:30:00+07:00'), ('r-fri-6', 'm-fri', '2026-12-25T17:30:00+07:00'),
  ('r-fri-7', 'm-fri', '2026-12-26T10:00:00+07:00'),
  ('r-reu-1', 'm-reunion', '2026-12-20T18:00:00+07:00'),
  ('r-reu-2', 'm-reunion', '2026-12-19T18:00:00+07:00'), ('r-reu-2', 'm-reunion', '2026-12-20T18:00:00+07:00'),
  ('r-reu-3', 'm-reunion', '2026-12-20T18:00:00+07:00'),
  ('r-reu-4', 'm-reunion', '2026-12-20T18:00:00+07:00'),
  ('r-reu-5', 'm-reunion', '2026-12-19T18:00:00+07:00'), ('r-reu-5', 'm-reunion', '2026-12-20T18:00:00+07:00');

INSERT INTO orders (id, meetup_id, person_id, menu_item_id, size, sugar, ice, note, qty, price, source, position, updated_at)
SELECT v.id, v.meetup_id, p.id, v.item, v.size, v.sugar, v.ice, v.note, v.qty, v.price, 'assumed', v.position, v.updated_at::timestamptz
FROM (VALUES
  ('o-f1', 'm-fri', 'Linh', 'bd-3', 'L', 50, 'less', '', 1, 45000, 0, '2026-12-22T09:00:00+07:00'),
  ('o-f2', 'm-fri', 'Minh', 'bd-1', 'M', 0, 'hot', '', 1, 39000, 1, '2026-12-22T09:05:00+07:00'),
  ('o-f3', 'm-fri', 'Hạnh', 'bd-4', 'M', 30, 'less', 'Oat milk please', 1, 55000, 2, '2026-12-22T09:10:00+07:00'),
  ('o-f4', 'm-fri', 'Quân', 'bd-2', 'M', 50, 'hot', '', 1, 49000, 3, '2026-12-22T09:15:00+07:00'),
  ('o-f5', 'm-fri', 'Trang', 'bd-5', 'L', 70, 'regular', '', 1, 47000, 4, '2026-12-22T09:20:00+07:00'),
  ('o-f6', 'm-fri', 'Đức', 'bd-6', 'M', 0, 'less', '', 1, 49000, 5, '2026-12-22T09:25:00+07:00'),
  ('o-r1', 'm-reunion', 'Linh', 'qcm-1', 'L', 50, 'regular', '', 1, 30000, 6, '2026-12-18T09:00:00+07:00'),
  ('o-r2', 'm-reunion', 'Minh', 'qcm-2', 'M', 0, 'regular', '', 1, 20000, 7, '2026-12-18T09:05:00+07:00'),
  ('o-r3', 'm-reunion', 'Hạnh', 'qcm-4', 'M', 100, 'less', '', 1, 20000, 8, '2026-12-18T09:10:00+07:00'),
  ('o-r4', 'm-reunion', 'Quân', 'qcm-3', 'M', 70, 'regular', 'Extra kumquat', 1, 22000, 9, '2026-12-18T09:15:00+07:00'),
  ('o-r5', 'm-reunion', 'Đức', 'qcm-6', 'L', 50, 'regular', '', 1, 30000, 10, '2026-12-18T09:20:00+07:00'),
  ('o-r6', 'm-reunion', 'Đức', 'qcm-1', 'M', 50, 'regular', '', 1, 25000, 11, '2026-12-18T09:25:00+07:00'),
  ('o-p1', 'm-s1', 'Linh', 'h24-1', 'L', 50, 'regular', '', 1, 45000, 12, '2026-11-28T15:00:00+07:00'),
  ('o-p2', 'm-s1', 'Minh', 'h24-2', 'M', 50, 'regular', '', 1, 39000, 13, '2026-11-28T15:00:00+07:00'),
  ('o-p3', 'm-s1', 'Hạnh', 'h24-6', 'M', 70, 'less', '', 1, 52000, 14, '2026-11-28T15:00:00+07:00'),
  ('o-p4', 'm-s2', 'Linh', 'bd-3', 'M', 50, 'regular', '', 1, 35000, 15, '2026-11-14T14:00:00+07:00'),
  ('o-p5', 'm-s2', 'Minh', 'bd-1', 'M', 0, 'hot', '', 1, 39000, 16, '2026-11-14T14:00:00+07:00'),
  ('o-p6', 'm-s3', 'Linh', 'stc-2', 'M', 30, 'less', '', 1, 59000, 17, '2026-10-31T16:30:00+07:00'),
  ('o-p7', 'm-s3', 'Quân', 'stc-6', 'M', 0, 'less', '', 1, 55000, 18, '2026-10-31T16:30:00+07:00'),
  ('o-p8', 'm-s4', 'Linh', 'tnm-3', 'M', 30, 'hot', '', 1, 40000, 19, '2026-10-17T13:00:00+07:00'),
  ('o-p9', 'm-s4', 'Hạnh', 'tnm-1', 'L', 50, 'regular', '', 1, 55000, 20, '2026-10-17T13:00:00+07:00'),
  ('o-p10', 'm-s5', 'Linh', 'qcm-1', 'M', 50, 'regular', '', 1, 25000, 21, '2026-10-02T17:30:00+07:00'),
  ('o-p11', 'm-s5', 'Trang', 'qcm-6', 'M', 50, 'regular', '', 1, 25000, 22, '2026-10-02T17:30:00+07:00'),
  ('o-p12', 'm-s6', 'Linh', 'h24-1', 'M', 50, 'regular', '', 1, 35000, 23, '2026-09-19T08:30:00+07:00'),
  ('o-p13', 'm-s6', 'Minh', 'h24-2', 'M', 50, 'regular', '', 1, 39000, 24, '2026-09-19T08:30:00+07:00')
) AS v (id, meetup_id, person, item, size, sugar, ice, note, qty, price, position, updated_at)
JOIN meetup_people p ON p.meetup_id = v.meetup_id AND p.name_key = lower(btrim(v.person));
UPDATE orders SET created_at = updated_at WHERE source = 'assumed';
