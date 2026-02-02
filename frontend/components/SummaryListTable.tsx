import { SummaryItem, SummaryStatusType, SUMMARY_STATUS_CONFIG } from "@/types";
import { Button } from "./ui/button";
import { Skeleton } from "./ui/skeleton";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "./ui/tooltip";
import { cn } from "@/lib/utils";
import { formatDate } from "@/lib/summary-utils";
import {
  RefreshCw,
  Clock,
  Loader2,
  CheckCircle2,
  XCircle,
  AlertCircle,
  ExternalLink,
  Trash2,
  Zap,
  Timer,
  Coins,
} from "lucide-react";

interface SummaryListTableProps {
  summaries: SummaryItem[];
  selectedSummary: SummaryItem | null;
  onOpenSummary: (summary: SummaryItem) => void;
  onDeleteSummary: (summaryId: number) => void;
  onRetrySummary?: (summary: SummaryItem) => void;
  deletingSummaryId: number | null;
  retryingSummaryId: number | null;
  deleteErrors: Record<number, string>;
  deleteMessages: Record<number, string>;
  retryErrors: Record<number, string>;
  loading?: boolean;
}

// Status Badge Component
const StatusBadge = ({ status, isProcessing }: { status?: string; isProcessing?: boolean }) => {
  const statusKey = (status || "pending") as SummaryStatusType;
  const config = SUMMARY_STATUS_CONFIG[statusKey] || SUMMARY_STATUS_CONFIG.pending;

  const IconComponent = {
    clock: Clock,
    loader: Loader2,
    check: CheckCircle2,
    x: XCircle,
    alert: AlertCircle,
  }[config.icon];

  return (
    <div
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-medium",
        config.bgColor,
        config.color
      )}
    >
      <IconComponent
        className={cn("h-3.5 w-3.5", isProcessing && "animate-spin")}
      />
      <span>{config.label}</span>
    </div>
  );
};

// Error Display Component
const ErrorDisplay = ({
  error,
  isTerminal,
  isRetryable,
}: {
  error?: string;
  isTerminal?: boolean;
  isRetryable?: boolean;
}) => {
  if (!error) return null;

  const getErrorInfo = () => {
    if (isTerminal) {
      return {
        icon: XCircle,
        color: "text-rose-600 bg-rose-50 border-rose-200",
        label: "Permanent error",
        hint: "This error cannot be fixed by retrying",
      };
    }
    if (isRetryable) {
      return {
        icon: RefreshCw,
        color: "text-amber-600 bg-amber-50 border-amber-200",
        label: "Retryable error",
        hint: "You can try again",
      };
    }
    return {
      icon: AlertCircle,
      color: "text-slate-600 bg-slate-50 border-slate-200",
      label: "Error",
      hint: "",
    };
  };

  const info = getErrorInfo();
  const Icon = info.icon;

  return (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <div
            className={cn(
              "flex items-start gap-2 rounded-md border p-2 text-xs",
              info.color
            )}
          >
            <Icon className="h-3.5 w-3.5 mt-0.5 flex-shrink-0" />
            <span className="line-clamp-2">{error}</span>
          </div>
        </TooltipTrigger>
        <TooltipContent side="top" className="max-w-xs">
          <div className="space-y-1">
            <p className="font-medium">{info.label}</p>
            {info.hint && <p className="text-muted-foreground">{info.hint}</p>}
            <p className="text-xs text-muted-foreground break-all">{error}</p>
          </div>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  );
};

// Metadata Display Component
const MetadataDisplay = ({
  tokenCount,
  cost,
  processingTimeMs,
  model,
  provider,
}: {
  tokenCount?: number;
  cost?: number;
  processingTimeMs?: number;
  model?: string;
  provider?: string;
}) => {
  const hasMetadata = tokenCount || cost || processingTimeMs || model;
  if (!hasMetadata) return null;

  return (
    <div className="flex flex-wrap gap-2 text-[10px] text-muted-foreground">
      {tokenCount && (
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <span className="inline-flex items-center gap-1 rounded bg-slate-100 px-1.5 py-0.5">
                <Zap className="h-3 w-3" />
                {tokenCount.toLocaleString()}
              </span>
            </TooltipTrigger>
            <TooltipContent>Tokens used</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      )}
      {processingTimeMs && (
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <span className="inline-flex items-center gap-1 rounded bg-slate-100 px-1.5 py-0.5">
                <Timer className="h-3 w-3" />
                {(processingTimeMs / 1000).toFixed(1)}s
              </span>
            </TooltipTrigger>
            <TooltipContent>Processing time</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      )}
      {cost !== undefined && cost > 0 && (
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <span className="inline-flex items-center gap-1 rounded bg-slate-100 px-1.5 py-0.5">
                <Coins className="h-3 w-3" />
                ${cost.toFixed(4)}
              </span>
            </TooltipTrigger>
            <TooltipContent>Estimated cost</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      )}
      {(model || provider) && (
        <span className="rounded bg-slate-100 px-1.5 py-0.5">
          {provider && <span>{provider}</span>}
          {provider && model && <span>/</span>}
          {model && <span>{model}</span>}
        </span>
      )}
    </div>
  );
};

