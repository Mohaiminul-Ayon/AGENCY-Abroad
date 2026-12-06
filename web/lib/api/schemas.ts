import { z } from "zod";
import type { components } from "./schema";

// Zod schemas mirror openapi.yaml; `satisfies` makes tsc fail if they drift from the generated types.

export const ProfileSchema = z.object({
  user_id: z.string(),
  language: z.enum(["en", "bn"]),
  countries: z.array(z.string()),
  department: z.string(),
  degree_mode: z.enum(["phd", "ms", "both"]),
  intake: z.string(),
  nationality: z.string(),
  cgpa: z.number().nullable(),
  cgpa_scale: z.number().nullable(),
  ielts: z.number().nullable(),
  toefl: z.number().int().nullable(),
  gre: z.number().int().nullable(),
  interests: z.array(z.string()),
  papers: z.enum(["unknown", "none", "has"]),
  paper_links: z.array(z.string()),
  areas: z.array(z.string()),
  active_mode: z.enum(["phd", "ms"]),
  updated_at: z.string(),
}) satisfies z.ZodType<components["schemas"]["Profile"]>;

export type Profile = z.infer<typeof ProfileSchema>;
export type ProfileInput = components["schemas"]["ProfileInput"];
export type Mode = Profile["active_mode"];

export const HealthSchema = z.object({ status: z.literal("ok") });

export const UndoSchema = z.object({ activity_id: z.number().int(), action: z.string() });

const httpUrl = z.url({ protocol: /^https?$/ });

export const ProfessorMatchSchema = z.object({
  openalex_id: z.string(),
  name: z.string(),
  orcid: z.string().nullable(),
  institution: z.string(),
  country: z.string(),
  works_count: z.number().int(),
  cited_by_count: z.number().int(),
  h_index: z.number().int(),
  last_active_year: z.number().int().nullable(),
  topics: z.array(z.object({ id: z.string(), name: z.string() })),
  // URLs come from OpenAlex: only http(s) links are rendered (no javascript: etc.).
  papers: z.array(z.object({ title: z.string(), year: z.number().int(), url: z.url({ protocol: /^https?$/ }) })),
  match: z.number().int().min(0).max(100),
  my_vote: z.enum(["up", "down"]).nullable(),
  source_url: z.url({ protocol: /^https?$/ }),
  homepage: z.url({ protocol: /^https?$/ }).nullable(),
  csrankings: z.boolean(),
  email: z.email().nullable(),
  email_source_url: httpUrl.nullable(),
  links: z.array(z.object({ kind: z.enum(["website", "linkedin"]), url: httpUrl, source_url: httpUrl })),
  stats_incomplete: z.boolean(),
  last_verified: z.string(),
}) satisfies z.ZodType<components["schemas"]["ProfessorMatch"]>;

export type ProfessorMatch = z.infer<typeof ProfessorMatchSchema>;

export const ProfessorListSchema = z.object({
  items: z.array(ProfessorMatchSchema),
  needs_refresh: z.boolean(),
}) satisfies z.ZodType<components["schemas"]["ProfessorList"]>;

export const FindResultSchema = z.object({
  candidates: z.number().int(),
  updated: z.number().int(),
  papers: z.number().int(),
  skipped_links: z.number().int(),
  emails: z.number().int(),
  contact_errors: z.number().int(),
}) satisfies z.ZodType<components["schemas"]["FindResult"]>;

export type Vote = components["schemas"]["VoteInput"]["kind"];
