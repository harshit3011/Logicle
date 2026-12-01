// Pure derivations over local play history for the profile page (kept out of components for tests).
import type { Topic } from "./api";
import type { PlayRecord } from "./history";
import { addDays } from "./time";

export type HeatLevel = 0 | 1 | 2 | 3 | 4;

export const scoreRatio = (r: Pick<PlayRecord, "score" | "maxScore">) => (r.maxScore > 0 ? r.score / r.maxScore : 0);

/** Played days get 1-4 by score (so a 0/5 day still differs from a missed one); 0 = not played. */
export function heatLevel(ratio: number): Exclude<HeatLevel, 0> {
  if (ratio <= 0.25) return 1;
  if (ratio <= 0.5) return 2;
  if (ratio <= 0.75) return 3;
  return 4;
}

export interface HeatCell {
  date: string;
  level: HeatLevel;
  record?: PlayRecord;
  future: boolean;
}

export interface Heatmap {
  /** Columns are weeks (Sunday first), oldest first; the last column contains today. */
  weeks: HeatCell[][];
  months: { col: number; label: string }[];
  played: number;
}

const monthLabel = (date: string) =>
  new Date(date + "T00:00:00Z").toLocaleDateString("en", { month: "short", timeZone: "UTC" });

/** Contribution-graph layout of daily results for the `weeks` weeks ending with today's week. */
export function heatmap(daily: Record<string, PlayRecord>, today: string, weeks = 53): Heatmap {
  const dow = new Date(today + "T00:00:00Z").getUTCDay();
  const start = addDays(today, -(dow + 7 * (weeks - 1)));
  const cols: HeatCell[][] = [];
  const months: Heatmap["months"] = [];
  let played = 0;
  for (let w = 0; w < weeks; w++) {
    const col: HeatCell[] = [];
    for (let d = 0; d < 7; d++) {
      const date = addDays(start, w * 7 + d);
      const record = date <= today ? daily[date] : undefined;
      if (record) played++;
      col.push({ date, record, level: record ? heatLevel(scoreRatio(record)) : 0, future: date > today });
    }
    // Label a column when its Sunday starts a new month (or for the first column).
    const first = col[0]!.date;
    const prev = cols.at(-1)?.[0]?.date;
    if (!prev || prev.slice(0, 7) !== first.slice(0, 7)) months.push({ col: w, label: monthLabel(first) });
    cols.push(col);
  }
  // The first label is only a partial month; drop it if it would collide with the next one.
  const [m0, m1] = months;
  if (m0 && m1 && m1.col - m0.col < 3) months.shift();
  return { weeks: cols, months, played };
}

export interface TopicStat {
  topic: Topic;
  plays: number;
  avgRatio: number;
  bestRatio: number;
  avgTimeSeconds: number;
}

/** Per-topic aggregates over every play (daily and practice), most played first. */
export function topicStats(records: PlayRecord[]): TopicStat[] {
  const by = new Map<string, { topic: Topic; plays: number; ratio: number; best: number; time: number }>();
  for (const r of records) {
    const a = by.get(r.topic.slug) ?? { topic: r.topic, plays: 0, ratio: 0, best: 0, time: 0 };
    const ratio = scoreRatio(r);
    a.plays++;
    a.ratio += ratio;
    a.best = Math.max(a.best, ratio);
    a.time += r.timeSeconds;
    by.set(r.topic.slug, a);
  }
  return [...by.values()]
    .map((a) => ({
      topic: a.topic,
      plays: a.plays,
      avgRatio: a.ratio / a.plays,
      bestRatio: a.best,
      avgTimeSeconds: Math.round(a.time / a.plays),
    }))
    .sort((x, y) => y.plays - x.plays || y.avgRatio - x.avgRatio || x.topic.name.localeCompare(y.topic.name));
}

/** Most recent plays first. */
export function recentPlays(records: PlayRecord[], n: number): PlayRecord[] {
  return [...records].sort((a, b) => b.finishedAt.localeCompare(a.finishedAt)).slice(0, n);
}

/** Mean score ratio, or null with no plays. */
export function averageRatio(records: PlayRecord[]): number | null {
  return records.length ? records.reduce((s, r) => s + scoreRatio(r), 0) / records.length : null;
}

/** Latest of the client's UTC date and any recorded date, so a skewed device clock never hides plays. */
export function profileToday(clientToday: string, records: PlayRecord[]): string {
  return records.reduce((max, r) => (r.date > max ? r.date : max), clientToday);
}

/** Distinct challenge ids, most recently played first — used to avoid repeats in practice. */
export function recentChallengeIds(records: PlayRecord[], limit: number): string[] {
  const out: string[] = [];
  for (const r of recentPlays(records, records.length)) {
    if (!out.includes(r.challengeId)) out.push(r.challengeId);
    if (out.length >= limit) break;
  }
  return out;
}
