-- +goose Up
CREATE SEQUENCE IF NOT EXISTS statuses_id_seq;
SELECT setval('statuses_id_seq', COALESCE((SELECT MAX(id) FROM statuses), 0) + 1, false);
ALTER TABLE statuses ALTER COLUMN id SET DEFAULT nextval('statuses_id_seq');

CREATE SEQUENCE IF NOT EXISTS banlist_id_seq;
SELECT setval('banlist_id_seq', COALESCE((SELECT MAX(id) FROM banlist), 0) + 1, false);
ALTER TABLE banlist ALTER COLUMN id SET DEFAULT nextval('banlist_id_seq');

-- +goose Down
ALTER TABLE banlist ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE IF EXISTS banlist_id_seq;

ALTER TABLE statuses ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE IF EXISTS statuses_id_seq;
