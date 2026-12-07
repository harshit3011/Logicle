import type { ReactNode } from "react";
import { useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router";
import { usePageTitle } from "../../lib/brand";
import { IssueHeader } from "../../components/IssueHeader";
import { Button, ErrorBox, Label, Segmented, Spinner } from "../../components/ui";
import type { Challenge, Format, Level, Topic } from "../../lib/api";
import { ApiError, api } from "../../lib/api";
import { practiceHistory } from "../../lib/history";
import type { FilterKey, PracticeCombo, PracticeFilters } from "../../lib/practice";
import { facets, fallbacks } from "../../lib/practice";
import { recentChallengeIds } from "../../lib/profile";
import { readJSON, removeKey, usePersistentState } from "../../lib/storage";
import { utcToday } from "../../lib/time";
import { DesignGame } from "../design/DesignGame";
import { gameKey } from "../game/common";
import { QuizGame } from "../quiz/QuizGame";

type AnyFormat = "" | Format;
type AnyLevel = "" | Level;

const formats: { value: AnyFormat; label: string }[] = [
  { value: "", label: "Any" },
  { value: "design", label: "Design" },
  { value: "quiz", label: "Quiz" },
];
const levels: { value: AnyLevel; label: string }[] = [
  { value: "", label: "Any" },
  { value: "junior", label: "Junior" },
  { value: "mid", label: "Mid" },
  { value: "senior", label: "Senior" },
];

/** v if it's one of the options, else "" (= any). */
const oneOf = <T extends string>(v: string | null, opts: { value: T }[]): T | "" =>
  opts.find((o) => o.value === v)?.value ?? "";

const practiceKey = (challenge: Challenge) => gameKey({ mode: "practice", date: "", challenge });
const isDone = (c: Challenge | null) => !!c && readJSON<{ phase?: string } | null>(practiceKey(c), null)?.phase === "done";

/** How many recent practice challenges to avoid repeating (the API accepts up to 50). */
const AVOID_RECENT = 40;

export function PracticePage() {
  usePageTitle("Practice");
  const [params, setParams] = useSearchParams();
  const topic = params.get("topic") ?? "";
  const format: AnyFormat = oneOf(params.get("format"), formats);
  const level: AnyLevel = oneOf(params.get("level"), levels);

  const [current, setCurrent] = usePersistentState<Challenge | null>("practice:current:v1", () => null);
  const [finishedId, setFinishedId] = useState<string | null>(() => (isDone(current) ? current!.id : null));
  const [topics, setTopics] = useState<Topic[] | null>(null);
  const [showFilters, setShowFilters] = useState(!current);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null); // real failures only (network, 5xx)
  const [empty, setEmpty] = useState(false); // nothing matches the filters (yet): not an error
  const [notice, setNotice] = useState<string | null>(null);
  const [combos, setCombos] = useState<PracticeCombo[] | null>(null);
  // Bumped per fetched challenge so a repeat of the same id still remounts as a fresh game.
  const [round, setRound] = useState(0);

  const filters: PracticeFilters = { topic, format, level };
  const counts = combos ? facets(combos, filters) : null;

  const loadAvailability = () => api.practiceAvailability().then((r) => setCombos(r.combos), () => setCombos(null));
  useEffect(() => {
    api.topics().then((r) => setTopics(r.topics), () => setTopics([]));
    void loadAvailability();
  }, []);

  /** Nothing matches: show the empty state and drop the old challenge so it can't look like a result. */
  function showEmpty() {
    if (current) removeKey(practiceKey(current));
    setCurrent(null);
    setFinishedId(null);
    setNotice(null);
    setError(null);
    setEmpty(true);
    setShowFilters(true);
  }

  // When the filters change to a combination with nothing in it, say so right away and clear the
  // old challenge. On first load, a challenge already in progress is kept.
  const total = counts?.total;
  const filterKey = `${topic}|${format}|${level}`;
  const seenFilters = useRef<string | null>(null);
  useEffect(() => {
    if (total === undefined) return;
    const changed = seenFilters.current !== null && seenFilters.current !== filterKey;
    seenFilters.current = filterKey;
    if (total > 0) setEmpty(false);
    else if (changed || !current) showEmpty();
  }, [filterKey, total]);

  function filterParams(f: PracticeFilters) {
    const next = new URLSearchParams(params);
    for (const k of ["topic", "format", "level"] as const) {
      if (f[k]) next.set(k, f[k]);
      else next.delete(k);
    }
    return next;
  }

  function setFilter(key: FilterKey, value: string) {
    setParams(filterParams({ ...filters, [key]: value }), { replace: true });
  }

  /** A fallback relaxes one filter and loads a challenge straight away. */
  function relax(key: FilterKey) {
    const relaxed = { ...filters, [key]: "" };
    setParams(filterParams(relaxed), { replace: true });
    void nextChallenge(relaxed);
  }

  async function nextChallenge(filters: PracticeFilters = { topic, format, level }) {
    setBusy(true);
    setError(null);
    setEmpty(false);
    setNotice(null);
    // Avoid recent repeats; if the filters are exhausted, allow repeats (but not the same one twice in a row).
    const recent = recentChallengeIds(practiceHistory(), AVOID_RECENT);
    const skipCurrent = current ? [current.id] : [];
    const attempts = [[...new Set([...skipCurrent, ...recent])], skipCurrent, []];
    try {
      for (let i = 0; i < attempts.length; i++) {
        try {
          const { challenge } = await api.practice({ ...filters, exclude: attempts[i] });
          if (current) removeKey(practiceKey(current));
          removeKey(practiceKey(challenge)); // a repeat starts fresh, never as an old finished game
          setCurrent(challenge);
          setFinishedId(null);
          setRound((r) => r + 1);
          if (i > 0) setNotice("You've played every challenge matching these filters recently, so this is a repeat.");
          setShowFilters(false);
          window.scrollTo({ top: 0 });
          return;
        } catch (e) {
          const retry = e instanceof ApiError && e.status === 404 && i < attempts.length - 1;
          if (!retry) throw e;
        }
      }
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) {
        showEmpty();
        void loadAvailability(); // the counts were stale (e.g. the day rolled over)
      } else {
        setError(e instanceof ApiError ? e.message : "Something went wrong. Please try again.");
      }
    } finally {
      setBusy(false);
    }
  }

  const selectedTopic = topics?.find((t) => t.slug === topic);
  const finished = !!current && finishedId === current.id;

  return (
    <div className="space-y-6">
      <section aria-label="Practice filters" className="rounded-md border border-border">
        <div className="flex flex-wrap items-center gap-2 bg-surface px-4 py-3">
          <h1 className="mr-1 text-base font-semibold">Practice</h1>
          <Label color={selectedTopic?.color}>
            {selectedTopic ? `${selectedTopic.emoji} ${selectedTopic.name}` : "All topics"}
          </Label>
          <Label>{format || "any format"}</Label>
          <Label>{level || "any level"}</Label>
          {current && (
            <Button
              variant="invisible"
              size="sm"
              className="ml-auto"
              aria-expanded={showFilters}
              onClick={() => setShowFilters((v) => !v)}
            >
              {showFilters ? "Hide filters" : "Filters"}
            </Button>
          )}
        </div>

        {showFilters && (
          <div className="space-y-4 border-t border-border p-4">
            <div>
              <h2 className="mb-2 text-xs font-medium text-muted">Topic</h2>
              {topics === null ? (
                <Spinner />
              ) : (
                <div role="radiogroup" aria-label="Topic" className="flex flex-wrap gap-2">
                  <TopicOption selected={!topic} count={counts?.relaxed.topic} onSelect={() => setFilter("topic", "")}>
                    All topics
                  </TopicOption>
                  {topics.map((t) => (
                    <TopicOption
                      key={t.slug}
                      color={t.color}
                      selected={topic === t.slug}
                      count={counts ? (counts.topics[t.slug] ?? 0) : undefined}
                      onSelect={() => setFilter("topic", t.slug)}
                    >
                      <span aria-hidden>{t.emoji}</span> {t.name}
                    </TopicOption>
                  ))}
                </div>
              )}
            </div>
            <div className="flex flex-wrap gap-x-6 gap-y-4">
              <div>
                <h2 className="mb-2 text-xs font-medium text-muted">Format</h2>
                <Segmented
                  label="Format"
                  value={format}
                  options={withCounts(formats, counts?.formats, counts?.relaxed.format)}
                  onChange={(v) => setFilter("format", v)}
                />
              </div>
              <div>
                <h2 className="mb-2 text-xs font-medium text-muted">Level</h2>
                <Segmented
                  label="Level"
                  value={level}
                  options={withCounts(levels, counts?.levels, counts?.relaxed.level)}
                  onChange={(v) => setFilter("level", v)}
                />
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <Button variant="primary" onClick={() => void nextChallenge()} disabled={busy || empty}>
                {busy && <Spinner className="border-t-on-accent" />}
                {current ? "New challenge with these filters" : "Start practicing"}
              </Button>
              <span className="text-sm text-muted">Unlimited rounds. Practice never affects your daily streak.</span>
            </div>
          </div>
        )}
      </section>

      {error && <ErrorBox title="Couldn't load a challenge" message={error} onRetry={() => void nextChallenge()} />}
      {empty && !error && (
        <EmptyState
          what={describeFilters(filters, selectedTopic?.name)}
          fallbacks={combos ? fallbacks(combos, filters) : []}
          busy={busy}
          onRelax={relax}
        />
      )}
      {notice && (
        <p role="status" className="rounded-md border border-attention/50 bg-attention/10 px-4 py-2.5 text-sm">
          {notice}
        </p>
      )}

      {current && (
        <div className="space-y-6">
          <IssueHeader challenge={current} done={finished} opened="practice round" />
          {current.format === "design" ? (
            <DesignGame key={`${current.id}:${round}`} challenge={current} mode="practice" date={utcToday()} onFinished={() => setFinishedId(current.id)} />
          ) : (
            <QuizGame key={`${current.id}:${round}`} challenge={current} mode="practice" date={utcToday()} onFinished={() => setFinishedId(current.id)} />
          )}
          <div className="flex flex-wrap items-center gap-3 border-t border-border pt-4">
            <Button variant={finished ? "primary" : "default"} onClick={() => void nextChallenge()} disabled={busy}>
              {busy && <Spinner />}
              {finished ? "Next challenge" : "Skip this one"}
            </Button>
            {!finished && <span className="text-sm text-muted">Skipping doesn't record a result.</span>}
          </div>
        </div>
      )}
    </div>
  );
}

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** "OS & Concurrency · Quiz · Mid", or null when no filter is set. */
function describeFilters(f: PracticeFilters, topicName?: string): string | null {
  const parts = [f.topic ? (topicName ?? f.topic) : "", cap(f.format), cap(f.level)].filter(Boolean);
  return parts.length ? parts.join(" · ") : null;
}

