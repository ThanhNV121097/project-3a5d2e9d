-- The six collections of src/data/schema.json and the child tables of their list
-- fields (docs/architecture/erd.md §4.3-4.12, erd/site-data-from-the-database.md §3).

CREATE TABLE venues (
    id             text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name           text NOT NULL,
    area           text NOT NULL DEFAULT '',
    kind           text NOT NULL DEFAULT '',
    tagline        text NOT NULL DEFAULT '',
    blurb          text NOT NULL DEFAULT '',
    good_for       text[] NOT NULL DEFAULT '{}',
    group_max      integer NOT NULL DEFAULT 0,
    seats          integer NOT NULL DEFAULT 0,
    image          text NOT NULL DEFAULT '',
    image_back     text NOT NULL DEFAULT '',
    picture_status text NOT NULL DEFAULT '',
    source         text NOT NULL DEFAULT 'app',
    position       integer NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_venues_name_len CHECK (char_length(name) BETWEEN 1 AND 28),
    CONSTRAINT ck_venues_area_len CHECK (char_length(area) <= 40),
    CONSTRAINT ck_venues_tagline_len CHECK (char_length(tagline) <= 80),
    CONSTRAINT ck_venues_blurb_len CHECK (char_length(blurb) <= 300),
    CONSTRAINT ck_venues_picture_status_len CHECK (char_length(picture_status) <= 20),
    CONSTRAINT ck_venues_source_len CHECK (char_length(source) <= 60),
    CONSTRAINT ck_venues_kind CHECK (kind IN ('', 'Specialty coffee', 'Street stall', 'Rooftop', 'Tea house', 'Work café')),
    CONSTRAINT ck_venues_counts_nonneg CHECK (group_max >= 0 AND seats >= 0)
);
CREATE INDEX idx_venues_updated_at_id ON venues (updated_at DESC, id);

CREATE TABLE menu_items (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    venue_id   text NOT NULL REFERENCES venues (id) ON DELETE RESTRICT,
    name       text NOT NULL,
    note       text NOT NULL DEFAULT '',
    kind       text NOT NULL DEFAULT '',
    price      bigint NOT NULL DEFAULT 0,
    size_up    bigint NOT NULL DEFAULT 0,
    source     text NOT NULL DEFAULT 'app',
    position   integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_menu_items_name_len CHECK (char_length(name) BETWEEN 1 AND 80),
    CONSTRAINT ck_menu_items_note_len CHECK (char_length(note) <= 120),
    CONSTRAINT ck_menu_items_source_len CHECK (char_length(source) <= 60),
    CONSTRAINT ck_menu_items_kind CHECK (kind IN ('', 'coffee', 'tea', 'milk tea', 'juice and smoothie', 'soda')),
    CONSTRAINT ck_menu_items_money_range CHECK (price BETWEEN 0 AND 999999999999 AND size_up BETWEEN 0 AND 999999999999)
);
CREATE INDEX idx_menu_items_venue_id_position ON menu_items (venue_id, position);
CREATE INDEX idx_menu_items_updated_at_id ON menu_items (updated_at DESC, id);

CREATE TABLE drinks (
    id             text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name           text NOT NULL,
    note           text NOT NULL DEFAULT '',
    kind           text NOT NULL DEFAULT '',
    price          bigint NOT NULL DEFAULT 0,
    image          text NOT NULL DEFAULT '',
    picture_status text NOT NULL DEFAULT '',
    source         text NOT NULL DEFAULT 'app',
    position       integer NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_drinks_name_len CHECK (char_length(name) BETWEEN 1 AND 24),
    CONSTRAINT ck_drinks_note_len CHECK (char_length(note) <= 120),
    CONSTRAINT ck_drinks_picture_status_len CHECK (char_length(picture_status) <= 20),
    CONSTRAINT ck_drinks_source_len CHECK (char_length(source) <= 60),
    CONSTRAINT ck_drinks_kind CHECK (kind IN ('', 'coffee', 'tea', 'milk tea', 'juice and smoothie', 'soda')),
    CONSTRAINT ck_drinks_price_range CHECK (price BETWEEN 0 AND 999999999999)
);
CREATE INDEX idx_drinks_updated_at_id ON drinks (updated_at DESC, id);

