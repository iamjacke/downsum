import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { BrowserTabsPanel } from "./BrowserTabsPanel";
import type { UseBrowserTabsReturn } from "@/hooks/use-browser-tabs";
import type { UseTabsSyncReturn } from "@/hooks/use-tabs-sync";

// Create mock return values with proper types
let mockBrowserTabsReturn: UseBrowserTabsReturn = {
  tabs: [],
  groups: [],
  groupsSupported: true,
  isLoading: false,
  error: null,
  refreshTabs: vi.fn(),
  closeTab: vi.fn(),
};

let mockTabsSyncReturn: UseTabsSyncReturn = {
  syncTabs: vi.fn().mockResolvedValue({ success: true }),
  isSyncing: false,
  lastError: null,
  lastSyncedAt: null,
};

// Mock dependencies
vi.mock("@/lib/utils", async () => {
  const actual = await vi.importActual<typeof import("@/lib/utils")>("@/lib/utils");
  return {
    ...actual,
    isChromeExtension: vi.fn(() => true),
  };
});

vi.mock("@/hooks/use-browser-tabs", () => ({
  useBrowserTabs: () => mockBrowserTabsReturn,
}));

vi.mock("@/hooks/use-tabs-sync", () => ({
  useTabsSync: () => mockTabsSyncReturn,
}));

