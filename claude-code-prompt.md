# Prompts for Claude Code

Put `PRD.md`, `AGENTS.md`, `engineer.md`, `design.md` and `CLAUDE.md` in the root of an empty project folder, open Claude Code there, and paste the prompts one by one.

---

## Prompt 1 — Kickoff (paste first)

```
You are the senior software engineer and mentor described in engineer.md.

First, read these files fully: CLAUDE.md, AGENTS.md, engineer.md, design.md, PRD.md.

Then:
1. Summarize the project back to me in 5–7 bullets so I know you understood it.
2. List anything in the PRD that is unclear or contradictory, and ask me about it.
3. Propose the plan for Milestone M0 (Setup) from PRD §13:
   Backend (/api, Go):
   - go.mod, cmd/server, cmd/ingest, cmd/embed, internal/* layout exactly as AGENTS.md §4
   - chi router + middleware (Supabase JWT auth, request ID, slog logging, recover, rate limit)
   - typed config from env, /healthz endpoint
   - pgx pool + sqlc setup + first migration (profile table with RLS)
   - internal/llm provider interface (Gemini primary, Groq fallback) with a fake for tests
   - internal/tools skeleton with one example tool + activity_log + undo, with tests
   - internal/observe + migrations for runs, agent_logs, llm_calls, feedback (logging from day one, PRD F16)
   - openapi.yaml with /healthz and /profile
   - golangci-lint config, table-driven test example
   Frontend (/web, Next.js):
   - Next.js (App Router, TypeScript strict) with pnpm
   - Tailwind + shadcn/ui init, Magic UI registry, motion, @dnd-kit/core + @dnd-kit/sortable, web/lib/motion.ts tokens
   - design tokens from design.md (colors, fonts incl. Hind Siliguri, radius, dark mode default)
   - next-intl with bn.json / en.json
   - typed API client generated from api/openapi.yaml + TanStack Query
   - Supabase Auth (login only)
   - Vitest + Playwright + ESLint
   Repo:
   - .env.example for both apps
   - /.claude/skills with SKILL.md files for go-backend, agent-tool, supabase-migration, api-contract, frontend-design to start
   - GitHub Actions: CI (go test, lint, web checks) + daily cron skeleton running cmd/ingest
   - deploy plan: web → ayon-abroad-agency.vercel.app, api → separate Vercel project (Go runtime); flag any serverless limits
4. List the files you will create and the commands you will run.

Do NOT write code yet. Wait for my approval of the plan.
```

---

## Prompt 2 — Build M0 (after you approve the plan)

```
Plan approved. Implement M0 step by step.
After each step, run the relevant checks (go test, golangci-lint, web typecheck/lint/test/build).
When everything passes, give me:
- what you built
- exact steps for me to: create a Supabase project, fill the .env files, run both apps locally, and deploy web as ayon-abroad-agency.vercel.app and the Go API as a second Vercel project
- the "Learn" section from engineer.md
```

---

## Prompt 3 — Each next milestone (reuse, change the milestone)

```
Next: Milestone M1 (Onboarding + Profile) from PRD.md §13, features F1, F2, F3.
Follow the AGENTS.md workflow (§8). Load the relevant skills from /.claude/skills.
API contract first (openapi.yaml → Go handlers/tools → regenerate client → UI).
Plan first and wait for my approval. Then implement, verify, and teach (engineer.md §3).
```

Milestone order: M1 → M2 (Professor matcher) → M3 (Scholarship feed + Waiver) → M4 (Favourites + Detail) → M5 (Email generator + Tracker) → M6 (Chat agent) → M7 (Roadmap + Notifications) → M8 (PhD/MS daily feed + Requirements) → M9 (Documents + Bangla polish) → M10 (Health Score + self-improvement, PRD F16).

### Health check (use anytime)
```
Run cmd/eval and open the Health data. Tell me the current score, which components are lowest and why,
and list the L3 improvement suggestions. Propose fixes in priority order. Plan first, wait for approval.
```

---

## Handy one-liners

- **Review:** `Review the code you just wrote using the code-review skill and the AGENTS.md Definition of Done. List problems before fixing them.`
- **Explain:** `Explain this file line by line, I want to learn: <path>`
- **Explain in Bangla (only when you want it):** `Explain this in Bangla: <topic or path>`
- **Teach me to do it:** `Don't write the code. Give me hints step by step and review what I write.`
- **Go deep-dive:** `Teach me the Go concept used here (<e.g. errgroup / interfaces / context>) with a tiny standalone example.`
- **New skill:** `I keep asking you to do <X>. Propose a skill for it in /.claude/skills (ask before creating).`
- **Debug:** `This error happens: <paste>. Find the root cause first, explain it, then propose the smallest fix.`
