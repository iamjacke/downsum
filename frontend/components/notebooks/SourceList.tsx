import { Plus, Trash2, Loader2, CheckCircle2, XCircle, Clock, Youtube, Globe, FileText } from "lucide-react";
import { Button } from "@/components/ui/button";
import { NotebookSource } from "@/types";

interface SourceListProps {
  sources: NotebookSource[];
  isLoading: boolean;
  onAddClick: () => void;
  onDelete: (sourceId: string) => void;
}

const STATUS_ICON: Record<NotebookSource["status"], React.ReactNode> = {
  pending: <Clock className="h-3.5 w-3.5 text-muted-foreground" />,
  processing: <Loader2 className="h-3.5 w-3.5 text-blue-500 animate-spin" />,
  completed: <CheckCircle2 className="h-3.5 w-3.5 text-emerald-500" />,
  failed: <XCircle className="h-3.5 w-3.5 text-destructive" />,
};

function SourceTypeIcon({ type }: { type: NotebookSource["source_type"] }) {
  switch (type) {
    case "youtube":
      return <Youtube className="h-3.5 w-3.5 text-red-500" />;
    case "url":
      return <Globe className="h-3.5 w-3.5 text-blue-500" />;
    default:
      return <FileText className="h-3.5 w-3.5 text-muted-foreground" />;
  }
}

export function SourceList({
  sources,
  isLoading,
  onAddClick,
  onDelete,
}: SourceListProps) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium text-muted-foreground">
          {sources.length} source{sources.length !== 1 ? "s" : ""}
        </span>
        <Button size="sm" variant="outline" onClick={onAddClick}>
          <Plus className="h-3.5 w-3.5 mr-1" />
          Add source
        </Button>
      </div>

      {isLoading && sources.length === 0 && (
        <div className="flex items-center justify-center py-8 text-sm text-muted-foreground">
          <Loader2 className="h-4 w-4 animate-spin mr-2" />
          Loading sources…
        </div>
      )}

      {!isLoading && sources.length === 0 && (
        <div className="flex flex-col items-center justify-center py-8 gap-2 text-center">
          <p className="text-sm text-muted-foreground">No sources yet</p>
          <p className="text-xs text-muted-foreground">
            Add a YouTube URL, web page, or text file to get started.
          </p>
        </div>
      )}

      {sources.map((source) => (
        <div
          key={source.id}
          className="flex items-start gap-3 rounded-lg border border-border p-3"
        >
          <div className="mt-0.5">
            <SourceTypeIcon type={source.source_type} />
          </div>
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2">
              <span className="text-sm font-medium truncate">
                {source.title || source.input}
              </span>
              {STATUS_ICON[source.status]}
            </div>
            <p className="text-xs text-muted-foreground truncate mt-0.5">
              {source.input}
            </p>
            {source.error && (
              <p className="text-xs text-destructive mt-1">{source.error}</p>
            )}
          </div>
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7 shrink-0 text-muted-foreground hover:text-destructive"
            onClick={() => onDelete(source.id)}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        </div>
      ))}
    </div>
  );
}
