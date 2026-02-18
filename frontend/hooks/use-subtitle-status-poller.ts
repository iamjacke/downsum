import { useEffect, useRef } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { SubtitleData, SubtitleStatus } from "@/types";

type UseSubtitleStatusPollerArgs = {
  subtitles: SubtitleData[];
  onStatusUpdate: (
    videoId: string,
    status: SubtitleStatus,
    data?: Partial<SubtitleData>
  ) => void;
  onPollingStop?: (videoId: string, reason: string) => void;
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
};

const FINAL_STATES = ["completed", "error", "unknown"];
const MAX_REPEATS = 5;

export const useSubtitleStatusPoller = ({
  subtitles,
  onStatusUpdate,
  onPollingStop,
  pollInterval = 2000,
  timeoutMs = 45000,
  maxFails = 50,
  enabled = true,
}: UseSubtitleStatusPollerArgs) => {
  const apiClient = useApiClient();
  const subtitlesRef = useRef(subtitles);
  const onStatusUpdateRef = useRef(onStatusUpdate);
  const onPollingStopRef = useRef(onPollingStop);
  const pollStateRef = useRef<Record<string, PollMeta>>({});
  const controllersRef = useRef<Record<string, AbortController>>({});

  useEffect(() => {
    subtitlesRef.current = subtitles;
  }, [subtitles]);

  useEffect(() => {
    onStatusUpdateRef.current = onStatusUpdate;
  }, [onStatusUpdate]);

  useEffect(() => {
    onPollingStopRef.current = onPollingStop;
  }, [onPollingStop]);

  useEffect(() => {
    if (!enabled) return;
    const maxIterations = Math.ceil(timeoutMs / pollInterval);

    const pollOnce = () => {
      const current = subtitlesRef.current;
      console.debug("[subtitle-status] poll tick", {
        total: current.length,
        pollInterval,
        timeoutMs,
        maxFails,
      });
      const active = current.filter((video) => {
        const state = video.status?.state;
        return state ? !FINAL_STATES.includes(state) : true;
      });
      console.debug("[subtitle-status] active videos", {
        count: active.length,
        ids: active.map((video) => video.videoId),
      });
      const activeIds = new Set(active.map((video) => video.videoId));

      Object.keys(pollStateRef.current).forEach((videoId) => {
        if (!activeIds.has(videoId)) {
          const controller = controllersRef.current[videoId];
          if (controller) {
            console.debug("[subtitle-status] aborting request", { videoId });
            controller.abort();
            delete controllersRef.current[videoId];
          }
          delete pollStateRef.current[videoId];
        }
      });

      active.forEach((video) => {
        const videoId = video.videoId;
        const meta =
          pollStateRef.current[videoId] || {
            failCount: 0,
            iterationCount: 0,
            repeatedCount: 0,
            lastStatus: null,
            startedAt: Date.now(),
            inFlight: false,
          };
        pollStateRef.current[videoId] = meta;

        if (meta.inFlight) return;
        if (Date.now() - meta.startedAt > timeoutMs) {
          console.error(
            `[poll] Timeout after ${timeoutMs}ms for videoId=${videoId}`
          );
          onStatusUpdateRef.current(videoId, { state: "error", progress: 0 });
          onPollingStopRef.current?.(videoId, "timeout");
          delete pollStateRef.current[videoId];
          return;
        }

        meta.iterationCount += 1;
        if (meta.iterationCount > maxIterations) {
          console.error(
            `[poll] Max iterations reached for videoId=${videoId}`
          );
          onStatusUpdateRef.current(videoId, { state: "error", progress: 0 });
          onPollingStopRef.current?.(videoId, "max_iterations");
          delete pollStateRef.current[videoId];
          return;
        }

        meta.inFlight = true;
        console.debug(`[subtitle-status] requesting`, {
          videoId,
          url: `/api/v1/view/${videoId}/status`,
        });
        const controller = new AbortController();
        controllersRef.current[videoId] = controller;

        // Use getPublic for status checks - guests can view status
        apiClient.getPublic(`/api/v1/view/${videoId}/status`, {
          signal: controller.signal,
        })
          .then((res) => {
            console.debug("[subtitle-status] response", {
              videoId,
              status: res.status,
            });
            if (!res.ok) throw new Error("HTTP error " + res.status);
            return res.json();
          })
          .then((data) => {
            console.debug("[subtitle-status] payload", { videoId, data });
            if (!pollStateRef.current[videoId]) return;
            if (
              typeof data !== "object" ||
              typeof data.state !== "string" ||
              typeof data.progress !== "number"
            ) {
              throw new Error("Invalid API response: " + JSON.stringify(data));
            }
            const status = data as { state: string; progress: number };

            if (FINAL_STATES.includes(status.state)) {
              console.debug("[subtitle-status] final status", {
                videoId,
                state: status.state,
              });
              onStatusUpdateRef.current(videoId, status, data.status);
              delete pollStateRef.current[videoId];
              return;
            }

            if (
              status.state === meta.lastStatus &&
              status.state !== "downloading"
            ) {
              meta.repeatedCount += 1;
              if (meta.repeatedCount >= MAX_REPEATS) {
                console.warn(
                  `[poll] Status "${status.state}" repeated ${MAX_REPEATS} times, stopping`
                );
                onStatusUpdateRef.current(videoId, {
                  state: "error",
                  progress: 0,
                });
                onPollingStopRef.current?.(videoId, "stalled");
                delete pollStateRef.current[videoId];
                return;
              }
            } else {
              meta.repeatedCount = 0;
              meta.lastStatus = status.state;
            }

            meta.failCount = 0;
            onStatusUpdateRef.current(videoId, status, data.data);
            console.debug("[subtitle-status] status update", {
              videoId,
              state: status.state,
              progress: status.progress,
            });
          })
          .catch((err) => {
            if (err && typeof err === "object" && (err as Error).name === "AbortError") {
              return;
            }
            if (!pollStateRef.current[videoId]) return;
            meta.failCount += 1;
            console.warn("[subtitle-status] poll error", {
              videoId,
              failCount: meta.failCount,
              error: err,
            });
            if (meta.failCount >= maxFails) {
              console.error(
                `[poll] Max fails reached for videoId=${videoId}. Stopping`
              );
              onStatusUpdateRef.current(videoId, {
                state: "error",
                progress: 0,
              });
              onPollingStopRef.current?.(videoId, "max_fails");
              delete pollStateRef.current[videoId];
            }
          })
          .finally(() => {
            delete controllersRef.current[videoId];
            const currentMeta = pollStateRef.current[videoId];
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
  }, [apiClient, enabled, pollInterval, timeoutMs, maxFails]);
};
