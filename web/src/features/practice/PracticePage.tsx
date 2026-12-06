import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { useSearchParams } from "react-router";
import { usePageTitle } from "../../lib/brand";
import { IssueHeader } from "../../components/IssueHeader";
import { Button, ErrorBox, Label, Segmented, Spinner } from "../../components/ui";
import type { Challenge, Format, Level, Topic } from "../../lib/api";
import { ApiError, api } from "../../lib/api";
import { practiceHistory } from "../../lib/history";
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
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  // Bumped per fetched challenge so a repeat of the same id still remounts as a fresh game.
  const [round, setRound] = useState(0);

  useEffect(() => {
    api.topics().then((r) => setTopics(r.topics), () => setTopics([]));
  }, []);

  function setFilter(key: "topic" | "format" | "level", value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    setParams(next, { replace: true });
  }

  async function nextChallenge() {
    setBusy(true);
    setError(null);
    setNotice(null);
    const filters = { topic, format, level };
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
      setError(
        e instanceof ApiError && e.status === 404
          ? "Nothing to practise for these filters yet. Challenges from daily topics unlock here the day after they've been the daily, so try widening the filters."
          : e instanceof ApiError
            ? e.message
            : "Something went wrong. Please try again.",
      );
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
                  <TopicOption selected={!topic} onSelect={() => setFilter("topic", "")}>
                    All topics
                  </TopicOption>
                  {topics.map((t) => (
                    <TopicOption key={t.slug} color={t.color} selected={topic === t.slug} onSelect={() => setFilter("topic", t.slug)}>
                      <span aria-hidden>{t.emoji}</span> {t.name}
                    </TopicOption>
                  ))}
                </div>
              )}
            </div>
            <div className="flex flex-wrap gap-x-6 gap-y-4">
              <div>
                <h2 className="mb-2 text-xs font-medium text-muted">Format</h2>
                <Segmented label="Format" value={format} options={formats} onChange={(v) => setFilter("format", v)} />
              </div>
              <div>
                <h2 className="mb-2 text-xs font-medium text-muted">Level</h2>
                <Segmented label="Level" value={level} options={levels} onChange={(v) => setFilter("level", v)} />
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <Button variant="primary" onClick={nextChallenge} disabled={busy}>
                {busy && <Spinner className="border-t-on-accent" />}
                {current ? "New challenge with these filters" : "Start practicing"}
              </Button>
              <span className="text-sm text-muted">Unlimited rounds. Practice never affects your daily streak.</span>
            </div>
          </div>
        )}
      </section>

      {error && <ErrorBox title="Couldn't load a challenge" message={error} />}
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
            <Button variant={finished ? "primary" : "default"} onClick={nextChallenge} disabled={busy}>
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

function TopicOption({
  selected,
  color,
  onSelect,
  children,
}: {
  selected: boolean;
  color?: string;
  onSelect: () => void;
  children: ReactNode;
}) {
  return (
    <button type="button" role="radio" aria-checked={selected} onClick={onSelect} className="rounded-full">
      <Label
        color={selected ? (color ?? "var(--accent)") : undefined}
        className={`h-7 px-3 text-[13px] ${selected ? "" : "hover:border-muted hover:text-fg"}`}
      >
        {children}
      </Label>
    </button>
  );
}
