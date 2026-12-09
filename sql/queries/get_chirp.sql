-- name: GetChirps :one
SELECT *
FROM chirps
WHERE id = $1;
