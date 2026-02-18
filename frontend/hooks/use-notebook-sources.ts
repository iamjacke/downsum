import { useCallback, useEffect, useState } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { NotebookSource } from "@/types";

export function useNotebookSources(notebookId: string | null) {
  const apiClient = useApiClient();
  const [sources, setSources] = useState<NotebookSource[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [refreshToken, setRefreshToken] = useState(0);

  const refresh = useCallback(() => setRefreshToken((t) => t + 1), []);

  useEffect(() => {
    if (!notebookId) return;
    let cancelled = false;
    setIsLoading(true);
    setError(null);

    apiClient
      .get(`/api/v1/notebooks/${notebookId}/sources`)
      .then((res) => res.json())
      .then((json) => {
        if (!cancelled) setSources(json.data ?? []);
      })
      .catch((err) => {
        if (!cancelled) setError(err.message ?? "Failed to load sources");
      })
      .finally(() => {
        if (!cancelled) setIsLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [apiClient, notebookId, refreshToken]);

  const addSource = useCallback(
    async (
      sourceType: NotebookSource["source_type"],
      input: string,
      title?: string
    ) => {
      if (!notebookId) throw new Error("No notebook selected");
      const res = await apiClient.post(
        `/api/v1/notebooks/${notebookId}/sources`,
        { source_type: sourceType, input, title }
      );
      const json = await res.json();
      if (!res.ok) throw new Error(json.error ?? "Failed to add source");
      refresh();
      return json.data?.source as NotebookSource;
    },
    [apiClient, notebookId, refresh]
  );

  const deleteSource = useCallback(
    async (sourceId: string) => {
      if (!notebookId) throw new Error("No notebook selected");
      const res = await apiClient.delete(
        `/api/v1/notebooks/${notebookId}/sources/${sourceId}`
      );
      if (!res.ok) {
        const json = await res.json();
        throw new Error(json.error ?? "Failed to delete source");
      }
      refresh();
    },
    [apiClient, notebookId, refresh]
  );

  // Poll until all sources are no longer "pending" or "processing"
  useEffect(() => {
    if (!notebookId) return;
    const hasActive = sources.some(
      (s) => s.status === "pending" || s.status === "processing"
    );
    if (!hasActive) return;

    const timer = setInterval(() => refresh(), 5000);
    return () => clearInterval(timer);
  }, [sources, notebookId, refresh]);

  return { sources, isLoading, error, refresh, addSource, deleteSource };
}
