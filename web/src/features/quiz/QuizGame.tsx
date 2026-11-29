import { useEffect, useRef, useState } from "react";
import { CheckIcon, CrossIcon } from "../../components/icons";
import { Markdown } from "../../components/Markdown";
import { ResultCard } from "../../components/ResultCard";
import { Button, ErrorBox, Spinner } from "../../components/ui";
import type { AnswerCheck, Question } from "../../lib/api";
import { api } from "../../lib/api";
import { deviceId } from "../../lib/device";
import type { PlayRecord } from "../../lib/history";
import { saveRecord } from "../../lib/history";
import { usePersistentState } from "../../lib/storage";
import { formatDuration, useNow } from "../../lib/time";
import type { GameProps } from "../game/common";
import { elapsedSeconds, errorMessage, gameKey, isAlreadyPlayed } from "../game/common";

const SOFT_LIMIT = 30; // seconds per question; a nudge, not a hard cutoff

interface QuizState {
  phase: "intro" | "playing" | "done";
  current: number; // 0-based
  qStartedAt?: number; // epoch ms for the current question — persisted, survives refresh
  durations: number[]; // seconds spent per answered question; total time is their sum
  answers: (string | null)[];
  checks: (AnswerCheck | null)[];
  record?: PlayRecord;
  note?: string;
}

const initial = (): QuizState => ({ phase: "intro", current: 0, durations: [], answers: [], checks: [] });

