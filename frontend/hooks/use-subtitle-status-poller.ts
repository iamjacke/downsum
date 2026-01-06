import { useEffect, useRef } from "react";
import { SubtitleData, SubtitleStatus } from "@/types";

type UseSubtitleStatusPollerArgs = {
  apiHost: string;
  subtitles: SubtitleData[];
  onStatusUpdate: (
    videoId: string,
    status: SubtitleStatus,
    data?: Partial<SubtitleData>
  ) => void;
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
  apiHost,
  subtitles,
  onStatusUpdate,
  pollInterval = 2000,
  timeoutMs = 45000,
  maxFails = 50,
  enabled = true,
}: UseSubtitleStatusPollerArgs) => {
  const subtitlesRef = useRef(subtitles);
  const onStatusUpdateRef = useRef(onStatusUpdate);
  const pollStateRef = useRef<Record<string, PollMeta>>({});
  const controllersRef = useRef<Record<string, AbortController>>({});

  useEffect(() => {
    subtitlesRef.current = subtitles;
  }, [subtitles]);

  useEffect(() => {
    onStatusUpdateRef.current = onStatusUpdate;
  }, [onStatusUpdate]);

  useEffect(() => {
    if (!enabled) return;
    const maxIterations = Math.ceil(timeoutMs / pollInterval);

    const pollOnce = () => {
      const current = subtitlesRef.current;
      const active = current.filter((video) => {
        const state = video.status?.state;
        return state ? !FINAL_STATES.includes(state) : true;
      });
      const activeIds = new Set(active.map((video) => video.videoId));

      Object.keys(pollStateRef.current).forEach((videoId) => {
        if (!activeIds.has(videoId)) {
          const controller = controllersRef.current[videoId];
          if (controller) {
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
            `[poll] ⏰ Timeout after ${timeoutMs}ms for videoId=${videoId}`
          );
          onStatusUpdateRef.current(videoId, { state: "error", progress: 0 });
          delete pollStateRef.current[videoId];
          return;
        }

        meta.iterationCount += 1;
        if (meta.iterationCount > maxIterations) {
          console.error(
            `[poll] 🛑 Max iterations reached for videoId=${videoId}`
          );
          onStatusUpdateRef.current(videoId, { state: "error", progress: 0 });
          delete pollStateRef.current[videoId];
          return;
        }

        meta.inFlight = true;
        console.log(`[poll] 🔄 Requesting /api/v1/view/${videoId}/status`);
        const controller = new AbortController();
        controllersRef.current[videoId] = controller;
        fetch(`${apiHost}/api/v1/view/${videoId}/status`, {
          signal: controller.signal,
        })
          .then((res) => {
            if (!res.ok) throw new Error("HTTP error " + res.status);
            return res.json();
          })
          .then((data) => {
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
              console.log(
                `[poll] ✅ Final status "${status.state}" for videoId=${videoId}, stopping`
              );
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
                  `[poll] 🔁 Status "${status.state}" repeated ${MAX_REPEATS} times, stopping`
                );
                onStatusUpdateRef.current(videoId, {
                  state: "error",
                  progress: 0,
                });
                delete pollStateRef.current[videoId];
                return;
              }
            } else {
              meta.repeatedCount = 0;
              meta.lastStatus = status.state;
            }

            meta.failCount = 0;
            onStatusUpdateRef.current(videoId, status, data.data);
            console.log(
              `[poll] 🟢 Status "${status.state}" — scheduling next poll`
            );
          })
          .catch((err) => {
            if (err && typeof err === "object" && (err as Error).name === "AbortError") {
              return;
            }
            if (!pollStateRef.current[videoId]) return;
            meta.failCount += 1;
            console.warn(
              `[poll] ⚠️ Error polling (failCount=${meta.failCount}):`,
              err
            );
            if (meta.failCount >= maxFails) {
              console.error(
                `[poll] 🚫 Max fails reached for videoId=${videoId}. Stopping`
              );
              onStatusUpdateRef.current(videoId, {
                state: "error",
                progress: 0,
              });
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
  }, [apiHost, enabled, pollInterval, timeoutMs, maxFails]);
};
