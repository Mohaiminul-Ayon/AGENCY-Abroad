import type { Profile, ProfileInput } from "@/lib/api/schemas";

// UI-side helpers for onboarding and the profile form. The Go API is the source of truth for
// validation; the checks here only decide when a step's "Next" button is enabled.

/** Common study destinations (ISO 3166-1 alpha-2). Names come from Intl.DisplayNames per locale. */
export const COUNTRIES = [
  "US", "CA", "GB", "IE", "DE", "NL", "SE", "FI", "NO", "DK", "FR", "IT", "ES", "AT",
  "CH", "BE", "HU", "AU", "NZ", "JP", "KR", "CN", "HK", "SG", "MY", "TW",
] as const;

export function countryName(code: string, locale: string): string {
  try {
    return new Intl.DisplayNames([locale], { type: "region" }).of(code) ?? code;
  } catch {
    return code;
  }
}

export const SEASONS = ["fall", "spring", "summer", "winter"] as const;
export type Season = (typeof SEASONS)[number];

/** This year to +4, matching the API's rule. */
export function intakeYears(now = new Date()): number[] {
  return Array.from({ length: 5 }, (_, i) => now.getFullYear() + i);
}

export function parseIntake(intake: string): { season: Season; year: number } | null {
  const m = /^(fall|spring|summer|winter) (\d{4})$/.exec(intake.trim().toLowerCase());
  return m ? { season: m[1] as Season, year: Number(m[2]) } : null;
}

export const CGPA_SCALES = [4, 5, 10] as const;

const DOI = /^10\.\d{4,9}\/\S+$/;
const ORCID = /^\d{4}-\d{4}-\d{4}-\d{3}[\dX]$/;

/** Same shapes the API accepts: DOI, ORCID iD, or a doi.org / orcid.org / Google Scholar URL. */
export function isPaperLink(s: string): boolean {
  const v = s.trim();
  if (DOI.test(v) || ORCID.test(v)) return true;
  try {
    const u = new URL(v);
    if (u.protocol !== "https:" && u.protocol !== "http:") return false;
    const host = u.hostname.toLowerCase().replace(/^www\./, "");
    const path = u.pathname.replace(/^\//, "");
    if (host === "doi.org" || host === "dx.doi.org") return DOI.test(path);
    if (host === "orcid.org") return ORCID.test(path);
    return host.startsWith("scholar.google.") && path !== "";
  } catch {
    return false;
  }
}

/**
 * Form state for onboarding and the profile page. Numbers are kept as strings while typing;
 * toInput converts them. Empty score strings mean "not given".
 */
export type Draft = {
  language: "en" | "bn";
  countries: string[];
  department: string;
  papers: "unknown" | "none" | "has";
  paper_links: string[];
  degree_mode: "phd" | "ms" | "both" | "";
  intake: string;
  nationality: string;
  cgpa: string;
  cgpa_scale: string;
  ielts: string;
  toefl: string;
  gre: string;
  interests: string[];
};

export function emptyDraft(language: Draft["language"]): Draft {
  return {
    language, countries: [], department: "", papers: "unknown", paper_links: [], degree_mode: "",
    intake: "", nationality: "Bangladesh", cgpa: "", cgpa_scale: "4", ielts: "", toefl: "", gre: "",
    interests: [],
  };
}

export function draftFromProfile(p: Profile): Draft {
  const s = (n: number | null) => (n == null ? "" : String(n));
  return {
    language: p.language, countries: p.countries, department: p.department, papers: p.papers,
    paper_links: p.paper_links, degree_mode: p.degree_mode, intake: p.intake, nationality: p.nationality,
    cgpa: s(p.cgpa), cgpa_scale: p.cgpa == null ? "4" : s(p.cgpa_scale), ielts: s(p.ielts),
    toefl: s(p.toefl), gre: s(p.gre), interests: p.interests,
  };
}

const num = (s: string) => (s.trim() === "" ? null : Number(s));
const int = (s: string) => (s.trim() === "" ? null : Math.round(Number(s)));

export function toInput(d: Draft): ProfileInput {
  const cgpa = num(d.cgpa);
  return {
    language: d.language,
    countries: d.countries,
    department: d.department.trim(),
    degree_mode: d.degree_mode || "phd",
    intake: d.intake,
    nationality: d.nationality.trim(),
    cgpa,
    cgpa_scale: cgpa == null ? null : num(d.cgpa_scale),
    ielts: num(d.ielts),
    toefl: int(d.toefl),
    gre: int(d.gre),
    interests: d.interests,
    papers: d.papers,
    paper_links: d.papers === "has" ? d.paper_links : [],
  };
}

/** Whether each field is filled well enough to move on (PRD F2 order). */
export const stepValid = {
  countries: (d: Draft) => d.countries.length > 0,
  department: (d: Draft) => d.department.trim() !== "",
  papers: (d: Draft) =>
    d.papers !== "has" || (d.paper_links.length > 0 && d.paper_links.every(isPaperLink)),
  degree: (d: Draft) => d.degree_mode !== "",
  intake: (d: Draft) => parseIntake(d.intake) !== null,
  nationality: (d: Draft) => d.nationality.trim() !== "",
  scores: (d: Draft) => {
    const inRange = (s: string, lo: number, hi: number) => s.trim() === "" || (Number(s) >= lo && Number(s) <= hi);
    const scale = Number(d.cgpa_scale);
    return (
      inRange(d.cgpa, 0, scale) && inRange(d.ielts, 0, 9) && inRange(d.toefl, 0, 120) && inRange(d.gre, 260, 340)
    );
  },
  interests: (d: Draft) => d.interests.length === 0 || (d.interests.length >= 3 && d.interests.length <= 5),
} satisfies Record<string, (d: Draft) => boolean>;

const DRAFT_KEY = "agent-abroad:onboarding-draft";

/** Answers survive a refresh or a closed tab until onboarding is submitted. */
export function loadDraft(storage: Pick<Storage, "getItem"> | undefined): Partial<Draft> & { step?: number } {
  try {
    return JSON.parse(storage?.getItem(DRAFT_KEY) ?? "{}");
  } catch {
    return {};
  }
}

export function saveDraft(storage: Pick<Storage, "setItem"> | undefined, d: Draft, step: number) {
  storage?.setItem(DRAFT_KEY, JSON.stringify({ ...d, step }));
}

export function clearDraft(storage: Pick<Storage, "removeItem"> | undefined) {
  storage?.removeItem(DRAFT_KEY);
}
