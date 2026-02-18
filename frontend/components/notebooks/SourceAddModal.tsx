import { useState } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NotebookSource } from "@/types";

interface SourceAddModalProps {
  open: boolean;
  onClose: () => void;
  onAdd: (
    type: NotebookSource["source_type"],
    input: string,
    title?: string
  ) => Promise<void>;
}

const SOURCE_TYPES: { value: NotebookSource["source_type"]; label: string; placeholder: string }[] = [
  { value: "youtube", label: "YouTube URL", placeholder: "https://youtube.com/watch?v=..." },
  { value: "url", label: "Web URL", placeholder: "https://example.com/article" },
  { value: "txt", label: "Text file path", placeholder: "/path/to/file.txt" },
  { value: "pdf", label: "PDF file path", placeholder: "/path/to/file.pdf" },
];

export function SourceAddModal({ open, onClose, onAdd }: SourceAddModalProps) {
  const [sourceType, setSourceType] = useState<NotebookSource["source_type"]>("youtube");
  const [input, setInput] = useState("");
  const [title, setTitle] = useState("");
  const [isAdding, setIsAdding] = useState(false);
  const [error, setError] = useState("");

  const currentType = SOURCE_TYPES.find((t) => t.value === sourceType)!;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!input.trim()) return;
    setIsAdding(true);
    setError("");
    try {
      await onAdd(sourceType, input.trim(), title.trim() || undefined);
      setInput("");
      setTitle("");
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to add source");
    } finally {
      setIsAdding(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={(v) => !v && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Add Source</DialogTitle>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-2">
          <div className="flex flex-col gap-1.5">
            <Label>Source type</Label>
            <div className="flex gap-2 flex-wrap">
              {SOURCE_TYPES.map((t) => (
                <button
                  key={t.value}
                  type="button"
                  onClick={() => setSourceType(t.value)}
                  className={`px-3 py-1 rounded-full text-xs border transition-colors ${
                    sourceType === t.value
                      ? "bg-primary text-primary-foreground border-primary"
                      : "border-border hover:bg-accent"
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="src-input">{currentType.label}</Label>
            <Input
              id="src-input"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder={currentType.placeholder}
              autoFocus
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="src-title">Title (optional)</Label>
            <Input
              id="src-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Custom title for this source"
            />
          </div>

          {error && <p className="text-xs text-destructive">{error}</p>}

          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={!input.trim() || isAdding}>
              {isAdding ? "Adding…" : "Add Source"}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
