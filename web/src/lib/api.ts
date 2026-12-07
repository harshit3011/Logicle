import type { PracticeCombo } from "./practice";

// Typed client for the Logicle API. Shapes mirror internal/game and internal/httpapi.

export type Format = "design" | "quiz";
export type Level = "junior" | "mid" | "senior";

export interface Topic {
  slug: string;
  name: string;
  emoji: string;
  color: string;
}

export interface Question {
  n: number; // 1-based
  prompt: string;
  kind: "mcq" | "short";
  options?: string[];
}

export interface Challenge {
  id: string;
  slug: string;
  title: string;
  topic: Topic;
  format: Format;
  level: Level;
  tags: string[];
  estimated_minutes: number;
  prompt_md: string;
  hint_count?: number;
  key_point_count?: number;
  questions?: Question[];
  max_score: number;
}

export interface Daily {
  number: number;
  date: string; // YYYY-MM-DD (UTC)
  track: string;
  resets_at: string; // RFC 3339
  server_time: string; // RFC 3339; used to correct client clock skew in countdowns
  challenge: Challenge;
  tomorrow: { date: string; number: number; topics: Topic[] };
}

export interface Reveal {
  reference_md: string;
  key_points: string[];
}

export interface AnswerCheck {
  n: number;
  correct: boolean;
  answer: string;
  explanation: string;
}

export interface ResultRequest {
  device_id: string;
  challenge_id: string;
  mode: "daily" | "practice";
  time_seconds: number;
  hints_used?: number;
  covered_key_points?: number[];
  answers?: (string | null)[];
}

export interface ResultResponse {
  id: number;
  mode: "daily" | "practice";
  date: string;
  score: number;
  max_score: number;
  hints_used: number;
  time_seconds: number;
  number?: number;
  track?: string;
  correct?: boolean[];
}

export interface StatsBucket {
  value: number;
  count: number;
}

export interface DailyStats {
  date: string;
  number: number;
  track: string;
  challenge_id: string;
  format: Format;
  stats: {
    plays: number;
    max_score: number;
    avg_score: number;
    avg_time_seconds: number;
    median_time_seconds: number;
    score_distribution: StatsBucket[];
    hint_distribution: StatsBucket[];
  };
  /** Present when score+time were sent and someone has played. better_than is 0-100. */
  percentile: { score: number; time_seconds: number; better_than: number } | null;
}

export interface PracticeFilters {
  topic?: string;
  format?: Format | "";
  level?: Level | "";
  exclude?: string[];
}

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields?: Record<string, string>,
    public details?: Record<string, unknown>,
  ) {
    super(message);
  }
}

// Same origin: the Go binary serves both this app and the API (Vite proxies /api in dev).
async function request<T>(method: "GET" | "POST", path: string, body?: unknown): Promise<T> {
  return (await requestWithHeaders<T>(method, path, body)).data;
}

async function requestWithHeaders<T>(
  method: "GET" | "POST",
  path: string,
  body?: unknown,
): Promise<{ data: T; headers: Headers }> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "network", "Can't reach the server. Check your connection and try again.");
  }
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    const e = data?.error;
    throw new ApiError(res.status, e?.code ?? "unknown", e?.message ?? `Request failed (${res.status})`, e?.fields, e?.details);
  }
  return { data: data as T, headers: res.headers };
}

/**
 * Server clock minus client clock, in ms, so countdowns hit the real reset even if the device
 * clock is off. Uses the HTTP Date header plus Age (time spent in a CDN or browser cache), which
 * stay correct for cached and revalidated responses; the body's server_time is only a fallback.
 */
export function clockSkewMs(headers: Headers, serverTime: string, now = Date.now()): number {
  const date = Date.parse(headers.get("Date") ?? "");
  if (!Number.isNaN(date)) {
    const age = Number(headers.get("Age") ?? 0);
    return date + (Number.isFinite(age) ? age * 1000 : 0) - now;
  }
  const t = Date.parse(serverTime);
  return Number.isNaN(t) ? 0 : t - now;
}

const enc = encodeURIComponent;

function query(params: Record<string, string | number | undefined>): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== "") q.set(k, String(v));
  const s = q.toString();
  return s ? `?${s}` : "";
}

export const api = {
  daily: async (): Promise<{ daily: Daily; skewMs: number }> => {
    const { data, headers } = await requestWithHeaders<Daily>("GET", "/api/daily");
    return { daily: data, skewMs: clockSkewMs(headers, data.server_time) };
  },
  dailyStats: (p: { date?: string; score?: number; time?: number } = {}) =>
    request<DailyStats>("GET", `/api/daily/stats${query(p)}`),
  practice: (f: PracticeFilters = {}) =>
    request<{ challenge: Challenge }>(
      "GET",
      `/api/practice${query({ topic: f.topic, format: f.format, level: f.level, exclude: f.exclude?.join(",") })}`,
    ),
  practiceAvailability: () =>
    request<{ date: string; combos: PracticeCombo[] }>("GET", "/api/practice/availability"),
  topics: () => request<{ topics: Topic[] }>("GET", "/api/topics"),
  challenge: (id: string) => request<{ challenge: Challenge }>("GET", `/api/challenges/${enc(id)}`),
  hint: (id: string, n: number) =>
    request<{ n: number; hint: string; hint_count: number }>("GET", `/api/challenges/${enc(id)}/hint/${n}`),
  reveal: (id: string) => request<Reveal>("POST", `/api/challenges/${enc(id)}/reveal`),
  answer: (id: string, n: number, answer: string) =>
    request<AnswerCheck>("POST", `/api/challenges/${enc(id)}/quiz/${n}/answer`, { answer }),
  submit: (r: ResultRequest) => request<ResultResponse>("POST", "/api/results", r),
};
