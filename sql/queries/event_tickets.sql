-- name: UpsertEventTicket :one
INSERT INTO event_tickets (
    event_id, contributor_id, ticket_tier, pre_purchased, 
    square_order_id, amount_paid_cents, notes
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (event_id, contributor_id) DO UPDATE SET
    updated_at = NOW(),
    ticket_tier = EXCLUDED.ticket_tier,
    pre_purchased = EXCLUDED.pre_purchased,
    square_order_id = COALESCE(EXCLUDED.square_order_id, event_tickets.square_order_id),
    amount_paid_cents = EXCLUDED.amount_paid_cents,
    notes = EXCLUDED.notes
RETURNING *;

-- name: CheckInContributor :one
UPDATE event_tickets
SET checked_in_at = NOW(), updated_at = NOW()
WHERE event_id = $1 AND contributor_id = $2
RETURNING *;

-- name: GetEventSummaryStats :one
SELECT 
    e.id,
    e.eventName,
    e.eventDate,
    COUNT(t.id) AS total_tickets,
    COUNT(t.id) FILTER (WHERE t.pre_purchased = TRUE) AS pre_purchased_count,
    COUNT(t.id) FILTER (WHERE t.checked_in_at IS NOT NULL) AS checked_in_count,
    COALESCE(SUM(t.amount_paid_cents), 0)::BIGINT AS total_revenue_cents
FROM events e
LEFT JOIN event_tickets t ON t.event_id = e.id
WHERE e.id = $1
GROUP BY e.id;

-- name: CreateSquareTicket :one
INSERT INTO event_tickets (
    event_id, contributor_id, ticket_tier, pre_purchased,
    square_order_id, amount_paid_cents, is_guest, buyer_email, notes
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;


-- name: ListEventRoster :many
SELECT 
    t.*,
    c.name AS contributor_name,
    c.scenename,
    c.fetname,
    c.email
FROM event_tickets t
JOIN contributors c ON c.id = t.contributor_id
WHERE t.event_id = $1
ORDER BY c.id ASC;

-- name: WipeEventTicketsTable :exec
DELETE FROM event_tickets;