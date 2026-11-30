-- +goose Up
-- Make contributors.id auto-assign sequentially
CREATE SEQUENCE IF NOT EXISTS contributors_id_seq;
SELECT setval('contributors_id_seq', COALESCE((SELECT MAX(id) FROM contributors), 0) + 1, false);
ALTER TABLE contributors ALTER COLUMN id SET DEFAULT nextval('contributors_id_seq');

ALTER TABLE contributors
    DROP COLUMN IF EXISTS ndaSigned,
    ADD COLUMN nda_signed_year INT NOT NULL DEFAULT 0,
    ADD COLUMN dues_paid_year INT NOT NULL DEFAULT 0,
    ADD COLUMN fetlife_url TEXT;

ALTER TABLE banlist
    ADD COLUMN email TEXT,
    ADD COLUMN fetname TEXT;

-- Drop old array columns from events (keeping educators/vendors or migrating as needed)
ALTER TABLE events
    DROP COLUMN IF EXISTS attendanceDemo,
    DROP COLUMN IF EXISTS attendancePlay,
    DROP COLUMN IF EXISTS attendanceFull,
    DROP COLUMN IF EXISTS volunteer;

CREATE TABLE event_tickets (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    event_id INT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    contributor_id INT NOT NULL REFERENCES contributors(id) ON DELETE CASCADE,
    ticket_tier TEXT NOT NULL, -- 'demo', 'play', 'full', 'volunteer'
    pre_purchased BOOLEAN NOT NULL DEFAULT FALSE,
    square_order_id TEXT UNIQUE,
    amount_paid_cents INT NOT NULL DEFAULT 0,
    checked_in_at TIMESTAMP,
    notes TEXT,
    UNIQUE(event_id, contributor_id)
);

-- +goose Down
DROP TABLE IF EXISTS event_tickets;
ALTER TABLE events
    ADD COLUMN attendanceDemo INT[],
    ADD COLUMN attendancePlay INT[],
    ADD COLUMN attendanceFull INT[],
    ADD COLUMN volunteer INT[];
ALTER TABLE banlist DROP COLUMN IF EXISTS email, DROP COLUMN IF EXISTS fetname;
ALTER TABLE contributors
    DROP COLUMN IF EXISTS nda_signed_year,
    DROP COLUMN IF EXISTS dues_paid_year,
    DROP COLUMN IF EXISTS fetlife_url,
    ADD COLUMN ndaSigned TIMESTAMP;
ALTER TABLE contributors ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE IF EXISTS contributors_id_seq;