-- name: StartRun :one
INSERT INTO runs (kind) VALUES ($1) RETURNING id;

-- name: FinishRun :exec
UPDATE runs SET finished_at = now(), status = $2, stats = $3, error = $4 WHERE id = $1;

-- name: InsertLLMCall :exec
INSERT INTO llm_calls (provider, model, task, tokens_in, tokens_out, latency_ms, cache_hit, fallback, valid, error)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
