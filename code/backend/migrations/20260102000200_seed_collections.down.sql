-- Removes every row still carrying source 'assumed', from the leaf tables up
-- (a sample meetup's slots, people, responses and ticks go with it by cascade).
-- A sample row the owner edited and re-sourced is kept; one he did not is gone.
DELETE FROM orders WHERE source = 'assumed';
DELETE FROM responses WHERE source = 'assumed';
DELETE FROM meetups WHERE source = 'assumed';
DELETE FROM menu_items WHERE source = 'assumed';
DELETE FROM drinks WHERE source = 'assumed';
DELETE FROM venues WHERE source = 'assumed';
