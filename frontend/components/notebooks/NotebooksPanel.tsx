import { useState } from "react";
import { Notebook } from "@/types";
import { useNotebooks } from "@/hooks/use-notebooks";
import { NotebookList } from "./NotebookList";
import { NotebookDetail } from "./NotebookDetail";
import { NotebookCreateModal } from "./NotebookCreateModal";

export function NotebooksPanel() {
  const { notebooks, isLoading, error, createNotebook, deleteNotebook } =
    useNotebooks();

  const [selectedNotebook, setSelectedNotebook] = useState<Notebook | null>(null);
  const [createOpen, setCreateOpen] = useState(false);

  async function handleDelete(id: string) {
    if (!confirm("Delete this notebook and all its sources?")) return;
    await deleteNotebook(id);
    if (selectedNotebook?.id === id) {
      setSelectedNotebook(null);
    }
  }

  if (selectedNotebook) {
    return (
      <NotebookDetail
        notebook={selectedNotebook}
        onBack={() => setSelectedNotebook(null)}
      />
    );
  }

  return (
    <>
      <NotebookList
        notebooks={notebooks}
        isLoading={isLoading}
        error={error}
        onSelect={setSelectedNotebook}
        onDelete={handleDelete}
        onCreateClick={() => setCreateOpen(true)}
      />
      <NotebookCreateModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreate={async (name, description) => {
          await createNotebook(name, description);
        }}
      />
    </>
  );
}
