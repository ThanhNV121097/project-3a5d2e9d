-- When "Lock orders" was pressed; NULL = never. Shared with the lock story, which declares it the same way, so
-- whichever runs first creates it and the other is a no-op. Billing only reads it, to pick the state a settled
-- meetup returns to when a tick is removed.
ALTER TABLE meetups ADD COLUMN IF NOT EXISTS orders_locked_at timestamptz NULL;

UPDATE meetups SET orders_locked_at = updated_at
WHERE orders_locked_at IS NULL AND status IN ('orders-locked', 'settled');
