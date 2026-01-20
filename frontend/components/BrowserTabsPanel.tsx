import { useMemo, useCallback } from "react";
import { Button } from "./ui/button";
import { useBrowserTabs, type BrowserTab, type BrowserTabGroup } from "@/hooks/use-browser-tabs";
import { useTabsSync } from "@/hooks/use-tabs-sync";
import { isChromeExtension } from "@/lib/utils";
import { Loader2, RefreshCw, X } from "lucide-react";
import clsx from "clsx";

/**
 * Grouped tabs entry for rendering
 */
interface GroupedTabsEntry {
  groupId: number;
  group?: BrowserTabGroup;
  tabs: BrowserTab[];
}

/**
 * Formats a date string to localized time string
 */
const formatLastSyncTime = (isoString: string | null): string => {
  if (!isoString) return "Not synced yet";
  return `Last sync: ${new Date(isoString).toLocaleTimeString()}`;
};

/**
 * Organizes tabs by their group IDs
 */
const organizeTabs = (
  tabs: BrowserTab[],
  groups: BrowserTabGroup[]
): GroupedTabsEntry[] => {
  const groupMap = new Map(groups.map((group) => [group.id, group]));
  const buckets = new Map<number, BrowserTab[]>();

  // Distribute tabs into buckets by group ID
  tabs.forEach((tab) => {
    const key = tab.groupId ?? -1;
    if (!buckets.has(key)) {
      buckets.set(key, []);
    }
    buckets.get(key)!.push(tab);
  });

  // Sort groups by window ID and group ID
  const sortedGroups = groups
    .slice()
    .sort((a, b) => (a.windowId ?? 0) - (b.windowId ?? 0) || a.id - b.id);

  const orderedEntries: GroupedTabsEntry[] = [];

  // Add grouped tabs
  sortedGroups.forEach((group) => {
    const groupTabs = buckets.get(group.id);
    if (groupTabs && groupTabs.length > 0) {
      orderedEntries.push({ groupId: group.id, group, tabs: groupTabs });
    }
  });

  // Add ungrouped tabs
  const ungroupedTabs = buckets.get(-1);
  if (ungroupedTabs && ungroupedTabs.length > 0) {
    orderedEntries.push({
      groupId: -1,
      group: groupMap.get(-1),
      tabs: ungroupedTabs,
    });
  }

  // Fallback: if we have tabs but no entries, add them as ungrouped
  if (orderedEntries.length === 0 && tabs.length > 0) {
    orderedEntries.push({ groupId: -1, tabs });
  }

  return orderedEntries;
};

/**
 * Sorts tabs by their index position in the browser
 */
const sortTabsByIndex = (tabs: BrowserTab[]): BrowserTab[] =>
  tabs.slice().sort((a, b) => a.index - b.index);

/**
 * Tab group header component
 */
const TabGroupHeader = ({
  entry,
}: {
  entry: GroupedTabsEntry;
}) => {
  const groupName = entry.group?.title || (entry.groupId === -1 ? "Ungrouped" : `Group ${entry.groupId}`);

  return (
    <div className="flex items-center justify-between border-b border-border px-3 py-2">
      <div className="flex items-center gap-2">
        <span
          className={clsx("h-2 w-2 rounded-full", entry.group?.color ? "" : "bg-muted")}
          style={entry.group?.color ? { backgroundColor: entry.group.color } : undefined}
          aria-hidden="true"
        />
        <span className="text-xs font-semibold text-foreground">{groupName}</span>
        {entry.group?.collapsed && (
          <span className="text-[10px] text-muted-foreground">collapsed</span>
        )}
      </div>
      <span className="text-[10px] text-muted-foreground">
        {entry.tabs.length} {entry.tabs.length === 1 ? "tab" : "tabs"}
      </span>
    </div>
  );
};

/**
 * Individual tab item component
 */
