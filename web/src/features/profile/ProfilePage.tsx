import type { PointerEvent as ReactPointerEvent } from "react";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router";
import { usePageTitle } from "../../lib/brand";
import { FlameIcon } from "../../components/icons";
import { Label, StatTile, TopicChip } from "../../components/ui";
import type { Topic } from "../../lib/api";
import { api } from "../../lib/api";
import type { PlayRecord } from "../../lib/history";
import { dailyHistory, practiceHistory, streaks } from "../../lib/history";
import type { HeatCell } from "../../lib/profile";
import { averageRatio, heatmap, profileToday, recentPlays, scoreRatio, topicStats } from "../../lib/profile";
import { formatDuration, shortDate, utcToday } from "../../lib/time";

const pctText = (r: number | null) => (r === null ? "—" : `${Math.round(r * 100)}%`);

export function ProfilePage() {
  usePageTitle("Profile");
  const data = useMemo(() => {
    const daily = dailyHistory();
    const dailies = Object.values(daily);
    const practice = practiceHistory();
    const all = [...dailies, ...practice];
    const today = profileToday(utcToday(), all);
    return {
      daily,
      dailies,
      practice,
      all,
      today,
      streak: streaks(Object.keys(daily), today),
      heat: heatmap(daily, today),
      topics: topicStats(all),
      recent: recentPlays(all, 8),
    };
  }, []);

  const [allTopics, setAllTopics] = useState<Topic[]>([]);
  useEffect(() => {
    api.topics().then((r) => setAllTopics(r.topics), () => {});
  }, []);
  const untried = allTopics.filter((t) => !data.topics.some((s) => s.topic.slug === t.slug));

  return (
    <div className="space-y-8">
      <header>
        <h1 className="text-[22px] font-semibold sm:text-[26px]">Your profile</h1>
        <p className="mt-1 text-sm text-muted">Stored only in this browser — no account needed.</p>
      </header>

      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <StatTile
          label="Current streak"
          value={
            <span className="inline-flex items-center gap-1.5">
              {data.streak.current}
              {data.streak.current > 0 && <FlameIcon className="text-attention" width={20} height={20} />}
            </span>
          }
          sub={data.streak.current === 1 ? "day" : "days"}
        />
        <StatTile label="Longest streak" value={data.streak.longest} sub={data.streak.longest === 1 ? "day" : "days"} />
        <StatTile label="Dailies played" value={data.dailies.length} sub={`+ ${data.practice.length} practice`} />
        <StatTile label="Daily avg score" value={pctText(averageRatio(data.dailies))} sub="of key points / answers" />
      </div>

      <section aria-labelledby="heat-h" className="space-y-3">
        <h2 id="heat-h" className="text-sm font-semibold">
          {data.heat.played} {data.heat.played === 1 ? "daily" : "dailies"} in the last year
        </h2>
        <HeatmapGrid weeks={data.heat.weeks} months={data.heat.months} played={data.heat.played} />
      </section>

      <section aria-labelledby="topics-h" className="space-y-3">
        <h2 id="topics-h" className="text-sm font-semibold">By topic</h2>
        {data.topics.length === 0 ? (
          <Empty />
        ) : (
          <ul className="divide-y divide-border rounded-md border border-border">
            {data.topics.map((t) => (
              <li key={t.topic.slug} className="space-y-2 px-4 py-3">
                <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                  <TopicChip topic={t.topic} />
                  <span className="text-sm text-muted">
                    <span className="font-mono tabular text-fg">{t.plays}</span> {t.plays === 1 ? "play" : "plays"} · avg{" "}
                    <span className="font-mono tabular text-fg">{pctText(t.avgRatio)}</span> · best{" "}
                    <span className="font-mono tabular text-fg">{pctText(t.bestRatio)}</span> ·{" "}
                    <span className="font-mono tabular">{formatDuration(t.avgTimeSeconds)}</span>
                  </span>
                </div>
                <div className="h-1.5 rounded-full bg-surface-2" aria-hidden>
                  <div className="h-full rounded-full bg-accent" style={{ width: `${Math.max(2, t.avgRatio * 100)}%` }} />
                </div>
              </li>
            ))}
          </ul>
        )}
        {untried.length > 0 && (
          <div className="flex flex-wrap items-center gap-2 pt-1 text-sm text-muted">
            <span>Not tried yet:</span>
            {untried.map((t) => (
              <Link key={t.slug} to={`/practice?topic=${encodeURIComponent(t.slug)}`} className="rounded-full hover:brightness-125">
                <TopicChip topic={t} />
              </Link>
            ))}
          </div>
        )}
      </section>

      {data.recent.length > 0 && (
        <section aria-labelledby="recent-h" className="space-y-3">
          <h2 id="recent-h" className="text-sm font-semibold">Recent activity</h2>
          <ul className="divide-y divide-border rounded-md border border-border">
            {data.recent.map((r) => (
              <RecentRow key={r.finishedAt + r.challengeId} r={r} />
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

function Empty() {
  return (
    <div className="rounded-md border border-dashed border-border px-4 py-8 text-center text-sm text-muted">
      Nothing here yet. Play <Link to="/" className="text-accent hover:underline">today's challenge</Link> or{" "}
      <Link to="/practice" className="text-accent hover:underline">practice</Link> to fill this in.
    </div>
  );
}

function RecentRow({ r }: { r: PlayRecord }) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1.5 px-4 py-3 text-sm">
      <span className="w-14 shrink-0 font-mono text-xs text-muted tabular">{shortDate(r.date)}</span>
      <span className="min-w-0 flex-1 truncate font-medium">
        {r.mode === "daily" && r.number !== undefined && <span className="mr-1 font-normal text-muted">#{r.number}</span>}
        {r.title}
      </span>
      <span className="flex items-center gap-2">
        <Label>{r.mode}</Label>
        <span className="font-mono tabular">
          {r.score}/{r.maxScore}
        </span>
      </span>
    </li>
  );
}

const CELL = 11; // px
const GAP = 3; // px
const DAY_LABELS = ["", "Mon", "", "Wed", "", "Fri", ""];

function HeatmapGrid({ weeks, months, played }: { weeks: HeatCell[][]; months: { col: number; label: string }[]; played: number }) {
  const scroller = useRef<HTMLDivElement>(null);
  const [tip, setTip] = useState<{ cell: HeatCell; x: number; y: number } | null>(null);

  // Most recent weeks are on the right; start scrolled there on narrow screens.
  useLayoutEffect(() => {
    const el = scroller.current;
    if (el) el.scrollLeft = el.scrollWidth;
  }, []);

  function show(e: ReactPointerEvent<HTMLElement>, cell: HeatCell) {
    const box = scroller.current!.parentElement!.getBoundingClientRect();
    const r = e.currentTarget.getBoundingClientRect();
    setTip({ cell, x: r.left - box.left + r.width / 2, y: r.top - box.top });
  }

  const width = weeks.length * (CELL + GAP);
  return (
    <div className="relative rounded-md border border-border p-3 sm:p-4">
      <div className="flex gap-2">
        <div aria-hidden className="shrink-0 pt-[18px] text-[10px] leading-none text-muted">
          {DAY_LABELS.map((d, i) => (
            <div key={i} style={{ height: CELL + GAP }} className="flex items-center">
              {d}
            </div>
          ))}
        </div>
        <div ref={scroller} className="overflow-x-auto pb-1" onPointerLeave={() => setTip(null)} onScroll={() => setTip(null)}>
          <div style={{ width }} className="relative">
            <div aria-hidden className="relative h-[18px] text-[10px] leading-none text-muted">
              {months.map((m) => (
                <span key={m.col} className="absolute top-0" style={{ left: m.col * (CELL + GAP) }}>
                  {m.label}
                </span>
              ))}
            </div>
            <div
              role="img"
              aria-label={`Daily activity heatmap: ${played} dailies played in the last year. Darker means a higher score.`}
              className="flex"
              style={{ gap: GAP }}
            >
              {weeks.map((col, w) => (
                <div key={w} className="flex flex-col" style={{ gap: GAP }}>
                  {col.map((cell) => (
                    <span
                      key={cell.date}
                      onPointerEnter={(e) => !cell.future && show(e, cell)}
                      onPointerDown={(e) => !cell.future && show(e, cell)}
                      className={`block rounded-[2px] ${cell.future ? "" : `heat-${cell.level}`} ${
                        tip?.cell.date === cell.date ? "outline outline-1 outline-fg" : ""
                      }`}
                      style={{ width: CELL, height: CELL }}
                    />
                  ))}
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      <div aria-hidden className="mt-3 flex items-center justify-end gap-1.5 text-[11px] text-muted">
        <span className="mr-1">Missed</span>
        <span className="heat-0 rounded-[2px]" style={{ width: CELL, height: CELL }} />
        <span className="ml-2 mr-1">Low score</span>
        {[1, 2, 3, 4].map((l) => (
          <span key={l} className={`heat-${l} rounded-[2px]`} style={{ width: CELL, height: CELL }} />
        ))}
        <span className="ml-1">High</span>
      </div>

      {tip && (
        <div
          role="tooltip"
          className="pointer-events-none absolute z-10 -translate-x-1/2 -translate-y-full whitespace-nowrap rounded-md border border-border bg-surface-2 px-2.5 py-1.5 text-xs shadow-lg"
          style={{ left: tip.x, top: tip.y - 6 }}
        >
          <span className="text-muted">{shortDate(tip.cell.date)} · </span>
          {tip.cell.record ? (
            <>
              {tip.cell.record.number !== undefined && <span className="text-muted">#{tip.cell.record.number} </span>}
              {tip.cell.record.topic.emoji} {tip.cell.record.topic.name} ·{" "}
              <span className="font-mono tabular">
                {tip.cell.record.score}/{tip.cell.record.maxScore} ({Math.round(scoreRatio(tip.cell.record) * 100)}%)
              </span>
            </>
          ) : (
            "no daily played"
          )}
        </div>
      )}
    </div>
  );
}
