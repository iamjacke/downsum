import { useCallback, useEffect, useRef, useState } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { AuthError } from "@/lib/api-client";
import { SubtitleData } from "@/types";

const PAGE_SIZE = 20;
const MAX_RETRIES = 1;
const RETRY_DELAY_MS = 2000;
const RETRY_INTERVAL = 30;

type UseSubtitlesListArgs = {
  page: number;
  searchQuery: string;
  pageSize?: number;
  maxRetries?: number;
  retryDelayMs?: number;
  retryInterval?: number;
};

const normalizeSubtitle = (item: Record<string, unknown>): SubtitleData => {
  const status = item.status as Record<string, unknown> | undefined;
  return {
    ...(item as SubtitleData),
    subtitleId:
      (item.subtitleId as number | undefined) ??
      (item.subtitle_id as number | undefined) ??
      (item.id as number | undefined),
    summaryId:
      (item.summaryId as number | undefined) ??
      (item.summary_id as number | undefined),
    summaryStatus:
      (item.summaryStatus as SubtitleData["summaryStatus"] | undefined) ??
      (item.summary_status as SubtitleData["summaryStatus"] | undefined),
    videoId:
      (item.videoId as string | undefined) ??
      (item.video_id as string | undefined) ??
      "",
    createdAt:
      (item.createdAt as string | undefined) ??
      (item.created_at as string | undefined) ??
      (item.added_at as string | undefined),
    updatedAt:
      (item.updatedAt as string | undefined) ??
      (item.updated_at as string | undefined),
    authorUrl:
      (item.authorUrl as string | undefined) ??
      (item.author_url as string | undefined),
    status: status
      ? {
          state: (status.state as string | undefined) ?? (status.type as string | undefined),
          progress: status.progress as number | undefined,
        }
      : undefined,
  };
};

