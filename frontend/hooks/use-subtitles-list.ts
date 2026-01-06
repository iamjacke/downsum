import { useEffect, useRef, useState } from "react";
import { SubtitleData } from "@/types";

const PAGE_SIZE = 20;
const MAX_RETRIES = 1;
const RETRY_DELAY_MS = 2000;
const RETRY_INTERVAL = 30;

type UseSubtitlesListArgs = {
  apiHost: string;
  page: number;
  searchQuery: string;
  pageSize?: number;
  maxRetries?: number;
  retryDelayMs?: number;
  retryInterval?: number;
};

export const useSubtitlesList = ({
  apiHost,
  page,
  searchQuery,
  pageSize = PAGE_SIZE,
  maxRetries = MAX_RETRIES,
  retryDelayMs = RETRY_DELAY_MS,
  retryInterval = RETRY_INTERVAL,
}: UseSubtitlesListArgs) => {
  const [subtitles, setSubtitles] = useState<SubtitleData[]>([]);
  const [isListLoading, setIsListLoading] = useState(false);
  const [subtitlesLoaded, setSubtitlesLoaded] = useState(false);
  const [isRetrying, setIsRetrying] = useState(false);
  const [retryCountdown, setRetryCountdown] = useState(retryInterval);
  const [totalPages, setTotalPages] = useState(1);
  const [totalResults, setTotalResults] = useState(0);
  const retryTimeoutRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const requestControllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    let cancelled = false;
    let attempts = 0;

    if (retryTimeoutRef.current) {
      clearInterval(retryTimeoutRef.current);
      retryTimeoutRef.current = null;
    }
    setIsRetrying(false);
    setRetryCountdown(retryInterval);

    function fetchWithRetry(pageNum = 1, search = "") {
      setIsListLoading(true);
      let url;
      if (search.trim().length > 0) {
        url = `${apiHost}/api/v1/search?query=${encodeURIComponent(search)}&page=${pageNum}&limit=${pageSize}`;
      } else {
        url = `${apiHost}/api/v1/list?page=${pageNum}&limit=${pageSize}`;
      }
      console.log("Fetching:", url);
      if (requestControllerRef.current) {
        requestControllerRef.current.abort();
      }
      const controller = new AbortController();
      requestControllerRef.current = controller;
      fetch(url, { signal: controller.signal })
        .then((res) => {
          if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
          return res.json();
        })
        .then((data) => {
          // data: { results, page, limit, total, ... }
          const { results, total, limit } = data;
          if (!cancelled) setSubtitles(Array.isArray(results) ? results : []);
          if (!cancelled) setIsListLoading(false);
          if (!cancelled) setSubtitlesLoaded(true);
          if (!cancelled && total && limit) {
            setTotalResults(total);
            setTotalPages(Math.ceil(total / limit));
          }
        })
        .catch((err) => {
          if (err && typeof err === "object" && (err as Error).name === "AbortError") {
            return;
          }
          console.log("Fetch failed, retrying...");
          if (!cancelled) setIsListLoading(false);
          attempts += 1;
          if (attempts < maxRetries && !cancelled) {
            setTimeout(() => fetchWithRetry(pageNum, search), retryDelayMs);
          } else if (!cancelled) {
            if (!cancelled) setIsListLoading(false);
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
        });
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
    apiHost,
    page,
    searchQuery,
    pageSize,
    maxRetries,
    retryDelayMs,
    retryInterval,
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
  };
};
