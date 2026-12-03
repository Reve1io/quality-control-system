CREATE TABLE analysis_results (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    inspection_id uuid NOT NULL,
    image_id uuid NOT NULL,
    model_name text NOT NULL,
    model_version text NOT NULL,
    status text NOT NULL,
    has_visible_defect boolean NOT NULL,
    overall_score double precision,
    annotated_object_key text, 
    error_message text,
    created_at timestamptz DEFAULT now(),
    completed_at timestamptz,

    CONSTRAINT fk_inspection 
        FOREIGN KEY (inspection_id) 
        REFERENCES inspections(id),

    CONSTRAINT fk_image 
        FOREIGN KEY (image_id) 
        REFERENCES inspection_images(id),

    CONSTRAINT chk_overall_score_range CHECK (overall_score >= 0 AND overall_score <= 1)
);