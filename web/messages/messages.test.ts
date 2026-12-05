import { describe, expect, it } from "vitest";
import bn from "./bn.json";
import en from "./en.json";

/** All leaf keys as dotted paths, so bn and en can be compared (AGENTS.md rule 21). */
function keys(obj: object, prefix = ""): string[] {
  return Object.entries(obj).flatMap(([k, v]) =>
    typeof v === "object" && v !== null ? keys(v, `${prefix}${k}.`) : [`${prefix}${k}`],
  );
}

describe("messages", () => {
  it("bn and en have exactly the same keys", () => {
    expect(keys(bn).sort()).toEqual(keys(en).sort());
  });

  it("keeps the same {placeholders} in every translation", () => {
    const get = (o: object, path: string) => path.split(".").reduce<unknown>((a, k) => (a as Record<string, unknown>)[k], o);
    for (const k of keys(en)) {
      const vars = (s: unknown) => String(s).match(/\{\w+\}/g)?.sort() ?? [];
      expect(vars(get(bn, k)), k).toEqual(vars(get(en, k)));
    }
  });
});