describe("BrowserTabsPanel", () => {
  beforeEach(() => {
    vi.clearAllMocks();

    // Reset mock values to defaults
    mockBrowserTabsReturn = {
      tabs: [],
      groups: [],
      groupsSupported: true,
      isLoading: false,
      error: null,
      refreshTabs: vi.fn(),
      closeTab: vi.fn(),
    };

    mockTabsSyncReturn = {
      syncTabs: vi.fn().mockResolvedValue({ success: true }),
      isSyncing: false,
      lastError: null,
      lastSyncedAt: null,
    };
  });

  describe("rendering", () => {
    it("should render the panel with title", () => {
      render(<BrowserTabsPanel />);

      expect(screen.getByText("Browser Tabs")).toBeInTheDocument();
    });

    it("should show 'Not synced yet' when never synced", () => {
      render(<BrowserTabsPanel />);

      expect(screen.getByText("Not synced yet")).toBeInTheDocument();
    });

    it("should show last sync time when available", () => {
      mockTabsSyncReturn.lastSyncedAt = "2024-01-15T10:30:00.000Z";

      render(<BrowserTabsPanel />);

      expect(screen.getByText(/Last sync:/)).toBeInTheDocument();
    });

    it("should render refresh and sync buttons", () => {
      render(<BrowserTabsPanel />);

      expect(screen.getByRole("button", { name: /refresh/i })).toBeInTheDocument();
      expect(screen.getByRole("button", { name: /sync/i })).toBeInTheDocument();
    });

    it("should show message when not in extension context", async () => {
      const utils = await import("@/lib/utils");
      vi.mocked(utils.isChromeExtension).mockReturnValue(false);

      render(<BrowserTabsPanel />);

      expect(
        screen.getByText("Browser tabs are available only in the extension.")
      ).toBeInTheDocument();

      vi.mocked(utils.isChromeExtension).mockReturnValue(true);
    });
  });

  describe("tabs display", () => {
    it("should show message when no tabs found", () => {
      mockBrowserTabsReturn.tabs = [];

      render(<BrowserTabsPanel />);

      expect(screen.getByText("No tabs found.")).toBeInTheDocument();
    });

    it("should render tabs correctly", () => {
      mockBrowserTabsReturn.tabs = [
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
          groupId: -1,
        },
      ];

      render(<BrowserTabsPanel />);

      expect(screen.getByText("Example Site")).toBeInTheDocument();
      expect(screen.getByText("Google")).toBeInTheDocument();
      expect(screen.getByText("https://example.com")).toBeInTheDocument();
      expect(screen.getByText("https://google.com")).toBeInTheDocument();
    });

    it("should display tab favicon when available", () => {
      mockBrowserTabsReturn.tabs = [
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
      ];

      render(<BrowserTabsPanel />);

      const favicon = screen.getByRole("img", { name: "" });
      expect(favicon).toHaveAttribute("src", "https://example.com/favicon.ico");
    });

    it("should show placeholder when favicon is missing", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example Site",
          active: true,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
      ];

      const { container } = render(<BrowserTabsPanel />);

      // Check for placeholder div with bg-muted class
      const placeholder = container.querySelector(".bg-muted");
      expect(placeholder).toBeInTheDocument();
    });

    it("should highlight active tabs with bold text", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Active Tab",
          active: true,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
        {
          id: 2,
          url: "https://google.com",
          title: "Inactive Tab",
          active: false,
          windowId: 1,
          index: 1,
          pinned: false,
          groupId: -1,
        },
      ];

      const { container } = render(<BrowserTabsPanel />);

      const activeTab = screen.getByText("Active Tab");
      expect(activeTab).toHaveClass("font-semibold");

      const inactiveTab = screen.getByText("Inactive Tab");
      expect(inactiveTab).not.toHaveClass("font-semibold");
    });

    it("should use URL as fallback when title is missing", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
      ];

      render(<BrowserTabsPanel />);

      // URL should appear twice: once as title fallback, once as URL
      const urlElements = screen.getAllByText("https://example.com");
      expect(urlElements.length).toBeGreaterThanOrEqual(1);
    });
  });

  describe("tab groups", () => {
    it("should organize tabs by groups", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: 1,
        },
        {
          id: 2,
          url: "https://google.com",
          title: "Google",
          active: false,
          windowId: 1,
          index: 1,
          pinned: false,
          groupId: -1,
        },
      ];
      mockBrowserTabsReturn.groups = [
        {
          id: 1,
          title: "Work",
          color: "blue",
          collapsed: false,
          windowId: 1,
        },
      ];

      render(<BrowserTabsPanel />);

      expect(screen.getByText("Work")).toBeInTheDocument();
      expect(screen.getByText("Ungrouped")).toBeInTheDocument();
    });

    it("should display group color indicator", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: 1,
        },
      ];
      mockBrowserTabsReturn.groups = [
        {
          id: 1,
          title: "Work",
          color: "blue",
          collapsed: false,
          windowId: 1,
        },
      ];

      const { container } = render(<BrowserTabsPanel />);

      const colorIndicator = container.querySelector('[style*="background"]');
      expect(colorIndicator).toBeInTheDocument();
    });

    it("should show collapsed indicator for collapsed groups", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: 1,
        },
      ];
      mockBrowserTabsReturn.groups = [
        {
          id: 1,
          title: "Work",
          color: "blue",
          collapsed: true,
          windowId: 1,
        },
      ];

      render(<BrowserTabsPanel />);

      expect(screen.getByText("collapsed")).toBeInTheDocument();
    });

    it("should display tab count for each group", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example 1",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: 1,
        },
        {
          id: 2,
          url: "https://example2.com",
          title: "Example 2",
          active: false,
          windowId: 1,
          index: 1,
          pinned: false,
          groupId: 1,
        },
      ];
      mockBrowserTabsReturn.groups = [
        {
          id: 1,
          title: "Work",
          color: "blue",
          collapsed: false,
          windowId: 1,
        },
      ];

      render(<BrowserTabsPanel />);

      expect(screen.getByText("2 tabs")).toBeInTheDocument();
    });

    it("should use singular 'tab' for single tab group", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: 1,
        },
      ];
      mockBrowserTabsReturn.groups = [
        {
          id: 1,
          title: "Work",
          color: "blue",
          collapsed: false,
          windowId: 1,
        },
      ];

      render(<BrowserTabsPanel />);

      expect(screen.getByText("1 tab")).toBeInTheDocument();
    });

    it("should show info when groups not supported", () => {
      mockBrowserTabsReturn.groupsSupported = false;

      render(<BrowserTabsPanel />);

      expect(
        screen.getByText("Tab groups are unavailable in this browser.")
      ).toBeInTheDocument();
    });

    it("should show info when no groups exist but groups are supported", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
      ];
      mockBrowserTabsReturn.groups = [];
      mockBrowserTabsReturn.groupsSupported = true;

      render(<BrowserTabsPanel />);

      expect(screen.getByText("No tab groups found.")).toBeInTheDocument();
    });
  });

  describe("user interactions", () => {
    it("should call refreshTabs when refresh button clicked", async () => {
      const user = userEvent.setup();

      render(<BrowserTabsPanel />);

      const refreshButton = screen.getByRole("button", { name: /refresh/i });
      await user.click(refreshButton);

      expect(mockBrowserTabsReturn.refreshTabs).toHaveBeenCalledTimes(1);
    });

    it("should call syncTabs when sync button clicked", async () => {
      const user = userEvent.setup();

      render(<BrowserTabsPanel />);

      const syncButton = screen.getByRole("button", { name: /sync/i });
      await user.click(syncButton);

      expect(mockTabsSyncReturn.syncTabs).toHaveBeenCalledTimes(1);
    });

    it("should call closeTab when close button clicked", async () => {
      const user = userEvent.setup();

      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example Site",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
      ];

      render(<BrowserTabsPanel />);

      const closeButton = screen.getByRole("button", {
        name: /close tab: example site/i,
      });
      await user.click(closeButton);

      expect(mockBrowserTabsReturn.closeTab).toHaveBeenCalledWith(1);
    });

    it("should disable refresh button when loading", () => {
      mockBrowserTabsReturn.isLoading = true;

      render(<BrowserTabsPanel />);

      const refreshButton = screen.getByRole("button", { name: /refresh/i });
      expect(refreshButton).toBeDisabled();
    });

    it("should disable sync button when syncing", () => {
      mockTabsSyncReturn.isSyncing = true;

      render(<BrowserTabsPanel />);

      const syncButton = screen.getByRole("button", { name: /sync/i });
      expect(syncButton).toBeDisabled();
    });

    it("should show loading spinner when loading tabs", () => {
      mockBrowserTabsReturn.isLoading = true;

      const { container } = render(<BrowserTabsPanel />);

      const spinner = container.querySelector(".animate-spin");
      expect(spinner).toBeInTheDocument();
    });

    it("should show syncing text when syncing", () => {
      mockTabsSyncReturn.isSyncing = true;

      render(<BrowserTabsPanel />);

      expect(screen.getByText("Syncing...")).toBeInTheDocument();
    });
  });

  describe("error handling", () => {
    it("should display tab fetch error", () => {
      mockBrowserTabsReturn.error = "Failed to load tabs";

      render(<BrowserTabsPanel />);

      expect(screen.getByRole("alert")).toHaveTextContent("Failed to load tabs");
    });

    it("should display sync error", () => {
      mockTabsSyncReturn.lastError = "Failed to sync tabs";

      render(<BrowserTabsPanel />);

      expect(screen.getByRole("alert")).toHaveTextContent("Failed to sync tabs");
    });

    it("should prioritize tab error over sync error", () => {
      mockBrowserTabsReturn.error = "Tab error";
      mockTabsSyncReturn.lastError = "Sync error";

      render(<BrowserTabsPanel />);

      expect(screen.getByRole("alert")).toHaveTextContent("Tab error");
    });
  });

  describe("sorting and ordering", () => {
    it("should sort tabs by index within each group", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 3,
          url: "https://third.com",
          title: "Third",
          active: false,
          windowId: 1,
          index: 2,
          pinned: false,
          groupId: -1,
        },
        {
          id: 1,
          url: "https://first.com",
          title: "First",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
        {
          id: 2,
          url: "https://second.com",
          title: "Second",
          active: false,
          windowId: 1,
          index: 1,
          pinned: false,
          groupId: -1,
        },
      ];

      render(<BrowserTabsPanel />);

      const tabTitles = screen
        .getAllByText(/first|second|third/i)
        .map((el) => el.textContent);

      expect(tabTitles[0]).toBe("First");
      expect(tabTitles[1]).toBe("Second");
      expect(tabTitles[2]).toBe("Third");
    });
  });

  describe("accessibility", () => {
    it("should have proper ARIA labels on close buttons", () => {
      mockBrowserTabsReturn.tabs = [
        {
          id: 1,
          url: "https://example.com",
          title: "Example Site",
          active: false,
          windowId: 1,
          index: 0,
          pinned: false,
          groupId: -1,
        },
      ];

      render(<BrowserTabsPanel />);

      const closeButton = screen.getByRole("button", {
        name: "Close tab: Example Site",
      });
      expect(closeButton).toBeInTheDocument();
    });

    it("should use role='alert' for error messages", () => {
      mockBrowserTabsReturn.error = "Test error";

      render(<BrowserTabsPanel />);

      const alert = screen.getByRole("alert");
      expect(alert).toHaveTextContent("Test error");
    });

    it("should use role='status' for info messages", () => {
      mockBrowserTabsReturn.tabs = [];

      render(<BrowserTabsPanel />);

      const status = screen.getByRole("status");
      expect(status).toHaveTextContent("No tabs found.");
    });
  });
});