/** Adds a count to each option label and dims options with no results. "Any" gets the relaxed count. */
function withCounts<T extends string>(opts: { value: T; label: string }[], by?: Record<string, number>, any?: number) {
  if (!by) return opts;
  return opts.map((o) => {
    const n = o.value ? (by[o.value] ?? 0) : (any ?? 0);
    return {
      value: o.value,
      dimmed: n === 0,
      label: (
        <>
          {o.label} <Count n={n} />
        </>
      ),
    };
  });
}

function Count({ n }: { n: number }) {
  return (
    <span className="ml-0.5 font-mono text-[11px] tabular text-muted" aria-label={`${n} available`}>
      {n}
    </span>
  );
}

function EmptyState({
  what,
  fallbacks,
  busy,
  onRelax,
}: {
  what: string | null;
  fallbacks: { key: FilterKey; label: string; count: number }[];
  busy: boolean;
  onRelax: (key: FilterKey) => void;
}) {
  return (
    <section role="status" aria-label="No challenges" className="rounded-md border border-border bg-surface p-4 text-sm">
      <p className="font-medium text-fg">{what ? `Nothing here yet for ${what}.` : "Nothing to practise yet."}</p>
      <p className="mt-1 text-muted">Practice unlocks a challenge the day after it's been the daily.</p>
      {fallbacks.length > 0 && (
        <div className="mt-3 flex flex-wrap gap-2">
          {fallbacks.map((f) => (
            <Button key={f.key} size="sm" disabled={busy} onClick={() => onRelax(f.key)}>
              {f.label} <Count n={f.count} />
            </Button>
          ))}
        </div>
      )}
    </section>
  );
}

function TopicOption({
  selected,
  color,
  count,
  onSelect,
  children,
}: {
  selected: boolean;
  color?: string;
  /** Results for this topic with the other filters; undefined while loading. Zero dims the chip (still clickable). */
  count?: number;
  onSelect: () => void;
  children: ReactNode;
}) {
  const dimmed = count === 0 && !selected;
  return (
    <button type="button" role="radio" aria-checked={selected} onClick={onSelect} className={`rounded-full ${dimmed ? "opacity-50" : ""}`}>
      <Label
        color={selected ? (color ?? "var(--accent)") : undefined}
        className={`h-7 px-3 text-[13px] ${selected ? "" : "hover:border-muted hover:text-fg"}`}
      >
        {children}
        {count !== undefined && <Count n={count} />}
      </Label>
    </button>
  );
}
