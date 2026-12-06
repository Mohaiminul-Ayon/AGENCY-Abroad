# Agent Abroad

Personal AI study-abroad assistant. Spec: [PRD.md](PRD.md) · Rules: [AGENTS.md](AGENTS.md) · UI: [design.md](design.md)

```
api/        Go backend (chi, pgx + sqlc, tools layer, LLM client, workers)
web/        Next.js 16 UI (shadcn, Motion, next-intl, TanStack Query)
supabase/   SQL migrations + local config
.github/    CI + daily cron
.claude/    Project skills for Claude Code
```

## 1. One-time setup

**Tools:** Go 1.26+, Node 24+, pnpm (`npm i -g pnpm`), golangci-lint, sqlc (`CGO_ENABLED=0 go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`). The Supabase CLI runs through `npx supabase`.

**Supabase** ([supabase.com](https://supabase.com), free plan; pick the Singapore region, closest to Bangladesh):
1. Create a project and save the database password.
2. **Google sign-in**:
   - In [Google Cloud Console](https://console.cloud.google.com/), open **APIs & Services**. Set up the OAuth consent screen with user type **External**. While it is in "Testing", only the test users you list can sign in; click **Publish app** to let anyone in (the basic email/profile scopes need no Google review). Then **Credentials → Create credentials → OAuth client ID → Web application**.
   - Authorized JavaScript origins: `http://localhost:3000` and `https://ayon-abroad-agency.vercel.app`.
   - Authorized redirect URI: `https://<project-ref>.supabase.co/auth/v1/callback` (Supabase shows this exact URL on its Google provider page).
   - In Supabase, open **Authentication → Sign In / Providers → Google**: enable it and paste the Client ID and Client Secret.
3. **Authentication → Sign In / Providers**: keep "Allow new users to sign up" **on**. Anyone with a Google account can create an account; each user only ever sees their own data (RLS + the API filters by user id).
4. **Authentication → URL Configuration**: Site URL `http://localhost:3000`. Redirect URLs: `http://localhost:3000/auth/callback` and `https://ayon-abroad-agency.vercel.app/auth/callback`.
5. **Project Settings → JWT Keys**: the current signing key must be asymmetric (ECC P-256 or RSA). New projects already use one. Older projects with only a "legacy JWT secret" must rotate to a new key here, because the Go API rejects HS256 tokens.
6. Apply the schema:
   ```bash
   npx supabase login
   npx supabase link --project-ref <project-ref>
   npx supabase db push --remote   # this CLI targets a local Docker DB unless --remote is given
   ```

**Env files** (never commit them):
- `api/.env` from [api/.env.example](api/.env.example). Use `DATABASE_URL` = **session pooler** (Connect → Session pooler, host `aws-…pooler.supabase.com`, port 5432). Don't use the direct `db.<ref>.supabase.co` address: it is IPv6-only and fails on most home networks. `SUPABASE_URL` = project URL. `GEMINI_API_KEY` powers professor matching (embeddings); without it `/professors` says matching isn't set up. `OPENALEX_API_KEY` is optional: OpenAlex works without one, and a free key (help.openalex.org/api/authentication) raises its limits.
- `web/.env.local` from [web/.env.example](web/.env.example). Use the project URL + the **publishable** key (`sb_publishable_…`).

## 2. Run locally

```powershell
# API (PowerShell): load api/.env, then start
cd api
Get-Content .env | Where-Object { $_ -match '^[A-Z_]+=' } | ForEach-Object { $k, $v = $_ -split '=', 2; Set-Item "env:$k" $v }
go run ./cmd/server          # http://localhost:8080/healthz
```

```bash
cd web && pnpm install && pnpm dev   # http://localhost:3000
```

Click **Continue with Google** → first sign-in goes through onboarding (`/onboarding`) → the home screen shows API status and your profile; edit it at `/profile`.

## 3. Checks

```bash
cd api && go test ./... && golangci-lint run && sqlc diff
cd web && pnpm typecheck && pnpm lint && pnpm test && pnpm build
cd web && pnpm test:e2e                      # builds + starts the app; Chromium via `pnpm exec playwright install chromium`
cd web && SCREENSHOTS=1 pnpm test:e2e        # also saves screenshots to web/test-results/
```

## 4. Deploy (Vercel Hobby, two projects)

**Web** → `ayon-abroad-agency.vercel.app`
1. Vercel → Add New Project → import this repo → **Root Directory: `web`**. Name it `ayon-abroad-agency`.
2. Env vars: `NEXT_PUBLIC_SUPABASE_URL`, `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, `NEXT_PUBLIC_API_URL` (the API URL from below), `CONTACT_EMAIL` (shown on /privacy and /terms).

**API** → e.g. `ayon-api.vercel.app`
1. Add another project from the same repo → **Root Directory: `api`**, Framework: Other. Vercel's Go runtime serves `api/api/index.go`; `api/vercel.json` routes every path to it.
2. Env vars: `DATABASE_URL` (the **transaction pooler**, port 6543, for serverless), `SUPABASE_URL`, `ALLOWED_ORIGINS=https://ayon-abroad-agency.vercel.app`, optional `OPENALEX_API_KEY`, `GEMINI_API_KEY`, `GROQ_API_KEY`.
3. Check `https://<api-url>/healthz` returns `{"status":"ok"}`.

> Known risk: the chat agent (M6) streams responses. Test SSE on Vercel's Go runtime before building on it; the fallback host is Render or Cloud Run.

**GitHub Actions secrets** (repo → Settings → Secrets and variables → Actions): `DATABASE_URL`, `GEMINI_API_KEY`, `GROQ_API_KEY`. The daily workflow runs `cmd/ingest`, `cmd/embed` and `cmd/eval`, which also keeps the free Supabase project from pausing. The weekly workflow runs `cmd/profseed`, which syncs the CSRankings faculty list (needs only `DATABASE_URL`).