-- account_id is the organizer's account (DATA open question 4). It is created
-- here, without its foreign key, because the read rule of DATA-003 needs it
-- and the auth story's migration adds the constraint once accounts exist.
CREATE TABLE meetups (
    id               text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    code             text NOT NULL,
    account_id       uuid,
    title            text NOT NULL,
    description      text NOT NULL DEFAULT '',
    organizer        text NOT NULL DEFAULT '',
    payer            text NOT NULL DEFAULT '',
    status           text NOT NULL DEFAULT 'polling',
    final_slot       timestamptz,
    venue_id         text REFERENCES venues (id) ON DELETE RESTRICT,
    bill_total       bigint NOT NULL DEFAULT 0,
    ship             bigint NOT NULL DEFAULT 0,
    discount         bigint NOT NULL DEFAULT 0,
    tip              bigint NOT NULL DEFAULT 0,
    split_mode       text NOT NULL DEFAULT 'orders',
    reminder_channel text NOT NULL DEFAULT 'email',
    source           text NOT NULL DEFAULT 'app',
    position         integer NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_meetups_code UNIQUE (code),
    CONSTRAINT ck_meetups_code_format CHECK (code ~ '^[a-z0-9-]{1,20}$'),
    CONSTRAINT ck_meetups_title_len CHECK (char_length(title) BETWEEN 1 AND 80),
    CONSTRAINT ck_meetups_description_len CHECK (char_length(description) <= 300),
    CONSTRAINT ck_meetups_organizer_len CHECK (char_length(organizer) <= 60),
    CONSTRAINT ck_meetups_payer_len CHECK (char_length(payer) <= 60),
    CONSTRAINT ck_meetups_source_len CHECK (char_length(source) <= 60),
    CONSTRAINT ck_meetups_status CHECK (status IN ('polling', 'scheduled', 'orders-locked', 'settled')),
    CONSTRAINT ck_meetups_split_mode CHECK (split_mode IN ('orders', 'equal', 'custom')),
    CONSTRAINT ck_meetups_reminder_channel CHECK (reminder_channel IN ('email', 'zalo')),
    CONSTRAINT ck_meetups_locked_has_time_venue CHECK (status = 'polling' OR (final_slot IS NOT NULL AND venue_id IS NOT NULL)),
    CONSTRAINT ck_meetups_money_range CHECK (
        bill_total BETWEEN 0 AND 999999999999 AND ship BETWEEN 0 AND 999999999999 AND
        discount BETWEEN 0 AND 999999999999 AND tip BETWEEN 0 AND 999999999999)
);
CREATE INDEX idx_meetups_venue_id ON meetups (venue_id);
CREATE INDEX idx_meetups_updated_at_id ON meetups (updated_at DESC, id);
CREATE INDEX idx_meetups_position_id ON meetups (position, id);

-- The position uniques are DEFERRABLE so an admin edit can reorder a meetup's
-- slots or people inside one transaction.
CREATE TABLE meetup_slots (
    meetup_id text NOT NULL REFERENCES meetups (id) ON DELETE CASCADE,
    starts_at timestamptz NOT NULL,
    position  smallint NOT NULL,
    PRIMARY KEY (meetup_id, starts_at),
    CONSTRAINT uq_meetup_slots_meetup_id_position UNIQUE (meetup_id, position) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT ck_meetup_slots_position_range CHECK (position BETWEEN 1 AND 10)
);

-- The locked time must be one of the proposed times. Deferred so a meetup and
-- its slots go in in one transaction; NO ACTION so deleting the meetup, which
-- cascades to its slots, does not trip it.
ALTER TABLE meetups ADD CONSTRAINT fk_meetups_final_slot
    FOREIGN KEY (id, final_slot) REFERENCES meetup_slots (meetup_id, starts_at)
    DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE meetup_candidate_venues (
    meetup_id text NOT NULL REFERENCES meetups (id) ON DELETE CASCADE,
    venue_id  text NOT NULL REFERENCES venues (id) ON DELETE RESTRICT,
    position  smallint NOT NULL,
    PRIMARY KEY (meetup_id, venue_id),
    CONSTRAINT uq_meetup_candidate_venues_meetup_id_position UNIQUE (meetup_id, position) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT ck_meetup_candidate_venues_position_range CHECK (position BETWEEN 1 AND 3)
);
CREATE INDEX idx_meetup_candidate_venues_venue_id ON meetup_candidate_venues (venue_id);

CREATE TABLE meetup_people (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    meetup_id       text NOT NULL REFERENCES meetups (id) ON DELETE CASCADE,
    name            text NOT NULL,
    name_key        text GENERATED ALWAYS AS (lower(btrim(name))) STORED,
    position        smallint NOT NULL,
    edit_token_hash bytea,
    has_paid        boolean NOT NULL DEFAULT false,
    custom_share    bigint NOT NULL DEFAULT 0,
    share_amount    bigint NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_meetup_people_meetup_id_name_key UNIQUE (meetup_id, name_key),
    CONSTRAINT uq_meetup_people_id_meetup_id UNIQUE (id, meetup_id),
    CONSTRAINT uq_meetup_people_meetup_id_position UNIQUE (meetup_id, position) DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT ck_meetup_people_edit_token_hash_len CHECK (edit_token_hash IS NULL OR octet_length(edit_token_hash) = 32),
    CONSTRAINT ck_meetup_people_money_range CHECK (custom_share BETWEEN 0 AND 999999999999 AND share_amount BETWEEN 0 AND 999999999999),
    CONSTRAINT ck_meetup_people_name_len CHECK (char_length(name) BETWEEN 1 AND 60)
);
CREATE INDEX idx_meetup_people_name_key ON meetup_people (name_key);

