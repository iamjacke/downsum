import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { useTabsSync } from "./use-tabs-sync";

// Mock dependencies
vi.mock("@/lib/utils", () => ({
  isChromeExtension: vi.fn(() => true),
}));

vi.mock("@/contexts/AuthContext", () => ({
  useApiClient: () => mockApiClient,
}));

const mockApiClient = {
  post: vi.fn(),
};

describe("useTabsSync", () => {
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
      lastAccessed: 1234567890,
      favIconUrl: "https://example.com/favicon.ico",
      audible: false,
      mutedInfo: { muted: false },
      incognito: false,
    },
    {
      id: 2,
      url: "https://google.com",
      title: "Google",
      active: false,
      windowId: 1,
      index: 1,
      pinned: true,
      audible: true,
      mutedInfo: { muted: true },
    },
    {
      id: 3,
      url: "chrome://extensions",
      title: "Extensions",
      active: false,
      windowId: 1,
      index: 2,
    },
  ];

  beforeEach(() => {
    // Mock Chrome API
    global.chrome = {
      tabs: {
        query: vi.fn((_, callback) => {
          callback(mockTabs);
        }),
      },
      runtime: {},
    } as any;

    // Reset mock API client
    mockApiClient.post.mockResolvedValue({
      ok: true,
      status: 200,
      text: vi.fn().mockResolvedValue(""),
    });
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  describe("initialization", () => {
    it("should initialize with default state", () => {
      const { result } = renderHook(() => useTabsSync());

      expect(result.current.isSyncing).toBe(false);
      expect(result.current.lastError).toBeNull();
      expect(result.current.lastSyncedAt).toBeNull();
      expect(typeof result.current.syncTabs).toBe("function");
    });
  });

  describe("syncTabs", () => {
    it("should sync tabs successfully", async () => {
      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(true);
      expect(syncResult.syncedCount).toBe(2); // chrome:// URLs filtered out
      expect(result.current.isSyncing).toBe(false);
      expect(result.current.lastError).toBeNull();
    });

    it("should send correct payload to API", async () => {
      const { result } = renderHook(() => useTabsSync());

      await result.current.syncTabs();

      expect(mockApiClient.post).toHaveBeenCalledWith(
        "/api/v1/browser-tabs/sync",
        expect.objectContaining({
          source: "extension",
          captured_at: expect.any(String),
          tabs: expect.arrayContaining([
            expect.objectContaining({
              id: 1,
              url: "https://example.com",
              title: "Example Site",
              active: true,
              window_id: 1,
              index: 0,
              pinned: false,
              last_accessed: 1234567890,
              fav_icon_url: "https://example.com/favicon.ico",
              audible: false,
              muted: false,
              incognito: false,
            }),
          ]),
        })
      );
    });

    it("should filter out non-HTTP(S) URLs", async () => {
      const { result } = renderHook(() => useTabsSync());

      await result.current.syncTabs();

      const payload = mockApiClient.post.mock.calls[0][1];
      expect(payload.tabs).toHaveLength(2);
      expect(payload.tabs.every((tab: any) => tab.url.startsWith("http"))).toBe(true);
    });

    it("should update lastSyncedAt on success", async () => {
      const { result } = renderHook(() => useTabsSync());

      const beforeSync = new Date().toISOString();
      const syncResult = await result.current.syncTabs();
      const afterSync = new Date().toISOString();

      expect(syncResult.success).toBe(true);

      await waitFor(() => {
        expect(result.current.lastSyncedAt).toBeTruthy();
      });

      expect(result.current.lastSyncedAt!).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/);
      expect(result.current.lastSyncedAt! >= beforeSync).toBe(true);
      expect(result.current.lastSyncedAt! <= afterSync).toBe(true);
    });

    it("should set isSyncing state during sync", async () => {
      let resolvePost: any;
      const postPromise = new Promise((resolve) => {
        resolvePost = resolve;
      });

      mockApiClient.post.mockReturnValue(postPromise);

      const { result } = renderHook(() => useTabsSync());

      const syncPromise = result.current.syncTabs();

      await waitFor(() => {
        expect(result.current.isSyncing).toBe(true);
      });

      resolvePost({ ok: true, status: 200, text: vi.fn().mockResolvedValue("") });

      await syncPromise;

      expect(result.current.isSyncing).toBe(false);
    });

    it("should clear previous errors on new sync", async () => {
      mockApiClient.post.mockResolvedValueOnce({
        ok: false,
        status: 500,
        text: vi.fn().mockResolvedValue("Server error"),
      });

      const { result } = renderHook(() => useTabsSync());

      // First sync with error
      await result.current.syncTabs();
      expect(result.current.lastError).toBeTruthy();

      // Second sync successful
      mockApiClient.post.mockResolvedValueOnce({
        ok: true,
        status: 200,
        text: vi.fn().mockResolvedValue(""),
      });

      await result.current.syncTabs();
      expect(result.current.lastError).toBeNull();
    });
  });

  describe("error handling", () => {
    it("should handle not being in extension context", async () => {
      const { isChromeExtension } = await import("@/lib/utils");
      vi.mocked(isChromeExtension).mockReturnValue(false);

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("Not running as extension");
      expect(result.current.lastError).toBe("Not running as extension");

      // Restore mock
      vi.mocked(isChromeExtension).mockReturnValue(true);
    });

    it("should handle missing Chrome tabs API", async () => {
      global.chrome = {
        tabs: undefined,
        runtime: {},
      } as any;

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("Chrome Tabs API is unavailable");
      expect(result.current.lastError).toBe("Chrome Tabs API is unavailable");
    });

    it("should handle Chrome API errors", async () => {
      global.chrome.runtime = {
        lastError: { message: "Permission denied" },
      } as any;

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("Permission denied");
      expect(result.current.lastError).toBe("Permission denied");
    });

    it("should handle API HTTP errors", async () => {
      mockApiClient.post.mockResolvedValue({
        ok: false,
        status: 500,
        text: vi.fn().mockResolvedValue("Internal server error"),
      });

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("Internal server error");
      expect(result.current.lastError).toBe("Internal server error");
    });

    it("should handle API errors without response text", async () => {
      mockApiClient.post.mockResolvedValue({
        ok: false,
        status: 404,
        text: vi.fn().mockResolvedValue(""),
      });

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("HTTP error! status: 404");
    });

    it("should handle network errors", async () => {
      mockApiClient.post.mockRejectedValue(new Error("Network error"));

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("Network error");
      expect(result.current.lastError).toBe("Network error");
    });

    it("should handle non-Error exceptions", async () => {
      mockApiClient.post.mockRejectedValue("Unknown error");

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(false);
      expect(syncResult.error).toBe("Failed to sync tabs");
      expect(result.current.lastError).toBe("Failed to sync tabs");
    });

    it("should reset isSyncing even on error", async () => {
      mockApiClient.post.mockRejectedValue(new Error("Test error"));

      const { result } = renderHook(() => useTabsSync());

      await result.current.syncTabs();

      expect(result.current.isSyncing).toBe(false);
    });
  });

  describe("edge cases", () => {
    it("should handle empty tabs array", async () => {
      global.chrome.tabs.query = vi.fn((_, callback) => {
        callback([]);
      });

      const { result } = renderHook(() => useTabsSync());

      const syncResult = await result.current.syncTabs();

      expect(syncResult.success).toBe(true);
      expect(syncResult.syncedCount).toBe(0);

      const payload = mockApiClient.post.mock.calls[0][1];
      expect(payload.tabs).toEqual([]);
    });

    it("should handle tabs without optional fields", async () => {
      global.chrome.tabs.query = vi.fn((_, callback) => {
        callback([
          {
            id: 1,
            url: "https://example.com",
          },
        ]);
      });

      const { result } = renderHook(() => useTabsSync());

      await result.current.syncTabs();

      const payload = mockApiClient.post.mock.calls[0][1];
      expect(payload.tabs[0]).toEqual({
        id: 1,
        url: "https://example.com",
        title: undefined,
        active: false,
        window_id: -1,
        index: 0,
        pinned: false,
        last_accessed: undefined,
        fav_icon_url: undefined,
        audible: undefined,
        muted: undefined,
        incognito: undefined,
      });
    });

    it("should preserve lastSyncedAt across failed syncs", async () => {
      const { result } = renderHook(() => useTabsSync());

      // First successful sync
      await result.current.syncTabs();
      const firstSyncTime = result.current.lastSyncedAt;

      // Failed sync
      mockApiClient.post.mockResolvedValueOnce({
        ok: false,
        status: 500,
        text: vi.fn().mockResolvedValue("Error"),
      });

      await result.current.syncTabs();

      // lastSyncedAt should remain unchanged
      expect(result.current.lastSyncedAt).toBe(firstSyncTime);
    });

    it("should handle multiple concurrent sync calls", async () => {
      const { result } = renderHook(() => useTabsSync());

      // Get the sync function once to avoid race conditions with hook updates
      const syncFn = result.current.syncTabs;

      const [result1, result2, result3] = await Promise.all([
        syncFn(),
        syncFn(),
        syncFn(),
      ]);

      // At least one should succeed (could be fewer if they share state)
      const successCount = [result1, result2, result3].filter((r) => r.success).length;
      expect(successCount).toBeGreaterThan(0);

      // API should have been called at least once
      expect(mockApiClient.post).toHaveBeenCalled();
    });
  });
});
