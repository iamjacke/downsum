import { useCallback, useState, useRef } from "react";
import { useApiHost } from "./use-api-host";
import { ChatMessage, ChatStreamChunk, Citation, ChatMetadata } from "@/types";

export interface UseRagChatStreamOptions {
  maxHistory?: number;
}

export const useRagChatStream = (options: UseRagChatStreamOptions = {}) => {
  const { apiHost } = useApiHost();
  const { maxHistory = 20 } = options;

  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isStreaming, setIsStreaming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [metadata, setMetadata] = useState<ChatMetadata | null>(null);
  const eventSourceRef = useRef<EventSource | null>(null);

  const sendMessage = useCallback(
    async (subtitleId: number, message: string, language?: string) => {
      if (!message.trim() || isStreaming) return;

      // Close any existing connection
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }

      setIsStreaming(true);
      setError(null);
      setMetadata(null);

      // Add user message immediately
      const userMessage: ChatMessage = {
        role: "user",
        content: message,
        timestamp: new Date().toISOString(),
      };

      // Add empty assistant message that will be filled with stream
      const assistantMessage: ChatMessage = {
        role: "assistant",
        content: "",
        timestamp: new Date().toISOString(),
      };

      setMessages((prev) => {
        const updated = [...prev, userMessage, assistantMessage];
        if (updated.length > maxHistory) {
          return updated.slice(-maxHistory);
        }
        return updated;
      });

      // Build URL with query params
      const url = new URL(`${apiHost}/api/v1/rag/chat/stream`);
      url.searchParams.set("subtitle_id", String(subtitleId));
      url.searchParams.set("message", message);
      if (language) {
        url.searchParams.set("language", language);
      }

      // Encode history (excluding current messages)
      const historyForApi = messages.map((m) => ({
        role: m.role,
        content: m.content,
      }));
      if (historyForApi.length > 0) {
        url.searchParams.set("history", JSON.stringify(historyForApi));
      }

      // Create EventSource for SSE
      const eventSource = new EventSource(url.toString(), {
        withCredentials: true,
      });
      eventSourceRef.current = eventSource;

      eventSource.onmessage = (event) => {
        const data = event.data;

        // Check for done signal
        if (data === "[DONE]") {
          eventSource.close();
          setIsStreaming(false);
          return;
        }

        try {
          const chunk: ChatStreamChunk = JSON.parse(data);

          switch (chunk.type) {
            case "content":
              // Append content to the last (assistant) message
              if (chunk.content) {
                setMessages((prev) => {
                  const updated = [...prev];
                  const lastMsg = updated[updated.length - 1];
                  if (lastMsg && lastMsg.role === "assistant") {
                    lastMsg.content += chunk.content;
                  }
                  return updated;
                });
              }
              break;

            case "citations":
              // Add citations to the last message
              if (chunk.citations) {
                setMessages((prev) => {
                  const updated = [...prev];
                  const lastMsg = updated[updated.length - 1];
                  if (lastMsg && lastMsg.role === "assistant") {
                    lastMsg.citations = chunk.citations;
                  }
                  return updated;
                });
              }
              break;

            case "done":
              // Store metadata
              if (chunk.metadata) {
                setMetadata(chunk.metadata);
              }
              break;

            case "error":
              setError(chunk.error || "Stream error occurred");
              eventSource.close();
              setIsStreaming(false);
              break;
          }
        } catch (e) {
          console.error("Failed to parse SSE chunk:", e, data);
        }
      };

      eventSource.onerror = (e) => {
        console.error("EventSource error:", e);
        eventSource.close();
        setIsStreaming(false);

        // Only set error if we were actually streaming
        if (eventSourceRef.current === eventSource) {
          setError("Connection lost");
        }
      };
    },
    [apiHost, messages, maxHistory, isStreaming]
  );

  const stopStreaming = useCallback(() => {
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
      eventSourceRef.current = null;
      setIsStreaming(false);
    }
  }, []);

  const clearChat = useCallback(() => {
    stopStreaming();
    setMessages([]);
    setError(null);
    setMetadata(null);
  }, [stopStreaming]);

  return {
    messages,
    isStreaming,
    error,
    metadata,
    sendMessage,
    stopStreaming,
    clearChat,
  };
};
