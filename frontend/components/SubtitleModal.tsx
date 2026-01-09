import * as Dialog from "@radix-ui/react-dialog";
import { X, ClipboardCheck } from "lucide-react";
import { useState, useRef, useEffect } from "react";
import { Button } from "./ui/button";
import { SubtitleData, ContentFormat } from "@/types";
import { isExtensionPopup, cn } from "@/lib/utils";
import ReactMarkdown from "react-markdown";
import { subtitleModalUi } from "../styles/uiClasses";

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
  // Тост для мобильных
  const [toast, setToast] = useState(false);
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
            // markdown container
            <div className={subtitleModalUi.markdown}>
              <ReactMarkdown>{content}</ReactMarkdown>
            </div>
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

          {/* copy button */}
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
