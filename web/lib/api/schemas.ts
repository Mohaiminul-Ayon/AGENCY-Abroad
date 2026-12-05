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
  active_mode: z.enum(["phd", "ms"]),
  updated_at: z.string(),
}) satisfies z.ZodType<components["schemas"]["Profile"]>;

export type Profile = z.infer<typeof ProfileSchema>;
export type ProfileInput = components["schemas"]["ProfileInput"];
export type Mode = Profile["active_mode"];

export const HealthSchema = z.object({ status: z.literal("ok") });

export const UndoSchema = z.object({ activity_id: z.number().int(), action: z.string() });
