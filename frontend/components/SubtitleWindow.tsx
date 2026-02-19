// Stateless UI component. All logic and handlers are provided via props.
// Tailwind UI classes moved to uiClasses.ts
import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck, Download } from "lucide-react";
import { Button } from "./ui/button";
import { SubtitleData, ContentFormat } from "@/types";
import { isExtensionPopup, cn } from "@/lib/utils";
import React, { useEffect, useRef, useCallback, useState } from "react";
import { subtitleWindowUi } from "../styles/uiClasses";
import { SummaryPanel } from "./SummaryPanel";

export interface SubtitleWindowProps {
  open: boolean;
  onClose: () => void;
  content: string;
  format: ContentFormat | null;
  video: SubtitleData | null;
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
    textAreaRef,
    onOpenLocation,
  } = props;

  const [copied, setCopied] = useState(false);
  const [downloaded, setDownloaded] = useState(false);
  const [toast, setToast] = useState(false);
  const [loadTimedOut, setLoadTimedOut] = useState(false);

  // All hooks must be called unconditionally, before any return
  const [activeHash, setActiveHash] = useState<string>(
    typeof window !== "undefined" ? window.location.hash : ""
  );
  const prevHashRef = useRef<string | null>(null);
  // --- SRT keyword highlight config (Russian subtitle annotation tokens, kept as-is for matching) ---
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

  // 15s loading timeout for non-summary formats
  useEffect(() => {
    if (!open || format === "sum") {
      setLoadTimedOut(false);
      return;
    }
    if (content) {
      setLoadTimedOut(false);
      return;
    }
    const timer = setTimeout(() => setLoadTimedOut(true), 15000);
    return () => clearTimeout(timer);
  }, [open, content, format]);

  useEffect(() => {
    setCopied(false);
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
      // Clear hash on close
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

  const isMobile = typeof window !== "undefined" && window.innerWidth <= 600;

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(content);
      setCopied(true);
      if (isMobile) {
        setToast(true);
        setTimeout(() => {
          setToast(false);
        }, 2000);
      } else {
        onClose();
      }
    } catch {
      // ignore errors
    }
  };

  const handleDownload = useCallback(() => {
    if (!content || !format || format === "sum") return;

    const extension = format === "txt" ? "txt" : "srt";
    const mimeType = "text/plain;charset=utf-8";
    const filename = `${video?.title || video?.videoId || "subtitle"}.${extension}`;

    const blob = new Blob([content], { type: mimeType });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);

    setDownloaded(true);
    setTimeout(() => setDownloaded(false), 1500);
  }, [content, format, video?.title, video?.videoId]);

  // Plain text (TXT) rendering
  function renderTXT(txt: string) {
    const paragraphs = txt
      .replace(/\r\n/g, "\n")
      .split(/\n{2,}/)
      .map((p) => p.trim())
      .filter(Boolean);
    const blocks = paragraphs.length ? paragraphs : [txt];
    return (
      <div className={subtitleWindowUi.txtContent}>
        {blocks.map((p, i) => (
          <p
            key={`${i}-${p.slice(0, 16)}`}
            className={i === blocks.length - 1 ? "" : "mb-4"}
            style={{ whiteSpace: "pre-wrap" }}
          >
            {p}
          </p>
        ))}
      </div>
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
      <div className={subtitleWindowUi.srtContent}>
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
                subtitleWindowUi.srtEntryBase,
                isActive && subtitleWindowUi.srtEntryActive
              )}
            >
              <div className="flex items-center gap-2 mb-1">
                <span className={subtitleWindowUi.srtIndex}>{entry.index}</span>
                <a
                  href={`#${id}`}
                  className={cn(
                    subtitleWindowUi.srtTime,
                    isActive && subtitleWindowUi.srtTimeActive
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
                      <span className={cn(subtitleWindowUi.keywordSpan, style)}>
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
      <div className={isMobile ? subtitleWindowUi.mobileContentScroll : ""}>
        <div className={subtitleWindowUi.stickyHeader}>
          <div className={subtitleWindowUi.header}>
            <div className="flex items-center gap-2 min-w-0">
              <span className={subtitleWindowUi.title}>
                {video?.title || video?.videoId}
                {format && (
                  <span className={subtitleWindowUi.formatBadge}>
                    {format}
                  </span>
                )}
              </span>
              {format !== "sum" && (
                <div className="flex items-center gap-1">
                  <Button
                    onClick={handleCopy}
                    className={subtitleWindowUi.copyButton}
                    variant="secondary"
                    size="icon"
                    title={copied ? "Copied" : "Copy"}
                    aria-label="Copy"
                  >
                    <ClipboardCheck className={cn("w-4 h-4", copied && "text-green-500")} />
                  </Button>
                  <Button
                    onClick={handleDownload}
                    className={subtitleWindowUi.copyButton}
                    variant="secondary"
                    size="icon"
                    title={downloaded ? "Downloaded" : `Download ${format?.toUpperCase()}`}
                    aria-label="Download"
                  >
                    <Download className={cn("w-4 h-4", downloaded && "text-green-500")} />
                  </Button>
                </div>
              )}
            </div>
            <button
              className={subtitleWindowUi.closeButton}
              onClick={onClose}
              aria-label="Close"
              tabIndex={0}
            >
              <X className="w-5 h-5" />
            </button>
          </div>
          {isMobile && toast && (
            <div className="pb-2 text-xs text-center text-green-600 dark:text-green-400">
              Text copied to clipboard!
            </div>
          )}
        </div>
        {format === "sum" ? (
          <SummaryPanel video={video} />
        ) : loadTimedOut && !content ? (
          <div className="flex flex-col items-center justify-center py-10 gap-3 text-center">
            <p className="text-sm text-muted-foreground">
              Loading is taking longer than expected.
            </p>
            <div className="flex gap-2">
              <button
                className="text-xs px-3 py-1.5 rounded border border-border bg-background hover:bg-muted transition-colors"
                onClick={() => {
                  setLoadTimedOut(false);
                  if (video?.videoId && format && onOpenLocation) {
                    onOpenLocation(format as "txt" | "srt" | "sum", video.videoId);
                  }
                }}
              >
                Retry
              </button>
              <button
                className="text-xs px-3 py-1.5 rounded border border-border bg-background hover:bg-muted transition-colors"
                onClick={onClose}
              >
                Cancel
              </button>
            </div>
          </div>
        ) : format === "srt" ? (
          renderSRT(srtEntries, srtEntryRefs, activeHash, handleSrtTimeClick)
        ) : format === "txt" ? (
          renderTXT(content)
        ) : (
          <pre className={subtitleWindowUi.fallbackPre}>{content}</pre>
        )}
      </div>
    </>
  );

  if (!open) return null;

  if (isExtensionPopup()) {
    // Show as modal dialog (current behavior)
    return (
      <Dialog.Root open={open} onOpenChange={(open) => !open && onClose()}>
        <Dialog.Portal>
          <Dialog.Overlay className={subtitleWindowUi.modalOverlay} />
          <Dialog.Content
            className={cn(
              subtitleWindowUi.modalContent,
              subtitleWindowUi.modalSize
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
        subtitleWindowUi.drawerAside,
        isMobile
          ? "w-full max-w-full left-0 top-0 h-full rounded-none shadow-none fixed z-50"
          : "fixed right-0 top-0 h-full [width:calc(100vw)] max-w-[calc(100vw)] min-w-[200px] z-40"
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
