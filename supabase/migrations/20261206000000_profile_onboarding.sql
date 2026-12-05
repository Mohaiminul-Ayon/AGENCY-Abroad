-- M1: onboarding fields (PRD F2 step 3) and the persisted PhD/Masters toggle (F3).
alter table public.profile
  add column papers      text   not null default 'unknown' check (papers in ('unknown', 'none', 'has')),
  add column paper_links text[] not null default '{}',
  -- Only meaningful when degree_mode = 'both'; otherwise the API keeps it equal to degree_mode.
  add column active_mode text   not null default 'phd' check (active_mode in ('phd', 'ms'));
