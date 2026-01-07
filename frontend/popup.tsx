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
import { useEffect, useRef, useState, useCallback } from "react";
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
import { LOCAL_URL, INITIAL_DATE } from "@/constants";
import { cn, extractYouTubeVideoId, isChromeExtension } from "@/lib/utils";
import { useApiHost } from "@/hooks/use-api-host";
import { useSubtitlesList } from "@/hooks/use-subtitles-list";
import { useSubtitleActions } from "@/hooks/use-subtitle-actions";
import { useSubtitleStatusPoller } from "@/hooks/use-subtitle-status-poller";
import { useSummaryStatusPoller } from "@/hooks/use-summary-status-poller";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { useSubtitleModals } from "@/hooks/use-subtitle-modals";
import { FETCH_TIMEOUT_MS } from "@/constants";
import { CSSTransition } from "react-transition-group";
import { SubtitleData, SubtitleStatus, SummaryStatus } from "@/types";
import {
  Tooltip,
  TooltipTrigger,
  TooltipContent,
} from "@/components/ui/tooltip";
import { SubtitleWindow } from "./components/SubtitleWindow";
import clsx from "clsx";

import {
  Alert,
  AlertDescription,
  AlertTitle,
} from "@/components/ui/alert";

export const Popup = () => {
  const [errorMessage, setErrorMessage] = useState("");
  useEffect(() => {
    if (errorMessage) {
      const timer = setTimeout(() => setErrorMessage(""), 3000);
      return () => clearTimeout(timer);
    }
  }, [errorMessage]);

  const [search, setSearch] = useState("");
  const [isActionLoading, setIsActionLoading] = useState(false);
  const [sortMode, setSortMode] = useState<"date" | "alpha">("date");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const inputRef = useRef<HTMLInputElement>(null);
  const nodeRef = useRef(null);

  const [page, setPage] = useState(1);
  const debouncedSearch = useDebouncedValue(search, 1000);
  const { apiHost, toggleApiHost } = useApiHost();
  const [downloadedVideoIds, setDownloadedVideoIds] = useState<Set<string>>(
    () => new Set()
  );

  const {
    subtitles,
    setSubtitles,
    isListLoading,
    isRetrying,
    retryCountdown,
    subtitlesLoaded,
    totalPages,
    totalResults,
    isSearching,
    startSearching,
  } = useSubtitlesList({
    apiHost,
    page,
    searchQuery: debouncedSearch,
  });


  useEffect(() => {
    setDownloadedVideoIds((prev) => {
      if (!subtitles.length) return prev;
      const next = new Set(prev);
      let changed = false;
      subtitles.forEach((video) => {
        if (video.videoId && !next.has(video.videoId)) {
          next.add(video.videoId);
          changed = true;
        }
      });
      return changed ? next : prev;
    });
  }, [subtitles]);
  const {
    fetchSubtitle,
    fetchSubtitleRecord,
    deleteSubtitle,
    fetchSubtitleContent,
    fetchLegacySummaryContent,
    createSummary,
    fetchSummaryStatus,
    fetchSummaryContent,
  } = useSubtitleActions(apiHost);
  const {
    modalSubContent,
    modalSumContent,
    modalFormat,
    currentVideo,
    openSubModal,
    openSumModal,
    closeModal,
    handleOpenLocation,
  } = useSubtitleModals({
    subtitles,
    subtitlesLoaded,
    fetchSubtitleContent,
    fetchSummaryContent,
    fetchLegacySummaryContent,
  });
  const isSearchMode = debouncedSearch.trim().length > 0;
  const shouldShowSearchSkeleton = isSearching;
  const isSearchLoading = shouldShowSearchSkeleton;
  const shouldShowGlobalLoader = shouldShowSearchSkeleton || (isListLoading && subtitles.length === 0);
  const isLoading = isListLoading || isActionLoading;
  const isFetching = (isRetrying || isListLoading) && subtitles.length === 0;

  // Validate YouTube URL
  const isValidYoutubeURL = (value: string) =>
    /(?:https?:\/\/)?(?:www\.)?(?:youtube\.com\/(?:watch\?(.*&)?v=|v\/|embed\/|shorts\/|live\/)|youtu\.be\/)([a-zA-Z0-9_-]{11})/.test(
      value
    );

  useEffect(() => {
    inputRef.current?.focus();
  }, [page, debouncedSearch, apiHost]);

  // Сброс page на 1 при изменении search
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch]);

  useEffect(() => {
    const trimmedSearch = search.trim();
    const trimmedDebounced = debouncedSearch.trim();
    if (!trimmedSearch && trimmedDebounced === "") {
      startSearching();
      return;
    }
    if (trimmedSearch && trimmedSearch !== trimmedDebounced) {
      startSearching();
    }
  }, [search, debouncedSearch, startSearching]);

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

  useSubtitleStatusPoller({
    apiHost,
    subtitles,
    onStatusUpdate: handleStatusUpdate,
  });

  const handleSummaryStatusUpdate = useCallback(
    (videoId: string, status: SummaryStatus) => {
      setSubtitles((prev) =>
        prev.map((s) =>
          s.videoId === videoId ? { ...s, summaryStatus: status } : s
        )
      );
      if (status.status === "failed" || status.status === "error") {
        setErrorMessage("Ошибка: не удалось создать summary");
      }
    },
    []
  );

  useSummaryStatusPoller({
    subtitles,
    fetchSummaryStatus,
    onStatusUpdate: handleSummaryStatusUpdate,
  });

  const handleSubmit = async () => {
    if (!isValidYoutubeURL(search)) return;
    const videoId = extractYouTubeVideoId(search);
    const isAlreadyDownloaded =
      videoId !== null && downloadedVideoIds.has(videoId);
    if (!videoId || subtitles.find((s) => s.videoId === videoId) || isAlreadyDownloaded) return;

    setIsActionLoading(true);
    setErrorMessage("");
    try {
      const data = await fetchSubtitle(search, FETCH_TIMEOUT_MS);
      setSubtitles((prev) => [data, ...prev]);
      setSearch("");
    } catch (error) {
      if ((error as any).name === "AbortError") {
        setErrorMessage("⏱️ Запрос прерван из-за превышения таймаута");
      } else {
        setErrorMessage("❌ Failed to download subtitle");
      }
    } finally {
      setIsActionLoading(false);
    }
  };

  const handleDelete = (id: string) => {
    deleteSubtitle(id).then(() =>
      setSubtitles((prev) => prev.filter((v) => v.videoId !== id))
    );
  };

  const currentSearchVideoId = extractYouTubeVideoId(search);
  const alreadyDownloaded =
    currentSearchVideoId !== null &&
    downloadedVideoIds.has(currentSearchVideoId);

  const handleSummaryCreate = useCallback(
    async (video: SubtitleData) => {
      const existingStatus = video.summaryStatus?.status;
      if (existingStatus === "pending" || existingStatus === "processing") return;

      setErrorMessage("");
      setSubtitles((prev) =>
        prev.map((s) =>
          s.videoId === video.videoId
            ? { ...s, summaryStatus: { status: "pending" } }
            : s
        )
      );
      try {
        const subtitleId = video.subtitleId ?? (await fetchSubtitleRecord(video.videoId));
        if (!subtitleId) {
          throw new Error("Subtitle ID not available");
        }
        const result = await createSummary({ subtitleId });
        const summaryStatus: SummaryStatus = {
          status: result.status,
          error: result.message,
        };
        setSubtitles((prev) =>
          prev.map((s) =>
            s.videoId === video.videoId
              ? {
                  ...s,
                  subtitleId,
                  summaryId: result.summary_id,
                  summaryStatus,
                }
              : s
          )
        );
      } catch (error) {
        const message =
          error instanceof Error && error.message.includes("Subtitle ID")
            ? "Не удалось получить ID субтитров"
            : "Ошибка при создании summary";
        setErrorMessage(message);
        setSubtitles((prev) =>
          prev.map((s) =>
            s.videoId === video.videoId
              ? {
                  ...s,
                  summaryStatus: { status: "failed", error: message },
                }
              : s
          )
        );
      }
    },
    [createSummary, fetchSubtitleRecord, setSubtitles]
  );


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
              onClick={toggleApiHost}
            >
              API: {apiHost === LOCAL_URL ? "Local" : "Production"}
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

                <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                  {isValidYoutubeURL(search) &&
                    currentSearchVideoId &&
                    !alreadyDownloaded &&
                    !subtitles.some((s) => s.videoId === currentSearchVideoId) && (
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
                    currentSearchVideoId &&
                    alreadyDownloaded && (
                      <span style={{ color: "#2563eb", fontWeight: 500 }}>
                        Already downloaded
                      </span>
                    )}
                </div>
              </div>

              <div className={clsx(popupUi.listSection)}>
                <div className={clsx(popupUi.headerInfoRow)}>
                  {!errorMessage && !isSearchLoading && sorted.length > 0 && (
                    <span>Total: {totalResults || sorted.length}</span>
                  )}
                  {!errorMessage && isSearchMode && isSearchLoading && (
                    <span className="text-sm text-muted-foreground">Searching...</span>
                  )}
                  <CSSTransition
                    in={!!errorMessage}
                    timeout={300}
                    classNames="fade"
                    unmountOnExit
                    nodeRef={nodeRef}
                  >
                    <Alert
                      ref={nodeRef}
                      variant="destructive"
                      className="w-full"
                    >
                      <AlertTitle>Ошибка</AlertTitle>
                      <AlertDescription>{errorMessage}</AlertDescription>
                    </Alert>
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
                {(isRetrying || isLoading || shouldShowGlobalLoader) &&
                  Array.from({ length: 3 }).map((_, i) => (
                    <div
                      key={i}
                      className={popupUi.skeletonCard}
                    />
                  ))}
                {!shouldShowGlobalLoader ? (
                  sorted.map((video) => (
                    <SubtitleCard
                      key={video.videoId}
                      video={video}
                      onSumOpen={openSumModal}
                      onSummaryCreate={handleSummaryCreate}
                      onSubOpen={openSubModal}
                      onDelete={handleDelete}
                    />
                  ))
                ) : (
                  <div className="flex flex-col items-center justify-center col-span-full gap-4 py-16 text-sm text-muted-foreground">
                    <div className="flex flex-col items-center gap-3 rounded-2xl border border-border/60 bg-gradient-to-b from-blue-50/60 to-white/60 px-6 py-8 text-center shadow-lg shadow-blue-500/10 backdrop-blur dark:from-slate-900/70 dark:to-slate-800/70">
                      <Loader2 className="animate-spin text-primary" size={40} />
                      <div className="space-y-1">
                        <p className="text-base font-semibold text-foreground">
                          Ведётся поиск субтитров
                        </p>
                        <p className="text-xs text-muted-foreground">
                          Мы обращаемся к API и покажем результат сразу, как только он будет готов.
                        </p>
                      </div>
                    </div>
                  </div>
                )}
                {/* Пагинация только если нет поиска и есть что пагинировать */}
                {!shouldShowSearchSkeleton && debouncedSearch.trim().length === 0 && totalPages > 1 && renderPagination()}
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
