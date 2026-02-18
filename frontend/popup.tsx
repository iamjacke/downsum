import { popupUi } from "@/styles/uiClasses";
import {
  CalendarDays,
  Clipboard,
  ChevronDown,
  ChevronUp,
  Loader2,
  Text,
  X,
  User,
} from "lucide-react";
import { ExternalLink } from "lucide-react";
import { useEffect, useRef, useState, useCallback, useMemo, CSSProperties } from "react";
import { Button } from "./components/ui/button";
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
import { useTabsSync } from "@/hooks/use-tabs-sync";
import { FETCH_TIMEOUT_MS } from "@/constants";
import { CSSTransition } from "react-transition-group";
import { SubtitleData, SubtitleStatus, SummaryStatus } from "@/types";
import { RateLimitError } from "@/lib/api-client";
import {
  Tooltip,
  TooltipTrigger,
  TooltipContent,
} from "@/components/ui/tooltip";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { SubtitleWindow } from "./components/SubtitleWindow";
import { BrowserTabsPanel } from "./components/BrowserTabsPanel";
import { NotebooksPanel } from "./components/notebooks/NotebooksPanel";
import clsx from "clsx";

import {
  Alert,
  AlertDescription,
  AlertTitle,
} from "@/components/ui/alert";
import { LoadingPanel } from "@/components/ui/loading-panel";
import { Skeleton } from "@/components/ui/skeleton";
import { UserProfile } from "./components/UserProfile";
import { LoginBanner } from "./components/LoginBanner";
import { useAuth } from "@/contexts/AuthContext";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

