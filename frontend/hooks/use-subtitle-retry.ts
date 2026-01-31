import { useState, useCallback } from "react";
import { useApiHost } from "./use-api-host";

interface RetrySubtitleResponse {
  videoId: string;
  status: string;
  message?: string;
}

interface UseSubtitleRetryReturn {
  retrySubtitle: (videoId: string) => Promise<RetrySubtitleResponse>;
  isRetrying: boolean;
  retryingVideoId: string | null;
  retryError: string | null;
  retrySuccess: string | null;
  clearRetryState: () => void;
}

export function useSubtitleRetry(): UseSubtitleRetryReturn {
  const { apiHost } = useApiHost();
  const [isRetrying, setIsRetrying] = useState(false);
  const [retryingVideoId, setRetryingVideoId] = useState<string | null>(null);
  const [retryError, setRetryError] = useState<string | null>(null);
  const [retrySuccess, setRetrySuccess] = useState<string | null>(null);

  const clearRetryState = useCallback(() => {
    setRetryError(null);
    setRetrySuccess(null);
    setRetryingVideoId(null);
  }, []);

  const retrySubtitle = useCallback(
    async (videoId: string): Promise<RetrySubtitleResponse> => {
      setIsRetrying(true);
      setRetryingVideoId(videoId);
      setRetryError(null);
      setRetrySuccess(null);

      try {
        const response = await fetch(
          `${apiHost}/api/v1/subtitles/${videoId}/retry`,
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
            errorText || `Failed to retry subtitle: ${response.status}`
          );
        }

        const data: RetrySubtitleResponse = await response.json();
        setRetrySuccess(data.message || "Subtitle retry queued successfully");
        return data;
      } catch (err) {
        const errorMessage =
          err instanceof Error ? err.message : "Unknown error occurred";
        setRetryError(errorMessage);
        throw err;
      } finally {
        setIsRetrying(false);
        setRetryingVideoId(null);
      }
    },
    [apiHost]
  );

  return {
    retrySubtitle,
    isRetrying,
    retryingVideoId,
    retryError,
    retrySuccess,
    clearRetryState,
  };
}
