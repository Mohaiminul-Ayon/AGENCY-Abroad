-- M0: profile + logging tables (PRD §7, F16). RLS on every table (AGENTS.md rule 17).
-- The Go API connects with the server-side postgres role and filters by user_id itself;
-- RLS policies protect against any client that uses the anon key directly.

create table public.profile (
  user_id     uuid primary key,
  language    text not null default 'en' check (language in ('en', 'bn')),
  countries   text[] not null default '{}',
  department  text not null default '',
  degree_mode text not null default 'phd' check (degree_mode in ('phd', 'ms', 'both')),
  intake      text not null default '',
  nationality text not null default 'Bangladesh',
  cgpa        double precision,
  cgpa_scale  double precision,
  ielts       double precision,
  toefl       integer,
  gre         integer,
  interests   text[] not null default '{}',
  updated_at  timestamptz not null default now()
);

create table public.activity_log (
  id           bigint generated always as identity primary key,
  user_id      uuid not null,
  actor        text not null check (actor in ('user', 'agent')),
  action       text not null,
  payload      jsonb not null default '{}',
  undo_payload jsonb,
  undone_at    timestamptz,
  created_at   timestamptz not null default now()
);
create index activity_log_user_id_idx on public.activity_log (user_id, id desc);

create table public.runs (
  id          bigint generated always as identity primary key,
  kind        text not null check (kind in ('ingest', 'embed', 'eval', 'notify')),
  started_at  timestamptz not null default now(),
  finished_at timestamptz,
  status      text not null default 'running' check (status in ('running', 'ok', 'error')),
  stats       jsonb not null default '{}',
  error       text
);

create table public.agent_logs (
  id           bigint generated always as identity primary key,
  user_id      uuid not null,
  request_text text not null,
  tools        jsonb not null default '[]',
  result       text not null default '',
  latency_ms   integer not null default 0,
  confirmed    boolean not null default false,
  undone       boolean not null default false,
  created_at   timestamptz not null default now()
);

create table public.llm_calls (
  id         bigint generated always as identity primary key,
  provider   text not null,
  model      text not null,
  task       text not null,
  tokens_in  integer not null default 0,
  tokens_out integer not null default 0,
  latency_ms integer not null default 0,
  cache_hit  boolean not null default false,
  fallback   boolean not null default false,
  valid      boolean not null default true,
  error      text,
  created_at timestamptz not null default now()
);

create table public.feedback (
  id          bigint generated always as identity primary key,
  user_id     uuid not null,
  target_type text not null check (target_type in ('post', 'match', 'email', 'chat', 'fact')),
  target_id   text not null,
  kind        text not null check (kind in ('up', 'down', 'wrong')),
  note        text,
  created_at  timestamptz not null default now()
);

alter table public.profile      enable row level security;
alter table public.activity_log enable row level security;
alter table public.runs         enable row level security;
alter table public.agent_logs   enable row level security;
alter table public.llm_calls    enable row level security;
alter table public.feedback     enable row level security;

-- User-owned tables: the signed-in user can read their own rows. Writes go through the Go API.
create policy profile_select_own      on public.profile      for select to authenticated using (user_id = (select auth.uid()));
create policy activity_log_select_own on public.activity_log for select to authenticated using (user_id = (select auth.uid()));
create policy agent_logs_select_own   on public.agent_logs   for select to authenticated using (user_id = (select auth.uid()));
create policy feedback_select_own     on public.feedback     for select to authenticated using (user_id = (select auth.uid()));
-- runs and llm_calls have no policies: only the server role can touch them.
