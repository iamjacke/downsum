import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck } from "lucide-react";
import { useState } from "react";
import { Button } from "./ui/button";

type SubtitleFormat = "txt" | "srt";

type SubtitleData = {
  videoId: string;
  title?: string;
  url: string;
};

interface Props {
  open: boolean;
  onClose: () => void;
  content: string;
  format: SubtitleFormat | null;
  video: SubtitleData | null;
}

export const SubtitleModal = ({ open, onClose, content, format, video }: Props) => {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(content);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
      onClose();
    } catch (err) {
      console.error("Failed to copy:", err);
    }
  };

  return (
    <Dialog.Root open={open} onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-black/50 z-40" />
        <Dialog.Content
          className="fixed z-50 top-1/2 left-1/2 w-[90vw] max-w-md max-h-[90vh] overflow-y-auto -translate-x-1/2 -translate-y-1/2 bg-white dark:bg-zinc-900 rounded-lg shadow-lg p-4 border border-border"
        >
          <div className="flex justify-between items-center mb-2">
            <Dialog.Title className="text-sm font-medium">
              {video?.title || video?.videoId} ({format})
            </Dialog.Title>
            <Dialog.Close asChild>
              <button className="text-muted-foreground hover:text-foreground">
                <X className="w-4 h-4" />
              </button>
            </Dialog.Close>
          </div>

          <pre className="text-sm whitespace-pre-wrap max-h-[50vh] overflow-y-auto mb-4">
            {content}
          </pre>

          <Button onClick={handleCopy} className="w-full" variant="secondary">
            {copied ? (
              <>
                <ClipboardCheck className="w-4 h-4 mr-2" /> Скопировано!
              </>
            ) : (
              <>
                <ClipboardCheck className="w-4 h-4 mr-2" /> Скопировать и закрыть
              </>
            )}
          </Button>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};
