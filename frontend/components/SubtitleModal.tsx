import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck } from "lucide-react";
import { useState } from "react";
import { Button } from "./ui/button";
import { useEffect, useRef } from "react";
import { SubtitleData, ContentFormat } from "@/types";
import { isExtensionPopup, cn } from "@/lib/utils";
import ReactMarkdown from "react-markdown";

interface Props {
  open: boolean;
  onClose: () => void;
  content: string;
  format: ContentFormat | null;
  video: SubtitleData | null;
}

export const SubtitleModal = ({
  open,
  onClose,
  content,
  format,
  video,
}: Props) => {
  const [copied, setCopied] = useState(false);
  const modalSizeClass = isExtensionPopup()
    ? "w-[95vw] max-w-[480px] max-h-[85vh]" // для popup — чуть больше, но в пределах
    : "w-[95vw] max-w-4xl max-h-[95vh]"; // для обычной веб-страницы — до 768px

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

  const textAreaRef = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    if (open && textAreaRef.current) {
      textAreaRef.current.focus();
      textAreaRef.current.select();
    }
  }, [open]);

  return (
    <Dialog.Root open={open} onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-black/50" />
        <Dialog.Content
          className={cn(
            "fixed z-50 top-1/2 left-1/2 overflow-y-auto -translate-x-1/2 -translate-y-1/2 bg-white dark:bg-zinc-900 rounded-lg shadow-lg p-4 border border-border",
            modalSizeClass
          )}
          onOpenAutoFocus={(e) => {
            e.preventDefault();
            textAreaRef.current?.focus();
            textAreaRef.current?.select();
          }}
        >
          <div className="flex items-center justify-between pb-2 mb-4 border-b">
            <Dialog.Title className="text-lg font-semibold tracking-tight text-foreground dark:text-white">
              {video?.title || video?.videoId}
              {format && (
                <span className="ml-2 text-xs font-medium text-muted-foreground uppercase bg-accent px-2 py-0.5 rounded">
                  {format}
                </span>
              )}
            </Dialog.Title>
            <Dialog.Close asChild>
              <button className="transition-colors text-muted-foreground hover:text-foreground">
                <X className="w-5 h-5" />
              </button>
            </Dialog.Close>
          </div>

          {format === "sum" ? (
            <div className="prose dark:prose-invert w-full max-w-none max-h-[60vh] overflow-y-auto mb-4 text-sm">
              <ReactMarkdown>{content}</ReactMarkdown>
            </div>
          ) : (
            <textarea
              ref={textAreaRef}
              value={content}
              onChange={() => {}}
              className="text-sm whitespace-pre-wrap max-h-[50vh] overflow-y-auto mb-4 w-full bg-white dark:bg-zinc-900 border border-input rounded p-2 resize-none focus:outline focus:outline-ring focus:outline-2"
              rows={10}
            />
          )}

          <Button onClick={handleCopy} className="w-full" variant="secondary">
            {copied ? (
              <>
                <ClipboardCheck className="w-4 h-4 mr-2" /> Copied!
              </>
            ) : (
              <>
                <ClipboardCheck className="w-4 h-4 mr-2" /> Copy and Close
              </>
            )}
          </Button>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};
