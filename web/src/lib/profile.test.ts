import { describe, expect, it } from "vitest";
import type { PlayRecord } from "./history";
import { averageRatio, heatLevel, heatmap, profileToday, recentChallengeIds, topicStats } from "./profile";

const db = { slug: "databases", name: "Databases", emoji: "🗄️", color: "#bf8700" };
const net = { slug: "networking", name: "Networking", emoji: "🌐", color: "#1a7f37" };

function rec(p: Partial<PlayRecord>): PlayRecord {
  return {
    mode: "daily", date: "2026-12-07", challengeId: "databases-001", title: "t", topic: db, format: "quiz",
    score: 3, maxScore: 5, timeSeconds: 100, hintsUsed: 0, marks: [], finishedAt: "2026-12-07T10:00:00Z", ...p,
  };
}

describe("heatmap", () => {
  it("lays out Sunday-first weeks ending with today's week", () => {
    // 2026-12-10 is a Thursday.
    const h = heatmap({ "2026-12-10": rec({ date: "2026-12-10", score: 5 }), "2026-12-06": rec({ date: "2026-12-06", score: 0 }) }, "2026-12-10", 3);
    expect(h.weeks).toHaveLength(3);
    expect(h.weeks.every((w) => w.length === 7)).toBe(true);
    expect(h.weeks[0]![0]!.date).toBe("2026-11-22"); // a Sunday
    const last = h.weeks[2]!;
    expect(last[0]!.date).toBe("2026-12-06");
    expect(last[0]!.level).toBe(1); // played, 0/5 still shows
    expect(last[4]!.level).toBe(4);
    expect(last[5]!.future).toBe(true);
    expect(last[3]!.level).toBe(0);
    expect(h.played).toBe(2);
  });

  it("labels months on the column where they start and drops a cramped first label", () => {
    const h = heatmap({}, "2027-01-14", 8);
    // Columns start 2026-11-22: Nov, (Nov 29), Dec 6 → "Dec" at col 2 is too close to "Nov" at col 0.
    expect(h.months.map((m) => m.label)).toEqual(["Dec", "Jan"]);
    expect(h.months[0]!.col).toBe(2);
  });

  it("maps score ratios to levels", () => {
    expect([0, 0.25, 0.4, 0.6, 0.8, 1].map(heatLevel)).toEqual([1, 1, 2, 3, 4, 4]);
  });
});

describe("topic stats", () => {
  it("aggregates per topic, most played first", () => {
    const s = topicStats([
      rec({ score: 5 }),
      rec({ score: 0, timeSeconds: 200, mode: "practice" }),
      rec({ topic: net, score: 4, maxScore: 4 }),
    ]);
    expect(s.map((t) => t.topic.slug)).toEqual(["databases", "networking"]);
    expect(s[0]).toMatchObject({ plays: 2, avgRatio: 0.5, bestRatio: 1, avgTimeSeconds: 150 });
    expect(averageRatio([])).toBeNull();
    expect(averageRatio([rec({ score: 5 }), rec({ score: 0 })])).toBe(0.5);
  });
});

describe("helpers", () => {
  it("never puts today before a recorded date", () => {
    expect(profileToday("2026-12-01", [rec({ date: "2026-12-10" })])).toBe("2026-12-10");
    expect(profileToday("2026-12-11", [rec({ date: "2026-12-10" })])).toBe("2026-12-11");
  });

  it("lists distinct recent challenge ids", () => {
    const ids = recentChallengeIds(
      [
        rec({ challengeId: "a", finishedAt: "2026-12-01T00:00:00Z" }),
        rec({ challengeId: "b", finishedAt: "2026-12-03T00:00:00Z" }),
        rec({ challengeId: "a", finishedAt: "2026-12-04T00:00:00Z" }),
        rec({ challengeId: "c", finishedAt: "2026-12-02T00:00:00Z" }),
      ],
      2,
    );
    expect(ids).toEqual(["a", "b"]);
  });
});
