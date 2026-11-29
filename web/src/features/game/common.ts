import type { Challenge } from "../../lib/api";
import { ApiError } from "../../lib/api";
import type { PlayRecord } from "../../lib/history";

export interface GameProps {
  challenge: Challenge;
  mode: "daily" | "practice";
  /** Daily date (or today's UTC date for practice). */
  date: string;
  number?: number;
  /** Called once a result is recorded (submitted, or already on the server). */
  onFinished?: (r: PlayRecord) => void;
}

/** localStorage key for in-progress game state; scoped so a new day never resumes an old game. */
export function gameKey(p: Pick<GameProps, "mode" | "date" | "challenge">): string {
  return p.mode === "daily" ? `game:daily:${p.date}:${p.challenge.id}` : `game:practice:${p.challenge.id}`;
}

export const elapsedSeconds = (startedAt: number, now = Date.now()) => Math.max(1, Math.round((now - startedAt) / 1000));

export function errorMessage(e: unknown): string {
  if (e instanceof ApiError) return e.message;
  return "Something went wrong. Please try again.";
}

export const isAlreadyPlayed = (e: unknown) => e instanceof ApiError && e.code === "already_played";
