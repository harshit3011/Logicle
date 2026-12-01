import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { IssueHeader } from "../../components/IssueHeader";
import { Outcome } from "../../components/Outcome";
import { ErrorBox, Spinner, TopicChip } from "../../components/ui";
import type { Daily } from "../../lib/api";
import { ApiError, api } from "../../lib/api";
import { APP_NAME, usePageTitle } from "../../lib/brand";
import type { PlayRecord } from "../../lib/history";
import { dailyHistory, dailyRecord, streaks } from "../../lib/history";
import { readJSON } from "../../lib/storage";
import { formatCountdown, useNow } from "../../lib/time";
import { DesignGame } from "../design/DesignGame";
import { gameKey } from "../game/common";
import { QuizGame } from "../quiz/QuizGame";

type Load =
  | { status: "loading" }
  | { status: "ok"; daily: Daily; skewMs: number }
  | { status: "error"; error: ApiError };

export function TodayPage() {
  const [load, setLoad] = useState<Load>({ status: "loading" });
  usePageTitle(load.status === "ok" ? `#${load.daily.number} ${load.daily.challenge.title}` : undefined);

  const fetchDaily = useCallback(async () => {
    setLoad((l) => (l.status === "ok" ? l : { status: "loading" }));
    try {
      const daily = await api.daily();
      // Server clock minus client clock, so countdowns match the real reset even if the device is off.
      const skewMs = Date.parse(daily.server_time) - Date.now();
      setLoad({ status: "ok", daily, skewMs });
    } catch (e) {
      setLoad({ status: "error", error: e instanceof ApiError ? e : new ApiError(0, "unknown", String(e)) });
    }
  }, []);

  useEffect(() => {
    void fetchDaily();
  }, [fetchDaily]);

  if (load.status === "loading") {
    return (
      <div className="flex items-center gap-3 py-16 text-muted">
        <Spinner /> Loading today's challenge…
      </div>
    );
  }
  if (load.status === "error") {
    if (load.error.code === "not_launched") return <PreLaunch error={load.error} onLaunch={fetchDaily} />;
    return <ErrorBox title="Couldn't load today's challenge" message={load.error.message} onRetry={fetchDaily} />;
  }
  return <Today key={load.daily.date} daily={load.daily} skewMs={load.skewMs} onReset={fetchDaily} />;
}

function Today({ daily, skewMs, onReset }: { daily: Daily; skewMs: number; onReset: () => void }) {
  const [record, setRecord] = useState<PlayRecord | undefined>(() => dailyRecord(daily.date));
  const { challenge } = daily;
  const streak = streaks(Object.keys(dailyHistory()), daily.date).current;
  const props = { challenge, mode: "daily" as const, date: daily.date, number: daily.number, onFinished: setRecord, streak };

  // Played already but the game state is gone (e.g. partially cleared storage): show the result alone.
  const gameDone = readJSON<{ phase?: string } | null>(gameKey(props), null)?.phase === "done";

  return (
    <div className="space-y-6">
      <IssueHeader challenge={challenge} number={daily.number} done={!!record} />
      {record && !gameDone ? (
        <Outcome record={record} streak={streak} />
      ) : challenge.format === "design" ? (
        <DesignGame {...props} />
      ) : (
        <QuizGame {...props} />
      )}
      {record && (
        <Link
          to={`/practice?topic=${encodeURIComponent(challenge.topic.slug)}`}
          className="flex items-center justify-between gap-3 rounded-md border border-border px-4 py-3 text-sm hover:border-muted"
        >
          <span>
            Want more? <span className="text-muted">Practice more {challenge.topic.name} while you wait.</span>
          </span>
          <span aria-hidden className="text-accent">→</span>
        </Link>
      )}
      <UpNext daily={daily} skewMs={skewMs} onReset={onReset} />
    </div>
  );
}

function UpNext({ daily, skewMs, onReset }: { daily: Daily; skewMs: number; onReset: () => void }) {
  const now = useNow(1000) + skewMs;
  const left = Date.parse(daily.resets_at) - now;
  const fired = useRef(false);
  useEffect(() => {
    if (left <= 0 && !fired.current) {
      fired.current = true;
      // Small delay so CDN caches have rolled over too.
      setTimeout(onReset, 3000);
    }
  }, [left, onReset]);

  return (
    <aside className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-border bg-surface px-4 py-3 text-sm">
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-muted">Tomorrow</span>
        <span className="font-mono text-muted tabular">#{daily.tomorrow.number}</span>
        {daily.tomorrow.topics.map((t) => (
          <TopicChip key={t.slug} topic={t} />
        ))}
      </div>
      <div className="text-muted">
        next in <span className="font-mono text-fg tabular">{left > 0 ? formatCountdown(left) : "a moment…"}</span>
      </div>
    </aside>
  );
}

function PreLaunch({ error, onLaunch }: { error: ApiError; onLaunch: () => void }) {
  const [target] = useState(() => Date.now() + Number(error.details?.starts_in_seconds ?? 0) * 1000);
  const left = target - useNow(1000);
  useEffect(() => {
    if (left <= 0) onLaunch();
  }, [left, onLaunch]);
  return (
    <div className="space-y-4 py-10 text-center">
      <h1 className="text-2xl font-semibold">{APP_NAME} #1 drops soon</h1>
      <p className="font-mono text-4xl tabular">{formatCountdown(left)}</p>
      <p className="text-muted">
        First daily challenge: {String(error.details?.launch_date ?? "")} at 00:00 UTC. One challenge a day, same for
        everyone.
      </p>
    </div>
  );
}
