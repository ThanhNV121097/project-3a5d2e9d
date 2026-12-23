-- Organizer and admin accounts, and the server-side sessions both sign in with.
-- The password is only ever stored as a bcrypt hash; a session is only ever
-- stored as the sha256 of the value in its cookie.
CREATE TABLE accounts (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email               text        NOT NULL,
    name                text        NOT NULL,
    password_hash       text        NOT NULL,
    role                text        NOT NULL DEFAULT 'organizer',
    bank_code           text        NOT NULL DEFAULT '',
    bank_account_number text        NOT NULL DEFAULT '',
    bank_account_holder text        NOT NULL DEFAULT '',
    reminder_channel    text        NOT NULL DEFAULT 'email',
    remind_day_before   boolean     NOT NULL DEFAULT true,
    remind_hour_before  boolean     NOT NULL DEFAULT true,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_accounts_email UNIQUE (email),
    CONSTRAINT uq_accounts_id_role UNIQUE (id, role),
    CONSTRAINT ck_accounts_email_normal CHECK (email = lower(btrim(email)) AND char_length(email) BETWEEN 3 AND 120),
    CONSTRAINT ck_accounts_name_len CHECK (char_length(btrim(name)) BETWEEN 1 AND 60),
    CONSTRAINT ck_accounts_role CHECK (role IN ('organizer', 'admin')),
    CONSTRAINT ck_accounts_bank_code_len CHECK (char_length(bank_code) <= 20),
    CONSTRAINT ck_accounts_bank_number CHECK (bank_account_number ~ '^[0-9]{0,20}$'),
    CONSTRAINT ck_accounts_holder_len CHECK (char_length(bank_account_holder) <= 60),
    CONSTRAINT ck_accounts_reminder_channel CHECK (reminder_channel IN ('email', 'zalo')),
    CONSTRAINT ck_accounts_bank_pair CHECK ((bank_code = '') = (bank_account_number = ''))
);

CREATE TABLE sessions (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id   uuid        NOT NULL,
    kind         text        NOT NULL,
    token_hash   bytea       NOT NULL,
    last_used_at timestamptz NOT NULL DEFAULT now(),
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_sessions_token_hash UNIQUE (token_hash),
    CONSTRAINT ck_sessions_kind CHECK (kind IN ('organizer', 'admin')),
    CONSTRAINT ck_sessions_token_hash_len CHECK (octet_length(token_hash) = 32),
    CONSTRAINT fk_sessions_account_role FOREIGN KEY (account_id, kind) REFERENCES accounts (id, role) ON DELETE CASCADE
);

CREATE INDEX idx_sessions_account_id_kind ON sessions (account_id, kind);
CREATE INDEX idx_sessions_last_used_at ON sessions (last_used_at);
