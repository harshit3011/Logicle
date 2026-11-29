import { useState } from "react";
import { BulbIcon, CheckIcon, ClockIcon, CrossIcon } from "../../components/icons";
import { Markdown } from "../../components/Markdown";
import { ResultCard } from "../../components/ResultCard";
import { Button, ErrorBox, Spinner } from "../../components/ui";
import type { Reveal } from "../../lib/api";
import { api } from "../../lib/api";
import { deviceId } from "../../lib/device";
import type { PlayRecord } from "../../lib/history";
import { saveRecord } from "../../lib/history";
import { usePersistentState } from "../../lib/storage";
import { formatDuration, useNow } from "../../lib/time";
import type { GameProps } from "../game/common";
import { elapsedSeconds, errorMessage, gameKey, isAlreadyPlayed } from "../game/common";

interface DesignState {
  phase: "intro" | "playing" | "review" | "done";
  startedAt?: number; // epoch ms — persisted, so the timer survives refresh
  timeSeconds?: number; // frozen at Push
  hints: string[];
  notes: string;
  reveal?: Reveal;
  covered: number[];
  record?: PlayRecord;
  note?: string;
}

const initial = (): DesignState => ({ phase: "intro", hints: [], notes: "", covered: [] });

export function DesignGame(props: GameProps & { streak?: number }) {
  const { challenge, mode, date, number, onFinished } = props;
  const [s, set] = usePersistentState<DesignState>(gameKey(props), initial);
  const [busy, setBusy] = useState<"hint" | "reveal" | "submit" | null>(null);
  const [error, setError] = useState<string | null>(null);
  const now = useNow(s.phase === "playing" ? 1000 : 60_000);
  const hintCount = challenge.hint_count ?? 3;

  const elapsed =
    s.timeSeconds ?? (s.startedAt ? elapsedSeconds(s.startedAt, now) : 0);

  async function unlockHint() {
    setBusy("hint");
    setError(null);
    try {
      const h = await api.hint(challenge.id, s.hints.length + 1);
      set((p) => ({ ...p, hints: [...p.hints, h.hint].slice(0, hintCount) }));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(null);
    }
  }

  async function push() {
    const timeSeconds = elapsedSeconds(s.startedAt ?? Date.now());
    setBusy("reveal");
    setError(null);
    try {
      const reveal = await api.reveal(challenge.id);
      set((p) => ({ ...p, phase: "review", timeSeconds, reveal }));
      window.scrollTo({ top: 0, behavior: "smooth" });
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(null);
    }
  }

  async function submit() {
    if (!s.reveal || s.timeSeconds === undefined) return;
    setBusy("submit");
    setError(null);
    const marks = s.reveal.key_points.map((_, i) => s.covered.includes(i));
    const base: PlayRecord = {
      mode, date, number, challengeId: challenge.id, title: challenge.title, topic: challenge.topic,
      format: "design", score: s.covered.length, maxScore: s.reveal.key_points.length,
      timeSeconds: s.timeSeconds, hintsUsed: s.hints.length, marks, finishedAt: new Date().toISOString(),
    };
    let note: string | undefined;
    try {
      const res = await api.submit({
        device_id: deviceId(), challenge_id: challenge.id, mode, time_seconds: s.timeSeconds,
        hints_used: s.hints.length, covered_key_points: [...s.covered].sort((a, b) => a - b),
      });
      base.score = res.score;
      base.maxScore = res.max_score;
    } catch (e) {
      if (!isAlreadyPlayed(e)) {
        setError(errorMessage(e));
        setBusy(null);
        return;
      }
      note = "This device already submitted today's daily — showing your local result.";
    }
    saveRecord(base);
    set((p) => ({ ...p, phase: "done", record: base, note }));
    onFinished?.(base);
    setBusy(null);
  }

  const toggle = (i: number) =>
    set((p) => ({ ...p, covered: p.covered.includes(i) ? p.covered.filter((x) => x !== i) : [...p.covered, i] }));

  if (s.phase === "intro") {
    return (
      <div className="space-y-4">
        <p className="text-muted">
          An open-ended design prompt. Think it through (or sketch notes), unlock up to {hintCount} hints if you get
          stuck, then <span className="font-semibold text-fg">Push</span> to compare with the reference answer and tick the
          key points you covered.
        </p>
        <Button variant="primary" size="lg" onClick={() => set((p) => ({ ...p, phase: "playing", startedAt: Date.now() }))}>
          Start the clock
        </Button>
      </div>
    );
  }

  const reviewing = s.phase === "review" || s.phase === "done";

  return (
    <div className="space-y-6">
      {s.phase === "done" && s.record && <ResultCard record={s.record} streak={props.streak} note={s.note} />}

      {!reviewing && <Markdown>{challenge.prompt_md}</Markdown>}

      {!reviewing && (
        <section aria-label="Hints" className="space-y-3">
          {s.hints.map((h, i) => (
            <div key={i} className="rounded-md border border-attention/40 bg-attention/10 p-3 text-sm">
              <p className="mb-1 inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wide text-attention">
                <BulbIcon /> Hint {i + 1}
              </p>
              <p>{h}</p>
            </div>
          ))}
          {s.hints.length < hintCount && (
            <Button onClick={unlockHint} disabled={busy !== null}>
              {busy === "hint" ? <Spinner /> : <BulbIcon className="text-attention" />}
              Unlock hint {s.hints.length + 1} of {hintCount}
            </Button>
          )}
        </section>
      )}

      {!reviewing && (
        <label className="block">
          <span className="mb-1.5 block text-sm font-medium">Scratchpad</span>
          <textarea
            value={s.notes}
            onChange={(e) => {
              const notes = e.target.value;
              set((p) => ({ ...p, notes }));
            }}
            rows={8}
            placeholder="Requirements, estimates, components, trade-offs… (stays on this device)"
            className="block w-full resize-y rounded-md border border-border bg-surface p-3 font-mono text-sm leading-relaxed placeholder:text-muted focus:border-accent focus:outline-none"
          />
        </label>
      )}

      {reviewing && s.reveal && (
        <>
          <section aria-label="Key points" className="overflow-hidden rounded-md border border-border">
            <div className="flex items-center justify-between border-b border-border bg-surface px-4 py-2.5">
              <h2 className="text-sm font-semibold">
                {s.phase === "done" ? "Key points" : "Which key points did you cover?"}
              </h2>
              <span className="font-mono text-sm tabular text-muted">
                {s.covered.length}/{s.reveal.key_points.length}
              </span>
            </div>
            <ul className="divide-y divide-border">
              {s.reveal.key_points.map((kp, i) => {
                const on = s.covered.includes(i);
                return (
                  <li key={i}>
                    <label
                      className={`flex cursor-pointer items-start gap-3 px-4 py-3 text-sm ${s.phase === "done" ? "cursor-default" : "hover:bg-surface"}`}
                    >
                      {s.phase === "done" ? (
                        on ? (
                          <CheckIcon className="mt-0.5 shrink-0 text-success" />
                        ) : (
                          <CrossIcon className="mt-0.5 shrink-0 text-muted" />
                        )
                      ) : (
                        <input
                          type="checkbox"
                          checked={on}
                          onChange={() => toggle(i)}
                          className="mt-0.5 h-4 w-4 shrink-0 accent-[var(--success)]"
                        />
                      )}
                      <span className={s.phase === "done" && !on ? "text-muted" : ""}>{kp}</span>
                    </label>
                  </li>
                );
              })}
            </ul>
            {s.phase === "review" && (
              <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border bg-surface px-4 py-3">
                <span className="text-sm text-muted">Be honest — it's your streak.</span>
                <Button variant="primary" onClick={submit} disabled={busy !== null}>
                  {busy === "submit" && <Spinner />} Submit score
                </Button>
              </div>
            )}
          </section>

          <details className="group rounded-md border border-border" open={s.phase === "review"}>
            <summary className="cursor-pointer select-none px-4 py-2.5 text-sm font-semibold">Reference answer</summary>
            <div className="border-t border-border p-4">
              <Markdown>{s.reveal.reference_md}</Markdown>
            </div>
          </details>
          <details className="rounded-md border border-border">
            <summary className="cursor-pointer select-none px-4 py-2.5 text-sm font-semibold">The prompt</summary>
            <div className="border-t border-border p-4">
              <Markdown>{challenge.prompt_md}</Markdown>
            </div>
          </details>
          {s.notes.trim() && (
            <details className="rounded-md border border-border">
              <summary className="cursor-pointer select-none px-4 py-2.5 text-sm font-semibold">Your notes</summary>
              <pre className="whitespace-pre-wrap border-t border-border p-4 font-mono text-sm">{s.notes}</pre>
            </details>
          )}
        </>
      )}

      {error && <ErrorBox title="That didn't work" message={error} />}

      {s.phase === "playing" && (
        // Sticky action bar: thumb-reachable on phones.
        <div className="sticky bottom-0 -mx-4 border-t border-border bg-canvas/95 px-4 py-3 backdrop-blur sm:mx-0 sm:rounded-md sm:border">
          <div className="flex items-center justify-between gap-3">
            <span className="inline-flex items-center gap-2 font-mono text-lg tabular" aria-label="Elapsed time">
              <ClockIcon className="text-muted" />
              {formatDuration(elapsed)}
            </span>
            <span className="hidden text-sm text-muted sm:inline">
              {s.hints.length}/{hintCount} hints
            </span>
            <Button variant="primary" size="lg" onClick={push} disabled={busy !== null}>
              {busy === "reveal" && <Spinner />} Push
            </Button>
          </div>
        </div>
      )}
      {reviewing && s.phase === "review" && (
        <p className="font-mono text-sm tabular text-muted">Time: {formatDuration(elapsed)}</p>
      )}
    </div>
  );
}
