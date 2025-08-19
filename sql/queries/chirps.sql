-- name: CreateChirp :one
INSERT INTO chirps (id, created_at, updated_at, body, user_id)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;


-- name: DeleteChirps :exec
DELETE FROM chirps;

-- name: GetChirpsASC :many
SELECT * FROM CHIRPS ORDER BY CREATED_AT ASC;
-- name: GetChirpsDESC :many
SELECT * FROM CHIRPS ORDER BY CREATED_AT DESC;

-- name: GetChirp :one
SELECT * FROM CHIRPS where id = $1 ORDER BY CREATED_AT ASC;

-- name: DeleteChirp :exec
DELETE FROM chirps where id = $1 and user_id=$2;

-- name: GetChirpsAuthor :many
SELECT * FROM CHIRPS where user_id=$1 ORDER BY CREATED_AT ASC;
