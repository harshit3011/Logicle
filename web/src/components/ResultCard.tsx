import { useState } from "react";
import type { PlayRecord } from "../lib/history";
import { copyText, shareGrid, shareText, xIntentUrl } from "../lib/share";
import { formatDuration } from "../lib/time";
import { CheckIcon, ClockIcon, CopyIcon, DoneIcon, FlameIcon, ShareIcon, BulbIcon } from "./icons";
import { Button } from "./ui";

/** Results card styled like a merged pull request, with the Wordle-style share block. */
export function ResultCard({ record, streak, note }: { record: PlayRecord; streak?: number; note?: string }) {
  const text = shareText({
    number: record.mode === "daily" ? record.number : undefined,
    topic: record.topic,
    format: record.format,
    timeSeconds: record.timeSeconds,
    score: record.score,
    maxScore: record.maxScore,
    hintsUsed: record.hintsUsed,
    marks: record.marks,
  });
  const [copied, setCopied] = useState<"idle" | "ok" | "fail">("idle");
  const canNativeShare = typeof navigator !== "undefined" && "share" in navigator;
  const unit = record.format === "design" ? "key points" : "correct";

  async function onCopy() {
    setCopied((await copyText(text)) ? "ok" : "fail");
    setTimeout(() => setCopied("idle"), 2000);
  }

  return (
    <section aria-label="Result" className="overflow-hidden rounded-md border border-border">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-border bg-surface px-4 py-3">
        <span className="inline-flex h-7 items-center gap-1.5 rounded-full bg-done px-3 text-sm font-medium text-on-accent">
          <DoneIcon /> Merged
        </span>
        <span className="font-mono text-sm tabular">
          {record.score}/{record.maxScore} {unit}
        </span>
      </div>

      <div className="space-y-4 p-4">
        <dl className="flex flex-wrap gap-x-5 gap-y-1 text-sm text-muted">
          <div className="inline-flex items-center gap-1.5">
            <ClockIcon />
            <dt className="sr-only">Time</dt>
            <dd className="font-mono tabular text-fg">{formatDuration(record.timeSeconds)}</dd>
          </div>
          {record.format === "design" && (
            <div className="inline-flex items-center gap-1.5">
              <BulbIcon />
              <dt className="sr-only">Hints</dt>
              <dd>
                {record.hintsUsed} hint{record.hintsUsed === 1 ? "" : "s"}
              </dd>
            </div>
          )}
          {streak !== undefined && streak > 0 && (
            <div className="inline-flex items-center gap-1.5">
              <FlameIcon className="text-attention" />
              <dt className="sr-only">Streak</dt>
              <dd>
                <span className="font-mono tabular text-fg">{streak}</span>-day streak
              </dd>
            </div>
          )}
        </dl>

        <p className="text-3xl leading-none tracking-[0.15em]" aria-label="Result grid">
          {shareGrid(record.format, record.marks, record.hintsUsed)}
        </p>

        <pre className="overflow-x-auto whitespace-pre rounded-md border border-border bg-surface p-3 font-mono text-[13px] leading-relaxed">
          {text}
        </pre>

        <div className="flex flex-wrap gap-2">
          <Button variant="primary" onClick={onCopy} aria-live="polite">
            {copied === "ok" ? <CheckIcon /> : <CopyIcon />}
            {copied === "ok" ? "Copied" : copied === "fail" ? "Copy failed" : "Copy result"}
          </Button>
          <a
            href={xIntentUrl(text)}
            target="_blank"
            rel="noreferrer noopener"
            className="inline-flex h-9 items-center justify-center gap-2 rounded-md border border-border bg-surface-2 px-4 text-sm font-medium hover:border-muted"
          >
            Share on X
          </a>
          {canNativeShare && (
            <Button onClick={() => navigator.share({ text }).catch(() => {})}>
              <ShareIcon /> Share…
            </Button>
          )}
        </div>
        {note && <p className="text-sm text-muted">{note}</p>}
      </div>
    </section>
  );
}
