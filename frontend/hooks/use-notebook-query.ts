import { useCallback, useState } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { NotebookQueryResult } from "@/types";

export interface NotebookChatMessage {
  role: "user" | "assistant";
  content: string;
  citations?: NotebookQueryResult["citations"];
  timestamp: string;
}

export function useNotebookQuery(notebookId: string | null) {
  const apiClient = useApiClient();
  const [messages, setMessages] = useState<NotebookChatMessage[]>([]);
  const [isQuerying, setIsQuerying] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const query = useCallback(
    async (text: string, topK = 5) => {
      if (!notebookId || !text.trim()) return;

      setIsQuerying(true);
      setError(null);

      // Add user message optimistically
      const userMsg: NotebookChatMessage = {
        role: "user",
        content: text,
        timestamp: new Date().toISOString(),
      };
      setMessages((prev) => [...prev, userMsg]);

      try {
        const res = await apiClient.post(
          `/api/v1/notebooks/${notebookId}/query`,
          { query: text, top_k: topK }
        );
        const json = await res.json();
        if (!res.ok) throw new Error(json.error ?? "Query failed");

        const result = json.data as NotebookQueryResult;
        const assistantMsg: NotebookChatMessage = {
          role: "assistant",
          content: result.answer,
          citations: result.citations,
          timestamp: new Date().toISOString(),
        };
        setMessages((prev) => [...prev, assistantMsg]);
      } catch (err) {
        const msg = err instanceof Error ? err.message : "Query failed";
        setError(msg);
        // Remove the optimistic user message on failure
        setMessages((prev) => prev.slice(0, -1));
      } finally {
        setIsQuerying(false);
      }
    },
    [apiClient, notebookId]
  );

  const clearMessages = useCallback(() => setMessages([]), []);

  return { messages, isQuerying, error, query, clearMessages };
}
