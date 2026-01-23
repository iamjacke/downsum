"use client";

import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { RagSearchBox } from "./RagSearchBox";
import { DeepSummaryForm } from "./DeepSummaryForm";
import { ChunksViewer } from "./ChunksViewer";

interface RagPanelProps {
  subtitleId: number | null;
}

export const RagPanel = ({ subtitleId }: RagPanelProps) => {
  if (!subtitleId) {
    return (
      <div className="rounded-lg border border-border bg-background p-4">
        <p className="text-sm text-muted-foreground">
          Select a subtitle to use RAG analysis features.
        </p>
      </div>
    );
  }

  return (
    <div className="rounded-lg border border-border bg-background p-4">
      <h3 className="mb-4 text-lg font-semibold">RAG Analysis</h3>

      <Tabs defaultValue="search" className="w-full">
        <TabsList className="grid w-full grid-cols-3">
          <TabsTrigger value="search">Search</TabsTrigger>
          <TabsTrigger value="summary">Deep Summary</TabsTrigger>
          <TabsTrigger value="chunks">Chunks</TabsTrigger>
        </TabsList>

        <TabsContent value="search" className="mt-4">
          <RagSearchBox subtitleId={subtitleId} />
        </TabsContent>

        <TabsContent value="summary" className="mt-4">
          <DeepSummaryForm subtitleId={subtitleId} />
        </TabsContent>

        <TabsContent value="chunks" className="mt-4">
          <ChunksViewer subtitleId={subtitleId} />
        </TabsContent>
      </Tabs>
    </div>
  );
};
