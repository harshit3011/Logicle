import { useCallback, useEffect, useState } from "react";
import type { DailyStats as Stats } from "../lib/api";
import { api } from "../lib/api";
import type { PlayRecord } from "../lib/history";
import { formatDuration } from "../lib/time";
import { Button, Spinner } from "./ui";

type Load = { status: "loading" } | { status: "ok"; data: Stats } | { status: "error" };

/** Everyone's results for the daily this record belongs to: percentile + score distribution. */
export function DailyStats({ record }: { record: PlayRecord }) {
  const [load, setLoad] = useState<Load>({ status: "loading" });

  const fetchStats = useCallback(async () => {
    setLoad({ status: "loading" });
    try {
      const data = await api.dailyStats({ date: record.date, score: record.score, time: record.timeSeconds });
      setLoad({ status: "ok", data });
    } catch {
      setLoad({ status: "error" });
    }
  }, [record.date, record.score, record.timeSeconds]);

  useEffect(() => {
    void fetchStats();
  }, [fetchStats]);

  return (
    <section aria-labelledby="daily-stats-h" className="rounded-md border border-border">
      <div className="flex items-center justify-between gap-3 border-b border-border bg-surface px-4 py-3">
        <h2 id="daily-stats-h" className="text-sm font-semibold">
          How everyone did{record.number !== undefined && <span className="font-normal text-muted"> · #{record.number}</span>}
        </h2>
        {load.status === "ok" && (
          <span className="text-sm text-muted">
            <span className="font-mono tabular text-fg">{load.data.stats.plays.toLocaleString("en")}</span>{" "}
            {load.data.stats.plays === 1 ? "player" : "players"}
          </span>
        )}
      </div>
      <div className="p-4">
        {load.status === "loading" && (
          <div className="flex items-center gap-2 text-sm text-muted">
            <Spinner /> Loading stats…
          </div>
        )}
        {load.status === "error" && (
          <div className="flex flex-wrap items-center gap-3 text-sm text-muted">
            Stats aren't available right now.
            <Button size="sm" onClick={fetchStats}>
              Try again
            </Button>
          </div>
        )}
        {load.status === "ok" && <StatsBody data={load.data} record={record} />}
      </div>
    </section>
  );
}

function StatsBody({ data, record }: { data: Stats; record: PlayRecord }) {
  const { stats, percentile } = data;
  if (stats.plays === 0) {
    return <p className="text-sm text-muted">You're one of the first to finish — check back later to see how you compare.</p>;
  }
  const rows = [...stats.score_distribution].reverse(); // best score on top
  const peak = Math.max(1, ...rows.map((b) => b.count));
  const noHints = stats.hint_distribution[0]?.count ?? 0;

  return (
    <div className="space-y-5">
      {percentile && (
        <p className="text-sm">
          You did better than{" "}
          <span className="font-mono text-base font-semibold tabular text-success">{Math.round(percentile.better_than)}%</span>{" "}
          of players <span className="text-muted">(score first, then time)</span>.
        </p>
      )}

      <dl className="grid grid-cols-3 gap-2 text-sm">
        <Fact label="Average score" value={`${stats.avg_score.toFixed(1)}/${stats.max_score}`} />
        <Fact label="Median time" value={formatDuration(stats.median_time_seconds)} />
        {data.format === "design" ? (
          <Fact label="No hints used" value={`${Math.round((noHints / stats.plays) * 100)}%`} />
        ) : (
          <Fact label="Perfect runs" value={`${Math.round(((stats.score_distribution.at(-1)?.count ?? 0) / stats.plays) * 100)}%`} />
        )}
      </dl>

      <div>
        <h3 className="mb-2 text-xs font-medium text-muted">Score distribution</h3>
        <ol className="space-y-1.5">
          {rows.map((b) => {
            const mine = b.value === record.score;
            const share = Math.round((b.count / stats.plays) * 100);
            return (
              <li
                key={b.value}
                className="grid grid-cols-[2.75rem_1fr] items-center gap-2"
                title={`${b.count} ${b.count === 1 ? "player" : "players"} · ${share}%`}
              >
                <span className={`text-right font-mono text-xs tabular ${mine ? "font-semibold text-fg" : "text-muted"}`}>
                  {b.value}/{stats.max_score}
                </span>
                <span className="flex items-center gap-2">
                  <span
                    className={`h-5 rounded-r-[4px] ${mine ? "bg-accent" : "bg-muted/35"}`}
                    style={{ width: b.count ? `max(4px, ${(b.count / peak) * 85}%)` : 0 }}
                  />
                  <span className={`font-mono text-xs tabular ${mine ? "text-fg" : "text-muted"}`}>
                    {b.count}
                    {mine && <span className="sr-only"> (your score)</span>}
                  </span>
                </span>
              </li>
            );
          })}
        </ol>
      </div>
    </div>
  );
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-md bg-surface px-3 py-2">
      <dt className="text-xs text-muted">{label}</dt>
      <dd className="mt-0.5 font-mono font-semibold tabular">{value}</dd>
    </div>
  );
}