export const useSubtitlesList = ({
  page,
  searchQuery,
  pageSize = PAGE_SIZE,
  maxRetries = MAX_RETRIES,
  retryDelayMs = RETRY_DELAY_MS,
  retryInterval = RETRY_INTERVAL,
}: UseSubtitlesListArgs) => {
  const apiClient = useApiClient();
  const [subtitles, setSubtitles] = useState<SubtitleData[]>([]);
  const [isListLoading, setIsListLoading] = useState(false);
  const [subtitlesLoaded, setSubtitlesLoaded] = useState(false);
  const [isSearching, setIsSearching] = useState(false);
  const [isRetrying, setIsRetrying] = useState(false);
  const [retryCountdown, setRetryCountdown] = useState(retryInterval);
  const [totalPages, setTotalPages] = useState(1);
  const [totalResults, setTotalResults] = useState(0);
  const retryTimeoutRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const requestControllerRef = useRef<AbortController | null>(null);
  const [refreshToken, setRefreshToken] = useState(0);

  const refresh = useCallback(() => setRefreshToken((t) => t + 1), []);

  const startSearching = useCallback(() => {
    console.debug("[subtitles-list] start searching");
    setIsSearching(true);
    setSubtitles([]);
    setSubtitlesLoaded(false);
  }, []);

  useEffect(() => {
    let cancelled = false;
    let attempts = 0;

    if (retryTimeoutRef.current) {
      clearInterval(retryTimeoutRef.current);
      retryTimeoutRef.current = null;
    }
    setIsRetrying(false);
    setRetryCountdown(retryInterval);

    async function fetchWithRetry(pageNum = 1, search = "") {
      setIsListLoading(true);
      const normalizedSearch = search.trim();
      if (normalizedSearch.length === 0) {
        setIsSearching(false);
      }

      let url;
      if (search.trim().length > 0) {
        url = `/api/v1/search?query=${encodeURIComponent(search)}&page=${pageNum}&limit=${pageSize}`;
      } else {
        url = `/api/v1/list?page=${pageNum}&limit=${pageSize}`;
      }

      console.debug("[subtitles-list] request", {
        url,
        page: pageNum,
        search,
      });

      if (requestControllerRef.current) {
        requestControllerRef.current.abort();
      }
      const controller = new AbortController();
      requestControllerRef.current = controller;

      try {
        // Use getPublic for list/search - guests can view subtitles
        // AuthError will be thrown for 401/403 by api-client
        const res = await apiClient.getPublic(url, { signal: controller.signal });

        if (!res.ok) {
          throw new Error(`HTTP error! status: ${res.status}`);
        }

        const data = await res.json();
        console.debug("[subtitles-list] response", {
          page: pageNum,
          total: data?.total,
          limit: data?.limit,
          count: Array.isArray(data?.results) ? data.results.length : 0,
        });

        const { results, total, limit } = data;
        const normalized = Array.isArray(results)
          ? results.map((item) => normalizeSubtitle(item))
          : [];

        if (!cancelled) {
          setSubtitles((prev) => {
            if (!prev.length) return normalized;
            const prevMap = new Map(prev.map((item) => [item.videoId, item]));
            return normalized.map((item) => {
              const existing = prevMap.get(item.videoId);
              if (!existing) return item;
              return {
                ...item,
                subtitleId: item.subtitleId ?? existing.subtitleId,
                summaryId: item.summaryId ?? existing.summaryId,
                summaryStatus: item.summaryStatus ?? existing.summaryStatus,
              };
            });
          });
        }
        if (!cancelled) setIsListLoading(false);
        if (!cancelled) setSubtitlesLoaded(true);
        if (!cancelled) setIsSearching(false);
        if (!cancelled && total && limit) {
          setTotalResults(total);
          setTotalPages(Math.ceil(total / limit));
        }
      } catch (err) {
        if (err && typeof err === "object" && (err as Error).name === "AbortError") {
          return;
        }

        // Check if this is an auth error (401 or 403) - don't retry, auth context handles it
        const isAuthError = err instanceof AuthError;

        console.error("[subtitles-list] fetch failed", {
          url,
          page: pageNum,
          search,
          error: err,
          isAuthError,
        });

        if (!cancelled) setIsListLoading(false);

        // Don't retry auth errors - auth context already called onAuthFailed
        if (isAuthError) {
          if (!cancelled) {
            setIsSearching(false);
            setSubtitlesLoaded(true); // Mark as loaded to stop loading indicator
          }
          return;
        }

        attempts += 1;
        if (attempts < maxRetries && !cancelled) {
          console.debug("[subtitles-list] retrying request", {
            attempt: attempts,
            maxRetries,
          });
          setTimeout(() => fetchWithRetry(pageNum, search), retryDelayMs);
        } else if (!cancelled) {
          if (!cancelled) setIsListLoading(false);
          setIsSearching(false);
          setRetryCountdown(retryInterval);
          setIsRetrying(true);
          retryTimeoutRef.current = setInterval(() => {
            setRetryCountdown((prev) => {
              if (prev <= 1) {
                if (retryTimeoutRef.current) {
                  clearInterval(retryTimeoutRef.current);
                  retryTimeoutRef.current = null;
                }
                setIsRetrying(false);
                fetchWithRetry(pageNum, search);
                return retryInterval;
              }
              return prev - 1;
            });
          }, 1000);
        }
      }
    }

    fetchWithRetry(page, searchQuery);

    return () => {
      cancelled = true;
      if (retryTimeoutRef.current) {
        clearInterval(retryTimeoutRef.current);
        retryTimeoutRef.current = null;
      }
      if (requestControllerRef.current) {
        requestControllerRef.current.abort();
        requestControllerRef.current = null;
      }
    };
  }, [
    apiClient,
    page,
    searchQuery,
    pageSize,
    maxRetries,
    retryDelayMs,
    retryInterval,
    refreshToken,
  ]);

  return {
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
    refresh,
  };
};
