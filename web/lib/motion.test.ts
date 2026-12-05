import { describe, expect, it } from "vitest";
import { stagger, staggerDelay } from "./motion";

describe("staggerDelay", () => {
  it("staggers the first items and caps the rest", () => {
    expect(staggerDelay(0)).toBe(0);
    expect(staggerDelay(2)).toBeCloseTo(2 * stagger.list);
    expect(staggerDelay(50)).toBeCloseTo(stagger.max * stagger.list);
  });
});
