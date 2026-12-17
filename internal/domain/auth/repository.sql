-- name: GetOrCreateUserWithGoogleID :one
INSERT INTO users(email, google_id)
  VALUES (@email, @google_id)
ON CONFLICT (google_id)
  DO UPDATE SET
    email = EXCLUDED.email
  RETURNING
    *;

-- name: CreateSession :one
INSERT INTO sessions(id, user_id, expires_at)
  VALUES (@id, @user_id, @expires_at)
RETURNING
  *;

-- name: GetSession :one
SELECT
  *
FROM
  sessions
WHERE
  id = @session_id;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE id = @session_id;

