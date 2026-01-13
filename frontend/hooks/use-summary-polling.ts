import { useEffect, useRef, useState } from "react";
import { SummaryItem } from "@/types";

interface UseSummaryPollingArgs {
  summaries: SummaryItem[];
  refreshSummaries: () => Promise<void>;
  enabled?: boolean;
  pollInterval?: number;
  maxAttempts?: number;
  maxRepeats?: number;
}

const DEFAULT_POLL_INTERVAL = 4000;
const DEFAULT_MAX_ATTEMPTS = 20;
const DEFAULT_MAX_REPEATS = 8;

export const useSummaryPolling = ({
  summaries,
  refreshSummaries,
  enabled = true,
  pollInterval = DEFAULT_POLL_INTERVAL,
  maxAttempts = DEFAULT_MAX_ATTEMPTS,
  maxRepeats = DEFAULT_MAX_REPEATS,
}: UseSummaryPollingArgs) => {
  const [pollingDisabled, setPollingDisabled] = useState(false);
  const pollMetaRef = useRef({ attempts: 0, repeats: 0, lastKey: "" });

  useEffect(() => {
    if (!summaries.length || !enabled) return;
    if (pollingDisabled) return;

    const parseDate = (value?: string) => {
      if (!value) return 0;
      const d = new Date(value);
      return Number.isNaN(d.getTime()) ? 0 : d.getTime();
    };

    const latestCompletedAt = summaries
      .filter((summary) => summary.status === "completed")
      .reduce((max, summary) => Math.max(max, parseDate(summary.updated_at || summary.created_at)), 0);

    const activeSummaries = summaries.filter((summary) => {
      if (summary.status !== "pending" && summary.status !== "processing") return false;
      const updatedAt = parseDate(summary.updated_at || summary.created_at);
      return updatedAt >= latestCompletedAt;
    });

    if (activeSummaries.length === 0) return;

    const intervalId = setInterval(async () => {
      const active = summaries.filter((summary) => {
        if (summary.status !== "pending" && summary.status !== "processing") return false;
        const updatedAt = parseDate(summary.updated_at || summary.created_at);
        return updatedAt >= latestCompletedAt;
      });

      if (active.length === 0) {
        setPollingDisabled(true);
        clearInterval(intervalId);
        return;
      }

      const statusKey = active
        .map((summary) => `${summary.id}:${summary.status}`)
        .sort()
        .join("|");

      if (statusKey === pollMetaRef.current.lastKey) {
        pollMetaRef.current.repeats += 1;
      } else {
        pollMetaRef.current.repeats = 0;
        pollMetaRef.current.lastKey = statusKey;
      }

      pollMetaRef.current.attempts += 1;

      if (
        pollMetaRef.current.attempts >= maxAttempts ||
        pollMetaRef.current.repeats >= maxRepeats
      ) {
        setPollingDisabled(true);
        clearInterval(intervalId);
        return;
      }

      await refreshSummaries();
    }, pollInterval);

    return () => clearInterval(intervalId);
  }, [refreshSummaries, summaries, pollingDisabled, enabled, pollInterval, maxAttempts, maxRepeats]);

  const resetPolling = () => {
    setPollingDisabled(false);
    pollMetaRef.current = { attempts: 0, repeats: 0, lastKey: "" };
  };

  return {
    pollingDisabled,
    resetPolling,
  };
};
