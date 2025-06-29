"use client";
import { useState, useEffect, useRef, useCallback } from "react";
import { Button } from "./ui/button";
import { BrainCircuit, FileType2, FileText, Trash } from "lucide-react";
import { SubtitleData, SubtitleStatus } from "@/types";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { API_HOST } from "@/constants";
import clsx from "clsx";

// ========================
// ПОЛЛИНГ СТАТУСА
// ========================
type UseSubtitleStatusPollingProps = {
  videoId: string;
  status: string;
  onStatusUpdate: (
    status: SubtitleStatus,
    data?: Partial<SubtitleData>
  ) => void;
  pollInterval?: number;
  timeoutMs?: number;
  maxFails?: number;
  enabled?: boolean;
};

// Тип для ответа статуса
export type SubtitleStatusApiResponse = {
  state: string;
  progress: number;
};

export function useSubtitleStatusPolling({
  videoId,
  status,
  onStatusUpdate,
  pollInterval = 2000,
  timeoutMs = 45000,
  maxFails = 50,
  enabled = true,
}: UseSubtitleStatusPollingProps) {
  const failCount = useRef(0);
  const stopped = useRef(false);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const timeout = useRef<ReturnType<typeof setTimeout> | null>(null);
  const iterationCount = useRef(0);
  const repeatedCount = useRef(0);
  const lastStatus = useRef<string | null>(null);
  const maxIterations = Math.ceil(timeoutMs / pollInterval);
  const maxRepeats = 5;

  useEffect(() => {
    if (!enabled) return;
    stopped.current = false;
    failCount.current = 0;
    iterationCount.current = 0;
    repeatedCount.current = 0;
    lastStatus.current = null;

    const stop = () => {
      stopped.current = true;
      if (timer.current) clearTimeout(timer.current);
      if (timeout.current) clearTimeout(timeout.current);
      console.log(`[poll] ⛔️ Polling stopped for videoId=${videoId}`);
    };

    const poll = async () => {
      console.log(
        `[poll] 🚦 Start polling for videoId=${videoId} status=${status}`
      );

      if (stopped.current) {
        console.log(
          `[poll] 💤 Early exit, stopped=true for videoId=${videoId}`
        );
        return;
      }

      iterationCount.current += 1;
      if (iterationCount.current > maxIterations) {
        console.error(
          `[poll] 🛑 Max iterations reached for videoId=${videoId}`
        );
        onStatusUpdate({ state: "error", progress: 0 });
        stop();
        return;
      }

      try {
        console.log(`[poll] 🔄 Requesting /api/v1/view/${videoId}/status`);
        const res = await fetch(`${API_HOST}/api/v1/view/${videoId}/status`);
        if (!res.ok) throw new Error("HTTP error " + res.status);
        const data = await res.json();

        // Валидация ответа
        if (
          typeof data !== "object" ||
          typeof data.state !== "string" ||
          typeof data.progress !== "number"
        ) {
          throw new Error("Invalid API response: " + JSON.stringify(data));
        }
        const status: SubtitleStatusApiResponse = data;

        // Проверка финального статуса
        if (["completed", "error", "unknown"].includes(status.state)) {
          console.log(
            `[poll] ✅ Final status "${status.state}" for videoId=${videoId}, stopping`
          );
          onStatusUpdate(status, data.status);
          stop();
          return;
        }

        // Проверка на повторение статуса
        if (
          status.state === lastStatus.current &&
          status.state != "downloading"
        ) {
          repeatedCount.current += 1;
          if (repeatedCount.current >= maxRepeats) {
            console.warn(
              `[poll] 🔁 Status "${status.state}" repeated ${maxRepeats} times, stopping`
            );
            onStatusUpdate({ state: "error", progress: 0 });
            stop();
            return;
          }
        } else {
          repeatedCount.current = 0;
          lastStatus.current = status.state;
        }

        failCount.current = 0;
        onStatusUpdate(status, data.data);
        console.log(
          `[poll] 🟢 Status "${status.state}" — scheduling next poll`
        );
        timer.current = setTimeout(poll, pollInterval);
      } catch (err) {
        failCount.current += 1;
        console.warn(
          `[poll] ⚠️ Error polling (failCount=${failCount.current}):`,
          err
        );
        if (failCount.current >= maxFails) {
          console.error(
            `[poll] 🚫 Max fails reached for videoId=${videoId}. Stopping`
          );
          onStatusUpdate({ state: "error", progress: 0 });
          stop();
        } else {
          timer.current = setTimeout(poll, pollInterval);
        }
      }
    };

    console.log(status);
    if (!["completed", "error", "unknown"].includes(status)) {
      console.log(
        `[poll] 🚦 Start polling for videoId=${videoId} status=${status}`
      );
      poll();
    }

    timeout.current = setTimeout(() => {
      if (!stopped.current) {
        console.error(
          `[poll] ⏰ Timeout after ${timeoutMs}ms for videoId=${videoId}`
        );
        onStatusUpdate({ state: "error", progress: 0 });
        stop();
      }
    }, timeoutMs);

    return () => {
      console.log(`[poll] 🔁 Cleanup effect for videoId=${videoId}`);
      stop();
    };
  }, [videoId, pollInterval, timeoutMs, maxFails, onStatusUpdate, enabled]);
}

// ========================
// КОМПОНЕНТ SUBTITLE CARD
// ========================
type Props = {
  video: SubtitleData;
  onSumOpen: (video: SubtitleData) => void;
  onSubOpen: (video: SubtitleData, format: "txt" | "srt") => void;
  onDelete: (id: string) => void;
  onStatusUpdate: (
    videoId: string,
    status: SubtitleStatus,
    data?: Partial<SubtitleData>
  ) => void;
};

