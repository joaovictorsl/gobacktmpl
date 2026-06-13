-- name: CreateUser :one
INSERT INTO users (email) VALUES ($1) RETURNING id;

-- name: CreateLinkedAccount :exec
INSERT INTO linked_accounts (user_id, provider, provider_user_id) VALUES ($1, $2, $3);

-- name: GetUserByProvider :one
SELECT u.* FROM users u JOIN linked_accounts la ON la.user_id = u.id WHERE la.provider = $1 AND la.provider_user_id = $2 AND u.deleted_at IS NULL;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 AND deleted_at IS NULL;