export function QuizGame(props: GameProps & { streak?: number }) {
  const { challenge, mode, date, number, onFinished } = props;
  const questions = challenge.questions ?? [];
  const [s, set] = usePersistentState<QuizState>(gameKey(props), initial);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [draft, setDraft] = useState("");
  const now = useNow(s.phase === "playing" ? 250 : 60_000);
  const nextRef = useRef<HTMLButtonElement>(null);

  const q: Question | undefined = questions[s.current];
  const check = s.checks[s.current] ?? null;
  const qElapsed = s.qStartedAt && !check ? (now - s.qStartedAt) / 1000 : (s.durations[s.current] ?? 0);
  const remaining = SOFT_LIMIT - qElapsed;
  const total = s.durations.reduce((a, b) => a + b, 0);

  async function answer(value: string) {
    if (!q || check || busy) return;
    setBusy(true);
    setError(null);
    const spent = elapsedSeconds(s.qStartedAt ?? Date.now());
    try {
      const res = await api.answer(challenge.id, q.n, value);
      set((p) => {
        const answers = [...p.answers];
        const checks = [...p.checks];
        const durations = [...p.durations];
        answers[p.current] = value === "" ? null : value;
        checks[p.current] = res;
        durations[p.current] = spent;
        return { ...p, answers, checks, durations };
      });
      setDraft("");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  }

  async function finish() {
    setBusy(true);
    setError(null);
    const timeSeconds = Math.max(1, total);
    const record: PlayRecord = {
      mode, date, number, challengeId: challenge.id, title: challenge.title, topic: challenge.topic,
      format: "quiz", score: s.checks.filter((c) => c?.correct).length, maxScore: questions.length,
      timeSeconds, hintsUsed: 0, marks: questions.map((_, i) => !!s.checks[i]?.correct),
      finishedAt: new Date().toISOString(),
    };
    let note: string | undefined;
    try {
      const res = await api.submit({
        device_id: deviceId(), challenge_id: challenge.id, mode, time_seconds: timeSeconds,
        answers: questions.map((_, i) => s.answers[i] ?? null),
      });
      record.score = res.score;
      record.maxScore = res.max_score;
      if (res.correct) record.marks = res.correct; // the server's grading is authoritative
    } catch (e) {
      if (!isAlreadyPlayed(e)) {
        setError(errorMessage(e));
        setBusy(false);
        return;
      }
      note = "This device already submitted today's daily — showing your local result.";
    }
    saveRecord(record);
    set((p) => ({ ...p, phase: "done", record, note }));
    onFinished?.(record);
    setBusy(false);
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function next() {
    if (s.current + 1 >= questions.length) {
      void finish();
      return;
    }
    set((p) => ({ ...p, current: p.current + 1, qStartedAt: Date.now() }));
  }

  // Keyboard: 1-6 picks an option, Enter moves on.
  useEffect(() => {
    if (s.phase !== "playing") return;
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (check && e.key === "Enter") {
        e.preventDefault();
        next();
      } else if (!check && q?.kind === "mcq") {
        const i = Number(e.key) - 1;
        const opt = q.options?.[i];
        if (opt !== undefined) void answer(opt);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  useEffect(() => {
    if (check) nextRef.current?.focus({ preventScroll: true });
  }, [check]);

  if (s.phase === "intro") {
    return (
      <div className="space-y-4">
        {challenge.prompt_md && <Markdown className="text-muted">{challenge.prompt_md}</Markdown>}
        <p className="text-muted">
          {questions.length} rapid-fire questions, ~{SOFT_LIMIT}s each. You'll see the explanation after every answer.
          Only time spent answering counts.
        </p>
        <Button variant="primary" size="lg" onClick={() => set((p) => ({ ...p, phase: "playing", qStartedAt: Date.now() }))}>
          Start quiz
        </Button>
      </div>
    );
  }

  if (s.phase === "done") {
    return (
      <div className="space-y-6">
        {s.record && <ResultCard record={s.record} streak={props.streak} note={s.note} />}
        <section aria-label="Review" className="space-y-3">
          <h2 className="text-sm font-semibold">Review</h2>
          {questions.map((qq, i) => {
            const c = s.checks[i];
            return (
              <details key={qq.n} className="rounded-md border border-border">
                <summary className="flex cursor-pointer select-none items-start gap-2 px-4 py-3 text-sm">
                  {c?.correct ? (
                    <CheckIcon className="mt-0.5 shrink-0 text-success" />
                  ) : (
                    <CrossIcon className="mt-0.5 shrink-0 text-danger" />
                  )}
                  <span className="line-clamp-2">{qq.prompt.replace(/```[\s\S]*?```/g, "[code]")}</span>
                </summary>
                <div className="space-y-2 border-t border-border p-4 text-sm">
                  <Markdown>{qq.prompt}</Markdown>
                  <p>
                    <span className="text-muted">Your answer: </span>
                    <span className={c?.correct ? "text-success" : "text-danger"}>{s.answers[i] ?? "—"}</span>
                  </p>
                  {!c?.correct && c && (
                    <p>
                      <span className="text-muted">Answer: </span>
                      <span className="text-success">{c.answer}</span>
                    </p>
                  )}
                  {c && <p className="text-muted">{c.explanation}</p>}
                </div>
              </details>
            );
          })}
        </section>
      </div>
    );
  }

  if (!q) return null;

  return (
    <div className="space-y-5">
      {/* Progress */}
      <div className="flex items-center justify-between gap-3">
        <ol className="flex gap-1.5" aria-label="Progress">
          {questions.map((qq, i) => {
            const c = s.checks[i];
            const color = c ? (c.correct ? "bg-success" : "bg-danger") : i === s.current ? "bg-accent" : "bg-surface-2";
            return <li key={qq.n} className={`h-2 w-8 rounded-full ${color}`} aria-label={`Question ${i + 1}`} />;
          })}
        </ol>
        <span className="font-mono text-sm tabular text-muted">
          {s.current + 1}/{questions.length} · {formatDuration(total + (check ? 0 : qElapsed))}
        </span>
      </div>

      {/* Soft timer */}
      <div>
        <div className="h-1 overflow-hidden rounded-full bg-surface-2">
          <div
            className={`h-full transition-[width] duration-200 ${remaining > 10 ? "bg-accent" : remaining > 0 ? "bg-attention" : "bg-danger"}`}
            style={{ width: `${Math.max(0, Math.min(100, (remaining / SOFT_LIMIT) * 100))}%` }}
          />
        </div>
        <p className={`mt-1 text-right font-mono text-xs tabular ${remaining > 0 ? "text-muted" : "text-danger"}`}>
          {check ? "answered" : remaining > 0 ? `${Math.ceil(remaining)}s` : "time's up — answer when ready"}
        </p>
      </div>

      <Markdown className="text-base">{q.prompt}</Markdown>

      {q.kind === "mcq" ? (
        <ul className="space-y-2">
          {q.options?.map((opt, i) => {
            const picked = s.answers[s.current] === opt;
            const isAnswer = check?.answer === opt;
            let cls = "border-border bg-surface hover:border-muted";
            if (check) {
              cls = isAnswer
                ? "border-success bg-success/15"
                : picked
                  ? "border-danger bg-danger/15"
                  : "border-border bg-surface opacity-60";
            }
            return (
              <li key={opt}>
                <button
                  type="button"
                  disabled={!!check || busy}
                  onClick={() => answer(opt)}
                  className={`flex w-full items-start gap-3 rounded-md border px-4 py-3 text-left text-sm transition-colors disabled:cursor-default ${cls}`}
                >
                  <kbd className="mt-px hidden font-mono text-xs text-muted sm:inline">{i + 1}</kbd>
                  <span className="flex-1">{opt}</span>
                  {check && isAnswer && <CheckIcon className="mt-0.5 text-success" />}
                  {check && picked && !isAnswer && <CrossIcon className="mt-0.5 text-danger" />}
                </button>
              </li>
            );
          })}
        </ul>
      ) : (
        <form
          className="flex flex-col gap-2 sm:flex-row"
          onSubmit={(e) => {
            e.preventDefault();
            if (draft.trim()) void answer(draft.trim());
          }}
        >
          <input
            value={check ? (s.answers[s.current] ?? "") : draft}
            onChange={(e) => setDraft(e.target.value)}
            disabled={!!check || busy}
            maxLength={200}
            autoFocus
            autoComplete="off"
            autoCapitalize="off"
            spellCheck={false}
            placeholder="Type your answer"
            aria-label="Your answer"
            className={`h-11 flex-1 rounded-md border bg-surface px-3 font-mono text-sm focus:border-accent focus:outline-none ${
              check ? (check.correct ? "border-success" : "border-danger") : "border-border"
            }`}
          />
          {!check && (
            <div className="flex gap-2">
              <Button type="submit" variant="primary" size="lg" disabled={busy || !draft.trim()} className="flex-1">
                {busy && <Spinner />} Submit
              </Button>
              <Button size="lg" disabled={busy} onClick={() => answer("")}>
                Skip
              </Button>
            </div>
          )}
        </form>
      )}

      {check && (
        <div
          className={`rounded-md border p-4 text-sm ${check.correct ? "border-success/40 bg-success/10" : "border-danger/40 bg-danger/10"}`}
          aria-live="polite"
        >
          <p className={`font-semibold ${check.correct ? "text-success" : "text-danger"}`}>
            {check.correct ? "Correct" : `Not quite — answer: ${check.answer}`}
          </p>
          <p className="mt-1">{check.explanation}</p>
        </div>
      )}

      {error && <ErrorBox title="That didn't work" message={error} onRetry={check ? finish : undefined} />}

      {check && (
        <div className="flex justify-end">
          <Button ref={nextRef} variant="primary" size="lg" onClick={next} disabled={busy}>
            {busy && <Spinner />}
            {s.current + 1 >= questions.length ? "See results" : "Next question"}
          </Button>
        </div>
      )}
    </div>
  );
}
