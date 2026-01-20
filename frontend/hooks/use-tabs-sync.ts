import { useCallback, useRef, useState } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { isChromeExtension } from "@/lib/utils";

/**
 * Chrome Tab API type definitions
 */
declare const chrome: {
  tabs?: {
    query: (
      queryInfo: Record<string, unknown>,
      callback: (tabs: ChromeTab[]) => void
    ) => void;
  };
  runtime?: {
    lastError?: { message: string };
  };
};

/**
 * Raw Chrome tab object from the browser API
 */
interface ChromeTab {
  id?: number;
  url?: string;
  title?: string;
  active?: boolean;
  windowId?: number;
  index?: number;
  pinned?: boolean;
  lastAccessed?: number;
  favIconUrl?: string;
  audible?: boolean;
  mutedInfo?: { muted?: boolean };
  incognito?: boolean;
}

/**
 * Normalized tab format for backend API (snake_case)
 */
interface SyncedTab {
  id: number;
  url: string;
  title?: string;
  active: boolean;
  window_id: number;
  index: number;
  pinned: boolean;
  last_accessed?: number;
  fav_icon_url?: string;
  audible?: boolean;
  muted?: boolean;
  incognito?: boolean;
}

/**
 * Payload structure for browser tabs sync API
 */
interface TabsSyncPayload {
  captured_at: string;
  source: "extension";
  tabs: SyncedTab[];
}

/**
 * Result of a tab sync operation
 */
export interface TabsSyncResult {
  success: boolean;
  error?: string;
  syncedCount?: number;
}

/**
 * Return type for the useTabsSync hook
 */
export interface UseTabsSyncReturn {
  syncTabs: () => Promise<TabsSyncResult>;
  isSyncing: boolean;
  lastError: string | null;
  lastSyncedAt: string | null;
}

/**
 * Validates if a URL is HTTP or HTTPS protocol
 */
const isHttpUrl = (value?: string): boolean =>
  typeof value === "string" &&
  (value.startsWith("http://") || value.startsWith("https://"));

/**
 * Validates if a Chrome tab object is complete and valid for syncing
 */
const isValidTabForSync = (
  tab: ChromeTab
): tab is ChromeTab & { id: number; url: string } =>
  typeof tab.id === "number" && isHttpUrl(tab.url);

/**
 * Normalizes a Chrome tab to backend API format (snake_case)
 */
const normalizeSyncedTab = (tab: ChromeTab & { id: number; url: string }): SyncedTab => ({
  id: tab.id,
  url: tab.url,
  title: tab.title,
  active: Boolean(tab.active),
  window_id: tab.windowId ?? -1,
  index: tab.index ?? 0,
  pinned: Boolean(tab.pinned),
  last_accessed: tab.lastAccessed,
  fav_icon_url: tab.favIconUrl,
  audible: tab.audible,
  muted: tab.mutedInfo?.muted,
  incognito: tab.incognito,
});

/**
 * Fetches all tabs from the Chrome Tabs API
 */
const fetchChromeTabs = (): Promise<ChromeTab[]> =>
  new Promise((resolve, reject) => {
    if (!chrome?.tabs?.query) {
      reject(new Error("Chrome Tabs API is unavailable"));
      return;
    }

    chrome.tabs.query({}, (tabs) => {
      if (chrome.runtime?.lastError) {
        reject(new Error(chrome.runtime.lastError.message));
        return;
      }
      resolve(tabs ?? []);
    });
  });

/**
 * Custom hook for syncing browser tabs to the backend
 *
 * Provides functionality to:
 * - Capture all open browser tabs
 * - Send tab data to backend API for persistence
 * - Track sync state and errors
 * - Store timestamp of last successful sync
 *
 * @returns {UseTabsSyncReturn} Hook state and sync function
 *
 * @example
 * ```tsx
 * function SyncButton() {
 *   const { syncTabs, isSyncing, lastError, lastSyncedAt } = useTabsSync();
 *
 *   const handleSync = async () => {
 *     const result = await syncTabs();
 *     if (result.success) {
 *       console.log(`Synced ${result.syncedCount} tabs`);
 *     }
 *   };
 *
 *   return (
 *     <button onClick={handleSync} disabled={isSyncing}>
 *       {isSyncing ? 'Syncing...' : 'Sync Tabs'}
 *     </button>
 *   );
 * }
 * ```
 */
export const useTabsSync = (): UseTabsSyncReturn => {
  const apiClient = useApiClient();
  const [isSyncing, setIsSyncing] = useState(false);
  const [lastError, setLastError] = useState<string | null>(null);
  const lastSyncedAtRef = useRef<string | null>(null);

  /**
   * Syncs current browser tabs to the backend API
   */
  const syncTabs = useCallback(async (): Promise<TabsSyncResult> => {
    if (!isChromeExtension()) {
      const error = "Not running as extension";
      setLastError(error);
      return { success: false, error };
    }

    setIsSyncing(true);
    setLastError(null);

    try {
      const tabs = await fetchChromeTabs();
      const validTabs = tabs.filter(isValidTabForSync);

      const capturedAt = new Date().toISOString();
      const payload: TabsSyncPayload = {
        captured_at: capturedAt,
        source: "extension",
        tabs: validTabs.map(normalizeSyncedTab),
      };

      const response = await apiClient.post("/api/v1/browser-tabs/sync", payload);

      if (!response.ok) {
        const errorText = await response.text().catch(() => "");
        throw new Error(errorText || `HTTP error! status: ${response.status}`);
      }

      lastSyncedAtRef.current = capturedAt;
      return { success: true, syncedCount: payload.tabs.length };
    } catch (error) {
      const message = error instanceof Error ? error.message : "Failed to sync tabs";
      setLastError(message);
      console.error("[useTabsSync] Sync failed:", error);
      return { success: false, error: message };
    } finally {
      setIsSyncing(false);
    }
  }, [apiClient]);

  return {
    syncTabs,
    isSyncing,
    lastError,
    lastSyncedAt: lastSyncedAtRef.current,
  };
};
