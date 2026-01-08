import { useEffect, useRef } from "react";
import { SubtitleData, SummaryStatus } from "@/types";

type UseSummaryStatusPollerArgs = {
  subtitles: SubtitleData[];
  fetchSummaryStatus: (summaryId: number, signal?: AbortSignal) => Promise<SummaryStatus>;
  onStatusUpdate: (videoId: string, status: SummaryStatus) => void;
  pollInterval?: number;
  timeoutMs?: number;
  maxFails?: number;
  enabled?: boolean;
};

type PollMeta = {
  failCount: number;
  iterationCount: number;
  repeatedCount: number;
  lastStatus: string | null;
  startedAt: number;
  inFlight: boolean;
  videoId: string;
};

const FINAL_STATES = ["completed", "failed", "error"];
const MAX_REPEATS = 8;

export const useSummaryStatusPoller = ({
  subtitles,
  fetchSummaryStatus,
  onStatusUpdate,
  pollInterval = 4000,
  timeoutMs = 600000,
  maxFails = 20,
  enabled = true,
}: UseSummaryStatusPollerArgs) => {
  const subtitlesRef = useRef(subtitles);
  const onStatusUpdateRef = useRef(onStatusUpdate);
  const fetchSummaryStatusRef = useRef(fetchSummaryStatus);
  const pollStateRef = useRef<Record<number, PollMeta>>({});
  const controllersRef = useRef<Record<number, AbortController>>({});

  useEffect(() => {
    subtitlesRef.current = subtitles;
  }, [subtitles]);

  useEffect(() => {
    onStatusUpdateRef.current = onStatusUpdate;
  }, [onStatusUpdate]);

  useEffect(() => {
    fetchSummaryStatusRef.current = fetchSummaryStatus;
  }, [fetchSummaryStatus]);

  useEffect(() => {
    if (!enabled) return;
    const maxIterations = Math.ceil(timeoutMs / pollInterval);

    const pollOnce = () => {
      const current = subtitlesRef.current;
      console.debug("[summary-status] poll tick", {
        total: current.length,
        pollInterval,
        timeoutMs,
        maxFails,
      });
      const active = current.filter((video) => {
        if (!video.summaryId) return false;
        const status = video.summaryStatus?.status;
        return !status || !FINAL_STATES.includes(status);
      });
      console.debug("[summary-status] active summaries", {
        count: active.length,
        ids: active.map((video) => video.summaryId),
      });
      const activeIds = new Set(active.map((video) => video.summaryId as number));

      Object.keys(pollStateRef.current).forEach((summaryId) => {
        const id = Number(summaryId);
        if (!activeIds.has(id)) {
          const controller = controllersRef.current[id];
          if (controller) {
            console.debug("[summary-status] aborting request", { summaryId: id });
            controller.abort();
            delete controllersRef.current[id];
          }
          delete pollStateRef.current[id];
        }
      });

      active.forEach((video) => {
        const summaryId = video.summaryId as number;
        const meta =
          pollStateRef.current[summaryId] || {
            failCount: 0,
            iterationCount: 0,
            repeatedCount: 0,
            lastStatus: null,
            startedAt: Date.now(),
            inFlight: false,
            videoId: video.videoId,
          };
        pollStateRef.current[summaryId] = meta;

        if (meta.inFlight) return;
        if (Date.now() - meta.startedAt > timeoutMs) {
          onStatusUpdateRef.current(video.videoId, {
            status: "failed",
            error: "Summary status timeout",
          });
          delete pollStateRef.current[summaryId];
          return;
        }

        meta.iterationCount += 1;
        if (meta.iterationCount > maxIterations) {
          onStatusUpdateRef.current(video.videoId, {
            status: "failed",
            error: "Summary status timeout",
          });
          delete pollStateRef.current[summaryId];
          return;
        }

        meta.inFlight = true;
        const controller = new AbortController();
        controllersRef.current[summaryId] = controller;
        console.debug("[summary-status] requesting", {
          summaryId,
          url: `.../api/v1/summaries/${summaryId}/status`,
        });
        fetchSummaryStatusRef
          .current(summaryId, controller.signal)
          .then((status) => {
            console.debug("[summary-status] payload", { summaryId, status });
            if (!pollStateRef.current[summaryId]) return;
            if (status.status) {
              if (FINAL_STATES.includes(status.status)) {
                onStatusUpdateRef.current(video.videoId, status);
                delete pollStateRef.current[summaryId];
                return;
              }
              if (status.status === meta.lastStatus) {
                meta.repeatedCount += 1;
                if (meta.repeatedCount >= MAX_REPEATS && status.status !== "processing") {
                  onStatusUpdateRef.current(video.videoId, {
                    status: "failed",
                    error: "Summary status stalled",
                  });
                  delete pollStateRef.current[summaryId];
                  return;
                }
              } else {
                meta.repeatedCount = 0;
                meta.lastStatus = status.status;
              }
            }

            meta.failCount = 0;
            onStatusUpdateRef.current(video.videoId, status);
          })
          .catch((err) => {
            if (err && typeof err === "object" && (err as Error).name === "AbortError") {
              return;
            }
            if (!pollStateRef.current[summaryId]) return;
            meta.failCount += 1;
            console.warn("[summary-status] poll error", {
              summaryId,
              failCount: meta.failCount,
              error: err,
            });
            if (meta.failCount >= maxFails) {
              onStatusUpdateRef.current(video.videoId, {
                status: "failed",
                error: "Failed to poll summary status",
              });
              delete pollStateRef.current[summaryId];
            }
          })
          .finally(() => {
            delete controllersRef.current[summaryId];
            const currentMeta = pollStateRef.current[summaryId];
            if (currentMeta) currentMeta.inFlight = false;
          });
      });
    };

    pollOnce();
    const intervalId = setInterval(pollOnce, pollInterval);

    return () => {
      clearInterval(intervalId);
      Object.values(controllersRef.current).forEach((controller) => {
        controller.abort();
      });
      controllersRef.current = {};
      pollStateRef.current = {};
    };
  }, [enabled, pollInterval, timeoutMs, maxFails]);
};
