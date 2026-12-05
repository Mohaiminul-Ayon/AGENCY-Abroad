---
name: supabase-migration
description: Use for any database schema change — new tables/columns/indexes, RLS policies, pgvector — followed by sqlc regeneration.
---

# Supabase migration

1. `supabase migration new <name>` (or create `supabase/migrations/<UTC timestamp>_<name>.sql`). **Never edit an applied migration**; add a new one.
2. Every new table:
   - `user_id uuid not null` if it holds user data.
   - `alter table ... enable row level security;`
   - User tables: `create policy <t>_select_own on public.<t> for select to authenticated using (user_id = (select auth.uid()));`. Writes go through the Go API (server role), so add write policies only if the browser must write directly (it shouldn't).
   - System tables (runs, llm_calls, ...): RLS on, no policies.
   - Index the columns you filter by (`user_id`, plus sort keys).
3. Use `CHECK` constraints for enums (keeps sqlc types simple). `double precision` for decimals, `timestamptz` for times, `jsonb` for flexible data.
4. pgvector (M2+): `create extension if not exists vector with schema extensions;`, `embedding extensions.vector(768)`, HNSW index with `vector_cosine_ops`.
5. Add queries in `api/internal/db/queries/*.sql`, then `cd api && sqlc generate`. Select explicit columns when a table has a vector column.
6. Update `dbtest.Fake` for any new query a tool uses.
7. Apply: `npx supabase db push --remote` (without `--remote` the CLI targets a local Docker DB) after `supabase link`. Purge-heavy tables need a cleanup plan (500 MB free limit).
