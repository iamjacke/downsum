import { useCallback, useState, useRef } from "react";
import { useApiHost } from "./use-api-host";
import { ChatMessage, ChatResponse } from "@/types";

export interface UseRagChatOptions {
  maxHistory?: number; // Maximum messages to keep in history (default: 20)
}

export const useRagChat = (options: UseRagChatOptions = {}) => {
  const { apiHost } = useApiHost();
  const { maxHistory = 20 } = options;

  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const abortControllerRef = useRef<AbortController | null>(null);

  const sendMessage = useCallback(
    async (
      subtitleId: number,
      message: string,
      language?: string
    ): Promise<ChatResponse | null> => {
      if (!message.trim()) {
        setError("Message cannot be empty");
        return null;
      }

      // Cancel any pending request
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
      abortControllerRef.current = new AbortController();

      setLoading(true);
      setError(null);

      // Add user message to history immediately
      const userMessage: ChatMessage = {
        role: "user",
        content: message,
        timestamp: new Date().toISOString(),
      };

      setMessages((prev) => {
        const updated = [...prev, userMessage];
        // Trim history if needed
        if (updated.length > maxHistory) {
          return updated.slice(-maxHistory);
        }
        return updated;
      });

      try {
        // Prepare history for API (excluding current message)
        const history = messages.map((m) => ({
          role: m.role,
          content: m.content,
        }));

        const res = await fetch(`${apiHost}/api/v1/rag/chat`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          credentials: "include",
          signal: abortControllerRef.current.signal,
          body: JSON.stringify({
            subtitle_id: subtitleId,
            message,
            history,
            language,
          }),
        });

        if (!res.ok) {
          const errorData = await res.json().catch(() => ({}));
          throw new Error(errorData.error || `HTTP ${res.status}`);
        }

        const data: ChatResponse = await res.json();

        // Add assistant message to history
        const assistantMessage: ChatMessage = {
          role: "assistant",
          content: data.message,
          timestamp: new Date().toISOString(),
          citations: data.citations,
        };

        setMessages((prev) => {
          const updated = [...prev, assistantMessage];
          if (updated.length > maxHistory) {
            return updated.slice(-maxHistory);
          }
          return updated;
        });

        return data;
      } catch (err) {
        if (err instanceof Error && err.name === "AbortError") {
          // Request was cancelled, don't set error
          return null;
        }
        const msg = err instanceof Error ? err.message : "Chat request failed";
        setError(msg);

        // Remove the pending user message if there was an error
        setMessages((prev) => prev.slice(0, -1));

        return null;
      } finally {
        setLoading(false);
        abortControllerRef.current = null;
      }
    },
    [apiHost, messages, maxHistory]
  );

  const clearChat = useCallback(() => {
    // Cancel any pending request
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
      abortControllerRef.current = null;
    }
    setMessages([]);
    setError(null);
    setLoading(false);
  }, []);

  const cancelRequest = useCallback(() => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
      abortControllerRef.current = null;
      setLoading(false);
    }
  }, []);

  return {
    messages,
    loading,
    error,
    sendMessage,
    clearChat,
    cancelRequest,
  };
};
