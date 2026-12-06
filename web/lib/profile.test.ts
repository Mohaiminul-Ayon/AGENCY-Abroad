import { describe, expect, it } from "vitest";
import {
  clearDraft,
  countryName,
  draftFromProfile,
  emptyDraft,
  intakeYears,
  isCSDepartment,
  isPaperLink,
  loadDraft,
  parseIntake,
  saveDraft,
  stepValid,
  toInput,
} from "./profile";

describe("intake", () => {
  it("parses the API's canonical form", () => {
    expect(parseIntake("fall 2027")).toEqual({ season: "fall", year: 2027 });
    expect(parseIntake("Spring 2028")).toEqual({ season: "spring", year: 2028 });
    expect(parseIntake("next year")).toBeNull();
  });

  it("offers this year to +4", () => {
    expect(intakeYears(new Date("2026-12-06"))).toEqual([2026, 2027, 2028, 2029, 2030]);
  });
});

describe("isPaperLink (mirrors the API)", () => {
  it.each([
    "10.1145/3292500.3330701",
    "https://doi.org/10.1145/3292500.3330701",
    "0000-0002-1825-009X",
    "https://orcid.org/0000-0002-1825-0097",
    "https://scholar.google.com/citations?user=abc",
  ])("accepts %s", (s) => expect(isPaperLink(s)).toBe(true));

  it.each(["https://evil.example/paper", "javascript:alert(1)", "doi:10.1/x", "https://doi.org/not-a-doi", ""])(
    "rejects %s",
    (s) => expect(isPaperLink(s)).toBe(false),
  );
});

describe("draft → API body", () => {
  it("converts strings to numbers and drops a lone CGPA scale", () => {
    const d = { ...emptyDraft("bn"), countries: ["DE"], department: " CSE ", degree_mode: "both" as const, intake: "fall 2027" };
    expect(toInput(d)).toMatchObject({ cgpa: null, cgpa_scale: null, ielts: null, department: "CSE", language: "bn" });
    expect(toInput({ ...d, cgpa: "3.6", ielts: "7.5", toefl: "101.4" })).toMatchObject({ cgpa: 3.6, cgpa_scale: 4, ielts: 7.5, toefl: 101 });
  });

  it("sends paper links only when papers is 'has'", () => {
    const d = { ...emptyDraft("en"), papers: "none" as const, paper_links: ["10.1/x"] };
    expect(toInput(d).paper_links).toEqual([]);
  });

  it("round-trips an API profile", () => {
    const p = {
      user_id: "u", language: "en" as const, countries: ["DE"], department: "CSE", degree_mode: "phd" as const,
      intake: "fall 2027", nationality: "Bangladesh", cgpa: 3.6, cgpa_scale: 4, ielts: null, toefl: 100, gre: null,
      interests: ["nlp", "vision", "robotics"], papers: "none" as const, paper_links: [], areas: ["nlp", "retired-code"],
      active_mode: "phd" as const,
      updated_at: "2026-12-06T00:00:00Z",
    };
    expect(toInput(draftFromProfile(p))).toEqual({
      language: "en", countries: ["DE"], department: "CSE", degree_mode: "phd", intake: "fall 2027",
      nationality: "Bangladesh", cgpa: 3.6, cgpa_scale: 4, ielts: null, toefl: 100, gre: null,
      interests: ["nlp", "vision", "robotics"], papers: "none", paper_links: [], areas: ["nlp"],
    });
  });
});

describe("step checks", () => {
  const d = emptyDraft("en");
  it("requires the PRD's non-skippable answers", () => {
    expect(stepValid.countries(d)).toBe(false);
    expect(stepValid.department(d)).toBe(false);
    expect(stepValid.degree(d)).toBe(false);
    expect(stepValid.intake({ ...d, intake: "fall 2027" })).toBe(true);
    expect(stepValid.nationality(d)).toBe(true);
  });

  it("allows skipping interests, but not 1–2 of them", () => {
    expect(stepValid.interests(d)).toBe(true);
    expect(stepValid.interests({ ...d, interests: ["nlp"] })).toBe(false);
    expect(stepValid.interests({ ...d, interests: ["a", "b", "c"] })).toBe(true);
  });

  it("counts picked CS areas and typed interests together", () => {
    expect(stepValid.interests({ ...d, interests: ["llm safety"], areas: ["nlp", "vision"] })).toBe(true);
    expect(stepValid.interests({ ...d, areas: ["nlp", "vision"] })).toBe(false);
    expect(stepValid.interests({ ...d, interests: ["a", "b", "c"], areas: ["nlp", "vision", "sec"] })).toBe(false);
  });

  it("spots CS-like departments", () => {
    for (const dept of ["CSE", "Computer Science & Engineering (CSE)", "software engineering", "IT", "B.Sc. in CS"]) {
      expect(isCSDepartment(dept)).toBe(true);
    }
    for (const dept of ["Architecture", "Civil Engineering", "Physics", "Mathematics"]) {
      expect(isCSDepartment(dept)).toBe(false);
    }
  });

  it("checks score ranges and the CGPA scale", () => {
    expect(stepValid.scores({ ...d, cgpa: "3.9" })).toBe(true);
    expect(stepValid.scores({ ...d, cgpa: "4.5" })).toBe(false);
    expect(stepValid.scores({ ...d, ielts: "9.5" })).toBe(false);
    expect(stepValid.scores({ ...d, gre: "200" })).toBe(false);
  });

  it("needs a valid link when papers is 'has'", () => {
    expect(stepValid.papers({ ...d, papers: "has" })).toBe(false);
    expect(stepValid.papers({ ...d, papers: "has", paper_links: ["10.1145/1.2"] })).toBe(true);
  });
});

describe("draft storage", () => {
  it("saves, loads and clears; tolerates garbage", () => {
    const store = new Map<string, string>();
    const s = {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => void store.set(k, v),
      removeItem: (k: string) => void store.delete(k),
    };
    saveDraft(s, { ...emptyDraft("en"), department: "CSE" }, 3);
    expect(loadDraft(s)).toMatchObject({ department: "CSE", step: 3 });
    clearDraft(s);
    expect(loadDraft(s)).toEqual({});
    store.set("agent-abroad:onboarding-draft", "{not json");
    expect(loadDraft(s)).toEqual({});
  });
});

it("names countries in the user's language", () => {
  expect(countryName("DE", "en")).toBe("Germany");
  expect(countryName("DE", "bn")).not.toBe("DE");
});
