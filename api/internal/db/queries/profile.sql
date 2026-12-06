-- name: GetProfile :one
SELECT * FROM profile WHERE user_id = $1;

-- name: UpsertProfile :one
INSERT INTO profile (
  user_id, language, countries, department, degree_mode, intake, nationality,
  cgpa, cgpa_scale, ielts, toefl, gre, interests, papers, paper_links, active_mode, areas, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, now()
)
ON CONFLICT (user_id) DO UPDATE SET
  language = EXCLUDED.language,
  countries = EXCLUDED.countries,
  department = EXCLUDED.department,
  degree_mode = EXCLUDED.degree_mode,
  intake = EXCLUDED.intake,
  nationality = EXCLUDED.nationality,
  cgpa = EXCLUDED.cgpa,
  cgpa_scale = EXCLUDED.cgpa_scale,
  ielts = EXCLUDED.ielts,
  toefl = EXCLUDED.toefl,
  gre = EXCLUDED.gre,
  interests = EXCLUDED.interests,
  papers = EXCLUDED.papers,
  paper_links = EXCLUDED.paper_links,
  active_mode = EXCLUDED.active_mode,
  areas = EXCLUDED.areas,
  updated_at = now()
RETURNING *;

-- name: SetActiveMode :one
UPDATE profile SET active_mode = $2, updated_at = now()
WHERE user_id = $1
RETURNING *;

-- name: DeleteProfile :exec
DELETE FROM profile WHERE user_id = $1;
