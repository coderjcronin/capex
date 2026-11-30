-- +goose Up
CREATE SEQUENCE IF NOT EXISTS events_id_seq;
SELECT setval('events_id_seq', COALESCE((SELECT MAX(id) FROM events), 0) + 1, false);
ALTER TABLE events ALTER COLUMN id SET DEFAULT nextval('events_id_seq');

-- +goose Down
ALTER TABLE events ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE IF EXISTS events_id_seq;
