import type { Format, Topic } from "./api";
import { APP_NAME, SITE_URL } from "./brand";
import { formatDuration } from "./time";

export const SQUARE = { hit: "🟩", miss: "⬛", wrong: "🟥", hint: "🟨" } as const;

export interface ShareInput {
  number?: number; // daily number; undefined for practice
  topic: Topic;
  format: Format;
  timeSeconds: number;
  score: number;
  maxScore: number;
  hintsUsed: number;
  /** design: covered flag per key point; quiz: correct flag per question */
  marks: boolean[];
  url?: string;
}

/** Design: key points (🟩 covered / ⬛ missed) then one 🟨 per hint. Quiz: 🟩 correct / 🟥 wrong. */
export function shareGrid(format: Format, marks: boolean[], hintsUsed: number): string {
  if (format === "quiz") return marks.map((m) => (m ? SQUARE.hit : SQUARE.wrong)).join("");
  return marks.map((m) => (m ? SQUARE.hit : SQUARE.miss)).join("") + SQUARE.hint.repeat(hintsUsed);
}

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;

/**
 * Wordle-style share text:
 *
 *   Logicle #42 · 🗄️ Databases · 18:32        Logicle #43 · 🌐 Networking · Quiz
 *   🟩🟩⬛🟩🟩🟨                                🟩🟩🟥🟩🟩  4/5 · 1:47
 *   4/5 key points · 1 hint                    https://…
 *   https://…
 */
export function shareText(i: ShareInput): string {
  const label = i.number === undefined ? `${APP_NAME} Practice` : `${APP_NAME} #${i.number}`;
  const topic = `${i.topic.emoji} ${i.topic.name}`;
  const grid = shareGrid(i.format, i.marks, i.hintsUsed);
  const url = i.url ?? SITE_URL;
  const time = formatDuration(i.timeSeconds);
  if (i.format === "quiz") {
    return [`${label} · ${topic} · Quiz`, `${grid}  ${i.score}/${i.maxScore} · ${time}`, url].join("\n");
  }
  return [
    `${label} · ${topic} · ${time}`,
    grid,
    `${i.score}/${i.maxScore} key points · ${plural(i.hintsUsed, "hint")}`,
    url,
  ].join("\n");
}

/** X (Twitter) web intent with the text prefilled. */
export function xIntentUrl(text: string): string {
  return `https://x.com/intent/post?text=${encodeURIComponent(text)}`;
}

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    // Fallback for non-secure contexts / older browsers.
    try {
      const ta = document.createElement("textarea");
      ta.value = text;
      ta.setAttribute("readonly", "");
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      const ok = document.execCommand("copy");
      document.body.removeChild(ta);
      return ok;
    } catch {
      return false;
    }
  }
}
