import { describe, expect, it } from "vitest";
import type { PracticeCombo } from "./practice";
import { facets, fallbacks } from "./practice";

const combos: PracticeCombo[] = [
  { topic: "frontend", format: "quiz", level: "mid", count: 3 },
  { topic: "frontend", format: "design", level: "senior", count: 1 },
  { topic: "backend-apis", format: "quiz", level: "mid", count: 2 },
  { topic: "os-concurrency", format: "design", level: "junior", count: 1 },
];

describe("practice facets", () => {
  it("counts each facet with the other filters applied", () => {
    const f = facets(combos, { topic: "frontend", format: "quiz", level: "" });
    expect(f.total).toBe(3);
    expect(f.topics).toEqual({ frontend: 3, "backend-apis": 2 }); // quiz, any level
    expect(f.formats).toEqual({ quiz: 3, design: 1 }); // frontend, any level
    expect(f.levels).toEqual({ mid: 3 }); // frontend quiz
    expect(f.relaxed).toEqual({ topic: 5, format: 4, level: 3 });
  });

  it("with no filters, totals everything", () => {
    const f = facets(combos, { topic: "", format: "", level: "" });
    expect(f.total).toBe(7);
    expect(f.topics["os-concurrency"]).toBe(1);
    expect(f.formats).toEqual({ quiz: 5, design: 2 });
  });
});

describe("practice fallbacks", () => {
  it("offers only relaxations that find something", () => {
    // OS & Concurrency · Quiz · Mid: nothing. Any level → still no OS quiz. Any format → no mid OS.
    // All topics → mid quizzes exist.
    expect(fallbacks(combos, { topic: "os-concurrency", format: "quiz", level: "mid" })).toEqual([
      { key: "topic", label: "All topics", count: 5 },
    ]);
    expect(fallbacks(combos, { topic: "os-concurrency", format: "quiz", level: "" })).toEqual([
      { key: "format", label: "Any format", count: 1 },
      { key: "topic", label: "All topics", count: 5 },
    ]);
    expect(fallbacks(combos, { topic: "os-concurrency", format: "design", level: "senior" })).toEqual([
      { key: "level", label: "Any level", count: 1 },
      { key: "topic", label: "All topics", count: 1 },
    ]);
  });

  it("offers nothing when no filter is set", () => {
    expect(fallbacks([], { topic: "", format: "", level: "" })).toEqual([]);
  });
});
