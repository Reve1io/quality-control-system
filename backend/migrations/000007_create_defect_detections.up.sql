CREATE TABLE defect_detections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    analysis_result_id uuid NOT NULL,
    category text NOT NULL,
    score double precision NOT NULL,
    area_ratio double precision NOT NULL,
    x_min double precision NOT NULL,
    y_min double precision NOT NULL,
    x_max double precision NOT NULL,
    y_max double precision NOT NULL,

    CONSTRAINT fk_analysis_result 
        FOREIGN KEY (analysis_result_id) 
        REFERENCES analysis_results(id),

    CONSTRAINT chk_category CHECK (category IN ('scratch', 'dent')),
    CONSTRAINT chk_score_range CHECK (score >= 0 AND score <= 1),
    CONSTRAINT chk_area_ratio_range CHECK (area_ratio >= 0 AND area_ratio <= 1),
    CONSTRAINT chk_bbox_range CHECK (x_max > x_min AND y_max > y_min)
);