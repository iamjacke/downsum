import { useCallback, useEffect, useState } from "react";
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
    remove: (tabIds: number | number[], callback?: () => void) => void;
  };
  tabGroups?: {
    query: (
      queryInfo: Record<string, unknown>,
      callback: (groups: ChromeTabGroup[]) => void
    ) => void;
  };
  runtime?: {
    lastError?: { message: string };
  };
};

/**
 * Raw Chrome tab object from the browser API
 */
type ChromeTab = {
  id?: number;
  url?: string;
  title?: string;
  active?: boolean;
  windowId?: number;
  index?: number;
  pinned?: boolean;
  groupId?: number;
  favIconUrl?: string;
};

/**
 * Raw Chrome tab group object from the browser API
 */
type ChromeTabGroup = {
  id: number;
  title?: string;
  color?: string;
  collapsed?: boolean;
  windowId?: number;
};

/**
 * Normalized browser tab interface for application use
 */
export interface BrowserTab {
  id: number;
  url: string;
  title?: string;
  active: boolean;
  windowId: number;
  index: number;
  pinned: boolean;
  groupId: number;
  favIconUrl?: string;
}

/**
 * Normalized browser tab group interface for application use
 */
export interface BrowserTabGroup {
  id: number;
  title?: string;
  color?: string;
  collapsed?: boolean;
  windowId?: number;
}

/**
 * Return type for the useBrowserTabs hook
 */
export interface UseBrowserTabsReturn {
  tabs: BrowserTab[];
  groups: BrowserTabGroup[];
  groupsSupported: boolean;
  isLoading: boolean;
  error: string | null;
  refreshTabs: () => Promise<void>;
  closeTab: (tabId: number) => Promise<void>;
}

/**
 * Validates if a URL is HTTP or HTTPS protocol
 */
const isHttpUrl = (value?: string): boolean =>
  typeof value === "string" &&
  (value.startsWith("http://") || value.startsWith("https://"));

/**
 * Validates if a Chrome tab object is complete and valid
 */
const isValidTab = (tab: ChromeTab): tab is ChromeTab & { id: number; url: string } =>
  typeof tab.id === "number" && isHttpUrl(tab.url);

/**
 * Normalizes a Chrome tab to application format
 */
const normalizeBrowserTab = (tab: ChromeTab & { id: number; url: string }): BrowserTab => ({
  id: tab.id,
  url: tab.url,
  title: tab.title,
  active: Boolean(tab.active),
  windowId: tab.windowId ?? -1,
  index: tab.index ?? 0,
  pinned: Boolean(tab.pinned),
  groupId: tab.groupId ?? -1,
  favIconUrl: tab.favIconUrl,
});

/**
 * Normalizes a Chrome tab group to application format
 */
const normalizeBrowserTabGroup = (group: ChromeTabGroup): BrowserTabGroup => ({
  id: group.id,
  title: group.title,
  color: group.color,
  collapsed: group.collapsed,
  windowId: group.windowId,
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

    chrome.tabs.query({}, (result) => {
      if (chrome.runtime?.lastError) {
        reject(new Error(chrome.runtime.lastError.message));
        return;
      }
      resolve(result ?? []);
    });
  });

/**
 * Fetches all tab groups from the Chrome Tab Groups API
 */
const fetchChromeTabGroups = (): Promise<ChromeTabGroup[]> =>
  new Promise((resolve, reject) => {
    if (!chrome?.tabGroups?.query) {
      resolve([]);
      return;
    }

    chrome.tabGroups.query({}, (result) => {
      if (chrome.runtime?.lastError) {
        reject(new Error(chrome.runtime.lastError.message));
        return;
      }
      resolve(result ?? []);
    });
  });

/**
 * Closes a specific tab using the Chrome Tabs API
 */
const closeChromeTab = (tabId: number): Promise<void> =>
  new Promise((resolve, reject) => {
    if (!chrome?.tabs?.remove) {
      reject(new Error("Chrome Tabs API is unavailable"));
      return;
    }

    chrome.tabs.remove(tabId, () => {
      if (chrome.runtime?.lastError) {
        reject(new Error(chrome.runtime.lastError.message));
        return;
      }
      resolve();
    });
  });

/**
 * Custom hook for managing browser tabs in Chrome extension context
 *
 * Provides functionality to:
 * - Fetch and display all open browser tabs
 * - Organize tabs by their groups
 * - Close individual tabs
 * - Track loading and error states
 *
 * @returns {UseBrowserTabsReturn} Hook state and control functions
 *
 * @example
 * ```tsx
 * function TabsList() {
 *   const { tabs, isLoading, error, refreshTabs, closeTab } = useBrowserTabs();
 *
 *   if (isLoading) return <Spinner />;
 *   if (error) return <Error message={error} />;
 *
 *   return (
 *     <div>
 *       {tabs.map(tab => (
 *         <TabItem key={tab.id} tab={tab} onClose={closeTab} />
 *       ))}
 *     </div>
 *   );
 * }
 * ```
 */
export const useBrowserTabs = (): UseBrowserTabsReturn => {
  const [tabs, setTabs] = useState<BrowserTab[]>([]);
  const [groups, setGroups] = useState<BrowserTabGroup[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const groupsSupported = isChromeExtension() && Boolean(chrome?.tabGroups?.query);

  /**
   * Refreshes the list of tabs and groups from the browser
   */
  const refreshTabs = useCallback(async (): Promise<void> => {
    if (!isChromeExtension() || !chrome?.tabs?.query) {
      setError("Tabs API is unavailable");
      return;
    }

    setIsLoading(true);
    setError(null);

    try {
      const [tabResults, groupResults] = await Promise.all([
        fetchChromeTabs(),
        fetchChromeTabGroups(),
      ]);

      const validTabs = tabResults.filter(isValidTab);
      setTabs(validTabs.map(normalizeBrowserTab));
      setGroups(groupResults.map(normalizeBrowserTabGroup));
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to load tabs";
      setError(message);
    } finally {
      setIsLoading(false);
    }
  }, []);

  /**
   * Closes a specific browser tab by ID
   */
  const closeTab = useCallback(async (tabId: number): Promise<void> => {
    if (!isChromeExtension() || !chrome?.tabs?.remove) {
      setError("Tabs API is unavailable");
      return;
    }

    try {
      await closeChromeTab(tabId);
      setTabs((prevTabs) => prevTabs.filter((tab) => tab.id !== tabId));
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to close tab";
      setError(message);
    }
  }, []);

  // Auto-fetch tabs on mount if in extension context
  useEffect(() => {
    if (isChromeExtension()) {
      refreshTabs();
    }
  }, [refreshTabs]);

  return {
    tabs,
    groups,
    groupsSupported,
    isLoading,
    error,
    refreshTabs,
    closeTab,
  };
};
