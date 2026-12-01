CREATE TABLE inspection_images (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    inspection_id uuid NOT NULL,
    object_key text NOT NULL UNIQUE,
    mime_type varchar NOT NULL,
    width integer,
    height integer,
    size_bytes bigint,
    checksum text,
    created_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT fk_inspection 
        FOREIGN KEY (inspection_id) 
        REFERENCES inspections(id)
);