export const Popup = () => {
  const { authState, authError, clearAuthError } = useAuth();
  const [profileOpen, setProfileOpen] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const tabsSyncOnceRef = useRef(false);
  const { syncTabs } = useTabsSync();

  // Auth-aware flags
  const isAuthenticated = authState === "authenticated";
  const canSubmit = isAuthenticated;

  useEffect(() => {
    if (errorMessage) {
      const timer = setTimeout(() => setErrorMessage(""), 3000);
      return () => clearTimeout(timer);
    }
  }, [errorMessage]);

  useEffect(() => {
    if (!isChromeExtension() || !isAuthenticated || tabsSyncOnceRef.current) return;
    tabsSyncOnceRef.current = true;
    syncTabs().catch((error) => {
      console.error("[popup] tabs sync failed", { error });
    });
  }, [isAuthenticated, syncTabs]);

  const [search, setSearch] = useState("");
  const [isActionLoading, setIsActionLoading] = useState(false);
  const [bulkLoading, setBulkLoading] = useState(false);
  const [bulkStatus, setBulkStatus] = useState<{
    type: "success" | "error";
    message: string;
  } | null>(null);
  const [sortMode, setSortMode] = useState<"date" | "alpha">(
    () => (localStorage.getItem("ds_sortMode") as "date" | "alpha") ?? "date"
  );
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">(
    () => (localStorage.getItem("ds_sortDir") as "asc" | "desc") ?? "desc"
  );
  const handleSortMode = useCallback((v: "date" | "alpha") => {
    localStorage.setItem("ds_sortMode", v);
    setSortMode(v);
  }, []);
  const handleSortDir = useCallback((v: "asc" | "desc") => {
    localStorage.setItem("ds_sortDir", v);
    setSortDirection(v);
  }, []);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const nodeRef = useRef(null);

  const [page, setPage] = useState(1);
  const debouncedSearch = useDebouncedValue(search, 400);
  const bulkUrls = useMemo(() => {
    const urls = new Set<string>();
    const tokens = search.split(/[\s,]+/).map((t) => t.trim()).filter(Boolean);
    tokens.forEach((token) => {
      const id =
        extractYouTubeVideoId(token) ||
        (/^[a-zA-Z0-9_-]{11}$/.test(token) ? token : null);
      if (id) {
        urls.add(`https://www.youtube.com/watch?v=${id}`);
      }
    });
    return Array.from(urls);
  }, [search]);
  const isBulkMode = bulkUrls.length > 1;
  const searchInputStyle: CSSProperties = isBulkMode
    ? {
        width: "100%",
        minHeight: 120,
        padding: "12px 14px",
        borderRadius: 8,
        border: "1px solid hsl(var(--border))",
        background: "hsl(var(--background))",
        color: "hsl(var(--foreground))",
        fontSize: 14,
        lineHeight: "22px",
        resize: "vertical",
        outline: "none",
        boxSizing: "border-box",
      }
    : {
        width: "100%",
        height: 48,
        paddingTop: 12,
        paddingBottom: 12,
        paddingLeft: 14,
        paddingRight: 14,
        borderRadius: 8,
        border: "1px solid hsl(var(--border))",
        background: "hsl(var(--background))",
        color: "hsl(var(--foreground))",
        fontSize: 14,
        lineHeight: "20px",
        resize: "none",
        outline: "none",
        overflowX: "auto",
        overflowY: "hidden",
        whiteSpace: "nowrap",
        boxSizing: "border-box",
      };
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
    refresh: refreshSubtitlesList,
  } = useSubtitlesList({
    page,
    searchQuery: isBulkMode ? "" : debouncedSearch,
  });
  const bulkNewUrls = useMemo(() => {
    if (!bulkUrls.length) return [];
    const knownIds = new Set<string>([
      ...downloadedVideoIds,
      ...subtitles.map((s) => s.videoId),
    ]);
    return bulkUrls.filter((url) => {
      const id = extractYouTubeVideoId(url);
      return id ? !knownIds.has(id) : true;
    });
  }, [bulkUrls, downloadedVideoIds, subtitles]);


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
    deleteSubtitle,
    fetchSubtitleContent,
    fetchSummaryStatus,
    bulkFetchSubtitles,
  } = useSubtitleActions();
  const {
    modalSubContent,
    modalFormat,
    currentVideo,
    isSummaryOpen,
    openSubModal,
    openSumModal,
    closeModal,
    handleOpenLocation,
  } = useSubtitleModals({
    subtitles,
    subtitlesLoaded,
    fetchSubtitleContent,
  });
  const isInputStale = search.trim() !== debouncedSearch.trim();
  const isSearchMode = !isBulkMode && debouncedSearch.trim().length > 0;
  const shouldShowGlobalLoader =
    (isInputStale || isSearching || isListLoading) && subtitles.length === 0;
  const isSearchLoading = shouldShowGlobalLoader && isSearchMode;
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

  // Reset page to 1 when search changes
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch]);

  useEffect(() => {
    if (isInputStale && !isBulkMode) {
      console.debug("[popup] search input stale", {
        search,
        debouncedSearch,
      });
      startSearching();
    }
  }, [isBulkMode, isInputStale, startSearching]);

  const handlePaste = async () => {
    try {
      const text = await navigator.clipboard.readText();
      setSearch((prev) => (prev ? `${prev}\n${text}` : text));
      setBulkStatus(null);
    } catch (err) {
      console.error("Clipboard error", err);
    }
  };

  // == Status update callback ==
  const handleStatusUpdate = useCallback(
    (videoId: string, status: SubtitleStatus, data?: Partial<SubtitleData>) => {
      console.debug("[popup] subtitle status update", {
        videoId,
        status,
        data,
      });
      setSubtitles((prev) =>
        prev.map((s) =>
          s.videoId === videoId
            ? (() => {
                if (s.status?.state !== status.state) {
                  console.debug("[popup] subtitle status transition", {
                    videoId,
                    from: s.status?.state,
                    to: status.state,
                  });
                }
                return { ...s, status, ...(data || {}) };
              })()
            : s
        )
      );
      if (status.state === "error") {
        console.error(
          `SubtitleStatus error videoId: ${videoId}, status: ${status.state}`
        );
        setErrorMessage("Error: could not get subtitle status");
      }
    },
    []
  );

  const handlePollingStop = useCallback((videoId: string, reason: string) => {
    console.warn("[popup] subtitle polling stopped", { videoId, reason });
    setErrorMessage("Subtitle processing timed out. Click retry or refresh the page.");
  }, []);

  useSubtitleStatusPoller({
    subtitles,
    onStatusUpdate: handleStatusUpdate,
    onPollingStop: handlePollingStop,
  });

  const handleSummaryStatusUpdate = useCallback(
    (videoId: string, status: SummaryStatus) => {
      console.debug("[popup] summary status update", {
        videoId,
        status,
      });
      setSubtitles((prev) =>
        prev.map((s) =>
          s.videoId === videoId
            ? (() => {
                if (s.summaryStatus?.status !== status.status) {
                  console.debug("[popup] summary status transition", {
                    videoId,
                    from: s.summaryStatus?.status,
                    to: status.status,
                  });
                }
                return { ...s, summaryStatus: status };
              })()
            : s
        )
      );
      if (status.status === "failed" || status.status === "error") {
        setErrorMessage("Error: could not create summary");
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
      console.debug("[popup] fetch subtitle", { url: search, videoId });
      const data = await fetchSubtitle(search, FETCH_TIMEOUT_MS);
      setSubtitles((prev) => [data, ...prev]);
      setSearch("");
      console.debug("[popup] subtitle added", { videoId: data.videoId });
    } catch (error) {
      console.error("[popup] fetch subtitle failed", { error });
      if (error instanceof RateLimitError) {
        const mins = error.resetAt
          ? Math.ceil((error.resetAt - Date.now()) / 60000)
          : null;
        setErrorMessage(
          mins && mins > 0
            ? `Rate limit reached. Try again in ${mins} minute${mins !== 1 ? "s" : ""}.`
            : "Rate limit reached. Please try again later."
        );
      } else if ((error as any).name === "AbortError") {
        setErrorMessage("⏱️ Request timed out");
      } else {
        setErrorMessage("❌ Failed to download subtitle");
      }
    } finally {
      setIsActionLoading(false);
    }
  };

  const handleDelete = (id: string) => {
    console.debug("[popup] delete subtitle", { videoId: id });
    deleteSubtitle(id)
      .then(() => {
        setSubtitles((prev) => prev.filter((v) => v.videoId !== id));
      })
      .catch((error) => {
        console.error("[popup] delete subtitle failed", { videoId: id, error });
      });
  };

  const currentSearchVideoId = extractYouTubeVideoId(search);
  const alreadyDownloaded =
    currentSearchVideoId !== null &&
    downloadedVideoIds.has(currentSearchVideoId);

  const handleBulkSubmit = useCallback(async () => {
    const maxItems = 100;
    if (bulkUrls.length === 0) {
      setBulkStatus({ type: "error", message: "Add at least one link." });
      return;
    }
    if (bulkNewUrls.length === 0) {
      setBulkStatus({ type: "error", message: "All links are already added." });
      return;
    }
    if (bulkNewUrls.length > maxItems) {
      setBulkStatus({
        type: "error",
        message: `Too many links. Max ${maxItems} at once.`,
      });
      return;
    }
    setBulkLoading(true);
    setBulkStatus(null);
    try {
      console.debug("[popup] bulk submit", {
        count: bulkNewUrls.length,
      });
      const response = await bulkFetchSubtitles({
        items: bulkNewUrls.map((url) => ({ url })),
      });
      const results = response.results || [];
      const successes = results.filter((r) => !r.error && (r.metadata || r.video_id));
      const failures = results.filter((r) => r.error);
      const failedUrls = failures.map((r) => r.url as string).filter(Boolean);

      const incoming = successes
        .map((r) => {
          const metadata = r.metadata as Partial<SubtitleData> | undefined;
          const videoId =
            (r.video_id as string | undefined) ||
            metadata?.videoId ||
            extractYouTubeVideoId(r.url);
          if (!videoId) return null;
          return {
            videoId,
            url: metadata?.url || r.url,
            title: metadata?.title,
            author: metadata?.author || "",
            authorUrl: metadata?.authorUrl,
            thumbnail: metadata?.thumbnail,
            createdAt: metadata?.createdAt,
            updatedAt: metadata?.updatedAt,
            status: metadata?.status || {
              state: r.status || "downloading",
              progress: 0,
            },
          } as SubtitleData;
        })
        .filter(Boolean) as SubtitleData[];

      setSubtitles((prev) => {
        if (!incoming.length) return prev;
        const incomingMap = new Map(incoming.map((item) => [item.videoId, item]));
        const prevMap = new Map(prev.map((item) => [item.videoId, item]));
        const updated = prev.map((item) =>
          incomingMap.has(item.videoId)
            ? { ...item, ...incomingMap.get(item.videoId) }
            : item
        );
        const newItems = incoming.filter((item) => !prevMap.has(item.videoId));
        return [...newItems, ...updated];
      });

      const successCount = incoming.length;
      const failureCount = failures.length;
      const shownFailedUrls = failedUrls.slice(0, 5);
      const hiddenCount = failedUrls.length - shownFailedUrls.length;
      const failedUrlsText = shownFailedUrls.length
        ? `\nFailed: ${shownFailedUrls.join(", ")}${hiddenCount > 0 ? ` and ${hiddenCount} more` : ""}`
        : "";
      setBulkStatus({
        type: failureCount ? "error" : "success",
        message: failureCount
          ? `Added: ${successCount}, errors: ${failureCount}${failedUrlsText}`
          : `Added: ${successCount}`,
      });
      if (failureCount === 0) {
        setSearch("");
      }
    } catch (error) {
      console.error("[popup] bulk submit failed", { error });
      if (error instanceof RateLimitError) {
        const mins = error.resetAt
          ? Math.ceil((error.resetAt - Date.now()) / 60000)
          : null;
        setBulkStatus({
          type: "error",
          message: mins && mins > 0
            ? `Rate limit reached. Try again in ${mins} minute${mins !== 1 ? "s" : ""}.`
            : "Rate limit reached. Please try again later.",
        });
      } else {
        setBulkStatus({
          type: "error",
          message: "Failed to send list. Check API connection.",
        });
      }
    } finally {
      setBulkLoading(false);
    }
  }, [
    bulkFetchSubtitles,
    bulkUrls,
    bulkNewUrls,
    setSubtitles,
  ]);

  const effectiveSearch = isBulkMode ? "" : search;
  const filtered = subtitles.filter((s) => {
    const videoIdMatch = s.videoId?.includes(effectiveSearch);
    const urlMatch = s.url?.includes(effectiveSearch);
    const titleMatch = s.title?.toLowerCase().includes(effectiveSearch.toLowerCase());
    const searchVideoId = extractYouTubeVideoId(effectiveSearch);
    const extractedMatch = searchVideoId && s.videoId?.includes(searchVideoId);
    return videoIdMatch || urlMatch || titleMatch || extractedMatch;
  });

  const getVideoTimestamp = (video: SubtitleData) => {
    const dateValue =
      video.updatedAt || video.createdAt || INITIAL_DATE;
    return new Date(dateValue).getTime();
  };

  const sorted = [...filtered].sort((a, b) => {
    const factor = sortDirection === "asc" ? 1 : -1;
    if (sortMode === "alpha") {
      return factor * (a.title || "").localeCompare(b.title || "");
    } else {
      const aTime = getVideoTimestamp(a);
      const bTime = getVideoTimestamp(b);
      return factor * (aTime - bTime);
    }
  });

  // Pagination UI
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

  if (authState === "loading") {
    return (
      <div className={clsx(popupUi.container)}>
        <div
          style={{ minWidth: 380, maxWidth: 380, width: "100%" }}
          className={clsx(popupUi.inner, isChromeExtension() ? "h-[480px]" : "h-screen")}
        >
          <div className="p-4 space-y-3">
            <Skeleton className="h-8 w-48" />
            <Skeleton className="h-10 w-full" />
            {Array.from({ length: 3 }).map((_, i) => (
              <div key={i} className="space-y-2 border rounded-md p-3">
                <Skeleton className="h-4 w-3/4" />
                <Skeleton className="h-3 w-1/2" />
                <div className="flex gap-2 mt-2">
                  <Skeleton className="h-7 w-16" />
                  <Skeleton className="h-7 w-16" />
                  <Skeleton className="h-7 w-20" />
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    );
  }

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
              <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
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
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => setProfileOpen(true)}
                    >
                      <User className="w-4 h-4" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>Profile</TooltipContent>
                </Tooltip>
              </div>
            </div>
            <button
              className={popupUi.apiButton}
              onClick={toggleApiHost}
            >
              API: {apiHost === LOCAL_URL ? "Local" : "Production"}
            </button>
          </div>

          {authError && (
            <div className="px-4 pb-2">
              <Alert variant="destructive" className="w-full">
                <AlertTitle>Login failed</AlertTitle>
                <AlertDescription className="flex items-center justify-between gap-2">
                  <span>{authError}</span>
                  <button className="text-xs underline shrink-0" onClick={clearAuthError}>Dismiss</button>
                </AlertDescription>
              </Alert>
            </div>
          )}
          {authState === "unauthenticated" && (
            <div className="px-4 pb-2">
              <LoginBanner compact />
            </div>
          )}

          <Tabs defaultValue="summaries" className="w-full">
            <TabsList className={clsx("mx-4 mt-2 grid w-[calc(100%-2rem)]", isChromeExtension() ? "grid-cols-3" : "grid-cols-2")}>
              <TabsTrigger value="summaries">Summaries</TabsTrigger>
              <TabsTrigger value="notebooks">Notebooks</TabsTrigger>
              {isChromeExtension() && <TabsTrigger value="tabs">Browser Tabs</TabsTrigger>}
            </TabsList>
            <TabsContent value="summaries">
              <div className={clsx(popupUi.stickySearch)}>
                <div className={clsx(popupUi.searchRow)}>
                  <div style={{ flex: 1 }}>
                    <textarea
                      ref={inputRef}
                      rows={isBulkMode ? 4 : 1}
                      wrap={isBulkMode ? "soft" : "off"}
                      placeholder={isBulkMode ? "Paste multiple links (one per line)" : "Paste a link or search"}
                      value={search}
                      onChange={(e) => {
                        setSearch(e.target.value);
                        setBulkStatus(null);
                      }}
                      onKeyDown={(e) => {
                        if (e.key === "Escape") {
                          setSearch("");
                          setBulkStatus(null);
                          return;
                        }
                        if (!isBulkMode && e.key === "Enter") {
                          e.preventDefault();
                          if (
                            isValidYoutubeURL(search) &&
                            !subtitles.some(
                              (s) => s.videoId === extractYouTubeVideoId(search)
                            )
                          ) {
                            handleSubmit();
                          }
                        }
                      }}
                      style={searchInputStyle}
                    />
                  </div>
                  {search.length > 0 ? (
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => {
                        setSearch("");
                        setBulkStatus(null);
                      }}
                      aria-label="Clear search"
                    >
                      <X className="w-4 h-4" />
                    </Button>
                  ) : (
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={handlePaste}
                          aria-label="Paste"
                        >
                          <Clipboard className="w-4 h-4" />
                        </Button>
                      </TooltipTrigger>
                      <TooltipContent side="top">Paste</TooltipContent>
                    </Tooltip>
                  )}
                </div>

                {!isBulkMode && (
                  <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                    {isValidYoutubeURL(search) &&
                      currentSearchVideoId &&
                      !alreadyDownloaded &&
                      !subtitles.some((s) => s.videoId === currentSearchVideoId) && (
                        canSubmit ? (
                          <Button
                            onClick={handleSubmit}
                            disabled={isLoading || shouldShowGlobalLoader}
                            className={popupUi.downloadButton}
                          >
                            {isLoading || shouldShowGlobalLoader ? (
                              <Loader2 className={popupUi.loaderIcon} />
                            ) : (
                              "Download"
                            )}
                          </Button>
                        ) : (
                          <span className="text-xs text-muted-foreground">
                            Sign in to download
                          </span>
                        )
                      )}
                  </div>
                )}

                {isBulkMode && (
                  <div className="mt-2 space-y-2 rounded-lg border border-border bg-muted/40 p-3">
                    <div className="flex items-center justify-between text-xs text-muted-foreground">
                      <span>
                        Prepared: {bulkNewUrls.length}/{bulkUrls.length}
                      </span>
                      <span>Bulk mode</span>
                    </div>
                    <div className="flex items-center gap-2">
                      {canSubmit ? (
                        <Button
                          className="h-8 w-full px-3 text-xs text-center"
                          onClick={handleBulkSubmit}
                          disabled={bulkLoading || bulkNewUrls.length === 0}
                        >
                          {bulkLoading ? (
                            <Loader2 className={popupUi.loaderIcon} />
                          ) : (
                            "Add"
                          )}
                        </Button>
                      ) : (
                        <span className="text-xs text-muted-foreground w-full text-center py-2">
                          Sign in to add subtitles
                        </span>
                      )}
                    </div>
                    {bulkStatus && (
                      <div
                        className={clsx(
                          "rounded-md px-3 py-2 text-xs",
                          bulkStatus.type === "success"
                            ? "bg-emerald-50 text-emerald-700"
                            : "bg-rose-50 text-rose-700"
                        )}
                      >
                        {bulkStatus.message}
                      </div>
                    )}
                    <p className="text-[11px] text-muted-foreground">
                      Up to 100 links at once. You can paste multiple lines.
                    </p>
                  </div>
                )}
              </div>

              {shouldShowGlobalLoader && (
                <LoadingPanel
                  title="Searching for subtitles"
                  message="We're calling the API and will show results as soon as they're ready."
                  className="py-4"
                />
              )}

              <div className={clsx(popupUi.listSection)}>
                {isFetching ? (
                  <LoadingPlaceholder />
                ) : (
                  <>
                <div className={clsx(popupUi.headerInfoRow)}>
                  {!errorMessage && !isSearchLoading && sorted.length > 0 && (
                    <span>Total: {totalResults || sorted.length}</span>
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
                      <AlertTitle>Error</AlertTitle>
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
                          onSelect={() => handleSortMode("date")}
                          className={cn(
                            "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                            sortMode === "date" && "text-muted-foreground"
                          )}
                        >
                          <CalendarDays className="w-4 h-4" /> By Date
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onSelect={() => handleSortMode("alpha")}
                          className={cn(
                            "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                            sortMode === "alpha" && "text-muted-foreground"
                          )}
                        >
                          <Text className="w-4 h-4" /> By Alphabet
                        </DropdownMenuItem>
                        <DropdownMenuSeparator className="h-px my-1 bg-border" />
                        <DropdownMenuItem
                          onSelect={() => handleSortDir("desc")}
                          className={cn(
                            "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                            sortDirection === "desc" && "text-muted-foreground"
                          )}
                        >
                          <ChevronDown className="w-4 h-4" /> Newest First
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onSelect={() => handleSortDir("asc")}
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
                {(isRetrying || isLoading) && !shouldShowGlobalLoader &&
                  Array.from({ length: 3 }).map((_, i) => (
                    <div
                      key={i}
                      className={popupUi.skeletonCard}
                    />
                  ))}
                {!shouldShowGlobalLoader &&
                  sorted.map((video) => (
                    <SubtitleCard
                      key={video.videoId}
                      video={video}
                      onSumOpen={openSumModal}
                      onSubOpen={openSubModal}
                      onDelete={isAuthenticated ? handleDelete : undefined}
                      onRetryComplete={refreshSubtitlesList}
                    />
                  ))}
                {!shouldShowGlobalLoader &&
                  sorted.length === 0 &&
                  debouncedSearch.trim().length === 0 &&
                  !isListLoading &&
                  !isFetching && (
                    <div className="flex flex-col items-center justify-center py-10 text-center gap-2 px-4">
                      <p className="text-sm font-medium">No subtitles yet</p>
                      <p className="text-xs text-muted-foreground">
                        Paste a YouTube link above to download subtitles and generate summaries.
                      </p>
                    </div>
                  )}
                {!shouldShowGlobalLoader &&
                  sorted.length === 0 &&
                  debouncedSearch.trim().length > 0 &&
                  !isListLoading && (
                    <div className="flex flex-col items-center justify-center py-8 text-center gap-2">
                      <p className="text-sm text-muted-foreground">
                        No results for &laquo;{debouncedSearch}&raquo;
                      </p>
                      <button
                        className="text-xs text-blue-500 hover:underline"
                        onClick={() => setSearch("")}
                      >
                        Clear search
                      </button>
                    </div>
                  )}
                {/* Pagination only when not searching and multiple pages */}
                {!shouldShowGlobalLoader && debouncedSearch.trim().length === 0 && totalPages > 1 && renderPagination()}
                  </>
                )}
              </div>
            </TabsContent>
            <TabsContent value="notebooks" className="h-full">
              <NotebooksPanel />
            </TabsContent>
            <TabsContent value="tabs" className="px-4 pt-2">
              <BrowserTabsPanel />
            </TabsContent>
          </Tabs>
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
              open={isSummaryOpen}
              onClose={closeModal}
              content=""
              format={"sum"}
              video={currentVideo}
            />
          </>
        )}
      </div>
      {/* Sidebar for web */}
      {!isChromeExtension() && (
        <SubtitleWindow
          open={!!modalSubContent || isSummaryOpen}
          onClose={closeModal}
          content={modalSubContent || ""}
          format={isSummaryOpen ? "sum" : modalFormat}
          video={currentVideo}
          onOpenLocation={handleOpenLocation}
        />
      )}

      {/* User Profile Dialog */}
      <Dialog open={profileOpen} onOpenChange={setProfileOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>User Profile</DialogTitle>
          </DialogHeader>
          <UserProfile />
        </DialogContent>
      </Dialog>
    </div>
  );
};
