-- M2: professor matcher (PRD F9 professor section, §9 "match score = embedding cosine").
create extension if not exists vector with schema extensions;

-- Shared researcher cache from OpenAlex. Not user data: every signed-in user may read it,
-- only the Go API (server role) writes it. Same-name people are told apart by openalex_id (PRD §12).
create table public.professors (
  id               bigint generated always as identity primary key,
  openalex_id      text not null unique,
  orcid            text,
  name             text not null,
  institution      text not null default '',
  institution_id   text,
  country          text not null default '',
  works_count      integer not null default 0,
  cited_by_count   integer not null default 0,
  h_index          integer not null default 0,
  last_active_year integer,
  topics           jsonb not null default '[]',
  latest_papers    jsonb not null default '[]',
  embedding        extensions.vector(768),
  content_hash     text not null default '',
  source_url       text not null,
  last_verified    timestamptz not null default now()
);
create index professors_country_idx on public.professors (country);
create index professors_embedding_idx on public.professors using hnsw (embedding extensions.vector_cosine_ops);

-- The user's own papers, resolved from their DOI / ORCID links.
create table public.user_papers (
  user_id     uuid not null,
  openalex_id text not null,
  doi         text,
  title       text not null,
  year        integer,
  abstract    text not null default '',
  source_url  text not null,
  primary key (user_id, openalex_id)
);

-- One vector per user; input_hash skips re-embedding an unchanged profile.
create table public.profile_embeddings (
  user_id    uuid primary key,
  embedding  extensions.vector(768) not null,
  input_hash text not null,
  updated_at timestamptz not null default now()
);

-- At most one 👍/👎 per user and target (a "wrong" report can repeat).
create unique index feedback_vote_once_idx on public.feedback (user_id, target_type, target_id)
  where kind in ('up', 'down');

alter table public.runs drop constraint runs_kind_check;
alter table public.runs add constraint runs_kind_check
  check (kind in ('ingest', 'embed', 'eval', 'notify', 'match'));

alter table public.professors         enable row level security;
alter table public.user_papers        enable row level security;
alter table public.profile_embeddings enable row level security;

create policy professors_select_authenticated on public.professors
  for select to authenticated using (true);
create policy user_papers_select_own on public.user_papers
  for select to authenticated using (user_id = (select auth.uid()));
create policy profile_embeddings_select_own on public.profile_embeddings
  for select to authenticated using (user_id = (select auth.uid()));