export const SummaryListTable = ({
  summaries,
  selectedSummary,
  onOpenSummary,
  onDeleteSummary,
  onRetrySummary,
  deletingSummaryId,
  retryingSummaryId,
  deleteErrors,
  deleteMessages,
  retryErrors,
  loading = false,
}: SummaryListTableProps) => {
  if (loading) {
    return (
      <div className="space-y-3">
        <Skeleton className="h-20 w-full" />
        <Skeleton className="h-20 w-full" />
        <Skeleton className="h-20 w-full" />
      </div>
    );
  }

  if (summaries.length === 0) {
    return (
      <div className="rounded-lg border border-dashed border-border p-6 text-center">
        <AlertCircle className="mx-auto h-8 w-8 text-muted-foreground/50" />
        <p className="mt-2 text-sm text-muted-foreground">No summaries yet</p>
        <p className="text-xs text-muted-foreground/70">
          Create your first summary using the form below
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-2">
      {summaries.map((summary) => {
        const isActive = summary.id === selectedSummary?.id;
        const isProcessing = summary.status === "processing";
        const isFailed = summary.status === "failed" || summary.status === "error";
        const isCompleted = summary.status === "completed";
        const canRetry = isFailed && (summary.is_retryable !== false);
        const isRetrying = retryingSummaryId === summary.id;
        const isDeleting = deletingSummaryId === summary.id;

        return (
          <div
            key={summary.id}
            className={cn(
              "rounded-lg border p-3 transition-colors",
              isActive && "border-primary bg-primary/5",
              !isActive && "border-border hover:border-primary/30"
            )}
          >
            {/* Header Row */}
            <div className="flex items-start justify-between gap-2">
              <div className="flex items-center gap-3">
                <span className="text-sm font-medium text-foreground">
                  #{summary.id}
                </span>
                <StatusBadge status={summary.status} isProcessing={isProcessing} />
              </div>

              {/* Action Buttons */}
              <div className="flex items-center gap-1">
                {canRetry && onRetrySummary && (
                  <TooltipProvider>
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Button
                          variant="outline"
                          size="sm"
                          className="h-7 px-2 text-amber-600 border-amber-200 hover:bg-amber-50"
                          onClick={() => onRetrySummary(summary)}
                          disabled={isRetrying}
                        >
                          <RefreshCw
                            className={cn(
                              "h-3.5 w-3.5",
                              isRetrying && "animate-spin"
                            )}
                          />
                          <span className="ml-1.5 text-xs">
                            {isRetrying ? "Retrying..." : "Retry"}
                          </span>
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent>
                        {summary.retry_count
                          ? `Retry (${summary.retry_count} previous attempts)`
                          : "Retry this summary"}
                      </TooltipContent>
                    </Tooltip>
                  </TooltipProvider>
                )}

                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button
                        variant="outline"
                        size="sm"
                        className="h-7 px-2"
                        onClick={() => onOpenSummary(summary)}
                        disabled={!isCompleted}
                      >
                        <ExternalLink className="h-3.5 w-3.5" />
                        <span className="ml-1.5 text-xs">Open</span>
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>
                      {isCompleted
                        ? "View summary content"
                        : "Available when summary is completed"}
                    </TooltipContent>
                  </Tooltip>
                </TooltipProvider>

                <TooltipProvider>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 px-2 text-muted-foreground hover:text-destructive"
                        onClick={() => onDeleteSummary(summary.id)}
                        disabled={isDeleting}
                      >
                        <Trash2
                          className={cn(
                            "h-3.5 w-3.5",
                            isDeleting && "animate-pulse"
                          )}
                        />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>Delete this summary</TooltipContent>
                  </Tooltip>
                </TooltipProvider>
              </div>
            </div>

            {/* Info Row */}
            <div className="mt-2 flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
              {summary.language && (
                <span className="rounded bg-slate-100 px-1.5 py-0.5">
                  {summary.language.toUpperCase()}
                </span>
              )}
              {summary.prompt_template_id && (
                <span>Template #{summary.prompt_template_id}</span>
              )}
              <span>{formatDate(summary.updated_at || summary.created_at)}</span>
            </div>

            {/* Metadata Row */}
            <div className="mt-2">
              <MetadataDisplay
                tokenCount={summary.token_count}
                cost={summary.cost}
                processingTimeMs={summary.processing_time_ms}
                model={summary.model}
                provider={summary.provider}
              />
            </div>

            {/* Error Display */}
            {summary.error && (
              <div className="mt-2">
                <ErrorDisplay
                  error={summary.error}
                  isTerminal={summary.is_terminal}
                  isRetryable={summary.is_retryable}
                />
              </div>
            )}

            {/* Operation Messages */}
            {deleteMessages[summary.id] && (
              <div className="mt-2 rounded-md bg-emerald-50 border border-emerald-200 p-2 text-xs text-emerald-600">
                <CheckCircle2 className="inline h-3.5 w-3.5 mr-1.5" />
                {deleteMessages[summary.id]}
              </div>
            )}
            {deleteErrors[summary.id] && (
              <div className="mt-2 rounded-md bg-rose-50 border border-rose-200 p-2 text-xs text-rose-600">
                <XCircle className="inline h-3.5 w-3.5 mr-1.5" />
                {deleteErrors[summary.id]}
              </div>
            )}
            {retryErrors[summary.id] && (
              <div className="mt-2 rounded-md bg-rose-50 border border-rose-200 p-2 text-xs text-rose-600">
                <XCircle className="inline h-3.5 w-3.5 mr-1.5" />
                {retryErrors[summary.id]}
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
};
