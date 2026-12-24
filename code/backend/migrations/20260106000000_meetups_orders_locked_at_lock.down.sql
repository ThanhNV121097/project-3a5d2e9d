-- Deliberately not a DROP COLUMN: billing's migration declares the same column
-- and its code reads it. Dropping it here would break billing when only this
-- story is rolled back; billing's own down file drops it.
SELECT 1;