const TabItem = ({
  tab,
  onClose,
}: {
  tab: BrowserTab;
  onClose: (tabId: number) => void;
}) => (
  <div className="flex items-center gap-2 px-3 py-2">
    {tab.favIconUrl ? (
      <img src={tab.favIconUrl} alt="" className="h-4 w-4 rounded-sm flex-shrink-0" />
    ) : (
      <div className="h-4 w-4 rounded-sm bg-muted flex-shrink-0" />
    )}
    <div className="min-w-0 flex-1">
      <p className={clsx("truncate text-xs", tab.active && "font-semibold")}>
        {tab.title || tab.url}
      </p>
      <p className="truncate text-[10px] text-muted-foreground">{tab.url}</p>
    </div>
    <Button
      variant="ghost"
      size="icon"
      onClick={() => onClose(tab.id)}
      aria-label={`Close tab: ${tab.title || tab.url}`}
      className="flex-shrink-0"
    >
      <X className="h-4 w-4" />
    </Button>
  </div>
);

/**
 * Error/info message component
 */
const InfoMessage = ({ message, variant = "error" }: { message: string; variant?: "error" | "info" }) => (
  <div
    className={clsx(
      "rounded-md border px-3 py-2 text-xs",
      variant === "error"
        ? "border-border bg-muted/30 text-muted-foreground"
        : "border-border bg-muted/30 text-muted-foreground"
    )}
    role={variant === "error" ? "alert" : "status"}
  >
    {message}
  </div>
);

/**
 * Browser tabs panel component
 *
 * Displays all open browser tabs organized by groups with the ability to:
 * - Refresh the tab list
 * - Sync tabs to the backend
 * - Close individual tabs
 * - View tabs organized by tab groups
 *
 * Only available in Chrome extension context.
 *
 * @example
 * ```tsx
 * <BrowserTabsPanel />
 * ```
 */
export const BrowserTabsPanel = () => {
  const { tabs, groups, groupsSupported, isLoading, error, refreshTabs, closeTab } = useBrowserTabs();
  const { syncTabs, isSyncing, lastError: syncError, lastSyncedAt } = useTabsSync();

  // Organize tabs into groups for rendering
  const groupedTabs = useMemo(() => organizeTabs(tabs, groups), [tabs, groups]);

  const handleSync = useCallback(async () => {
    await syncTabs();
  }, [syncTabs]);

  const handleCloseTab = useCallback(
    (tabId: number) => {
      closeTab(tabId);
    },
    [closeTab]
  );

  // Show message if not in extension context
  if (!isChromeExtension()) {
    return (
      <InfoMessage
        message="Browser tabs are available only in the extension."
        variant="info"
      />
    );
  }

  const displayError = error || syncError;
  const hasNoTabs = groupedTabs.length === 0 && !isLoading;

  return (
    <div className="space-y-3 pb-4">
      {/* Header with title and action buttons */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-sm font-semibold">Browser Tabs</h2>
          <p className="text-xs text-muted-foreground">
            {formatLastSyncTime(lastSyncedAt)}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            onClick={refreshTabs}
            disabled={isLoading}
            aria-label="Refresh tabs"
          >
            {isLoading ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <RefreshCw className="h-4 w-4" />
            )}
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={handleSync}
            disabled={isSyncing}
          >
            {isSyncing ? "Syncing..." : "Sync"}
          </Button>
        </div>
      </div>

      {/* Error messages */}
      {displayError && <InfoMessage message={displayError} variant="error" />}

      {/* Info messages about tab groups support */}
      {!groupsSupported && (
        <InfoMessage
          message="Tab groups are unavailable in this browser."
          variant="info"
        />
      )}
      {groupsSupported && groups.length === 0 && tabs.length > 0 && (
        <InfoMessage message="No tab groups found." variant="info" />
      )}

      {/* Tabs list */}
      <div className="space-y-3">
        {hasNoTabs && <InfoMessage message="No tabs found." variant="info" />}

        {groupedTabs.map((entry) => (
          <div
            key={entry.groupId}
            className="rounded-lg border border-border bg-background"
          >
            <TabGroupHeader entry={entry} />
            <div className="divide-y divide-border">
              {sortTabsByIndex(entry.tabs).map((tab) => (
                <TabItem key={tab.id} tab={tab} onClose={handleCloseTab} />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
