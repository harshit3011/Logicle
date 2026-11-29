// Local play history: drives "already played today", streaks, and (milestone 4) the profile page.
import type { Format, Topic } from "./api";
import { readJSON, writeJSON } from "./storage";
import { addDays } from "./time";

export interface PlayRecord {
  mode: "daily" | "practice";
  date: string; // UTC date of the play (the daily's date for daily mode)
  number?: number; // daily only
  challengeId: string;
  title: string;
  topic: Topic;
  format: Format;
  score: number;
  maxScore: number;
  timeSeconds: number;
  hintsUsed: number;
  marks: boolean[];
  finishedAt: string; // ISO timestamp
}

const DAILY_KEY = "history:daily:v1";
const PRACTICE_KEY = "history:practice:v1";
const MAX_PRACTICE = 500;

export function dailyHistory(): Record<string, PlayRecord> {
  return readJSON<Record<string, PlayRecord>>(DAILY_KEY, {});
}

export function practiceHistory(): PlayRecord[] {
  return readJSON<PlayRecord[]>(PRACTICE_KEY, []);
}

export function dailyRecord(date: string): PlayRecord | undefined {
  return dailyHistory()[date];
}

export function saveRecord(r: PlayRecord): void {
  if (r.mode === "daily") {
    const h = dailyHistory();
    if (!h[r.date]) writeJSON(DAILY_KEY, { ...h, [r.date]: r }); // first result for a day wins
  } else {
    writeJSON(PRACTICE_KEY, [r, ...practiceHistory()].slice(0, MAX_PRACTICE));
  }
}

/**
 * Daily streaks over played dates. The current streak counts back from today, or from yesterday
 * if today isn't played yet (so the streak isn't "lost" until a day is actually missed).
 */
export function streaks(playedDates: Iterable<string>, today: string): { current: number; longest: number } {
  const set = new Set(playedDates);
  let longest = 0;
  for (const d of set) {
    if (set.has(addDays(d, -1))) continue; // not the start of a run
    let len = 1;
    while (set.has(addDays(d, len))) len++;
    longest = Math.max(longest, len);
  }
  let current = 0;
  let cursor = set.has(today) ? today : addDays(today, -1);
  while (set.has(cursor)) {
    current++;
    cursor = addDays(cursor, -1);
  }
  return { current, longest };
}
