CREATE TABLE inspections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_type varchar NOT NULL,
    product_number varchar NOT NULL,
    workshop varchar NOT NULL,
    operation varchar NOT NULL,
    status varchar NOT NULL DEFAULT 'CREATED',
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT fk_creater 
        FOREIGN KEY (created_by) 
        REFERENCES users(id)
);