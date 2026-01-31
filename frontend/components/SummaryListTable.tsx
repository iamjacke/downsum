import { SummaryItem } from "@/types";
import { Button } from "./ui/button";
import { Skeleton } from "./ui/skeleton";
import { cn } from "@/lib/utils";
import { STATUS_LABELS, formatDate } from "@/lib/summary-utils";
import { RefreshCw } from "lucide-react";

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
      <div className="space-y-2">
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-12 w-full" />
      </div>
    );
  }

  if (summaries.length === 0) {
    return <p className="text-xs text-muted-foreground">No summaries yet.</p>;
  }

  return (
    <div className="overflow-x-auto">
      <div className="min-w-[600px] lg:min-w-0">
        <div className="overflow-hidden rounded-md border border-border">
          <div className="grid grid-cols-[120px_70px_90px_1fr_140px] gap-2 border-b border-border bg-muted/30 px-3 py-2 text-[11px] uppercase tracking-wide text-muted-foreground">
            <span>ID</span>
            <span>Lang</span>
            <span>Template</span>
            <span>Status</span>
            <span className="text-right">Actions</span>
          </div>
          <div className="divide-y divide-border">
            {summaries.map((summary) => {
              const isActive = summary.id === selectedSummary?.id;
              return (
                <div
                  key={summary.id}
                  className={cn(
                    "grid grid-cols-[120px_70px_90px_1fr_140px] gap-2 px-3 py-2 text-xs",
                    isActive && "bg-muted/40"
                  )}
                >
                  <div className="font-medium text-foreground">#{summary.id}</div>
                  <div className="text-muted-foreground">
                    {summary.language || "n/a"}
                  </div>
                  <div className="text-muted-foreground">
                    {summary.prompt_template_id ? `T${summary.prompt_template_id}` : "—"}
                  </div>
                  <div className="flex flex-col gap-1">
                    <span className="text-[11px] uppercase tracking-wide text-muted-foreground">
                      {STATUS_LABELS[summary.status || ""] || summary.status || "unknown"}
                    </span>
                    <span className="text-[11px] text-muted-foreground">
                      {formatDate(summary.updated_at || summary.created_at)}
                    </span>
                    {summary.error && (
                      <span className="text-[11px] text-rose-500">{summary.error}</span>
                    )}
                    {deleteMessages[summary.id] && (
                      <span className="text-[11px] text-emerald-600">
                        {deleteMessages[summary.id]}
                      </span>
                    )}
                    {deleteErrors[summary.id] && (
                      <span className="text-[11px] text-rose-500">
                        {deleteErrors[summary.id]}
                      </span>
                    )}
                    {retryErrors[summary.id] && (
                      <span className="text-[11px] text-rose-500">
                        {retryErrors[summary.id]}
                      </span>
                    )}
                  </div>
                  <div className="flex items-start justify-end gap-1">
                    {summary.status === "failed" && onRetrySummary && (
                      <Button
                        variant="outline"
                        size="sm"
                        className="h-6 px-2 text-[11px] text-amber-600 border-amber-200 hover:bg-amber-50"
                        onClick={() => onRetrySummary(summary)}
                        disabled={retryingSummaryId === summary.id}
                      >
                        {retryingSummaryId === summary.id ? (
                          <RefreshCw className="h-3 w-3 animate-spin" />
                        ) : (
                          <RefreshCw className="h-3 w-3" />
                        )}
                        <span className="ml-1">Retry</span>
                      </Button>
                    )}
                    <Button
                      variant="outline"
                      size="sm"
                      className="h-6 px-2 text-[11px]"
                      onClick={() => onOpenSummary(summary)}
                      disabled={summary.status !== "completed"}
                    >
                      Open
                    </Button>
                    <Button
                      variant="destructive"
                      size="sm"
                      className="h-6 px-2 text-[11px]"
                      onClick={() => onDeleteSummary(summary.id)}
                      disabled={deletingSummaryId === summary.id}
                    >
                      {deletingSummaryId === summary.id ? "Удаляю..." : "Delete"}
                    </Button>
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </div>
  );
};
