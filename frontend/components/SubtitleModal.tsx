// Определение isMobile на верхнем уровне
function isMobile() {
  if (typeof window === "undefined") return false;
  return /Mobi|Android|iPhone|iPad|iPod|Opera Mini|IEMobile|WPDesktop/i.test(navigator.userAgent);
}

import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck } from "lucide-react";
import { useState, useRef, useEffect } from "react";
import { Button } from "./ui/button";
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
  // Тост для мобильных
  const [toast, setToast] = useState(false);
  const modalSizeClass = isMobile()
    ? "w-[99vw] max-w-[99vw] max-h-[95dvh] p-2 rounded-md"
    : isExtensionPopup()
      ? "w-[95vw] max-w-[480px] max-h-[85vh] p-4 rounded-lg"
      : "w-[95vw] max-w-4xl max-h-[95vh] p-4 rounded-lg";

  // Копирование: разное поведение для мобильных и десктопа
  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(content);
      setCopied(true);
      if (isMobile()) {
        setToast(true);
        setTimeout(() => setToast(false), 1400);
        setTimeout(() => setCopied(false), 1200);
      } else {
        setTimeout(() => setCopied(false), 1200);
        onClose();
      }
    } catch (err) {
      console.error("Failed to copy:", err);
    }
  };

  const textAreaRef = useRef<HTMLTextAreaElement>(null);
  // Автофокус: только для десктопа
  useEffect(() => {
    if (open && textAreaRef.current && !isMobile()) {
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
            if (!isMobile()) {
              textAreaRef.current?.focus();
              textAreaRef.current?.select();
            }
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
              <button className="min-w-[44px] min-h-[44px] flex items-center justify-center text-muted-foreground hover:text-foreground">
                <X className="w-8 h-8" />
              </button>
            </Dialog.Close>
          </div>

          {format === "sum" ? (
            <div className="prose dark:prose-invert w-full max-w-none max-h-[60vh] overflow-y-auto mb-4 text-sm">
              <ReactMarkdown>{content}</ReactMarkdown>
            </div>
          ) : (
            <>
              <textarea
                ref={textAreaRef}
                value={content}
                onChange={() => {}}
                className={
                  isMobile()
                    ? "text-base p-3 min-h-[100px] max-h-[40vh] mb-3 w-full bg-white dark:bg-zinc-900 border border-input rounded resize-none focus:outline focus:outline-ring focus:outline-2"
                    : "text-sm whitespace-pre-wrap max-h-[50vh] overflow-y-auto mb-4 w-full bg-white dark:bg-zinc-900 border border-input rounded p-2 resize-none focus:outline focus:outline-ring focus:outline-2"
                }
              />
              {/* Кнопка "Выделить всё" только для мобильных и не для summary */}
              {format !== "sum" && isMobile() && (
                <Button
                  variant="ghost"
                  className="w-full mb-3 min-h-[44px] text-base bg-muted"
                  onClick={() => {
                    textAreaRef.current?.focus();
                    textAreaRef.current?.select();
                  }}
                >
                  Выделить всё
                </Button>
              )}
            </>
          )}

          <Button onClick={handleCopy} className="w-full min-h-[44px] text-base" variant="secondary">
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
          {/* Тост только для мобильных */}
          {toast && isMobile() && (
            <div className="fixed z-50 px-5 py-3 text-base text-white -translate-x-1/2 bg-green-600 rounded-lg shadow-lg left-1/2 bottom-5">
              Скопировано!
            </div>
          )}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};
