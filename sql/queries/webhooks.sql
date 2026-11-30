-- name: ClaimSquareWebhook :one
INSERT INTO processed_webhooks (event_id, event_type, square_order_id)
VALUES ($1, $2, NULLIF(sqlc.arg(square_order_id)::TEXT, ''))
ON CONFLICT DO NOTHING
RETURNING event_id;

-- name: DeleteProcessedWebhook :exec
DELETE FROM processed_webhooks WHERE event_id = $1;

-- name: WipeProcessedWebhooksTable :exec
DELETE FROM processed_webhooks;
