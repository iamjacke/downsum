import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck, Download } from "lucide-react";
import { useState, useRef, useEffect, useCallback } from "react";
import { Button } from "./ui/button";
import { SubtitleData, ContentFormat } from "@/types";
import { isExtensionPopup, cn } from "@/lib/utils";
import { subtitleModalUi } from "../styles/uiClasses";
import { SummaryPanel } from "./SummaryPanel";

function isMobile() {
  if (typeof window === "undefined") return false;
  return /Mobi|Android|iPhone|iPad|iPod|Opera Mini|IEMobile|WPDesktop/i.test(navigator.userAgent);
}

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
  const [downloaded, setDownloaded] = useState(false);
  // Тост для мобильных
  const [toast, setToast] = useState(false);

  // Скачивание файла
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
  // Определение класса модального окна в зависимости от устройства и окружения
  const modalSizeClass = isMobile()
    ? subtitleModalUi.contentMobile
    : isExtensionPopup()
      ? subtitleModalUi.contentExtensionPopup
      : subtitleModalUi.contentDefault;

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

  const renderTxt = (text: string) => {
    const paragraphs = text
      .replace(/\r\n/g, "\n")
      .split(/\n{2,}/)
      .map((p) => p.trim())
      .filter(Boolean);
    const blocks = paragraphs.length ? paragraphs : [text];
    return (
      <div className={subtitleModalUi.txtContent}>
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
  };

  return (
    <Dialog.Root open={open} onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        {/* overlay */}
        <Dialog.Overlay className={subtitleModalUi.overlay} />
        <Dialog.Content
          className={cn(
            // content base styles
            subtitleModalUi.contentBase,
            // conditional modal size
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
          {/* header */}
          <div className={subtitleModalUi.header}>
            {/* title */}
            <Dialog.Title className={subtitleModalUi.title}>
              {video?.title || video?.videoId}
              {format && (
                <span className={subtitleModalUi.formatBadge}>
                  {format}
                </span>
              )}
            </Dialog.Title>
            {/* close button */}
            <Dialog.Close asChild>
              <button className={subtitleModalUi.closeButton}>
                <X className="w-8 h-8" />
              </button>
            </Dialog.Close>
          </div>

          {format === "sum" ? (
            <SummaryPanel video={video} />
          ) : format === "txt" ? (
            renderTxt(content)
          ) : (
            <div className="flex-1 max-h-[80%]">
              {/* textarea */}
              <textarea
                ref={textAreaRef}
                value={content}
                onChange={() => {}}
                className={cn(
                  isMobile()
                    ? subtitleModalUi.textareaMobile
                    : subtitleModalUi.textareaDesktop
                )}
              />
              {/* Кнопка "Выделить всё" только для мобильных и не для summary */}
              {format !== "sum" && isMobile() && (
                <Button
                  variant="ghost"
                  className={subtitleModalUi.selectAllButton}
                  onClick={() => {
                    textAreaRef.current?.focus();
                    textAreaRef.current?.select();
                  }}
                >
                  Выделить всё
                </Button>
              )}
            </div>
          )}

          {/* action buttons */}
          {format !== "sum" && (
            <div className="flex gap-2 mt-2">
              <Button onClick={handleCopy} className={subtitleModalUi.copyButton} variant="secondary">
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
              <Button onClick={handleDownload} className={subtitleModalUi.copyButton} variant="secondary">
                {downloaded ? (
                  <>
                    <Download className="w-4 h-4 mr-2" /> Downloaded!
                  </>
                ) : (
                  <>
                    <Download className="w-4 h-4 mr-2" /> Download {format?.toUpperCase()}
                  </>
                )}
              </Button>
            </div>
          )}
          {/* Тост только для мобильных */}
          {toast && isMobile() && (
            <div className={subtitleModalUi.mobileToast}>
              Скопировано!
            </div>
          )}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};
