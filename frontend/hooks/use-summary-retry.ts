import { useState, useCallback } from "react";
import { useApiHost } from "./use-api-host";

interface RetrySummaryResponse {
  summary_id: string;
  status: string;
  cached: boolean;
  message?: string;
}

interface UseSummaryRetryReturn {
  retrySummary: (summaryId: string) => Promise<RetrySummaryResponse>;
  isRetrying: boolean;
  retryError: string | null;
  retrySuccess: string | null;
  clearRetryState: () => void;
}

export function useSummaryRetry(): UseSummaryRetryReturn {
  const { apiHost } = useApiHost();
  const [isRetrying, setIsRetrying] = useState(false);
  const [retryError, setRetryError] = useState<string | null>(null);
  const [retrySuccess, setRetrySuccess] = useState<string | null>(null);

  const clearRetryState = useCallback(() => {
    setRetryError(null);
    setRetrySuccess(null);
  }, []);

  const retrySummary = useCallback(
    async (summaryId: string): Promise<RetrySummaryResponse> => {
      setIsRetrying(true);
      setRetryError(null);
      setRetrySuccess(null);

      try {
        const response = await fetch(
          `${apiHost}/api/v1/summaries/${summaryId}/retry`,
          {
            method: "POST",
            credentials: "include",
            headers: {
              "Content-Type": "application/json",
            },
          }
        );

        if (!response.ok) {
          const errorText = await response.text();
          throw new Error(
            errorText || `Failed to retry summary: ${response.status}`
          );
        }

        const data: RetrySummaryResponse = await response.json();
        setRetrySuccess(data.message || "Summary retry queued successfully");
        return data;
      } catch (err) {
        const errorMessage =
          err instanceof Error ? err.message : "Unknown error occurred";
        setRetryError(errorMessage);
        throw err;
      } finally {
        setIsRetrying(false);
      }
    },
    [apiHost]
  );

  return {
    retrySummary,
    isRetrying,
    retryError,
    retrySuccess,
    clearRetryState,
  };
}
