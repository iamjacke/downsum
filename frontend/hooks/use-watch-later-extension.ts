import { useState, useCallback, useEffect } from "react";
import { isChromeExtension } from "@/lib/utils";

// Chrome extension types (available when running as extension)
declare const chrome: {
  runtime?: {
    sendMessage: (message: unknown, callback: (response: unknown) => void) => void;
    lastError?: { message: string };
  };
  tabs?: {
    create: (options: { url: string }) => void;
  };
};

export interface WatchLaterVideo {
  videoId: string;
  title: string;
  channel: string;
  channelUrl?: string;
  thumbnail: string;
  duration: string;
  index: string;
}

export interface WatchLaterData {
  playlist: {
    title: string;
    videoCount: string;
    privacy: string;
  };
  videos: WatchLaterVideo[];
  totalCount: number;
}

export interface UseWatchLaterExtensionResult {
  data: WatchLaterData | null;
  isLoading: boolean;
  error: string | null;
  isExtension: boolean;
  fetchFromCache: () => Promise<void>;
  fetchFresh: () => Promise<void>;
  openWatchLaterPage: () => void;
}

export function useWatchLaterExtension(): UseWatchLaterExtensionResult {
  const [data, setData] = useState<WatchLaterData | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const isExtension = isChromeExtension();

  // Send message to background script
  const sendMessage = useCallback((message: { type: string }): Promise<any> => {
    return new Promise((resolve, reject) => {
      if (!isExtension || !chrome?.runtime?.sendMessage) {
        reject(new Error("Not running as extension"));
        return;
      }

      chrome.runtime.sendMessage(message, (response) => {
        if (chrome.runtime.lastError) {
          reject(new Error(chrome.runtime.lastError.message));
        } else {
          resolve(response);
        }
      });
    });
  }, [isExtension]);

  // Fetch from cache (fast, might be stale)
  const fetchFromCache = useCallback(async () => {
    if (!isExtension) {
      setError("Not running as extension");
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const response = await sendMessage({ type: "GET_CACHED_WATCH_LATER" });

      if (response.success && response.data) {
        setData(response.data);
        console.log("[useWatchLaterExtension] Got cached data:", response.source);
      } else {
        setError(response.error || "No cached data available");
      }
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to get cached data";
      setError(message);
      console.error("[useWatchLaterExtension] Cache fetch error:", err);
    } finally {
      setIsLoading(false);
    }
  }, [isExtension, sendMessage]);

  // Fetch fresh data (slower, requires YouTube tab)
  const fetchFresh = useCallback(async () => {
    if (!isExtension) {
      setError("Not running as extension");
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const response = await sendMessage({ type: "FETCH_WATCH_LATER" });

      if (response.success && response.data) {
        setData(response.data);
        console.log("[useWatchLaterExtension] Got fresh data:", response.data.totalCount, "videos");
      } else {
        setError(response.error || "Failed to fetch Watch Later");
      }
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to fetch data";
      setError(message);
      console.error("[useWatchLaterExtension] Fresh fetch error:", err);
    } finally {
      setIsLoading(false);
    }
  }, [isExtension, sendMessage]);

  // Open Watch Later page in new tab (user can then come back)
  const openWatchLaterPage = useCallback(() => {
    if (isExtension && chrome?.tabs?.create) {
      chrome.tabs.create({ url: "https://www.youtube.com/playlist?list=WL" });
    } else {
      window.open("https://www.youtube.com/playlist?list=WL", "_blank");
    }
  }, [isExtension]);

  // Auto-fetch from cache on mount
  useEffect(() => {
    if (isExtension) {
      fetchFromCache();
    }
  }, [isExtension, fetchFromCache]);

  return {
    data,
    isLoading,
    error,
    isExtension,
    fetchFromCache,
    fetchFresh,
    openWatchLaterPage,
  };
}
