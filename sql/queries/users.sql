-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, hashed_password)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: ResetDatabase :exec
DELETE FROM users;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UpdateCredentials :exec
UPDATE users SET
    updated_at = NOW(),
    email = $1,
    hashed_password = $2
WHERE id = $3;

-- name: UpdateChirpyRedByID :exec
UPDATE users SET
    is_chirpy_red = $1
WHERE id = $2;