"use client";
import { useState } from "react";
import { Button } from "./ui/button";
import { Badge } from "@/components/ui/badge";
import { BrainCircuit, FileType2, FileText, Trash } from "lucide-react";
import { SubtitleData } from "@/types";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import clsx from "clsx";

// ========================
// КОМПОНЕНТ SUBTITLE CARD
// ========================
type Props = {
  video: SubtitleData;
  onSumOpen: (video: SubtitleData) => void;
  onSummaryCreate: (video: SubtitleData) => void;
  onSubOpen: (video: SubtitleData, format: "txt" | "srt") => void;
  onDelete: (id: string) => void;
};

const getStatusBadgeVariant = (state?: string) => {
  switch (state) {
    case "completed":
      return "default";
    case "downloading":
      return "secondary";
    case "summarizing":
      return "outline";
    case "error":
    case "failed":
      return "destructive";
    default:
      return "outline";
  }
};

const getStatusLabel = (state?: string) => {
  switch (state) {
    case "completed":
      return "✅";
    case "downloading":
      return "⬇️";
    case "summarizing":
      return "🧠";
    case "error":
    case "failed":
      return "⚠️";
    case "unknown":
    default:
      return "⏳";
  }
};

export const SubtitleCard = ({
  video,
  onDelete,
  onSubOpen,
  onSumOpen,
  onSummaryCreate,
}: Props) => {
  const [hovered, setHovered] = useState(false);
  const [isThumbVisible, setThumbVisible] = useState(false);
  const subtitleStatus = video.status?.state as string;
  const summaryStatus = video.summaryStatus?.status;
  const summaryError = video.summaryStatus?.error;
  const hasLegacySummary = Boolean(video.summary);
  const isSummaryReady = summaryStatus === "completed" || hasLegacySummary;
  const isSummaryPending =
    summaryStatus === "pending" ||
    summaryStatus === "processing" ||
    (!summaryStatus && !!video.summaryId);
  const isSummaryFailed = summaryStatus === "failed" || summaryStatus === "error";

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

      {video.status &&
        (video.status.state === "downloading" ||
          video.status.state === "error" ||
          video.status.state === "failed") && (
          <Badge
            variant={getStatusBadgeVariant(video.status.state)}
            className="ml-auto text-[11px] leading-none"
          >
            {getStatusLabel(video.status.state)}
          </Badge>
        )}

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
          {isSummaryReady ? (
            <Button
              variant="outline"
              className="h-8 px-3 py-1 text-sm"
              onClick={() => onSumOpen?.(video)}
            >
              <BrainCircuit className="w-3 h-3 mr-1" />
              Summary
            </Button>
          ) : isSummaryPending ? (
            <Button
              variant="secondary"
              className="h-8 px-3 py-1 text-sm"
              disabled
            >
              <BrainCircuit className="w-3 h-3 mr-1" />
              Generating...
            </Button>
          ) : isSummaryFailed && summaryError ? (
            <Tooltip>
              <TooltipTrigger asChild>
                <span tabIndex={0}>
                  <Button
                    variant="secondary"
                    className="h-8 px-3 py-1 text-sm"
                    onClick={() => onSummaryCreate?.(video)}
                  >
                    <BrainCircuit className="w-3 h-3 mr-1" />
                    Retry Summary
                  </Button>
                </span>
              </TooltipTrigger>
              <TooltipContent side="top">{summaryError}</TooltipContent>
            </Tooltip>
          ) : (
            <Button
              variant="secondary"
              className="h-8 px-3 py-1 text-sm"
              onClick={() => onSummaryCreate?.(video)}
            >
              <BrainCircuit className="w-3 h-3 mr-1" />
              Generate
            </Button>
          )}
        </div>
      )}
    </div>
  );
};
