---
name: go-backend
description: Use for any Go code in /api — package layout, errors, context, handlers, middleware, DB access, LLM calls, workers and tests.
---

# Go backend

## Where things go
- HTTP: `internal/http` (package `httpapi`). Handlers stay thin: decode → call `internal/tools` → write JSON. No business logic in handlers.
- User actions: `internal/tools` only (see the `agent-tool` skill).
- SQL: `internal/db/queries/*.sql` → `sqlc generate`. Never hand-edit `internal/db/*.sql.go`, `models.go`, `querier.go`.
- LLM: only through `llm.Client` (`internal/llm`). Never import `genai` or call Groq elsewhere.
- Workers: `cmd/<name>/main.go` calls `observe.RunWorker(kind, timeout, job)` so every run writes a `runs` row.
- Vercel entry: `api/index.go` reuses `httpapi.Build`. Keep it tiny.

## Rules
- `ctx context.Context` first in every I/O function; respect cancellation.
- Wrap errors with context: `fmt.Errorf("load profile %s: %w", id, err)`. Never `_ =` an error except a documented best-effort (response write, deferred rollback).
- User id comes from `httpapi.UserID(ctx)` (verified JWT) → `tools.Call`. Every query filters by it.
- Multi-step writes go in `store.InTx`.
- Strict JSON: `decodeStrict` (unknown fields → 400). Validate with `validator` tags + explicit checks.
- Logging: `log/slog` JSON. Never log document contents, IDs, or other people's email bodies.
- Nullable SQL columns map to pointers; `NOT NULL text[]` must never receive a nil slice (`nonNil`).

## Tests
- Table-driven, `testify/require` for preconditions, `assert` for checks.
- DB: `dbtest.Fake` (in-memory, rollback on error). Add the fake method when a tool needs a new query.
- HTTP: `httptest` + ES256 tokens signed in-test (see `router_test.go`).
- LLM: `llm.Fake`; never call real models in unit tests.

## Checks
```bash
cd api && sqlc generate && go vet ./... && go test ./... && golangci-lint run
```
On Windows, install sqlc with `CGO_ENABLED=0 go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`.
