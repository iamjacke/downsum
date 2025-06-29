import { popupUi } from "@/styles/uiClasses";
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
import { LoadingPlaceholder } from "@/components/ui/loading";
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
import { cn, extractYouTubeVideoId, fetchWithTimeout, isChromeExtension, isLocalEnv } from "@/lib/utils";
import { FETCH_TIMEOUT_MS } from "@/constants";
import { CSSTransition } from "react-transition-group";
import { SubtitleData, SubtitleStatus, ContentFormat } from "@/types";
import {
  Tooltip,
  TooltipTrigger,
  TooltipContent,
} from "@/components/ui/tooltip";
import { SubtitleWindow } from "./components/SubtitleWindow";
import clsx from "clsx";


const MAX_RETRIES = 1;
const RETRY_DELAY_MS = 2000;
const PAGE_SIZE = 20;

let retryTimeout: NodeJS.Timeout;

// Debounce hook
function useDebouncedValue(value: string, delay: number) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const handler = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(handler);
  }, [value, delay]);
  return debounced;
}

export const Popup = () => {
  const [errorMessage, setErrorMessage] = useState("");
  const RETRY_INTERVAL = 30;
  const [retryCountdown, setRetryCountdown] = useState(RETRY_INTERVAL);
  const [isRetrying, setIsRetrying] = useState(false);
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
  // Track if the first subtitle fetch has completed
  const [subtitlesLoaded, setSubtitlesLoaded] = useState(false);
  const [sortMode, setSortMode] = useState<"date" | "alpha">("date");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const inputRef = useRef<HTMLInputElement>(null);
  const [isPending, startTransition] = useTransition();
  const nodeRef = useRef(null);
  const [error, setError] = useState<string | null>(null);
  const isFetching = (isRetrying || isLoading) && subtitles.length === 0;
  const [copied, setCopied] = useState(false);
  const handleCopy = useCallback(() => {
    setCopied(true);
    setTimeout(() => setCopied(false), 1200);
  }, []);

  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalResults, setTotalResults] = useState(0);
  const debouncedSearch = useDebouncedValue(search, 1000);

  // Validate YouTube URL
  const isValidYoutubeURL = (value: string) =>
    /(?:https?:\/\/)?(?:www\.)?(?:youtube\.com\/(?:watch\?(.*&)?v=|v\/|embed\/|shorts\/|live\/)|youtu\.be\/)([a-zA-Z0-9_-]{11})/.test(
      value
    );

  // Initial fetch with retry
  useEffect(() => {
    inputRef.current?.focus();

    let cancelled = false;
    let attempts = 0;

    function fetchWithRetry(pageNum = 1, searchQuery = "") {
      setIsLoading(true);
      let url;
      if (searchQuery.trim().length > 0) {
        url = `${API_HOST}/api/v1/search?query=${encodeURIComponent(searchQuery)}&page=${pageNum}&limit=${PAGE_SIZE}`;
      } else {
        url = `${API_HOST}/api/v1/list?page=${pageNum}&limit=${PAGE_SIZE}`;
      }
      console.log("Fetching:", url);
      fetch(url)
        .then((res) => {
          if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
          return res.json();
        })
        .then((data) => {
          // data: { results, page, limit, total, ... }
          const { results, total, limit } = data;
          if (!cancelled) setSubtitles(Array.isArray(results) ? results : []);
          if (!cancelled) setIsLoading(false);
          if (!cancelled) setSubtitlesLoaded(true);
          if (!cancelled && total && limit) {
            setTotalResults(total);
            setTotalPages(Math.ceil(total / limit));
          }
        })
        .catch(() => {
          console.log("Fetch failed, retrying...");
          if (!cancelled) setIsLoading(false);
          attempts++;
          if (attempts < MAX_RETRIES && !cancelled) {
            setTimeout(() => fetchWithRetry(pageNum, searchQuery), RETRY_DELAY_MS);
          } else if (!cancelled) {
            if (!cancelled) setIsLoading(false);
            setRetryCountdown(RETRY_INTERVAL);
            setIsRetrying(true);
            retryTimeout = setInterval(() => {
              setRetryCountdown((prev) => {
                if (prev <= 1) {
                  clearInterval(retryTimeout);
                  setIsRetrying(false);
                  fetchWithRetry(pageNum, searchQuery);
                  return RETRY_INTERVAL;
                }
                return prev - 1;
              });
            }, 1000);
          }
        });
    }
    fetchWithRetry(page, debouncedSearch);
    return () => {
      cancelled = true;
    };
  }, [page, API_HOST, debouncedSearch]);

  // Сброс page на 1 при изменении search
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch]);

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
          `SubtitleStatus error videoId: ${videoId}, status: ${status.state}`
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
      setSearch("");
    } catch (error) {
      if ((error as any).name === "AbortError") {
        setErrorMessage("⏱️ Запрос прерван из-за превышения таймаута");
      } else {
        setErrorMessage("❌ Failed to download subtitle");
      }
    } finally {
      setIsLoading(false);
    }
  };

  const handleDelete = (id: string) => {
    fetch(`${API_HOST}/api/v1/delete/${id}`, { method: "DELETE" }).then(() =>
      setSubtitles((prev) => prev.filter((v) => v.videoId !== id))
    );
  };

  // Update hash for subtitle modals
  const handleOpenLocation = (type: "txt" | "srt" | "sum", videoId: string | undefined) => {
    if (!videoId) return;
    window.location.hash = `#sub-${videoId}-${type}`;
  };

  // Helper: close all modals and reset modal state
  const closeModal = useCallback(() => {
    setModalSumContent(null);
    setModalSubContent(null);
    setModalFormat(null);
    setCurrentVideo(null);
    // Always reset hash when closing modal
    window.location.hash = "";
  }, []);

  // Helper to open subtitle modal, closing any currently open modal first
  const openSubModal = useCallback(
    (video: SubtitleData, format: ContentFormat) => {
      // Перед открытием нового окна всегда сначала сбрасываем hash, затем выставляем нужный
      window.location.hash = "";
      // If another modal is open, close it first, then open the new one after state reset
      if (modalSumContent || modalSubContent) {
        closeModal();
        setTimeout(() => {
          window.location.hash = `#sub-${video.videoId}-${format}`;
          if (!subtitlesLoaded) return;
          fetch(`${API_HOST}/api/v1/view/${video.videoId}/${format}`)
            .then((res) => res.text())
            .then((text) => {
              setModalSubContent(text);
              setModalFormat(format);
              setCurrentVideo(video);
              // handleOpenLocation(format, video.videoId); // hash уже установлен выше
            });
        }, 0);
      } else {
        window.location.hash = `#sub-${video.videoId}-${format}`;
        if (!subtitlesLoaded) return;
        fetch(`${API_HOST}/api/v1/view/${video.videoId}/${format}`)
          .then((res) => res.text())
          .then((text) => {
            setModalSubContent(text);
            setModalFormat(format);
            setCurrentVideo(video);
            // handleOpenLocation(format, video.videoId); // hash уже установлен выше
          });
      }
    },
    [modalSumContent, modalSubContent, closeModal, subtitlesLoaded]
  );

  // Helper to open summary modal, closing any currently open modal first
  const openSumModal = useCallback(
    (video: SubtitleData) => {
      // Перед открытием нового окна всегда сначала сбрасываем hash, затем выставляем нужный
      window.location.hash = "";
      if (modalSumContent || modalSubContent) {
        closeModal();
        setTimeout(() => {
          window.location.hash = `#sub-${video.videoId}-sum`;
          if (!subtitlesLoaded) return;
          fetch(`${API_HOST}/api/v1/view/${video.videoId}/summary`)
            .then((res) => res.text())
            .then((text) => {
              setModalSumContent(text);
              setModalFormat("sum");
              setCurrentVideo(video);
              // handleOpenLocation("sum", video.videoId); // hash уже установлен выше
            });
        }, 0);
      } else {
        window.location.hash = `#sub-${video.videoId}-sum`;
        if (!subtitlesLoaded) return;
        fetch(`${API_HOST}/api/v1/view/${video.videoId}/summary`)
          .then((res) => res.text())
          .then((text) => {
            setModalSumContent(text);
            setModalFormat("sum");
            setCurrentVideo(video);
            // handleOpenLocation("sum", video.videoId); // hash уже установлен выше
          });
      }
    },
    [modalSumContent, modalSubContent, closeModal, subtitlesLoaded]
  );

  // closeModal is now defined above as useCallback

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

  const [apiHost, setApiHost] = useState<string>(() => {
    const stored = localStorage.getItem("apiHost");
    if (stored) return stored;
    return isLocalEnv ? LOCAL_URL : PRODUCTION_URL;
  });

  useEffect(() => {
    localStorage.setItem("apiHost", apiHost);
  }, [apiHost]);

  const toggleHost = () => {
    setApiHost((prev) => {
      const next = prev === LOCAL_URL ? PRODUCTION_URL : LOCAL_URL;
      localStorage.setItem("apiHost", next);
      return next;
    });
    window.location.reload();
  };

  // Handle location.hash after subtitles are loaded
  useEffect(() => {
    if (!subtitlesLoaded) return;
    // Only process hash if not loading and subtitles exist
    const hash = window.location.hash;
    // Example hash: #sub-VIDEOID-txt, #sub-VIDEOID-srt, #sub-VIDEOID-sum
    const match = hash.match(/^#sub-([a-zA-Z0-9_-]{11,})-(txt|srt|sum)$/);
    if (match) {
      const videoId = match[1];
      const type = match[2] as ContentFormat | "sum";
      const video = subtitles.find((s) => s.videoId === videoId);
      if (!video) return;
      if (type === "sum") {
        // Only open if not already open or for different video
        if (!(modalSumContent && currentVideo?.videoId === videoId)) {
          openSumModal(video);
        }
      } else if (type === "txt" || type === "srt") {
        if (!(modalSubContent && currentVideo?.videoId === videoId && modalFormat === type)) {
          openSubModal(video, type);
        }
      }
    }
    // If hash doesn't match, close modal
    else if ((modalSumContent || modalSubContent) && !hash) {
      closeModal();
    }
    // eslint-disable-next-line
  }, [subtitlesLoaded, subtitles, openSubModal, openSumModal]);

  // Пагинация UI
  const renderPagination = () => {
    if (totalPages <= 1) return null;
    const pages = [];
    for (let i = 1; i <= totalPages; ++i) {
      pages.push(
        <button
          key={i}
          onClick={() => setPage(i)}
          style={{
            margin: 2,
            padding: '4px 10px',
            borderRadius: 6,
            border: i === page ? '2px solid #2563eb' : '1px solid #ddd',
            background: i === page ? '#e0e7ff' : '#fff',
            color: i === page ? '#2563eb' : '#222',
            fontWeight: i === page ? 600 : 400,
            cursor: 'pointer',
            minWidth: 32,
          }}
          disabled={i === page}
        >
          {i}
        </button>
      );
    }
    return (
      <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap', margin: '16px 0', justifyContent: 'center' }}>
        {pages}
      </div>
    );
  };

  console.log("rendered", this);
  return (
    <div className={clsx(popupUi.container)}>
      <div
        style={{ minWidth: 380, maxWidth: 380, width: "100%" }}
        className={clsx(
          popupUi.inner,
          isChromeExtension() ? "h-[480px]" : "h-screen"
        )}
      >
        <div className={clsx(popupUi.scroll)}>
          <div className={clsx(popupUi.header)}>
            <div className={clsx(popupUi.headerTitleRow)}>
              <h1 className="text-lg font-medium">YouTube Summarizer</h1>
              {isChromeExtension() && (
                <a
                  href={
                    apiHost === LOCAL_URL
                      ? "http://localhost:5173/"
                      : "https://downsum-production.up.railway.app/"
                  }
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex items-center text-sm text-blue-500 hover:underline"
                >
                  <ExternalLink className="w-4 h-4" />
                </a>
              )}
            </div>
            <button
              className={popupUi.apiButton}
              onClick={toggleHost}
            >
              API: {apiHost === LOCAL_URL ? "Local" : "Production"}
              {error && <div style={{ color: "red" }}>{error}</div>}
            </button>
          </div>

          {!isFetching ? (
            <>
              <div className={clsx(popupUi.stickySearch)}>
                <div className={clsx(popupUi.searchRow)}>
                  <Input
                    ref={inputRef}
                    placeholder="Paste a link or search"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className={popupUi.searchInput}
                    onKeyDown={(e) => {
                      if (
                        e.key === "Enter" &&
                        isValidYoutubeURL(search) &&
                        !subtitles.some(
                          (s) => s.videoId === extractYouTubeVideoId(search)
                        )
                      ) {
                        handleSubmit();
                      } else if (e.key === "Escape") {
                        setSearch("");
                      }
                    }}
                  />
                  {search.length > 0 ? (
                    <button
                      onClick={() => setSearch("")}
                      className={popupUi.searchClear}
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
                          className={popupUi.searchPaste}
                        >
                          <Clipboard className="w-4 h-4" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="top">Paste</TooltipContent>
                    </Tooltip>
                  )}
                </div>

                <div style={{display:'flex',alignItems:'center',gap:8}}>
                  {isValidYoutubeURL(search) &&
                    !subtitles.some(
                      (s) => s.videoId === extractYouTubeVideoId(search)
                    ) && (
                      <Button
                        onClick={handleSubmit}
                        disabled={isLoading}
                        className={popupUi.downloadButton}
                      >
                        {isLoading ? (
                          <Loader2 className={popupUi.loaderIcon} />
                        ) : (
                          "Download"
                        )}
                      </Button>
                    )}
                  {isValidYoutubeURL(search) &&
                    subtitles.some(
                      (s) => s.videoId === extractYouTubeVideoId(search)
                    ) && (
                      <span style={{ color: '#2563eb', fontWeight: 500 }}>Already downloaded</span>
                    )}
                </div>
              </div>

              <div className={clsx(popupUi.listSection)}>
                <div className={clsx(popupUi.headerInfoRow)}>
                  {!errorMessage && sorted.length > 0 && (
                    <span>Total: {totalResults || sorted.length}</span>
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
                {isRetrying && (
                  <div className="flex flex-col items-center justify-center py-6 text-center text-muted-foreground animate-pulse">
                    <Loader2 className="w-5 h-5 mb-2 animate-spin" />
                    <p>Connection not working</p>
                    <p>
                      Retrying in {retryCountdown} second
                      {retryCountdown !== 1 ? "s" : ""}
                      ...
                    </p>
                  </div>
                )}
                {(isRetrying || isLoading) &&
                  Array.from({ length: 3 }).map((_, i) => (
                    <div
                      key={i}
                      className={popupUi.skeletonCard}
                    />
                  ))}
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
                {/* Пагинация только если нет поиска и есть что пагинировать */}
                {debouncedSearch.trim().length === 0 && totalPages > 1 && renderPagination()}
              </div>
            </>
          ) : (
            <LoadingPlaceholder />
          )}
        </div>
        {/* SubtitleModal only for chrome extension */}
        {isChromeExtension() && (
          <>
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
          </>
        )}
      </div>
      {/* Sidebar справа для web */}
      {!isChromeExtension() && (
        <SubtitleWindow
          open={!!modalSubContent || !!modalSumContent}
          onClose={closeModal}
          content={modalSumContent ? modalSumContent : (modalSubContent || "")}
          format={modalSumContent ? "sum" : modalFormat}
          video={currentVideo}
          onOpenLocation={handleOpenLocation}
        />
      )}
    </div>
  );
};
