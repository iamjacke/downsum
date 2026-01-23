"use client";

import { useState, useCallback } from "react";
import { useRagSearch } from "@/hooks/use-rag-search";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Loader2, Search, X } from "lucide-react";
import { HybridSearchResult } from "@/types";

interface RagSearchBoxProps {
  subtitleId: number;
}

export const RagSearchBox = ({ subtitleId }: RagSearchBoxProps) => {
  const [query, setQuery] = useState("");
  const { results, loading, error, search, clearResults } = useRagSearch({
    subtitleId,
  });

  const handleSearch = useCallback(() => {
    if (query.trim()) {
      search(query);
    }
  }, [query, search]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === "Enter") {
        handleSearch();
      }
    },
    [handleSearch]
  );

  const handleClear = useCallback(() => {
    setQuery("");
    clearResults();
  }, [clearResults]);

  return (
    <div className="space-y-4">
      <div className="flex gap-2">
        <div className="relative flex-1">
          <Input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Search within subtitles..."
            className="pr-8"
          />
          {query && (
            <button
              onClick={handleClear}
              className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
            >
              <X className="h-4 w-4" />
            </button>
          )}
        </div>
        <Button onClick={handleSearch} disabled={loading || !query.trim()}>
          {loading ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <Search className="h-4 w-4" />
          )}
        </Button>
      </div>

      {error && (
        <Alert variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {results.length > 0 && (
        <div className="space-y-2">
          <p className="text-sm text-muted-foreground">
            Found {results.length} results
          </p>
          <div className="max-h-[400px] space-y-2 overflow-y-auto">
            {results.map((result) => (
              <SearchResultCard key={result.chunk_id} result={result} />
            ))}
          </div>
        </div>
      )}

      {!loading && !error && results.length === 0 && query && (
        <p className="text-sm text-muted-foreground">
          No results found for "{query}"
        </p>
      )}
    </div>
  );
};

interface SearchResultCardProps {
  result: HybridSearchResult;
}

const SearchResultCard = ({ result }: SearchResultCardProps) => {
  return (
    <div className="rounded-md border border-border bg-card p-3">
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-center gap-2 text-xs text-muted-foreground">
          {result.start_time && result.end_time && (
            <span className="font-mono">
              {result.start_time} - {result.end_time}
            </span>
          )}
          {result.speaker && (
            <span className="rounded bg-secondary px-1.5 py-0.5">
              {result.speaker}
            </span>
          )}
        </div>
        <div className="flex items-center gap-1 text-xs">
          <span
            className="rounded bg-blue-100 px-1.5 py-0.5 text-blue-700 dark:bg-blue-900 dark:text-blue-300"
            title={`Semantic: ${result.semantic_score.toFixed(3)}, BM25: ${result.bm25_score.toFixed(3)}`}
          >
            {result.score.toFixed(3)}
          </span>
        </div>
      </div>
      <p className="mt-2 text-sm">{result.content}</p>
      {result.context && (
        <p className="mt-1 text-xs italic text-muted-foreground">
          {result.context}
        </p>
      )}
    </div>
  );
};
