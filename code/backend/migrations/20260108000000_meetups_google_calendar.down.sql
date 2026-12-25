-- Dropping the columns forgets which meetups already have a Google event (the events stay in the
-- organizers' calendars); the pending rows are ten minutes old and disposable.
DROP TABLE IF EXISTS google_calendar_requests;

ALTER TABLE meetups
    DROP CONSTRAINT IF EXISTS ck_meetups_google_event_len,
    DROP CONSTRAINT IF EXISTS ck_meetups_google_event,
    DROP COLUMN IF EXISTS google_invited,
    DROP COLUMN IF EXISTS google_event_url,
    DROP COLUMN IF EXISTS google_event_id;
