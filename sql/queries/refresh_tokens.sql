-- name: DeleteRefreshToken :exec
DELETE FROM refresh_tokens
WHERE value=$1;

-- name: GetRefreshTokenByValue :one
SELECT *
FROM refresh_tokens
WHERE value=$1;

-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (user_id, value, expires_at)
VALUES ($1, $2, $3);

-- name: UpdateRefreshToken :exec
UPDATE refresh_tokens
SET value = sqlc.arg('newValue'), expires_at = sqlc.arg('expiresAt')
WHERE value = sqlc.arg('oldValue');
