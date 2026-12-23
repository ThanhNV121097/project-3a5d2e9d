-- Destroys every record in the six collections, including what visitors and
-- the owner added since the seed. Run by hand, with a backup.
ALTER TABLE meetups DROP CONSTRAINT fk_meetups_final_slot;
DROP TABLE response_free_slots;
DROP TABLE orders;
DROP TABLE responses;
DROP TABLE meetup_people;
DROP TABLE meetup_candidate_venues;
DROP TABLE meetup_slots;
DROP TABLE meetups;
DROP TABLE menu_items;
DROP TABLE drinks;
DROP TABLE venues;
