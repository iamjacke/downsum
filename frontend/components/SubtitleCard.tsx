"use client";
import { useState } from "react";
import { Button } from "./ui/button";
import { Badge } from "@/components/ui/badge";
import { Progress } from "@/components/ui/progress";
import { useToast } from "@/components/ui/use-toast";
import { BrainCircuit, FileType2, FileText, RefreshCw, Trash } from "lucide-react";
import { SubtitleData, YOUTUBE_ERROR_MESSAGES, YOUTUBE_ERROR_RETRYABLE, YouTubeErrorType } from "@/types";
import { useSubtitleRetry } from "@/hooks/use-subtitle-retry";
import { useTheme } from "./theme-provider";
import clsx from "clsx";

// ========================
// SUBTITLE CARD COMPONENT
// ========================
type Props = {
  video: SubtitleData;
  onSumOpen: (video: SubtitleData) => void;
  onSubOpen: (video: SubtitleData, format: "txt" | "srt") => void;
  onDelete?: (id: string) => void;
  onRetryComplete?: () => void;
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

const getStatusEmoji = (state?: string) => {
  switch (state) {
    case "completed":
      return "\u2705";
    case "downloading":
      return "\u2B07\uFE0F";
    case "summarizing":
      return "\uD83E\uDDE0";
    case "error":
    case "failed":
      return "\u26A0\uFE0F";
    case "unknown":
    default:
      return "\u23F3";
  }
};

const STATUS_DOT_COLORS: Record<string, string> = {
  completed: "bg-emerald-500",
  downloading: "bg-blue-500 animate-pulse",
  summarizing: "bg-violet-500 animate-pulse",
  error: "bg-red-500",
  failed: "bg-red-500",
  unknown: "bg-gray-400",
  pending: "bg-gray-400",
};

export const SubtitleCard = ({
  video,
  onDelete,
  onSubOpen,
  onSumOpen,
  onRetryComplete,
}: Props) => {
  const [hovered, setHovered] = useState(false);
  const [isThumbVisible, setThumbVisible] = useState(false);
  const { retrySubtitle, isRetrying, retryingVideoId } = useSubtitleRetry();
  const { toast } = useToast();
  const { theme } = useTheme();
  const isMinimal = theme === "minimal";

  const subtitleStatus = video.status?.state as string;
  const isCompleted = subtitleStatus === "completed";

  // Disabled overlay flag
  const isInactive = ["error", "unknown", "failed"].includes(subtitleStatus);

  // Check if retry is possible for this error type
  const errorType = video.errorType as YouTubeErrorType | undefined;
  // "terminal_*" prefix means permanently blocked; unknown types default to retryable
  const canRetry = !errorType
    ? true
    : errorType.startsWith("terminal_")
    ? false
    : (YOUTUBE_ERROR_RETRYABLE[errorType] ?? true);

  // Get user-friendly error message
  const errorMessage = errorType
    ? YOUTUBE_ERROR_MESSAGES[errorType]
    : video.error || "Error";

  const isCurrentlyRetrying = retryingVideoId === video.videoId;

  const handleRetry = async () => {
    try {
      await retrySubtitle(video.videoId);
      toast({
        title: "Retry queued",
        description: "Subtitle download retry has been queued",
      });
    } catch (err) {
      const message = err instanceof Error ? err.message : "Retry failed";
      toast({
        title: "Retry failed",
        description: message,
        variant: "destructive",
      });
    } finally {
      onRetryComplete?.();
    }
  };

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

  const getStatusLabel = (state?: string) => {
    if (isMinimal) {
      const dotColor = STATUS_DOT_COLORS[state || "unknown"] || STATUS_DOT_COLORS.unknown;
      return <span className={clsx("inline-block h-2 w-2 rounded-full", dotColor)} />;
    }
    return getStatusEmoji(state);
  };

  return (
    <div
      className={clsx(
        "relative flex flex-col gap-2 border rounded-md bg-background transition-shadow",
        isMinimal ? "p-2.5 shadow-none border-border/60" : "p-3",
        hovered && !isMinimal && "shadow-lg border-primary",
        hovered && isMinimal && "border-muted-foreground/30"
      )}
      tabIndex={0}
      onMouseEnter={handleMouseEnter}
      onMouseLeave={handleMouseLeave}
      onFocus={handleFocus}
      onBlur={handleBlur}
    >
      {/* Overlay for disabled state */}
      {isInactive && (
        <div className="absolute inset-0 z-20 flex flex-col items-center justify-center gap-2 bg-black rounded-md bg-opacity-40">
          <span className="text-xs font-bold text-white select-none px-2 text-center">
            {errorMessage}
          </span>

          <div className="flex items-center gap-2">
            {canRetry && (
              <Button
                variant="outline"
                size="sm"
                className="h-7 px-3 text-[11px] bg-white/90 hover:bg-white text-gray-800"
                onClick={handleRetry}
                disabled={isCurrentlyRetrying}
              >
                {isCurrentlyRetrying ? (
                  <RefreshCw className="h-3 w-3 animate-spin mr-1" />
                ) : (
                  <RefreshCw className="h-3 w-3 mr-1" />
                )}
                Retry
              </Button>
            )}

            {onDelete && (
              <Button
                variant="outline"
                size="sm"
                className="h-7 px-3 text-[11px] bg-white/90 hover:bg-white text-gray-800"
                onClick={() => onDelete(video.videoId)}
              >
                <Trash className="h-3 w-3 mr-1" />
                Delete
              </Button>
            )}
          </div>

          {video.url && (
            <a
              href={video.url}
              target="_blank"
              rel="noopener noreferrer"
              className="text-[11px] text-blue-300 underline hover:text-blue-100"
            >
              Open video
            </a>
          )}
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

        {!isInactive && onDelete && (
          <Button
            onClick={() => onDelete(video.videoId)}
            variant="ghost"
            size="icon"
            className="shrink-0 text-muted-foreground hover:text-destructive"
            title="Delete"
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

      {video.status &&
        (video.status.state === "downloading" ||
          video.status.state === "summarizing") &&
        typeof video.status.progress === "number" &&
        video.status.progress > 0 && (
          <Progress
            value={video.status.progress}
            className="h-1.5"
          />
        )}

      {!isInactive && (
        <div className={clsx(
          "flex items-center justify-between",
          isMinimal ? "mt-1.5" : "mt-2"
        )}>
          <Button
            variant="outline"
            className={clsx("h-8 px-3 py-1 text-sm", isMinimal && "h-7 text-xs")}
            onClick={() => onSubOpen(video, "txt")}
            disabled={!isCompleted}
          >
            <FileType2 className="w-3 h-3 mr-1" />
            TXT
          </Button>
          <Button
            variant="outline"
            className={clsx("h-8 px-3 py-1 text-sm", isMinimal && "h-7 text-xs")}
            onClick={() => onSubOpen(video, "srt")}
            disabled={!isCompleted}
          >
            <FileText className="w-3 h-3 mr-1" />
            SRT
          </Button>
          <Button
            variant="outline"
            className={clsx("h-8 px-3 py-1 text-sm", isMinimal && "h-7 text-xs")}
            onClick={() => onSumOpen?.(video)}
          >
            <BrainCircuit className="w-3 h-3 mr-1" />
            Summary
          </Button>
        </div>
      )}
    </div>
  );
};
