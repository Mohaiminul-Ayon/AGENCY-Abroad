import { describe, expect, it } from "vitest";
import { ProfessorMatchSchema, ProfileSchema } from "./schemas";

const valid = {
  user_id: "6f1c1a8e-0000-4000-8000-000000000000",
  language: "en",
  countries: ["DE"],
  department: "CSE",
  degree_mode: "phd",
  intake: "fall 2027",
  nationality: "Bangladesh",
  cgpa: 3.6,
  cgpa_scale: 4,
  ielts: 7,
  toefl: null,
  gre: null,
  interests: [],
  papers: "has",
  paper_links: ["10.1145/3292500.3330701"],
  areas: ["nlp"],
  active_mode: "phd",
  updated_at: "2026-12-05T10:00:00Z",
};

describe("ProfileSchema", () => {
  it("accepts an API profile", () => {
    expect(ProfileSchema.parse(valid)).toEqual(valid);
  });

  it("rejects unexpected values from the API", () => {
    expect(() => ProfileSchema.parse({ ...valid, degree_mode: "mba" })).toThrow();
    expect(() => ProfileSchema.parse({ ...valid, cgpa: "3.6" })).toThrow();
    expect(() => ProfileSchema.parse({ ...valid, active_mode: "both" })).toThrow();
    expect(() => ProfileSchema.parse({ ...valid, papers: undefined })).toThrow();
  });
});

describe("ProfessorMatchSchema", () => {
  const prof = {
    openalex_id: "A1", name: "Ada", orcid: null, institution: "TU Example", country: "DE", works_count: 100,
    cited_by_count: 9000, h_index: 40, last_active_year: 2026, topics: [{ id: "T1", name: "NLP" }],
    papers: [{ title: "Paper", year: 2026, url: "https://doi.org/10.1/a" }], match: 82, my_vote: null,
    source_url: "https://openalex.org/A1", homepage: "https://ada.example.org", csrankings: true,
    email: "ada@tu-example.de", email_source_url: "https://www.tu-example.de/~ada",
    links: [{ kind: "linkedin" as const, url: "https://www.linkedin.com/in/ada", source_url: "https://orcid.org/0000-0002-1825-0097" }],
    stats_incomplete: false, last_verified: "2026-12-06T00:00:00Z",
  };
  it("accepts an API match", () => expect(ProfessorMatchSchema.parse(prof)).toEqual(prof));
  it("rejects unsafe links and out-of-range scores", () => {
    expect(() => ProfessorMatchSchema.parse({ ...prof, source_url: "javascript:alert(1)" })).toThrow();
    expect(() => ProfessorMatchSchema.parse({ ...prof, homepage: "javascript:alert(1)" })).toThrow();
    expect(() => ProfessorMatchSchema.parse({ ...prof, papers: [{ ...prof.papers[0], url: "data:text/html,x" }] })).toThrow();
    expect(() => ProfessorMatchSchema.parse({ ...prof, match: 140 })).toThrow();
    expect(() => ProfessorMatchSchema.parse({ ...prof, links: [{ ...prof.links[0], url: "javascript:alert(1)" }] })).toThrow();
    expect(() => ProfessorMatchSchema.parse({ ...prof, links: [{ ...prof.links[0], kind: "phone" }] })).toThrow();
    expect(() => ProfessorMatchSchema.parse({ ...prof, email: "not an email" })).toThrow();
  });
});
