-- name: InsertActivity :one
INSERT INTO activity_log (user_id, actor, action, payload, undo_payload)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: LastUndoableActivity :one
SELECT * FROM activity_log
WHERE user_id = $1 AND undone_at IS NULL AND undo_payload IS NOT NULL
ORDER BY id DESC
LIMIT 1;

-- name: MarkActivityUndone :exec
UPDATE activity_log SET undone_at = now() WHERE id = $1 AND user_id = $2;
