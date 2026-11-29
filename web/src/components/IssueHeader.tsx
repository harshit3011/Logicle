import type { Challenge } from "../lib/api";
import { DoneIcon, OpenIcon } from "./icons";
import { Label, TopicChip } from "./ui";

/** Challenge header styled like an issue: "#42 Title", state badge, "opened today", label chips. */
export function IssueHeader({
  challenge,
  number,
  done,
  opened = "opened today",
}: {
  challenge: Challenge;
  number?: number;
  done?: boolean;
  opened?: string;
}) {
  return (
    <header className="border-b border-border pb-4">
      <h1 className="text-[22px] font-semibold leading-tight sm:text-[26px]">
        {number !== undefined && <span className="mr-2 font-normal text-muted">#{number}</span>}
        {challenge.title}
      </h1>
      <div className="mt-3 flex flex-wrap items-center gap-x-2 gap-y-2 text-sm text-muted">
        {done ? (
          <span className="inline-flex h-7 items-center gap-1.5 rounded-full bg-done px-3 text-sm font-medium text-on-accent">
            <DoneIcon /> Closed
          </span>
        ) : (
          <span className="inline-flex h-7 items-center gap-1.5 rounded-full bg-success px-3 text-sm font-medium text-on-accent">
            <OpenIcon /> Open
          </span>
        )}
        <span>{opened}</span>
        <span aria-hidden>·</span>
        <TopicChip topic={challenge.topic} />
        <Label>{challenge.format === "design" ? "design" : "quiz"}</Label>
        <Label>{challenge.level}</Label>
        <span className="font-mono text-xs tabular">~{challenge.estimated_minutes} min</span>
      </div>
    </header>
  );
}
