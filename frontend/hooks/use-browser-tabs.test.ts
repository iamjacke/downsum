import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { useBrowserTabs } from "./use-browser-tabs";

// Mock isChromeExtension utility
vi.mock("@/lib/utils", () => ({
  isChromeExtension: vi.fn(() => true),
}));

describe("useBrowserTabs", () => {
  const mockTabs = [
    {
      id: 1,
      url: "https://example.com",
      title: "Example Site",
      active: true,
      windowId: 1,
      index: 0,
      pinned: false,
      groupId: -1,
      favIconUrl: "https://example.com/favicon.ico",
    },
    {
      id: 2,
      url: "https://google.com",
      title: "Google",
      active: false,
      windowId: 1,
      index: 1,
      pinned: true,
      groupId: 1,
    },
    {
      id: 3,
      url: "chrome://extensions",
      title: "Extensions",
      active: false,
      windowId: 1,
      index: 2,
      pinned: false,
    },
  ];

  const mockGroups = [
    {
      id: 1,
      title: "Work",
      color: "blue",
      collapsed: false,
      windowId: 1,
    },
  ];

  beforeEach(() => {
    // Mock Chrome API
    global.chrome = {
      tabs: {
        query: vi.fn((_, callback) => {
          callback(mockTabs);
        }),
        remove: vi.fn((_, callback) => {
          if (callback) callback();
        }),
      },
      tabGroups: {
        query: vi.fn((_, callback) => {
          callback(mockGroups);
        }),
      },
      runtime: {},
    } as any;
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  describe("initialization", () => {
    it("should initialize and auto-fetch tabs", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      // Initially tabs are empty
      expect(result.current.tabs).toEqual([]);
      expect(result.current.groups).toEqual([]);

      // Wait for auto-fetch to complete
      await waitFor(() => {
        expect(result.current.tabs.length).toBeGreaterThan(0);
      });

      expect(result.current.isLoading).toBe(false);
      expect(result.current.error).toBeNull();
    });

    it("should automatically fetch tabs on mount", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(2); // chrome:// URLs are filtered out
      });

      expect(chrome.tabs.query).toHaveBeenCalledWith({}, expect.any(Function));
    });

    it("should detect tab groups support", () => {
      const { result } = renderHook(() => useBrowserTabs());

      expect(result.current.groupsSupported).toBe(true);
    });

    it("should handle missing tab groups API", () => {
      global.chrome = {
        ...global.chrome,
        tabGroups: undefined,
      } as any;

      const { result } = renderHook(() => useBrowserTabs());

      expect(result.current.groupsSupported).toBe(false);
    });
  });

  describe("refreshTabs", () => {
    it("should fetch and normalize tabs correctly", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(2);
      });

      const firstTab = result.current.tabs[0];
      expect(firstTab).toEqual({
        id: 1,
        url: "https://example.com",
        title: "Example Site",
        active: true,
        windowId: 1,
        index: 0,
        pinned: false,
        groupId: -1,
        favIconUrl: "https://example.com/favicon.ico",
      });
    });

    it("should filter out non-HTTP(S) URLs", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(2);
      });

      const chromeTab = result.current.tabs.find((tab) => tab.url.startsWith("chrome://"));
      expect(chromeTab).toBeUndefined();
    });

    it("should fetch and normalize tab groups", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.groups.length).toBe(1);
      });

      expect(result.current.groups[0]).toEqual({
        id: 1,
        title: "Work",
        color: "blue",
        collapsed: false,
        windowId: 1,
      });
    });

    it("should set loading state during fetch", async () => {
      let queryCallback: any;
      global.chrome.tabs.query = vi.fn((_, callback) => {
        queryCallback = callback;
      });

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.isLoading).toBe(true);
      });

      queryCallback([]);

      await waitFor(() => {
        expect(result.current.isLoading).toBe(false);
      });
    });

    it("should handle Chrome API errors", async () => {
      global.chrome.runtime = {
        lastError: { message: "API error occurred" },
      } as any;

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.error).toBe("API error occurred");
      });
    });

    it("should handle missing tabs API", async () => {
      global.chrome.tabs = undefined as any;

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.error).toBe("Tabs API is unavailable");
      });
    });

    it("should clear error on successful refresh", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      // First call with error
      global.chrome.runtime = {
        lastError: { message: "Test error" },
      } as any;

      await result.current.refreshTabs();

      await waitFor(() => {
        expect(result.current.error).toBe("Test error");
      });

      // Second call without error
      global.chrome.runtime = {} as any;

      await result.current.refreshTabs();

      await waitFor(() => {
        expect(result.current.error).toBeNull();
      });
    });
  });

  describe("closeTab", () => {
    it("should close a tab and remove it from state", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(2);
      });

      await result.current.closeTab(1);

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(1);
      });

      expect(chrome.tabs.remove).toHaveBeenCalledWith(1, expect.any(Function));
      expect(result.current.tabs.find((tab) => tab.id === 1)).toBeUndefined();
    });

    it("should handle close tab errors", async () => {
      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(2);
      });

      // Set error for close operation
      global.chrome.runtime = {
        lastError: { message: "Failed to close tab" },
      } as any;

      await result.current.closeTab(1);

      await waitFor(() => {
        expect(result.current.error).toBe("Failed to close tab");
        // Tab should not be removed from state on error
        expect(result.current.tabs.length).toBe(2);
      });
    });

    it("should handle missing tabs.remove API", async () => {
      global.chrome.tabs.remove = undefined as any;

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(2);
      });

      await result.current.closeTab(1);

      await waitFor(() => {
        expect(result.current.error).toBe("Tabs API is unavailable");
      });
    });
  });

  describe("edge cases", () => {
    it("should handle tabs without IDs", async () => {
      global.chrome.tabs.query = vi.fn((_, callback) => {
        callback([{ url: "https://example.com" }]);
      });

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(0);
      });
    });

    it("should handle tabs with missing optional fields", async () => {
      global.chrome.tabs.query = vi.fn((_, callback) => {
        callback([
          {
            id: 1,
            url: "https://example.com",
          },
        ]);
      });

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs.length).toBe(1);
      });

      const tab = result.current.tabs[0];
      expect(tab.title).toBeUndefined();
      expect(tab.active).toBe(false);
      expect(tab.windowId).toBe(-1);
      expect(tab.index).toBe(0);
      expect(tab.pinned).toBe(false);
      expect(tab.groupId).toBe(-1);
    });

    it("should handle null/undefined tab results", async () => {
      global.chrome.tabs.query = vi.fn((_, callback) => {
        callback(null as any);
      });

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.tabs).toEqual([]);
      });
    });

    it("should handle empty groups array", async () => {
      global.chrome.tabGroups.query = vi.fn((_, callback) => {
        callback([]);
      });

      const { result } = renderHook(() => useBrowserTabs());

      await waitFor(() => {
        expect(result.current.groups).toEqual([]);
      });
    });
  });
});
