// Stateless UI component. All logic and handlers are provided via props.
import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck } from "lucide-react";
import { Button } from "./ui/button";
import { SubtitleData, ContentFormat } from "@/types";
import { isExtensionPopup, cn } from "@/lib/utils";
import ReactMarkdown from "react-markdown";
import React, { useEffect, useRef, useCallback, useState } from "react";

export interface SubtitleWindowProps {
  open: boolean;
  onClose: () => void;
  content: string;
  format: ContentFormat | null;
  video: SubtitleData | null;
  copied: boolean;
  onCopy: () => void;
  textAreaRef?: React.RefObject<HTMLTextAreaElement>;
  onOpenLocation?: (type: "txt" | "srt" | "sum", videoId: string | undefined) => void;
}

export const SubtitleWindow = (props: SubtitleWindowProps) => {
  const {
    open,
    onClose,
    content,
    format,
    video,
    copied,
    onCopy,
    textAreaRef,
    onOpenLocation,
  } = props;

  // Все хуки должны быть вызваны всегда, до любого return
  const [activeHash, setActiveHash] = useState<string>(
    typeof window !== "undefined" ? window.location.hash : ""
  );
  const prevHashRef = useRef<string | null>(null);
  // --- SRT keyword highlight config (moved out for reuse) ---
  const keywordStyles: Record<string, string> = {
    "[музыка]": "bg-blue-100 text-blue-700 dark:bg-blue-900 dark:text-blue-200",
    "[аплодисменты]": "bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-200",
    "[смех]": "bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200",
    "[шум]": "bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-200",
  };
  const keywordRegex = new RegExp(
    Object.keys(keywordStyles).map(k => k.replace(/\[/g, "\\[").replace(/\]/g, "\\]")).join("|"),
    "gi"
  );
  // --- SRT entry refs and scroll/highlight effect ---
  const srtEntryRefs = useRef<Record<string, HTMLDivElement | null>>({});
  // SRT parser and formatting (function, no hooks)
  function parseSRT(srt: string) {
    // Splitting SRT blocks
    const blocks = srt
      .replace(/\r\n/g, "\n")
      .replace(/\r/g, "\n")
      .split(/\n{2,}/)
      .map((block) => block.trim())
      .filter(Boolean);
    return blocks
      .map((block) => {
        const lines = block.split("\n");
        if (lines.length < 2) return null;
        const index = lines[0];
        const time = lines[1];
        const text = lines.slice(2).join("\n");
        return { index, time, text };
      })
      .filter(Boolean);
  }
  // Compute SRT entries at top-level so we can use them in effect and render
  const srtEntries = React.useMemo(() => (format === "srt" ? parseSRT(content) : []), [format, content]);

  useEffect(() => {
    // moved hook to always run, with open as a dep, but effect logic gated as before
    if (!open) return;
    // Save previous hash
    prevHashRef.current = window.location.hash;
    let type: "txt" | "srt" | "sum" | undefined;
    if (format === "txt") type = "txt";
    else if (format === "srt") type = "srt";
    else if (format === "sum") type = "sum";
    if (onOpenLocation && video?.videoId && type) {
      onOpenLocation(type, video.videoId);
    } else if (video?.videoId && type) {
      window.location.hash = `#sub-${video.videoId}-${type}`;
    }
    // Listen to hashchange for highlight
    const onHashChange = () => setActiveHash(window.location.hash);
    window.addEventListener("hashchange", onHashChange);
    setActiveHash(window.location.hash);
    return () => {
      // Просто очищаем hash
      window.location.hash = "";
      window.removeEventListener("hashchange", onHashChange);
    };
    // eslint-disable-next-line
  }, [open, video?.videoId, format]);

  useEffect(() => {
    if (format !== "srt" || !activeHash || !video?.videoId) return;
    // Match #sub-<videoId>-srt-<index>
    const match = activeHash.match(new RegExp(`^#sub-${video.videoId}-srt-(\\d+)$`));
    if (match) {
      const id = `sub-${video.videoId}-srt-${match[1]}`;
      const el = srtEntryRefs.current[id];
      if (el) {
        el.scrollIntoView({ behavior: "smooth", block: "center" });
      }
    }
  }, [activeHash, format, srtEntries.length, video?.videoId]);

  const handleSrtTimeClick = React.useCallback(
    (id: string) => (e: React.MouseEvent) => {
      e.preventDefault();
      if (window.location.hash === `#${id}`) {
        // Already active, just highlight/scroll
        setActiveHash(`#${id}`);
        const el = srtEntryRefs.current[id];
        if (el) el.scrollIntoView({ behavior: "smooth", block: "center" });
      } else {
        window.location.hash = `#${id}`;
      }
    },
    []
  );

  // Plain text (TXT) rendering
  function renderTXT(txt: string) {
    return (
      <pre className="text-sm whitespace-pre-wrap bg-muted/40 max-h-[60vh] overflow-y-auto mb-2 rounded border border-input p-2 font-mono">{txt}</pre>
    );
  }

  // Highlight time ranges and keywords in SRT
  function renderSRT(
    entries: ReturnType<typeof parseSRT>,
    entryRefs: React.MutableRefObject<Record<string, HTMLDivElement | null>>,
    activeHash: string,
    handleTimeClick: (id: string) => (e: React.MouseEvent) => void
  ) {
    // videoId is required for unique SRT ids
    if (!video?.videoId) return null;
    return (
      <div className="overflow-y-auto max-h-[60vh] mb-2 space-y-4 px-1">
        {entries.map((entry, i) => {
          const id = `sub-${video.videoId}-srt-${entry.index}`;
          const isActive = activeHash === `#${id}`;
          return (
            <div
              key={id}
              id={id}
              ref={el => {
                entryRefs.current[id] = el;
              }}
              className={cn(
                "p-2 mb-1 border rounded shadow-sm border-border bg-muted/40",
                isActive && "bg-yellow-100 dark:bg-yellow-900 border-yellow-400"
              )}
            >
              <div className="flex items-center gap-2 mb-1">
                <span className="font-mono text-xs text-muted-foreground">{entry.index}</span>
                <a
                  href={`#${id}`}
                  className={cn(
                    "text-xs font-mono px-2 py-0.5 rounded bg-zinc-200 dark:bg-zinc-800 text-blue-700 dark:text-blue-200 transition-colors hover:bg-blue-200 dark:hover:bg-blue-700",
                    isActive && "ring-2 ring-blue-400"
                  )}
                  onClick={handleTimeClick(id)}
                >
                  {entry.time}
                </a>
              </div>
              <div className="text-sm whitespace-pre-line">
                {entry.text.split(keywordRegex).map((part, j) => {
                  // If not first, previous match is a keyword
                  if (j === 0) return part;
                  // Find matched keyword
                  const before = entry.text.match(keywordRegex)?.[j - 1] || "";
                  const style =
                    keywordStyles[
                      Object.keys(keywordStyles).find(
                        k => k.toLowerCase() === before.toLowerCase()
                      ) || ""
                    ] || "bg-gray-200 text-gray-800";
                  return (
                    <React.Fragment key={j}>
                      <span className={cn("inline-block px-2 py-0.5 mr-1 rounded font-semibold text-xs align-middle", style)}>
                        {before}
                      </span>
                      {part}
                    </React.Fragment>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    );
  }

  // Main renderContent function (no hooks inside)
  const renderContent = () => (
    <>
      <div className="flex items-center justify-between pb-2 mb-4 border-b">
        <span className="text-lg font-semibold tracking-tight text-foreground dark:text-white">
          {video?.title || video?.videoId}
          {format && (
            <span className="ml-2 text-xs font-medium text-muted-foreground uppercase bg-accent px-2 py-0.5 rounded">
              {format}
            </span>
          )}
        </span>
        <button
          className="transition-colors text-muted-foreground hover:text-foreground"
          onClick={onClose}
          aria-label="Close"
          tabIndex={0}
        >
          <X className="w-5 h-5" />
        </button>
      </div>
      {/* Copy/Copy-and-Close button above content, with extra spacing */}
      <div className="mb-4">
        <Button onClick={onCopy} className="w-full" variant="secondary">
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
      </div>
      {/* Content area */}
      {format === "sum" ? (
        <div className="prose dark:prose-invert w-full max-w-none max-h-[60vh] overflow-y-auto text-sm">
          <ReactMarkdown>{content}</ReactMarkdown>
        </div>
      ) : format === "srt" ? (
        renderSRT(srtEntries, srtEntryRefs, activeHash, handleSrtTimeClick)
      ) : format === "txt" ? (
        renderTXT(content)
      ) : (
        // fallback for other formats, show as plain pre
        <pre className="text-sm whitespace-pre-wrap max-h-[60vh] overflow-y-auto mb-2 w-full bg-white dark:bg-zinc-900 border border-input rounded p-2 font-mono">{content}</pre>
      )}
    </>
  );

  if (!open) return null;

  if (isExtensionPopup()) {
    // Show as modal dialog (current behavior)
    const modalSizeClass = "w-[95vw] max-w-[480px] max-h-[85vh]";
    return (
      <Dialog.Root open={open} onOpenChange={(open) => !open && onClose()}>
        <Dialog.Portal>
          <Dialog.Overlay className="fixed inset-0 z-40 bg-black/50" />
          <Dialog.Content
            className={cn(
              "fixed z-50 top-1/2 left-1/2 overflow-y-auto -translate-x-1/2 -translate-y-1/2 bg-white dark:bg-zinc-900 rounded-lg shadow-lg p-4 border border-border",
              modalSizeClass
            )}
            // focus/autoFocus logic should be handled outside via props
          >
            {renderContent()}
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    );
  }

  // Web browser: Drawer sidebar from right (no overlay, not fixed, just aside at right)
  return (
    <aside
      className={cn(
        "flex-1 min-w-0 h-screen bg-white dark:bg-zinc-900 shadow-2xl flex flex-col p-4 border-l border-border"
      )}
      role="dialog"
      aria-modal="true"
      tabIndex={-1}
      onClick={e => e.stopPropagation()}
    >
      {renderContent()}
    </aside>
  );
};
