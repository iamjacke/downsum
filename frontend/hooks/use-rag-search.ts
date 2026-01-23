import { useCallback, useState } from "react";
import { useApiHost } from "./use-api-host";
import { HybridSearchResult, SearchResponse } from "@/types";

interface UseRagSearchOptions {
  subtitleId: number | null;
}

export const useRagSearch = ({ subtitleId }: UseRagSearchOptions) => {
  const { apiHost } = useApiHost();
  const [results, setResults] = useState<HybridSearchResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [lastQuery, setLastQuery] = useState<string>("");

  const search = useCallback(
    async (query: string, topK = 10) => {
      if (!query.trim() || !subtitleId) {
        setResults([]);
        return;
      }

      setLoading(true);
      setError(null);
      setLastQuery(query);

      try {
        const res = await fetch(`${apiHost}/api/v1/rag/search`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          credentials: "include",
          body: JSON.stringify({
            subtitle_id: subtitleId,
            query,
            top_k: topK,
          }),
        });

        if (!res.ok) {
          const errorData = await res.json().catch(() => ({}));
          throw new Error(errorData.error || `HTTP ${res.status}`);
        }

        const data: SearchResponse = await res.json();
        setResults(data.results || []);
      } catch (err) {
        const msg = err instanceof Error ? err.message : "Search failed";
        setError(msg);
        setResults([]);
      } finally {
        setLoading(false);
      }
    },
    [apiHost, subtitleId]
  );

  const clearResults = useCallback(() => {
    setResults([]);
    setError(null);
    setLastQuery("");
  }, []);

  return {
    results,
    loading,
    error,
    lastQuery,
    search,
    clearResults,
  };
};
