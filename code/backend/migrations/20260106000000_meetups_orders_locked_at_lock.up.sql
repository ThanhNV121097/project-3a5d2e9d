-- The moment the organizer's "Lock orders" fixed the orders; NULL means never
-- locked. Declared with IF NOT EXISTS because billing's migration adds the same
-- column: whichever runs first creates it and the other changes nothing.
ALTER TABLE meetups ADD COLUMN IF NOT EXISTS orders_locked_at timestamptz NULL;

UPDATE meetups SET orders_locked_at = updated_at
WHERE orders_locked_at IS NULL AND status IN ('orders-locked', 'settled');
