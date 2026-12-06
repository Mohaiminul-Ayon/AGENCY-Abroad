import createClient from "openapi-fetch";
import type { z } from "zod";
import { createClient as createSupabase } from "@/lib/supabase/client";
import type { paths } from "./schema";
import {
  FindResultSchema,
  HealthSchema,
  ProfessorListSchema,
  ProfileSchema,
  UndoSchema,
  type Mode,
  type ProfileInput,
  type Vote,
} from "./schemas";

/** Typed client for the Go API. Every request carries the Supabase access token. */
export const api = createClient<paths>({ baseUrl: process.env.NEXT_PUBLIC_API_URL });

api.use({
  async onRequest({ request }) {
    const { data } = await createSupabase().auth.getSession();
    const token = data.session?.access_token;
    if (token) request.headers.set("Authorization", `Bearer ${token}`);
    return request;
  },
});

/** Error with the HTTP status so UI code can branch on 404 vs 500. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

type Result = { data?: unknown; error?: unknown; response: Response };

/** Throws ApiError on a non-2xx response, then validates the body with Zod (AGENTS.md rule 12). */
function parse<S extends z.ZodType>(schema: S, { data, error, response }: Result): z.infer<S> {
  if (!response.ok) {
    const msg = (error as { error?: string } | undefined)?.error ?? response.statusText;
    throw new ApiError(response.status, msg);
  }
  return schema.parse(data);
}

export const getHealth = async () => parse(HealthSchema, await api.GET("/healthz"));
export const getProfile = async () => parse(ProfileSchema, await api.GET("/v1/profile"));
export const updateProfile = async (body: ProfileInput) =>
  parse(ProfileSchema, await api.PUT("/v1/profile", { body }));
export const setMode = async (mode: Mode) => parse(ProfileSchema, await api.PUT("/v1/profile/mode", { body: { mode } }));
export const listProfessors = async (country?: string) =>
  parse(ProfessorListSchema, await api.GET("/v1/professors", { params: { query: { country, limit: 30 } } }));
export const refreshProfessors = async () => parse(FindResultSchema, await api.POST("/v1/professors/refresh"));
export async function voteProfessor(id: string, kind: Vote) {
  const res = await api.PUT("/v1/professors/{id}/vote", { params: { path: { id } }, body: { kind } });
  if (!res.response.ok) throw new ApiError(res.response.status, (res.error as { error?: string } | undefined)?.error ?? res.response.statusText);
}
export const undoLastAction = async () => parse(UndoSchema, await api.POST("/v1/actions/undo"));
