import { useCallback, useEffect, useState } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { Notebook } from "@/types";

export function useNotebooks() {
  const apiClient = useApiClient();
  const [notebooks, setNotebooks] = useState<Notebook[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [refreshToken, setRefreshToken] = useState(0);

  const refresh = useCallback(() => setRefreshToken((t) => t + 1), []);

  useEffect(() => {
    let cancelled = false;
    setIsLoading(true);
    setError(null);

    apiClient
      .get("/api/v1/notebooks")
      .then((res) => res.json())
      .then((json) => {
        if (!cancelled) {
          setNotebooks(json.data ?? []);
        }
      })
      .catch((err) => {
        if (!cancelled) setError(err.message ?? "Failed to load notebooks");
      })
      .finally(() => {
        if (!cancelled) setIsLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [apiClient, refreshToken]);

  const createNotebook = useCallback(
    async (name: string, description?: string) => {
      const res = await apiClient.post("/api/v1/notebooks", {
        name,
        description,
      });
      const json = await res.json();
      if (!res.ok) throw new Error(json.error ?? "Failed to create notebook");
      refresh();
      return json.data as Notebook;
    },
    [apiClient, refresh]
  );

  const deleteNotebook = useCallback(
    async (id: string) => {
      const res = await apiClient.delete(`/api/v1/notebooks/${id}`);
      if (!res.ok) {
        const json = await res.json();
        throw new Error(json.error ?? "Failed to delete notebook");
      }
      refresh();
    },
    [apiClient, refresh]
  );

  return { notebooks, isLoading, error, refresh, createNotebook, deleteNotebook };
}

export function useNotebook(id: string | null) {
  const apiClient = useApiClient();
  const [notebook, setNotebook] = useState<Notebook | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    setIsLoading(true);
    setError(null);

    apiClient
      .get(`/api/v1/notebooks/${id}`)
      .then((res) => res.json())
      .then((json) => {
        if (!cancelled) setNotebook(json.data ?? null);
      })
      .catch((err) => {
        if (!cancelled) setError(err.message ?? "Failed to load notebook");
      })
      .finally(() => {
        if (!cancelled) setIsLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [apiClient, id]);

  return { notebook, isLoading, error };
}
