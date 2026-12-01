import type { PlayRecord } from "../lib/history";
import { DailyStats } from "./DailyStats";
import { ResultCard } from "./ResultCard";

/** What a finished game shows: the merged-PR results card, plus everyone's stats for a daily. */
export function Outcome({ record, streak, note }: { record: PlayRecord; streak?: number; note?: string }) {
  return (
    <div className="space-y-6">
      <ResultCard record={record} streak={record.mode === "daily" ? streak : undefined} note={note} />
      {record.mode === "daily" && <DailyStats record={record} />}
    </div>
  );
}
