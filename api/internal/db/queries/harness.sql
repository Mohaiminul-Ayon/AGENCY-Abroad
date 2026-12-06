-- name: InsertAgentTask :one
INSERT INTO agent_tasks (run_id, agent, mode, input) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: FinishAgentTask :exec
UPDATE agent_tasks SET status = $2, steps = $3, error = $4, finished_at = now() WHERE id = $1;

-- name: InsertFact :one
INSERT INTO facts (entity_type, entity_id, field, value, quote, source_url, found_by_task)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id;

-- name: VerifyFact :exec
UPDATE facts SET status = $2, reject_reason = $3, verified_by_task = $4, verified_at = now() WHERE id = $1;

-- name: GetActivePrompt :one
SELECT version, prompt FROM prompt_versions WHERE task = $1 AND active;

-- name: GetScholarshipHash :one
SELECT source_hash FROM scholarships WHERE id = $1;

-- name: TouchScholarship :exec
UPDATE scholarships SET last_verified = now() WHERE id = $1;

-- name: UpsertScholarship :exec
INSERT INTO scholarships (id, name, country, levels, status, opens_on, deadline, bangladesh_eligible,
  coverage, source_url, source_hash, last_verified, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now(), now())
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name, country = EXCLUDED.country, levels = EXCLUDED.levels, status = EXCLUDED.status,
  opens_on = EXCLUDED.opens_on, deadline = EXCLUDED.deadline, bangladesh_eligible = EXCLUDED.bangladesh_eligible,
  coverage = EXCLUDED.coverage, source_url = EXCLUDED.source_url, source_hash = EXCLUDED.source_hash,
  last_verified = now(), updated_at = now();
