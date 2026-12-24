-- A guest's edit token is looked up on every guest read and write; the partial
-- unique index makes that one probe and states that a token names one person.
CREATE UNIQUE INDEX IF NOT EXISTS uq_meetup_people_edit_token_hash
    ON meetup_people (edit_token_hash) WHERE edit_token_hash IS NOT NULL;
