-- name: CreateInspection :one

INSERT INTO inspections (product_type, product_number, workshop, operation, created_by)
    VALUES ($1,$2,$3,$4,$5) 
    RETURNING *;


-- name: GetInspectionByID :one

SELECT i.id, i.product_type, i.product_number, i.workshop, i.operation, i.status, i.created_by, i.created_at, i.updated_at
FROM inspections i
JOIN users u ON i.created_by = u.id 
WHERE i.id = $1;

-- name: ListInspections :many

SELECT i.id, i.product_type, i.product_number, i.workshop, i.operation, i.status, i.created_by, i.created_at, i.updated_at
FROM inspections i
ORDER BY i.created_at DESC, i.id ASC
LIMIT $1
OFFSET $2;

-- name: CreateInspectionImage :one

INSERT INTO inspection_images (inspection_id, object_key, mime_type)
    VALUES ($1,$2,$3)
    RETURNING *;

-- name: GetInspectionImageByID :one

SELECT i.id, i.inspection_id, i.object_key
FROM inspection_images i
WHERE i.inspection_id = $1 AND i.id = $2;