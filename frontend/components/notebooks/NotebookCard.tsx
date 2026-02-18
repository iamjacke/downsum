import { BookOpen, Trash2, Layers, MessageSquare } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Notebook } from "@/types";

interface NotebookCardProps {
  notebook: Notebook;
  onSelect: (nb: Notebook) => void;
  onDelete: (id: string) => void;
}

export function NotebookCard({ notebook, onSelect, onDelete }: NotebookCardProps) {
  return (
    <div
      className="flex flex-col gap-2 rounded-lg border border-border bg-card p-4 shadow-sm hover:shadow-md transition-shadow cursor-pointer"
      onClick={() => onSelect(notebook)}
    >
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <BookOpen className="h-4 w-4 text-muted-foreground shrink-0" />
          <span className="font-medium text-sm truncate">{notebook.name}</span>
        </div>
        <Button
          variant="ghost"
          size="icon"
          className="h-7 w-7 shrink-0 text-muted-foreground hover:text-destructive"
          onClick={(e) => {
            e.stopPropagation();
            onDelete(notebook.id);
          }}
        >
          <Trash2 className="h-3.5 w-3.5" />
        </Button>
      </div>

      {notebook.description && (
        <p className="text-xs text-muted-foreground line-clamp-2">
          {notebook.description}
        </p>
      )}

      <div className="flex items-center gap-3 mt-1 text-xs text-muted-foreground">
        <span className="flex items-center gap-1">
          <Layers className="h-3 w-3" />
          {notebook.source_count} source{notebook.source_count !== 1 ? "s" : ""}
        </span>
        <span className="flex items-center gap-1">
          <MessageSquare className="h-3 w-3" />
          {notebook.chunk_count} chunks
        </span>
      </div>
    </div>
  );
}