CREATE TABLE responses (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    meetup_id  text NOT NULL REFERENCES meetups (id) ON DELETE CASCADE,
    person_id  uuid NOT NULL,
    area       text NOT NULL DEFAULT '',
    budget     text NOT NULL DEFAULT '',
    favourite  text NOT NULL DEFAULT '',
    dietary    text NOT NULL DEFAULT '',
    rsvp       text NOT NULL DEFAULT 'pending',
    source     text NOT NULL DEFAULT 'app',
    position   integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_responses_person FOREIGN KEY (person_id, meetup_id)
        REFERENCES meetup_people (id, meetup_id) ON DELETE CASCADE,
    CONSTRAINT uq_responses_person_id UNIQUE (person_id),
    CONSTRAINT uq_responses_id_meetup_id UNIQUE (id, meetup_id),
    CONSTRAINT ck_responses_area_len CHECK (char_length(area) <= 60),
    CONSTRAINT ck_responses_favourite_len CHECK (char_length(favourite) <= 80),
    CONSTRAINT ck_responses_dietary_len CHECK (char_length(dietary) <= 120),
    CONSTRAINT ck_responses_source_len CHECK (char_length(source) <= 60),
    CONSTRAINT ck_responses_budget CHECK (budget IN ('', 'under-40', '40-60', '60-90', 'over-90')),
    CONSTRAINT ck_responses_rsvp CHECK (rsvp IN ('going', 'not-going', 'pending'))
);
CREATE INDEX idx_responses_meetup_id ON responses (meetup_id);
CREATE INDEX idx_responses_updated_at_id ON responses (updated_at DESC, id);
CREATE INDEX idx_responses_position_id ON responses (position, id);

CREATE TABLE response_free_slots (
    response_id text NOT NULL,
    starts_at   timestamptz NOT NULL,
    meetup_id   text NOT NULL,
    PRIMARY KEY (response_id, starts_at),
    CONSTRAINT fk_response_free_slots_response FOREIGN KEY (response_id, meetup_id)
        REFERENCES responses (id, meetup_id) ON DELETE CASCADE,
    CONSTRAINT fk_response_free_slots_slot FOREIGN KEY (meetup_id, starts_at)
        REFERENCES meetup_slots (meetup_id, starts_at) ON DELETE CASCADE
);
CREATE INDEX idx_response_free_slots_meetup_id_starts_at ON response_free_slots (meetup_id, starts_at);

CREATE TABLE orders (
    id           text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    meetup_id    text NOT NULL REFERENCES meetups (id) ON DELETE CASCADE,
    person_id    uuid NOT NULL,
    menu_item_id text NOT NULL REFERENCES menu_items (id) ON DELETE RESTRICT,
    size         text NOT NULL DEFAULT 'M',
    sugar        smallint NOT NULL DEFAULT 50,
    ice          text NOT NULL DEFAULT 'regular',
    note         text NOT NULL DEFAULT '',
    qty          smallint NOT NULL DEFAULT 1,
    price        bigint NOT NULL,
    source       text NOT NULL DEFAULT 'app',
    position     integer NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_orders_person FOREIGN KEY (person_id, meetup_id)
        REFERENCES meetup_people (id, meetup_id) ON DELETE CASCADE,
    CONSTRAINT ck_orders_size CHECK (size IN ('M', 'L')),
    CONSTRAINT ck_orders_sugar CHECK (sugar IN (0, 30, 50, 70, 100)),
    CONSTRAINT ck_orders_ice CHECK (ice IN ('none', 'less', 'regular', 'hot')),
    CONSTRAINT ck_orders_note_len CHECK (char_length(note) <= 50),
    CONSTRAINT ck_orders_source_len CHECK (char_length(source) <= 60),
    CONSTRAINT ck_orders_qty_range CHECK (qty BETWEEN 1 AND 20),
    CONSTRAINT ck_orders_price_range CHECK (price BETWEEN 0 AND 999999999999)
);
CREATE INDEX idx_orders_meetup_id ON orders (meetup_id);
CREATE INDEX idx_orders_person_id ON orders (person_id);
CREATE INDEX idx_orders_menu_item_id ON orders (menu_item_id);
CREATE INDEX idx_orders_updated_at_id ON orders (updated_at DESC, id);
CREATE INDEX idx_orders_position_id ON orders (position, id);
