---
name: api-contract
description: Use when an API endpoint is added or changed — update api/openapi.yaml first, regenerate the web client, and keep the Zod schemas in sync.
---

# API contract

Order is fixed (AGENTS.md rule 20): **openapi.yaml → Go handler → regenerate client → UI.**

1. Edit `api/openapi.yaml`: path, `operationId`, request schema (`additionalProperties: false` to match strict Go decoding), responses including 400/401/404 via `#/components/responses/Error`. Nullable fields: `type: [number, "null"]`.
2. Implement the Go handler + tool; JSON field names must match the spec exactly (sqlc `json` tags are snake_case).
3. `cd web && pnpm api:gen` → updates `lib/api/schema.d.ts` (committed; CI fails if it is stale).
4. Add/extend the Zod schema in `web/lib/api/schemas.ts` with `satisfies z.ZodType<components["schemas"]["X"]>` so drift is a type error.
5. Add a typed call in `web/lib/api/client.ts` using `parse(Schema, await api.GET(...))`, which throws `ApiError(status)` on non-2xx.
6. Add a schema test in `lib/api/schemas.test.ts` for one valid and one invalid payload.
