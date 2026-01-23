import { useCallback, useState, useEffect } from "react";
import { useApiHost } from "./use-api-host";
import { SubtitleChunk, ChunksResponse } from "@/types";

interface UseRagChunksOptions {
  subtitleId: number | null;
  autoFetch?: boolean;
}

export const useRagChunks = ({ subtitleId, autoFetch = false }: UseRagChunksOptions) => {
  const { apiHost } = useApiHost();
  const [chunks, setChunks] = useState<SubtitleChunk[]>([]);
  const [totalCount, setTotalCount] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchChunks = useCallback(async () => {
    if (!subtitleId) {
      setChunks([]);
      setTotalCount(0);
      return;
    }

    setLoading(true);
    setError(null);

    try {
      const res = await fetch(`${apiHost}/api/v1/rag/subtitles/${subtitleId}/chunks`, {
        method: "GET",
        credentials: "include",
      });

      if (!res.ok) {
        const errorData = await res.json().catch(() => ({}));
        throw new Error(errorData.error || `HTTP ${res.status}`);
      }

      const data: ChunksResponse = await res.json();
      setChunks(data.chunks || []);
      setTotalCount(data.total_count || 0);
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Failed to fetch chunks";
      setError(msg);
      setChunks([]);
      setTotalCount(0);
    } finally {
      setLoading(false);
    }
  }, [apiHost, subtitleId]);

  const indexSubtitle = useCallback(async (): Promise<void> => {
    if (!subtitleId) return;

    setLoading(true);
    setError(null);

    try {
      const res = await fetch(`${apiHost}/api/v1/rag/subtitles/${subtitleId}/index`, {
        method: "POST",
        credentials: "include",
      });

      if (!res.ok) {
        const errorData = await res.json().catch(() => ({}));
        throw new Error(errorData.error || `HTTP ${res.status}`);
      }

      // Refresh chunks after indexing
      await fetchChunks();
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Failed to index subtitle";
      setError(msg);
      throw err;
    } finally {
      setLoading(false);
    }
  }, [apiHost, subtitleId, fetchChunks]);

  // Auto-fetch chunks when subtitleId changes
  useEffect(() => {
    if (autoFetch && subtitleId) {
      fetchChunks();
    }
  }, [autoFetch, subtitleId, fetchChunks]);

  const clearChunks = useCallback(() => {
    setChunks([]);
    setTotalCount(0);
    setError(null);
  }, []);

  return {
    chunks,
    totalCount,
    loading,
    error,
    fetchChunks,
    indexSubtitle,
    clearChunks,
  };
};
