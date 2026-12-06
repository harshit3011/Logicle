import { describe, expect, it } from "vitest";
import { streaks } from "./history";
import { shareGrid, shareText, xIntentUrl } from "./share";
import { addDays, formatCountdown, formatDuration } from "./time";
import { APP_NAME, SITE_URL } from "./brand";
import { clockSkewMs } from "./api";

const db = { slug: "databases", name: "Databases", emoji: "🗄️", color: "#bf8700" };
const net = { slug: "networking", name: "Networking", emoji: "🌐", color: "#1a7f37" };

describe("share text", () => {
  it("formats a design result like the spec", () => {
    const text = shareText({
      number: 42, topic: db, format: "design", timeSeconds: 18 * 60 + 32,
      score: 4, maxScore: 5, hintsUsed: 1, marks: [true, true, false, true, true], url: "https://x.test",
    });
    expect(text).toBe(`${APP_NAME} #42 · 🗄️ Databases · 18:32\n🟩🟩⬛🟩🟩🟨\n4/5 key points · 1 hint\nhttps://x.test`);
  });

  it("formats a quiz result like the spec", () => {
    const text = shareText({
      number: 43, topic: net, format: "quiz", timeSeconds: 107,
      score: 4, maxScore: 5, hintsUsed: 0, marks: [true, true, false, true, true],
    });
    expect(text).toBe(`${APP_NAME} #43 · 🌐 Networking · Quiz\n🟩🟩🟥🟩🟩  4/5 · 1:47\n${SITE_URL}`);
  });

  it("pluralizes hints and labels practice", () => {
    const text = shareText({ topic: db, format: "design", timeSeconds: 60, score: 0, maxScore: 5, hintsUsed: 0, marks: [] });
    expect(text.startsWith(`${APP_NAME} Practice · `)).toBe(true);
    expect(text).toContain("0 hints");
    expect(shareGrid("design", [false], 3)).toBe("⬛🟨🟨🟨");
  });

  it("builds an X intent URL", () => {
    expect(xIntentUrl("a b\n#1")).toBe("https://x.com/intent/post?text=a%20b%0A%231");
  });
});

describe("streaks", () => {
  it("counts the current run from today or yesterday", () => {
    expect(streaks(["2026-12-05", "2026-12-06", "2026-12-07"], "2026-12-07")).toEqual({ current: 3, longest: 3 });
    // Today not played yet: streak still alive from yesterday.
    expect(streaks(["2026-12-05", "2026-12-06"], "2026-12-07")).toEqual({ current: 2, longest: 2 });
    // Missed yesterday: streak broken.
    expect(streaks(["2026-12-05"], "2026-12-07")).toEqual({ current: 0, longest: 1 });
  });

  it("finds the longest run across gaps and month boundaries", () => {
    const dates = ["2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02", "2027-01-05", "2027-01-06"];
    expect(streaks(dates, "2027-01-06")).toEqual({ current: 2, longest: 4 });
    expect(streaks([], "2027-01-06")).toEqual({ current: 0, longest: 0 });
  });
});

describe("time", () => {
  it("formats durations", () => {
    expect(formatDuration(0)).toBe("0:00");
    expect(formatDuration(107)).toBe("1:47");
    expect(formatDuration(18 * 60 + 32)).toBe("18:32");
    expect(formatDuration(3723)).toBe("1:02:03");
  });
  it("formats countdowns", () => {
    expect(formatCountdown(5 * 3600_000 + 12 * 60_000 + 33_000)).toBe("05:12:33");
    expect(formatCountdown(2 * 86400_000 + 1000)).toBe("2d 00:00:01");
    expect(formatCountdown(-5)).toBe("00:00:00");
  });
  it("adds days in UTC", () => {
    expect(addDays("2026-12-31", 1)).toBe("2027-01-01");
    expect(addDays("2026-03-01", -1)).toBe("2026-02-28");
  });
});

describe("clockSkewMs", () => {
  const now = Date.parse("2026-12-07T10:00:00Z");
  it("uses Date plus Age, so CDN-cached responses stay correct", () => {
    const h = new Headers({ Date: "Mon, 07 Dec 2026 09:57:00 GMT", Age: "180" });
    expect(clockSkewMs(h, "2026-12-07T09:57:00Z", now)).toBe(0);
  });
  it("reports a device clock that runs behind", () => {
    const h = new Headers({ Date: "Mon, 07 Dec 2026 10:02:00 GMT" });
    expect(clockSkewMs(h, "", now)).toBe(120_000);
  });
  it("falls back to server_time without a Date header", () => {
    expect(clockSkewMs(new Headers(), "2026-12-07T10:00:05Z", now)).toBe(5_000);
    expect(clockSkewMs(new Headers(), "garbage", now)).toBe(0);
  });
});
