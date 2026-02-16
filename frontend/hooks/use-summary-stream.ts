import { useState, useEffect, useRef, useCallback } from "react";
import { useApiHost } from "./use-api-host";

export type SummaryStreamStatus = "idle" | "streaming" | "done" | "error";

export interface SummaryStreamChunk {
  type: "chunk" | "done" | "error";
  content?: string;
  summary_id?: string;
  error?: string;
}

export interface UseSummaryStreamResult {
  content: string;
  status: SummaryStreamStatus;
  error: string | null;
  summaryId: string | null;
  startStream: (summaryId: string) => void;
  stopStream: () => void;
  reset: () => void;
}

/**
 * Hook for streaming summary content via Server-Sent Events (SSE).
 * Replaces polling-based status checks with real-time token-by-token streaming.
 *
 * Usage:
 *   const { content, status, startStream } = useSummaryStream();
 *   startStream(summaryId);
 *   // content updates in real-time as tokens arrive
 */
export const useSummaryStream = (): UseSummaryStreamResult => {
  const { apiHost } = useApiHost();
  const [content, setContent] = useState("");
  const [status, setStatus] = useState<SummaryStreamStatus>("idle");
  const [error, setError] = useState<string | null>(null);
  const [summaryId, setSummaryId] = useState<string | null>(null);
  const eventSourceRef = useRef<EventSource | null>(null);

  const stopStream = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
      eventSourceRef.current = null;
    }
  }, []);

  const reset = useCallback(() => {
    stopStream();
    setContent("");
    setStatus("idle");
    setError(null);
    setSummaryId(null);
  }, [stopStream]);

  const startStream = useCallback(
    (id: string) => {
      // Close any existing connection
      stopStream();

      setContent("");
      setError(null);
      setSummaryId(id);
      setStatus("streaming");

      const url = `${apiHost}/api/v1/summaries/${encodeURIComponent(id)}/stream`;
      const es = new EventSource(url, { withCredentials: true });
      eventSourceRef.current = es;

      es.onmessage = (event) => {
        const data = event.data;

        // Check for done signal
        if (data === "[DONE]") {
          setStatus("done");
          es.close();
          eventSourceRef.current = null;
          return;
        }

        try {
          const chunk: SummaryStreamChunk = JSON.parse(data);

          switch (chunk.type) {
            case "chunk":
              if (chunk.content) {
                setContent((prev) => prev + chunk.content);
              }
              break;

            case "done":
              setStatus("done");
              if (chunk.summary_id) {
                setSummaryId(chunk.summary_id);
              }
              break;

            case "error":
              setError(chunk.error || "Stream error occurred");
              setStatus("error");
              es.close();
              eventSourceRef.current = null;
              break;
          }
        } catch (e) {
          console.error("Failed to parse SSE chunk:", e, data);
        }
      };

      es.onerror = () => {
        // Only set error if we were actively streaming (not after clean close)
        if (eventSourceRef.current === es) {
          setError("Connection lost");
          setStatus("error");
          es.close();
          eventSourceRef.current = null;
        }
      };
    },
    [apiHost, stopStream]
  );

  // Cleanup on unmount
  useEffect(() => {
    return () => {
      stopStream();
    };
  }, [stopStream]);

  return {
    content,
    status,
    error,
    summaryId,
    startStream,
    stopStream,
    reset,
  };
};
