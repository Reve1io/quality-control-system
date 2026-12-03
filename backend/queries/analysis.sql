-- name: CreateAnalysisResult :one

INSERT INTO analysis_results (inspection_id, image_id, model_name, model_version, status, has_visible_defect, overall_score, annotated_object_key, error_message, completed_at)
VALUES ($1,$2,$3,$4,'COMPLETED',$5,$6,$7,$8,$9)
RETURNING id;

-- name: CreateDefectDetection :exec 

INSERT INTO defect_detections (analysis_result_id, category, score, area_ratio, x_min, y_min, x_max, y_max)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8);