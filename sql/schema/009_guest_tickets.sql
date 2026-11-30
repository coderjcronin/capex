-- +goose Up
ALTER TABLE event_tickets
    DROP CONSTRAINT IF EXISTS event_tickets_event_id_contributor_id_key,
    ALTER COLUMN contributor_id DROP NOT NULL,
    ADD COLUMN is_guest BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN buyer_email TEXT;

-- +goose Down
ALTER TABLE event_tickets
    DROP COLUMN IF EXISTS is_guest,
    DROP COLUMN IF EXISTS buyer_email,
    ALTER COLUMN contributor_id SET NOT NULL,
    ADD CONSTRAINT event_tickets_event_id_contributor_id_key UNIQUE(event_id, contributor_id);
