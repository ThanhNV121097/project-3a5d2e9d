-- The Google Calendar event of a meetup (one per meetup) and the ten-minute pending step between
-- "Create event and invite" and Google's return. No Google token is stored anywhere.
ALTER TABLE meetups
    ADD COLUMN google_event_id  text NULL,
    ADD COLUMN google_event_url text NULL,
    ADD COLUMN google_invited   smallint NOT NULL DEFAULT 0;

ALTER TABLE meetups
    ADD CONSTRAINT ck_meetups_google_event CHECK (
        (google_event_id IS NULL AND google_event_url IS NULL AND google_invited = 0) OR
        (google_event_id IS NOT NULL AND google_event_url IS NOT NULL AND google_invited BETWEEN 0 AND 20)),
    ADD CONSTRAINT ck_meetups_google_event_len CHECK (
        char_length(google_event_id) <= 1024 AND char_length(google_event_url) <= 2048);

CREATE TABLE google_calendar_requests (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    state_hash   bytea NOT NULL,
    meetup_id    text NOT NULL REFERENCES meetups (id) ON DELETE CASCADE,
    account_id   uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    guest_emails text[] NOT NULL DEFAULT '{}',
    expires_at   timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_google_calendar_requests_state_hash UNIQUE (state_hash),
    CONSTRAINT uq_google_calendar_requests_meetup_id UNIQUE (meetup_id),
    CONSTRAINT ck_google_calendar_requests_state_hash_len CHECK (octet_length(state_hash) = 32),
    CONSTRAINT ck_google_calendar_requests_emails_max CHECK (cardinality(guest_emails) <= 20)
);
CREATE INDEX idx_google_calendar_requests_account_id ON google_calendar_requests (account_id);
CREATE INDEX idx_google_calendar_requests_expires_at ON google_calendar_requests (expires_at);