export const SubtitleCard = ({
  video,
  onDelete,
  onSubOpen,
  onSumOpen,
  onStatusUpdate,
}: Props) => {
  const [hovered, setHovered] = useState(false);
  const [isThumbVisible, setThumbVisible] = useState(false);

  const memoizedStatusUpdate = useCallback(
    (status: SubtitleStatus, data?: Partial<SubtitleData>) => {
      onStatusUpdate(video.videoId, status, data);
    },
    [video.videoId, onStatusUpdate]
  );
  const subtitleStatus = video.status?.state as string;

  // Disabled overlay flag
  const isInactive = ["error", "unknown"].includes(subtitleStatus);

  // Показывать thumbnail только при фокусе/hover
  const handleMouseEnter = () => {
    setHovered(true);
    setThumbVisible(true);
  };
  const handleMouseLeave = () => {
    setHovered(false);
    setThumbVisible(false);
  };
  const handleFocus = () => setThumbVisible(true);
  const handleBlur = () => setThumbVisible(false);

  // Поллинг только если не финальный статус
  useSubtitleStatusPolling({
    videoId: video.videoId,
    status: video.status?.state || "unknown",
    onStatusUpdate: memoizedStatusUpdate,
    pollInterval: 2000,
    timeoutMs: 45000,
    enabled: !["completed", "error", "unknown"].includes(subtitleStatus),
  });

  return (
    <div
      className={clsx(
        "relative flex flex-col gap-2 p-3 border rounded-md bg-background transition-shadow",
        hovered && "shadow-lg border-primary"
      )}
      tabIndex={0}
      onMouseEnter={handleMouseEnter}
      onMouseLeave={handleMouseLeave}
      onFocus={handleFocus}
      onBlur={handleBlur}
    >
      {/* Overlay for disabled state */}
      {isInactive && (
        <div
          className="absolute inset-0 z-20 flex items-center justify-center bg-black rounded-md bg-opacity-40"
          style={{ pointerEvents: "all" }}
        >
          <span className="text-xs font-bold text-white select-none">
            {subtitleStatus === "error"
              ? "❌ Error"
              : subtitleStatus === "unknown"
              ? "Unknown"
              : ""}
          </span>
        </div>
      )}

      <div className="flex items-start gap-3">
        {video.thumbnail && (
          <a href={video.url} target="_blank" rel="noopener noreferrer">
            <img
              src={video.thumbnail}
              alt="Thumbnail"
              className="object-cover w-16 h-10 rounded"
              loading="lazy"
            />
          </a>
        )}
        <div className="flex-1 min-w-0">
          {video.title ? (
            <a
              href={video.url}
              className="block text-sm font-medium truncate hover:underline"
              target="_blank"
              rel="noopener noreferrer"
            >
              {video.title}
            </a>
          ) : (
            <span className="text-sm truncate text-muted-foreground">
              {video.videoId}
            </span>
          )}
          {video.author && (
            <p className="text-xs text-muted-foreground">
              <a
                href={video.authorUrl}
                target="_blank"
                rel="noopener noreferrer"
              >
                {video.author}
              </a>
            </p>
          )}
          {video.status && (
            <p className="text-xs text-muted-foreground">
              {video.status.progress !== 100 && <span>{video.status.progress} </span>}
              <span>
                {video.status.state === "downloading" && "⬇️ Downloading..."}
                {video.status.state === "summarizing" && "💡 Summarizing..."}
                {video.status.state === "completed" && "✅ Completed"}
                {video.status.state === "error" && "❌ Error"}
                {video.status.state === "unknown" && "⬇️ Unknown"}
              </span>
            </p>
          )}
        </div>

        {/* Не показываем кнопку, если неактивно */}
        {/*!isInactive && hovered &&*/ false && (
          <Button
            onClick={() => onDelete(video.videoId)}
            variant="destructive"
            size="icon"
            className="absolute z-10 top-2 right-2"
            title="Удалить"
          >
            <Trash className="w-4 h-4" />
          </Button>
        )}
      </div>

      {/* Не показываем экшены, если неактивно */}
      {!isInactive && video.status && video.status.state === "completed" && (
        <div className="flex items-center justify-between mt-2">
          <Button
            variant="outline"
            className="h-8 px-3 py-1 text-sm"
            onClick={() => onSubOpen(video, "txt")}
          >
            <FileType2 className="w-3 h-3 mr-1" />
            TXT
          </Button>
          <Button
            variant="outline"
            className="h-8 px-3 py-1 text-sm"
            onClick={() => onSubOpen(video, "srt")}
          >
            <FileText className="w-3 h-3 mr-1" />
            SRT
          </Button>
          {!video.summary ? (
            <Tooltip>
              <TooltipTrigger asChild>
                <span tabIndex={0}>
                  <Button
                    variant="secondary"
                    className="h-8 px-3 py-1 text-sm"
                    onClick={() => onSumOpen?.(video)}
                  >
                    <BrainCircuit className="w-3 h-3 mr-1" />
                    Summary
                  </Button>
                </span>
              </TooltipTrigger>
              <TooltipContent side="top">Not ready yet</TooltipContent>
            </Tooltip>
          ) : (
            <Button
              variant="outline"
              className="h-8 px-3 py-1 text-sm"
              onClick={() => onSumOpen?.(video)}
            >
              <BrainCircuit className="w-3 h-3 mr-1" />
              Summary
            </Button>
          )}
        </div>
      )}
    </div>
  );
};
