-- +goose Up
CREATE TABLE processed_webhooks (
    event_id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    square_order_id TEXT,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_processed_webhooks_order_id 
    ON processed_webhooks(square_order_id) 
    WHERE square_order_id IS NOT NULL AND square_order_id <> '';

-- +goose Down
DROP TABLE IF EXISTS processed_webhooks;
