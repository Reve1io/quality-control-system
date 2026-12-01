CREATE TABLE outbox_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    image_id uuid NOT NULL,
    event_type varchar NOT NULL,
    body jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);


CREATE UNIQUE INDEX idx_outbox_events_unique_image_id 
ON outbox_events (image_id) 
WHERE event_type = 'inspection.photo_uploaded.v1';