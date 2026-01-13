import ReactMarkdown from "react-markdown";
import { Alert, AlertDescription, AlertTitle } from "./ui/alert";
import { Skeleton } from "./ui/skeleton";
import { Button } from "./ui/button";
import { AlertCircle } from "lucide-react";

interface SummaryContentViewerProps {
  content: string | null;
  loading: boolean;
  statusMessage?: string | null;
  onRetry?: () => void;
}

export const SummaryContentViewer = ({
  content,
  loading,
  statusMessage,
  onRetry,
}: SummaryContentViewerProps) => {
  return (
    <div className="rounded-lg border border-border bg-background p-3">
      <p className="text-sm font-semibold">Summary content</p>

      {loading && (
        <div className="mt-2 space-y-2">
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-4/5" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-3/4" />
        </div>
      )}

      {!loading && statusMessage && (
        <Alert variant="destructive" className="mt-2">
          <AlertCircle className="h-4 w-4" />
          <AlertTitle>Error</AlertTitle>
          <AlertDescription className="flex items-center justify-between">
            <span>{statusMessage}</span>
            {onRetry && (
              <Button variant="ghost" size="sm" onClick={onRetry}>
                Retry
              </Button>
            )}
          </AlertDescription>
        </Alert>
      )}

      {!loading && !statusMessage && content && (
        <div className="prose mt-2 max-w-none text-sm dark:prose-invert">
          <ReactMarkdown>{content}</ReactMarkdown>
        </div>
      )}

      {!loading && !statusMessage && !content && (
        <p className="mt-2 text-xs text-muted-foreground">
          Select a completed summary to view content.
        </p>
      )}
    </div>
  );
};
