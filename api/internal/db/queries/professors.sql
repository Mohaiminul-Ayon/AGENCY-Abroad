-- name: ProfessorHashes :many
SELECT openalex_id, content_hash, last_verified, contacts_checked_at,
  latest_papers = '[]'::jsonb AS no_papers
FROM professors
WHERE openalex_id = ANY(sqlc.arg(ids)::text[]);

-- name: UpsertProfessor :exec
INSERT INTO professors (
  openalex_id, orcid, name, institution, institution_id, country, works_count, cited_by_count,
  h_index, last_active_year, topics, latest_papers, embedding, content_hash, source_url, homepage, csrankings, last_verified
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, now()
)
ON CONFLICT (openalex_id) DO UPDATE SET
  orcid = EXCLUDED.orcid,
  name = EXCLUDED.name,
  institution = EXCLUDED.institution,
  institution_id = EXCLUDED.institution_id,
  country = EXCLUDED.country,
  works_count = EXCLUDED.works_count,
  cited_by_count = EXCLUDED.cited_by_count,
  h_index = EXCLUDED.h_index,
  last_active_year = EXCLUDED.last_active_year,
  topics = EXCLUDED.topics,
  latest_papers = EXCLUDED.latest_papers,
  embedding = EXCLUDED.embedding,
  content_hash = EXCLUDED.content_hash,
  source_url = EXCLUDED.source_url,
  -- the topic search knows no homepage: keep what CSRankings gave
  homepage = COALESCE(EXCLUDED.homepage, professors.homepage),
  csrankings = professors.csrankings OR EXCLUDED.csrankings,
  last_verified = now();

-- name: TouchProfessors :exec
UPDATE professors SET last_verified = now() WHERE openalex_id = ANY(sqlc.arg(ids)::text[]);

-- name: ProfessorExists :one
SELECT EXISTS (SELECT 1 FROM professors WHERE openalex_id = $1);

-- name: ListProfessorMatches :many
-- Cosine similarity in SQL (PRD §9) over the professors the user's own search found, with at
-- least one contact route. Downvoted researchers sink to the bottom. top_venue_papers is
-- CSRankings' 5-year adjusted top-venue count (each paper 1/authors; 0 if not listed), to spot
-- incomplete OpenAlex profiles.
SELECT p.openalex_id, p.orcid, p.name, p.institution, p.country, p.works_count, p.cited_by_count,
  p.h_index, p.last_active_year, p.topics, p.latest_papers, p.source_url, p.homepage, p.csrankings, p.last_verified,
  p.email, p.email_source_url, p.links,
  (1 - (p.embedding <=> pe.embedding))::float8 AS score,
  f.kind AS my_vote,
  COALESCE((SELECT max(t.n) FROM public.csrankings_faculty cf,
    LATERAL (SELECT sum(e.value::float8) AS n FROM jsonb_each_text(cf.area_counts) e) t
    WHERE cf.orcid = p.orcid), 0)::float8 AS top_venue_papers
FROM professor_matches m
JOIN professors p ON p.openalex_id = m.openalex_id
JOIN profile_embeddings pe ON pe.user_id = m.user_id
LEFT JOIN feedback f ON f.user_id = m.user_id AND f.target_type = 'match'
  AND f.target_id = p.openalex_id AND f.kind IN ('up', 'down')
WHERE m.user_id = sqlc.arg(user_id) AND p.embedding IS NOT NULL AND p.country = ANY(sqlc.arg(countries)::text[])
  AND (p.email IS NOT NULL OR p.homepage IS NOT NULL OR p.links <> '[]'::jsonb)
ORDER BY (f.kind IS NOT DISTINCT FROM 'down'), p.embedding <=> pe.embedding
LIMIT sqlc.arg(lim);

-- name: SetProfessorContacts :exec
UPDATE professors SET email = $2, email_source_url = $3, links = $4, contacts_checked_at = now()
WHERE openalex_id = $1;

-- name: DeleteProfessorMatches :exec
DELETE FROM professor_matches WHERE user_id = $1;

-- name: InsertProfessorMatches :exec
INSERT INTO professor_matches (user_id, openalex_id)
SELECT sqlc.arg(user_id), unnest(sqlc.arg(ids)::text[])
ON CONFLICT DO NOTHING;

-- name: GetProfileEmbeddingHash :one
SELECT input_hash FROM profile_embeddings WHERE user_id = $1;

-- name: UpsertProfileEmbedding :exec
INSERT INTO profile_embeddings (user_id, embedding, input_hash, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (user_id) DO UPDATE SET embedding = EXCLUDED.embedding, input_hash = EXCLUDED.input_hash, updated_at = now();

-- name: DeleteUserPapers :exec
DELETE FROM user_papers WHERE user_id = $1;

-- name: InsertUserPaper :exec
INSERT INTO user_papers (user_id, openalex_id, doi, title, year, abstract, source_url)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, openalex_id) DO NOTHING;

-- name: ListUserPapers :many
SELECT * FROM user_papers WHERE user_id = $1 ORDER BY year DESC NULLS LAST, title;

-- name: GetVote :one
SELECT kind FROM feedback
WHERE user_id = $1 AND target_type = $2 AND target_id = $3 AND kind IN ('up', 'down');

-- name: DeleteVote :exec
DELETE FROM feedback WHERE user_id = $1 AND target_type = $2 AND target_id = $3 AND kind IN ('up', 'down');

-- name: InsertFeedback :exec
INSERT INTO feedback (user_id, target_type, target_id, kind, note) VALUES ($1, $2, $3, $4, $5);
