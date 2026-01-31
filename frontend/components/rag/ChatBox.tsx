"use client";

import { useState, useCallback, useRef, useEffect } from "react";
import { useRagChatStream } from "@/hooks/use-rag-chat-stream";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Badge } from "@/components/ui/badge";
import {
  Loader2,
  Send,
  Trash2,
  User,
  Bot,
  Clock,
  StopCircle,
  Zap,
} from "lucide-react";
import { ChatMessage, Citation } from "@/types";
import { cn } from "@/lib/utils";

interface ChatBoxProps {
  subtitleId: number;
  language?: string;
}

export const ChatBox = ({ subtitleId, language }: ChatBoxProps) => {
  const [input, setInput] = useState("");
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const { messages, isStreaming, error, metadata, sendMessage, stopStreaming, clearChat } =
    useRagChatStream();

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const handleSend = useCallback(async () => {
    const trimmedInput = input.trim();
    if (!trimmedInput || isStreaming) return;

    setInput("");
    await sendMessage(subtitleId, trimmedInput, language);
  }, [input, isStreaming, sendMessage, subtitleId, language]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === "Enter" && !e.shiftKey) {
        e.preventDefault();
        handleSend();
      }
    },
    [handleSend]
  );

  const handleClear = useCallback(() => {
    clearChat();
    setInput("");
    textareaRef.current?.focus();
  }, [clearChat]);

  return (
    <div className="flex flex-col h-[500px] border rounded-lg bg-background">
      {/* Messages area */}
      <ScrollArea className="flex-1 p-4">
        {messages.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-full text-muted-foreground">
            <Bot className="h-12 w-12 mb-4 opacity-50" />
            <p className="text-sm text-center">
              Ask questions about the video content.
              <br />
              I'll use the transcript to provide accurate answers.
            </p>
          </div>
        ) : (
          <div className="space-y-4">
            {messages.map((message, index) => (
              <MessageBubble key={index} message={message} />
            ))}
            {isStreaming && (
              <div className="flex items-center gap-2 text-muted-foreground">
                <Zap className="h-4 w-4 animate-pulse text-yellow-500" />
                <span className="text-sm">Streaming...</span>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={stopStreaming}
                  className="h-6 px-2"
                >
                  <StopCircle className="h-3 w-3 mr-1" />
                  Stop
                </Button>
              </div>
            )}
            <div ref={messagesEndRef} />
          </div>
        )}
      </ScrollArea>

      {/* Error display */}
      {error && (
        <div className="px-4 pb-2">
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        </div>
      )}

      {/* Input area */}
      <div className="border-t p-4">
        <div className="flex gap-2">
          <Textarea
            ref={textareaRef}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Ask a question about the video..."
            className="min-h-[60px] max-h-[120px] resize-none"
            disabled={isStreaming}
          />
          <div className="flex flex-col gap-2">
            <Button
              onClick={handleSend}
              disabled={isStreaming || !input.trim()}
              size="icon"
              className="h-[60px]"
            >
              {isStreaming ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Send className="h-4 w-4" />
              )}
            </Button>
            {messages.length > 0 && (
              <Button
                onClick={handleClear}
                variant="outline"
                size="icon"
                className="h-8"
                title="Clear chat"
              >
                <Trash2 className="h-3 w-3" />
              </Button>
            )}
          </div>
        </div>
        <p className="text-xs text-muted-foreground mt-2">
          Press Enter to send, Shift+Enter for new line
        </p>
      </div>
    </div>
  );
};

// Message bubble component
const MessageBubble = ({ message }: { message: ChatMessage }) => {
  const isUser = message.role === "user";

  return (
    <div
      className={cn(
        "flex gap-3",
        isUser ? "flex-row-reverse" : "flex-row"
      )}
    >
      {/* Avatar */}
      <div
        className={cn(
          "flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center",
          isUser ? "bg-primary text-primary-foreground" : "bg-muted"
        )}
      >
        {isUser ? (
          <User className="h-4 w-4" />
        ) : (
          <Bot className="h-4 w-4" />
        )}
      </div>

      {/* Message content */}
      <div
        className={cn(
          "flex flex-col max-w-[80%]",
          isUser ? "items-end" : "items-start"
        )}
      >
        <div
          className={cn(
            "rounded-lg px-4 py-2",
            isUser
              ? "bg-primary text-primary-foreground"
              : "bg-muted"
          )}
        >
          <p className="text-sm whitespace-pre-wrap">{message.content}</p>
        </div>

        {/* Citations for assistant messages */}
        {!isUser && message.citations && message.citations.length > 0 && (
          <div className="mt-2 flex flex-wrap gap-1">
            {message.citations.slice(0, 3).map((citation, idx) => (
              <CitationBadge key={idx} citation={citation} />
            ))}
            {message.citations.length > 3 && (
              <Badge variant="outline" className="text-xs">
                +{message.citations.length - 3} more
              </Badge>
            )}
          </div>
        )}

        {/* Timestamp */}
        {message.timestamp && (
          <div className="flex items-center gap-1 mt-1 text-xs text-muted-foreground">
            <Clock className="h-3 w-3" />
            {new Date(message.timestamp).toLocaleTimeString()}
          </div>
        )}
      </div>
    </div>
  );
};

// Citation badge component
const CitationBadge = ({ citation }: { citation: Citation }) => {
  return (
    <Badge
      variant="secondary"
      className="text-xs cursor-help"
      title={citation.text_preview}
    >
      {citation.start_time ? (
        <>
          <Clock className="h-3 w-3 mr-1" />
          {citation.start_time}
        </>
      ) : (
        `Ref ${citation.chunk_id.slice(0, 6)}`
      )}
    </Badge>
  );
};
