-- +goose Up
ALTER TABLE event_tickets DROP CONSTRAINT IF EXISTS event_tickets_square_order_id_key;
CREATE INDEX IF NOT EXISTS idx_event_tickets_square_order_id ON event_tickets(square_order_id);

-- +goose Down
DROP INDEX IF EXISTS idx_event_tickets_square_order_id;
