-- PRD F17: a professor is shown only with a way to reach them, and each user ranks only
-- the professors their own search found.

-- Email only from an official university page (AGENTS rule 7), with its source.
-- links: [{kind: website|linkedin, url, source_url}] from the researcher's ORCID record.
alter table public.professors
  add column email            text,
  add column email_source_url text,
  add column links            jsonb not null default '[]';

-- The professors a user's last search found; other users' searches no longer leak into their list.
create table public.professor_matches (
  user_id     uuid not null,
  openalex_id text not null references public.professors (openalex_id) on delete cascade,
  found_at    timestamptz not null default now(),
  primary key (user_id, openalex_id)
);

-- The list joins CSRankings by ORCID to spot incomplete OpenAlex profiles.
create index csrankings_faculty_orcid_idx on public.csrankings_faculty (orcid);

alter table public.professor_matches enable row level security;
create policy professor_matches_select_own on public.professor_matches
  for select to authenticated using (user_id = (select auth.uid()));

-- Emails are served only through the API, one user's matches at a time (no bulk export,
-- AGENTS rule 7). The web never read this table directly.
drop policy professors_select_authenticated on public.professors;
