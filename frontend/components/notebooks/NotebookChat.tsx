import { useRef, useState, useEffect } from "react";
import { Send, Loader2, BookOpen } from "lucide-react";
import { Button } from "@/components/ui/button";
import { NotebookChatMessage } from "@/hooks/use-notebook-query";
import { NotebookCitation } from "@/types";

interface NotebookChatProps {
  messages: NotebookChatMessage[];
  isQuerying: boolean;
  error: string | null;
  onQuery: (text: string) => void;
  hasContent: boolean;
}

function CitationList({ citations }: { citations: NotebookCitation[] }) {
  if (!citations.length) return null;
  return (
    <div className="mt-2 flex flex-col gap-1">
      <span className="text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
        Sources
      </span>
      {citations.map((c, i) => (
        <div key={c.chunk_id} className="rounded bg-muted px-2 py-1 text-xs text-muted-foreground">
          <span className="font-mono mr-1">[{i + 1}]</span>
          {c.start_time && <span className="mr-1">{c.start_time}</span>}
          {c.text_preview}
        </div>
      ))}
    </div>
  );
}

export function NotebookChat({
  messages,
  isQuerying,
  error,
  onQuery,
  hasContent,
}: NotebookChatProps) {
  const [input, setInput] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages, isQuerying]);

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    const text = input.trim();
    if (!text || isQuerying) return;
    onQuery(text);
    setInput("");
  }

  function handleKeyDown(e: React.KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      handleSubmit(e);
    }
  }

  if (!hasContent) {
    return (
      <div className="flex flex-col items-center justify-center py-12 gap-3 text-center">
        <BookOpen className="h-8 w-8 text-muted-foreground" />
        <p className="text-sm text-muted-foreground">
          Add and process sources first to enable chat.
        </p>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full">
      {/* Message list */}
      <div className="flex-1 overflow-y-auto flex flex-col gap-3 pb-2">
        {messages.length === 0 && (
          <div className="flex flex-col items-center justify-center py-12 gap-2 text-center">
            <p className="text-sm text-muted-foreground">
              Ask a question about your notebook sources.
            </p>
          </div>
        )}

        {messages.map((msg, i) => (
          <div
            key={i}
            className={`flex ${msg.role === "user" ? "justify-end" : "justify-start"}`}
          >
            <div
              className={`max-w-[85%] rounded-lg px-3 py-2 text-sm ${
                msg.role === "user"
                  ? "bg-primary text-primary-foreground"
                  : "bg-muted"
              }`}
            >
              <p className="whitespace-pre-wrap">{msg.content}</p>
              {msg.role === "assistant" && msg.citations && msg.citations.length > 0 && (
                <CitationList citations={msg.citations} />
              )}
            </div>
          </div>
        ))}

        {isQuerying && (
          <div className="flex justify-start">
            <div className="bg-muted rounded-lg px-3 py-2 flex items-center gap-2 text-sm text-muted-foreground">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              Thinking…
            </div>
          </div>
        )}

        {error && (
          <p className="text-xs text-destructive px-1">{error}</p>
        )}

        <div ref={bottomRef} />
      </div>

      {/* Input */}
      <form
        onSubmit={handleSubmit}
        className="flex gap-2 border-t border-border pt-3 mt-2"
      >
        <textarea
          ref={textareaRef}
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="Ask about your sources…"
          rows={1}
          className="flex-1 resize-none rounded-md border border-input bg-background px-3 py-2 text-sm placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring"
          style={{ minHeight: "38px", maxHeight: "120px" }}
        />
        <Button
          type="submit"
          size="icon"
          disabled={!input.trim() || isQuerying}
          className="shrink-0"
        >
          <Send className="h-4 w-4" />
        </Button>
      </form>
    </div>
  );
}
