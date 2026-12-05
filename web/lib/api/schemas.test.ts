import { describe, expect, it } from "vitest";
import { ProfileSchema } from "./schemas";

const valid = {
  user_id: "6f1c1a8e-0000-4000-8000-000000000000",
  language: "en",
  countries: ["Germany"],
  department: "CSE",
  degree_mode: "phd",
  intake: "Fall 2027",
  nationality: "Bangladesh",
  cgpa: 3.6,
  cgpa_scale: 4,
  ielts: 7,
  toefl: null,
  gre: null,
  interests: [],
  updated_at: "2026-12-05T10:00:00Z",
};

describe("ProfileSchema", () => {
  it("accepts an API profile", () => {
    expect(ProfileSchema.parse(valid)).toEqual(valid);
  });

  it("rejects unexpected values from the API", () => {
    expect(() => ProfileSchema.parse({ ...valid, degree_mode: "mba" })).toThrow();
    expect(() => ProfileSchema.parse({ ...valid, cgpa: "3.6" })).toThrow();
  });
});
