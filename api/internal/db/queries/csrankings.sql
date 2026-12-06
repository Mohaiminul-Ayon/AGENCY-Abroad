-- name: UpsertCSRankingsFaculty :exec
-- rows is a JSON array of faculty objects; areas are the keys of area_counts.
INSERT INTO csrankings_faculty (name, affiliation, country, homepage, scholar_id, orcid, areas, area_counts, last_year, seen_at)
SELECT r.name, r.affiliation, r.country, r.homepage, r.scholar_id, r.orcid,
  ARRAY(SELECT jsonb_object_keys(r.area_counts) ORDER BY 1), r.area_counts, r.last_year, now()
FROM jsonb_to_recordset(sqlc.arg(rows)::jsonb) AS r(
  name text, affiliation text, country text, homepage text, scholar_id text, orcid text, area_counts jsonb, last_year integer
)
ON CONFLICT (name) DO UPDATE SET
  affiliation = EXCLUDED.affiliation,
  country = EXCLUDED.country,
  homepage = EXCLUDED.homepage,
  scholar_id = EXCLUDED.scholar_id,
  orcid = EXCLUDED.orcid,
  areas = EXCLUDED.areas,
  area_counts = EXCLUDED.area_counts,
  last_year = EXCLUDED.last_year,
  seen_at = now();

-- name: DeleteStaleCSRankingsFaculty :execrows
-- In the upsert's transaction, now() is the transaction start: rows this sync didn't touch.
DELETE FROM csrankings_faculty WHERE seen_at < now();

-- name: CSRankingsCandidates :many
-- Faculty in the user's countries with recent papers in the user's areas, most output first.
SELECT f.name, f.affiliation, f.country, f.homepage, f.orcid::text AS orcid,
  (SELECT coalesce(sum((f.area_counts ->> a.code)::float8), 0)
   FROM unnest(sqlc.arg(areas)::text[]) AS a(code))::float8 AS area_score
FROM csrankings_faculty f
WHERE f.country = ANY(sqlc.arg(countries)::text[])
  AND f.areas && sqlc.arg(areas)::text[]
  AND f.orcid IS NOT NULL
  AND f.last_year >= sqlc.arg(since_year)::integer
ORDER BY area_score DESC, f.name
LIMIT sqlc.arg(lim);
