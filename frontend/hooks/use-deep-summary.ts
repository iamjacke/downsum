import { useCallback, useState } from "react";
import { useApiHost } from "./use-api-host";
import { DeepSummaryRequest, DeepSummaryResponse } from "@/types";

export const useDeepSummary = () => {
  const { apiHost } = useApiHost();
  const [summary, setSummary] = useState<DeepSummaryResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const generate = useCallback(
    async (request: DeepSummaryRequest): Promise<DeepSummaryResponse> => {
      setLoading(true);
      setError(null);

      try {
        const res = await fetch(`${apiHost}/api/v1/rag/summaries/deep`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          credentials: "include",
          body: JSON.stringify(request),
        });

        if (!res.ok) {
          const errorData = await res.json().catch(() => ({}));
          throw new Error(errorData.error || `HTTP ${res.status}`);
        }

        const data: DeepSummaryResponse = await res.json();
        setSummary(data);
        return data;
      } catch (err) {
        const msg = err instanceof Error ? err.message : "Generation failed";
        setError(msg);
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [apiHost]
  );

  const clearSummary = useCallback(() => {
    setSummary(null);
    setError(null);
  }, []);

  return {
    summary,
    loading,
    error,
    generate,
    clearSummary,
  };
};
