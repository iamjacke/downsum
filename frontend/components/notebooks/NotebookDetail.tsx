import { ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Notebook } from "@/types";
import { useNotebookSources } from "@/hooks/use-notebook-sources";
import { useNotebookQuery } from "@/hooks/use-notebook-query";
import { SourceList } from "./SourceList";
import { SourceAddModal } from "./SourceAddModal";
import { NotebookChat } from "./NotebookChat";
import { useState } from "react";

interface NotebookDetailProps {
  notebook: Notebook;
  onBack: () => void;
}

export function NotebookDetail({ notebook, onBack }: NotebookDetailProps) {
  const [addSourceOpen, setAddSourceOpen] = useState(false);

  const {
    sources,
    isLoading: sourcesLoading,
    addSource,
    deleteSource,
  } = useNotebookSources(notebook.id);

  const { messages, isQuerying, error: queryError, query } = useNotebookQuery(notebook.id);

  const hasCompletedSources = sources.some((s) => s.status === "completed");

  async function handleAddSource(
    type: Parameters<typeof addSource>[0],
    input: string,
    title?: string
  ) {
    await addSource(type, input, title);
  }

  async function handleDeleteSource(sourceId: string) {
    if (!confirm("Remove this source from the notebook?")) return;
    await deleteSource(sourceId);
  }

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center gap-2 px-4 py-3 border-b border-border">
        <Button variant="ghost" size="icon" className="h-7 w-7" onClick={onBack}>
          <ArrowLeft className="h-4 w-4" />
        </Button>
        <div className="flex-1 min-w-0">
          <h2 className="text-sm font-semibold truncate">{notebook.name}</h2>
          {notebook.description && (
            <p className="text-xs text-muted-foreground truncate">
              {notebook.description}
            </p>
          )}
        </div>
      </div>

      {/* Tabs */}
      <Tabs defaultValue="sources" className="flex-1 flex flex-col min-h-0">
        <TabsList className="mx-4 mt-2 grid w-[calc(100%-2rem)] grid-cols-2">
          <TabsTrigger value="sources">Sources</TabsTrigger>
          <TabsTrigger value="chat">Chat</TabsTrigger>
        </TabsList>

        <TabsContent value="sources" className="flex-1 overflow-y-auto px-4 py-3">
          <SourceList
            sources={sources}
            isLoading={sourcesLoading}
            onAddClick={() => setAddSourceOpen(true)}
            onDelete={handleDeleteSource}
          />
        </TabsContent>

        <TabsContent value="chat" className="flex-1 flex flex-col min-h-0 px-4 py-3">
          <NotebookChat
            messages={messages}
            isQuerying={isQuerying}
            error={queryError}
            onQuery={query}
            hasContent={hasCompletedSources}
          />
        </TabsContent>
      </Tabs>

      <SourceAddModal
        open={addSourceOpen}
        onClose={() => setAddSourceOpen(false)}
        onAdd={handleAddSource}
      />
    </div>
  );
}
