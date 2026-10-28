-- name: GetUserByUsername :one

SELECT u.id, u.username, u.password_hash, r.code AS role, u.is_active 
FROM users u
JOIN roles r ON u.role_id = r.id 
WHERE u.username = $1;