import {
  CalendarDays,
  Clipboard,
  ChevronDown,
  ChevronUp,
  Loader2,
  Text,
  X,
} from "lucide-react";
import { ExternalLink } from "lucide-react";
import { useEffect, useRef, useState, useTransition, useCallback } from "react";
import { Button } from "./components/ui/button";
import { Input } from "./components/ui/input";
import { SubtitleCard } from "./components/SubtitleCard";
import { SubtitleModal } from "./components/SubtitleModal";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./components/ui/dropdown";
import { DropdownMenuSeparator } from "@radix-ui/react-dropdown-menu";
import { API_HOST, PRODUCTION_URL, LOCAL_URL, INITIAL_DATE } from "@/constants";
import { cn, extractYouTubeVideoId, fetchWithTimeout, isChromeExtension } from "@/lib/utils";
import { FETCH_TIMEOUT_MS } from "@/constants";
import { CSSTransition } from "react-transition-group";
import { SubtitleData, SubtitleStatus, ContentFormat } from "@/types";
import {
  Tooltip,
  TooltipTrigger,
  TooltipContent,
} from "@/components/ui/tooltip";

const MAX_RETRIES = 5;
const RETRY_DELAY_MS = 2000;

export const Popup = () => {
  const [errorMessage, setErrorMessage] = useState("");
  useEffect(() => {
    if (errorMessage) {
      const timer = setTimeout(() => setErrorMessage(""), 3000);
      return () => clearTimeout(timer);
    }
  }, [errorMessage]);

  const [search, setSearch] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [subtitles, setSubtitles] = useState<SubtitleData[]>([]);
  const [modalSubContent, setModalSubContent] = useState<string | null>(null);
  const [modalSumContent, setModalSumContent] = useState<string | null>(null);

  const [modalFormat, setModalFormat] = useState<ContentFormat | null>(null);
  const [currentVideo, setCurrentVideo] = useState<SubtitleData | null>(null);
  const [sortMode, setSortMode] = useState<"date" | "alpha">("date");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const inputRef = useRef<HTMLInputElement>(null);
  const [isPending, startTransition] = useTransition();
  const nodeRef = useRef(null);
  const [error, setError] = useState<string | null>(null);

  // Validate YouTube URL
  const isValidYoutubeURL = (value: string) =>
    /(?:https?:\/\/)?(?:www\.)?(?:youtube\.com\/(?:watch\?(.*&)?v=|v\/|embed\/|shorts\/|live\/)|youtu\.be\/)([a-zA-Z0-9_-]{11})/.test(
      value
    );

  // Initial fetch with retry
  useEffect(() => {
    inputRef.current?.focus();

    let attempts = 0;
    let cancelled = false;

    function fetchWithRetry() {
      fetch(`${API_HOST}/api/v1/list`)
        .then((res) => {
          if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
          return res.json();
        })
        .then((data: SubtitleData[]) => {
          if (!cancelled) setSubtitles(data);
        })
        .catch(() => {
          attempts++;
          if (attempts < MAX_RETRIES && !cancelled) {
            setTimeout(fetchWithRetry, RETRY_DELAY_MS);
          } else if (!cancelled) {
            setError("❌ Cannot load subtitles");
          }
        });
    }
    fetchWithRetry();
    return () => {
      cancelled = true;
    };
  }, []);

  const handlePaste = async () => {
    try {
      const text = await navigator.clipboard.readText();
      setSearch(text);
    } catch (err) {
      console.error("Clipboard error", err);
    }
  };

  // == СЮДА КОЛЛБЕК ДЛЯ ОБНОВЛЕНИЯ СТАТУСА ==
  const handleStatusUpdate = useCallback(
    (videoId: string, status: SubtitleStatus, data?: Partial<SubtitleData>) => {
      console.log("handleStatusUpdate", this);
      setSubtitles((prev) =>
        prev.map((s) =>
          s.videoId === videoId ? { ...s, status, ...(data || {}) } : s
        )
      );
      if (status.state === "error") {
        console.error(
          `SubtitleStatus error videoId: ${videoId}, status: ${status}`
        );
        setErrorMessage("Ошибка: не удалось получить статус субтитров");
      }
    },
    []
  );

  const handleSubmit = async () => {
    if (!isValidYoutubeURL(search)) return;
    const videoId = extractYouTubeVideoId(search);
    if (!videoId || subtitles.find((s) => s.videoId === videoId)) return;

    setIsLoading(true);
    setErrorMessage("");
    try {
      const res = await fetchWithTimeout(
        `${API_HOST}/api/v1/fetch/${encodeURIComponent(search)}`,
        {},
        FETCH_TIMEOUT_MS
      );
      if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
      const data = await res.json();
      setSubtitles((prev) => [data, ...prev]);
    } catch (error) {
      if ((error as any).name === "AbortError") {
        setErrorMessage("⏱️ Запрос прерван из-за превышения таймаута");
      } else {
        setErrorMessage("❌ Failed to download subtitle");
      }
    } finally {
      setIsLoading(false);
      setSearch("");
    }
  };

  const handleDelete = (id: string) => {
    fetch(`${API_HOST}/api/v1/delete/${id}`, { method: "DELETE" }).then(() =>
      setSubtitles((prev) => prev.filter((v) => v.videoId !== id))
    );
  };

  const openSubModal = (video: SubtitleData, format: ContentFormat) => {
    fetch(`${API_HOST}/api/v1/view/${video.videoId}/${format}`)
      .then((res) => res.json())
      .then((json) => json.content)
      .then((text) => {
        setModalSubContent(text);
        setModalFormat(format);
        setCurrentVideo(video);
      });
  };

  const openSumModal = (video: SubtitleData) => {
    fetch(`${API_HOST}/api/v1/view/${video.videoId}/summary`)
      .then((res) => res.json())
      .then((json) => json.summary)
      .then((text) => {
        setModalSumContent(text);
        setModalFormat("sum");
        setCurrentVideo(video);
      });
  };

  const closeModal = () => {
    setModalSumContent(null);
    setModalSubContent(null);
    setModalFormat(null);
    setCurrentVideo(null);
  };

  const filtered = subtitles.filter((s) => {
    const videoIdMatch = s.videoId?.includes(search);
    const urlMatch = s.url?.includes(search);
    const titleMatch = s.title?.toLowerCase().includes(search.toLowerCase());
    const searchVideoId = extractYouTubeVideoId(search);
    const extractedMatch = searchVideoId && s.videoId?.includes(searchVideoId);
    return videoIdMatch || urlMatch || titleMatch || extractedMatch;
  });

  const sorted = [...filtered].sort((a, b) => {
    const factor = sortDirection === "asc" ? 1 : -1;
    if (sortMode === "alpha") {
      return factor * (a.title || "").localeCompare(b.title || "");
    } else {
      const aTime = new Date(a.createdAt || INITIAL_DATE).getTime();
      const bTime = new Date(b.createdAt || INITIAL_DATE).getTime();
      return factor * (aTime - bTime);
    }
  });

  const [apiHost, setApiHost] = useState<string>(
    () => localStorage.getItem("apiHost") || LOCAL_URL
  );

  useEffect(() => {
    localStorage.setItem("apiHost", apiHost);
  }, [apiHost]);

  const toggleHost = () => {
    setApiHost((prev) => (prev === LOCAL_URL ? PRODUCTION_URL : LOCAL_URL));
  };

  console.log("rendered", this);
  return (
    <div className="relative w-[380px] h-[480px] bg-background text-foreground border border-muted rounded-md overflow-hidden">
      <div className="absolute inset-0 overflow-y-auto">
        <div className="flex items-center justify-between px-4 mt-3 space-x-2">
          <h1 className="text-lg font-medium">YouTube Subtitles</h1>
          {isChromeExtension() && (
            <a
              href={apiHost === LOCAL_URL ? "http://localhost:5173/" : "https://positive-comfort-production.up.railway.app/"}
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center text-sm text-blue-500 hover:underline"
            >
              <ExternalLink className="w-4 h-4 mr-1" />
            </a>
          )}
          <button
            className="px-2 py-1 text-xs text-lg font-medium border rounded"
            onClick={toggleHost}
          >
            API: {apiHost === LOCAL_URL ? "Local" : "Production"}
            {error && <div style={{ color: "red" }}>{error}</div>}
          </button>
        </div>

        <div className="sticky top-0 z-20 px-4 pt-4 pb-3 space-y-2 bg-background">
          <div className="relative flex items-center gap-2">
            <Input
              ref={inputRef}
              placeholder="Paste a link or search"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="flex-1 pr-20 border-border"
            />
            {search.length > 0 ? (
              <button
                onClick={() => setSearch("")}
                className="absolute -translate-y-1/2 right-3 top-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="w-4 h-4" />
              </button>
            ) : (
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={handlePaste}
                    className="absolute right-0 -translate-y-1/2 top-1/2"
                  >
                    <Clipboard className="w-4 h-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="top">Paste</TooltipContent>
              </Tooltip>
            )}
          </div>

          {isValidYoutubeURL(search) &&
            !subtitles.some(
              (s) => s.videoId === extractYouTubeVideoId(search)
            ) && (
              <Button
                onClick={handleSubmit}
                disabled={isLoading}
                className="w-full"
              >
                {isLoading ? (
                  <Loader2 className="w-4 h-4 animate-spin" />
                ) : (
                  "Скачать"
                )}
              </Button>
            )}
        </div>

        <div className="px-4 pb-4 space-y-3">
          <div className="flex items-center justify-between text-sm text-muted-foreground">
            {!errorMessage && sorted.length > 0 && (
              <span>Found: {sorted.length}</span>
            )}
            <CSSTransition
              in={!!errorMessage}
              timeout={300}
              classNames="fade"
              unmountOnExit
              nodeRef={nodeRef}
            >
              <span ref={nodeRef} className="text-red-500">
                {errorMessage}
              </span>
            </CSSTransition>
            {sorted.length > 0 && (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="hover:bg-transparent ring-0 ring-offset-0 focus:outline-none focus:ring-0 focus:ring-offset-0"
                  >
                    {sortMode === "date" ? (
                      sortDirection === "asc" ? (
                        <CalendarDays className="w-4 h-4 transition-transform rotate-180 text-primary" />
                      ) : (
                        <CalendarDays className="w-4 h-4 transition-transform text-primary" />
                      )
                    ) : sortDirection === "asc" ? (
                      <Text className="w-4 h-4 transition-transform rotate-180 text-primary" />
                    ) : (
                      <Text className="w-4 h-4 transition-transform text-primary" />
                    )}
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent className="bg-background border border-border p-1 rounded z-30 shadow-md min-w-[160px] text-sm">
                  <DropdownMenuItem
                    onSelect={() => setSortMode("date")}
                    className={cn(
                      "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                      sortMode === "date" && "text-muted-foreground"
                    )}
                  >
                    <CalendarDays className="w-4 h-4" /> By Date
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onSelect={() => setSortMode("alpha")}
                    className={cn(
                      "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                      sortMode === "alpha" && "text-muted-foreground"
                    )}
                  >
                    <Text className="w-4 h-4" /> By Alphabet
                  </DropdownMenuItem>
                  <DropdownMenuSeparator className="h-px my-1 bg-border" />
                  <DropdownMenuItem
                    onSelect={() => setSortDirection("desc")}
                    className={cn(
                      "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                      sortDirection === "desc" && "text-muted-foreground"
                    )}
                  >
                    <ChevronDown className="w-4 h-4" /> Newest First
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    onSelect={() => setSortDirection("asc")}
                    className={cn(
                      "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                      sortDirection === "asc" && "text-muted-foreground"
                    )}
                  >
                    <ChevronUp className="w-4 h-4" /> Oldest First
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </div>
          {sorted.map((video) => (
            <SubtitleCard
              key={video.videoId}
              video={video}
              onSumOpen={openSumModal}
              onSubOpen={openSubModal}
              onDelete={handleDelete}
              onStatusUpdate={handleStatusUpdate}
            />
          ))}
        </div>
      </div>

      <SubtitleModal
        open={!!modalSubContent}
        onClose={closeModal}
        content={modalSubContent || ""}
        format={modalFormat}
        video={currentVideo}
      />
      <SubtitleModal
        open={!!modalSumContent}
        onClose={closeModal}
        content={modalSumContent || ""}
        format={"sum"}
        video={currentVideo}
      />
    </div>
  );
};
