-- name: CreateEvent :exec

INSERT INTO outbox_events (id, image_id, event_type, body)
VALUES ($1,$2,$3,$4)
ON CONFLICT (image_id) WHERE event_type = 'inspection.photo_uploaded.v1' DO NOTHING;

-- name: ListPendingOutboxEvents :many

SELECT e.id, e.event_type, e.body
FROM outbox_events e
WHERE e.published_at IS NULL
ORDER BY e.created_at ASC, e.id ASC
LIMIT $1;

-- name: MarkOutboxEventPublished :exec

UPDATE outbox_events 
SET published_at = now()
WHERE id = $1 AND published_at IS NULL;

-- name: RegisterInboxEvent :execrows

INSERT INTO inbox_events (event_id, event_type)
VALUES ($1,$2)
ON CONFLICT (event_id) DO NOTHING;