import { useEffect, useRef, useState } from "react";
import { SummaryItem } from "@/types";

export type PollingStopReason =
  | "completed"
  | "max_attempts"
  | "max_repeats"
  | "no_active"
  | null;

interface UseSummaryPollingArgs {
  summaries: SummaryItem[];
  refreshSummaries: () => Promise<void>;
  enabled?: boolean;
  pollInterval?: number;
  maxAttempts?: number;
  maxRepeats?: number;
  onPollingStop?: (reason: PollingStopReason) => void;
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
  onPollingStop,
}: UseSummaryPollingArgs) => {
  const [pollingDisabled, setPollingDisabled] = useState(false);
  const [pollingStopReason, setPollingStopReason] = useState<PollingStopReason>(null);
  const [pollAttempts, setPollAttempts] = useState(0);
  const pollMetaRef = useRef({ attempts: 0, repeats: 0, lastKey: "" });

  const stopPolling = (reason: PollingStopReason) => {
    setPollingDisabled(true);
    setPollingStopReason(reason);
    onPollingStop?.(reason);
  };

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
        stopPolling("completed");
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
      setPollAttempts(pollMetaRef.current.attempts);

      if (pollMetaRef.current.attempts >= maxAttempts) {
        stopPolling("max_attempts");
        clearInterval(intervalId);
        return;
      }

      if (pollMetaRef.current.repeats >= maxRepeats) {
        stopPolling("max_repeats");
        clearInterval(intervalId);
        return;
      }

      await refreshSummaries();
    }, pollInterval);

    return () => clearInterval(intervalId);
  }, [refreshSummaries, summaries, pollingDisabled, enabled, pollInterval, maxAttempts, maxRepeats]);

  const resetPolling = () => {
    setPollingDisabled(false);
    setPollingStopReason(null);
    setPollAttempts(0);
    pollMetaRef.current = { attempts: 0, repeats: 0, lastKey: "" };
  };

  // Check if there are active summaries still processing
  const hasActiveSummaries = summaries.some(
    (s) => s.status === "pending" || s.status === "processing"
  );

  // User-friendly message for polling status
  const getPollingMessage = (): string | null => {
    if (!pollingDisabled) return null;

    switch (pollingStopReason) {
      case "max_attempts":
        return "Auto-refresh stopped (timeout). Click refresh to check status.";
      case "max_repeats":
        return "Status unchanged for a while. Click refresh to check updates.";
      case "completed":
        return null; // No message needed when completed normally
      default:
        return null;
    }
  };

  return {
    pollingDisabled,
    pollingStopReason,
    pollAttempts,
    maxAttempts,
    hasActiveSummaries,
    pollingMessage: getPollingMessage(),
    resetPolling,
  };
};
