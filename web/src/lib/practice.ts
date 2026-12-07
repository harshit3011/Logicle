import type { Format, Level } from "./api";

/** How many practice challenges share one topic, format and level today (GET /api/practice/availability). */
export interface PracticeCombo {
  topic: string;
  format: Format;
  level: Level;
  count: number;
}

export interface PracticeFilters {
  topic: string; // "" = any
  format: "" | Format;
  level: "" | Level;
}

export type FilterKey = keyof PracticeFilters;

/**
 * Counts for the current filters. Each facet applies the *other* two filters, so a chip's count
 * is what you'd get by picking it while keeping the rest: `topics.databases` is the count for
 * databases with the current format and level.
 */
export interface Facets {
  total: number;
  topics: Record<string, number>;
  formats: Record<string, number>;
  levels: Record<string, number>;
  /** Count with this one filter set to "any" (the others kept). */
  relaxed: Record<FilterKey, number>;
}

const matches = (c: PracticeCombo, f: PracticeFilters, skip?: FilterKey) =>
  (skip === "topic" || !f.topic || c.topic === f.topic) &&
  (skip === "format" || !f.format || c.format === f.format) &&
  (skip === "level" || !f.level || c.level === f.level);

export function facets(combos: PracticeCombo[], f: PracticeFilters): Facets {
  const out: Facets = { total: 0, topics: {}, formats: {}, levels: {}, relaxed: { topic: 0, format: 0, level: 0 } };
  const add = (m: Record<string, number>, k: string, n: number) => (m[k] = (m[k] ?? 0) + n);
  for (const c of combos) {
    if (matches(c, f)) out.total += c.count;
    if (matches(c, f, "topic")) {
      add(out.topics, c.topic, c.count);
      out.relaxed.topic += c.count;
    }
    if (matches(c, f, "format")) {
      add(out.formats, c.format, c.count);
      out.relaxed.format += c.count;
    }
    if (matches(c, f, "level")) {
      add(out.levels, c.level, c.count);
      out.relaxed.level += c.count;
    }
  }
  return out;
}

export interface Fallback {
  key: FilterKey;
  label: string;
  count: number;
}

const fallbackLabels: Record<FilterKey, string> = { level: "Any level", format: "Any format", topic: "All topics" };

/** One-click ways out of an empty result: relax one set filter at a time, only if that finds something. */
export function fallbacks(combos: PracticeCombo[], f: PracticeFilters): Fallback[] {
  const { relaxed } = facets(combos, f);
  return (["level", "format", "topic"] as const)
    .filter((k) => f[k] !== "" && relaxed[k] > 0)
    .map((k) => ({ key: k, label: fallbackLabels[k], count: relaxed[k] }));
}
