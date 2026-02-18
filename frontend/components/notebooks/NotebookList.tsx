import { Plus, Loader2, BookOpen } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Notebook } from "@/types";
import { NotebookCard } from "./NotebookCard";

interface NotebookListProps {
  notebooks: Notebook[];
  isLoading: boolean;
  error: string | null;
  onSelect: (nb: Notebook) => void;
  onDelete: (id: string) => void;
  onCreateClick: () => void;
}

export function NotebookList({
  notebooks,
  isLoading,
  error,
  onSelect,
  onDelete,
  onCreateClick,
}: NotebookListProps) {
  return (
    <div className="flex flex-col gap-3 px-4 py-3">
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium">Notebooks</span>
        <Button size="sm" onClick={onCreateClick}>
          <Plus className="h-3.5 w-3.5 mr-1" />
          New notebook
        </Button>
      </div>

      {isLoading && (
        <div className="flex items-center justify-center py-12 text-sm text-muted-foreground">
          <Loader2 className="h-4 w-4 animate-spin mr-2" />
          Loading notebooks…
        </div>
      )}

      {error && (
        <p className="text-sm text-destructive">{error}</p>
      )}

      {!isLoading && !error && notebooks.length === 0 && (
        <div className="flex flex-col items-center justify-center py-12 gap-3 text-center">
          <BookOpen className="h-10 w-10 text-muted-foreground" />
          <div>
            <p className="text-sm font-medium">No notebooks yet</p>
            <p className="text-xs text-muted-foreground mt-1">
              Create a notebook and add YouTube videos, PDFs, or web pages as sources.
            </p>
          </div>
          <Button size="sm" onClick={onCreateClick}>
            <Plus className="h-3.5 w-3.5 mr-1" />
            Create your first notebook
          </Button>
        </div>
      )}

      {!isLoading && !error && notebooks.length > 0 && (
        <div className="flex flex-col gap-2">
          {notebooks.map((nb) => (
            <NotebookCard
              key={nb.id}
              notebook={nb}
              onSelect={onSelect}
              onDelete={onDelete}
            />
          ))}
        </div>
      )}
    </div>
  );
}
