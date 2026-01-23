"use client";

import { useEffect } from "react";
import { useRagChunks } from "@/hooks/use-rag-chunks";
import { Button } from "@/components/ui/button";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Loader2, RefreshCw, Database } from "lucide-react";
import { SubtitleChunk } from "@/types";

interface ChunksViewerProps {
  subtitleId: number;
}

export const ChunksViewer = ({ subtitleId }: ChunksViewerProps) => {
  const { chunks, totalCount, loading, error, fetchChunks, indexSubtitle } =
    useRagChunks({ subtitleId, autoFetch: true });

  // Refresh when subtitleId changes
  useEffect(() => {
    fetchChunks();
  }, [subtitleId, fetchChunks]);

  const handleIndex = async () => {
    try {
      await indexSubtitle();
    } catch {
      // Error is handled by the hook
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <h4 className="font-medium">Chunks</h4>
          {totalCount > 0 && (
            <Badge variant="secondary">{totalCount} total</Badge>
          )}
        </div>
        <div className="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={fetchChunks}
            disabled={loading}
          >
            {loading ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <RefreshCw className="h-4 w-4" />
            )}
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={handleIndex}
            disabled={loading}
            title="Index subtitle for hybrid search"
          >
            <Database className="mr-1 h-4 w-4" />
            Index
          </Button>
        </div>
      </div>

      {error && (
        <Alert variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {loading && chunks.length === 0 && (
        <div className="flex items-center justify-center py-8">
          <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
        </div>
      )}

      {!loading && chunks.length === 0 && !error && (
        <div className="rounded-md border border-dashed p-6 text-center">
          <p className="text-sm text-muted-foreground">
            No chunks found. Click "Index" to process this subtitle for RAG.
          </p>
        </div>
      )}

      {chunks.length > 0 && (
        <div className="max-h-[500px] space-y-2 overflow-y-auto">
          {chunks.map((chunk) => (
            <ChunkCard key={chunk.id} chunk={chunk} />
          ))}
        </div>
      )}
    </div>
  );
};

interface ChunkCardProps {
  chunk: SubtitleChunk;
}

const ChunkCard = ({ chunk }: ChunkCardProps) => {
  return (
    <div className="rounded-md border border-border bg-card p-3">
      <div className="flex items-start justify-between gap-2">
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <span className="font-mono">#{chunk.chunk_index + 1}</span>
          {chunk.start_time && chunk.end_time && (
            <span className="font-mono">
              {chunk.start_time} - {chunk.end_time}
            </span>
          )}
          {chunk.speaker && (
            <Badge variant="outline" className="text-xs">
              {chunk.speaker}
            </Badge>
          )}
        </div>
        <Badge variant="secondary" className="text-xs">
          {chunk.token_count} tokens
        </Badge>
      </div>

      <p className="mt-2 text-sm">{chunk.content}</p>

      {chunk.chunk_summary && (
        <p className="mt-2 border-t pt-2 text-xs italic text-muted-foreground">
          {chunk.chunk_summary}
        </p>
      )}
    </div>
  );
};
