-- M2b: CSE professor discovery (PRD F17), first slice: CSRankings faculty + research areas.

-- CSRankings area codes the user picked (PRD F17.1), 0–5.
alter table public.profile add column areas text[] not null default '{}';

-- Homepage from CSRankings; csrankings marks rows that came from its curated faculty list.
alter table public.professors
  add column homepage   text,
  add column csrankings boolean not null default false;

-- Weekly CSRankings snapshot (cmd/profseed). Public faculty data, licensed CC BY-NC-ND 4.0:
-- used while Agent Abroad is free (PRD F17.2). Only the Go API reads it, so RLS has no policies.
create table public.csrankings_faculty (
  name        text primary key,            -- CSRankings' unique name, e.g. "Jane Doe 0001"
  affiliation text not null,
  country     text not null,               -- ISO 3166-1 alpha-2, upper case
  homepage    text,
  scholar_id  text,                        -- identifier only; Google Scholar is never fetched
  orcid       text,
  areas       text[] not null default '{}', -- areas with papers in the last 5 years
  area_counts jsonb not null default '{}',  -- area -> adjusted paper count, last 5 years
  last_year   integer,                      -- latest top-venue paper, any area
  seen_at     timestamptz not null default now()
);
create index csrankings_faculty_country_idx on public.csrankings_faculty (country);
create index csrankings_faculty_areas_idx on public.csrankings_faculty using gin (areas);

alter table public.csrankings_faculty enable row level security;
