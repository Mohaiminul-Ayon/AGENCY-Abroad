---
name: agent-tool
description: Use when adding or changing a user action (a "tool") in api/internal/tools — schema, validation, activity_log, undo, confirmation, tests and the REST/OpenAPI entry.
---

# Adding a tool

A tool is one method on `tools.Service`. UI handlers and the chat agent (M6) both call it.

## Steps
1. **Input struct** with `json` + `validate` tags (see `ProfileInput`). Add explicit cross-field checks; return `*ValidationError`.
2. **Method** `func (s *Service) DoThing(ctx context.Context, call Call, in Input) (Out, error)`:
   - `s.check(in)` first.
   - Inside `s.store.InTx`: read the "before" state, write, then `logActivity(ctx, q, call, "do_thing", in, undoPayload)`.
   - Return `ErrNotFound` for missing rows (map `pgx.ErrNoRows`).
3. **Undo**: define a `doThingUndo` struct holding everything needed to restore. Add a `case "do_thing":` in `UndoLast`. Undo rows themselves are logged with a nil undo payload.
4. **Irreversible actions** (send email, delete): the tool must not execute on the first call. Return a confirmation request; execute only with an explicit confirm token from the UI click or a "yes" in chat (AGENTS.md rule 1).
5. **Tests** in `internal/tools`: validation table, happy path, undo restores the exact previous state, other users can't see or undo it.
6. **REST**: add the handler in `internal/http/handlers.go`, the route in `router.go`, a handler test, and the path in `api/openapi.yaml` (see the `api-contract` skill).
7. **Agent (M6+)**: register the tool's JSON schema in the agent registry from the same input struct.
