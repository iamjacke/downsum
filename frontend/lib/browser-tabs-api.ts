import { getApiClient, AuthError } from "./api-client";

export interface BrowserTabSnapshot {
  id: number;
  url: string;
  title: string;
  active: boolean;
  windowId: number;
  index: number;
  pinned: boolean;
  lastAccessed?: string;
  favIconUrl?: string;
  audible?: boolean;
  muted?: boolean;
  incognito?: boolean;
}

export interface LatestTabsSnapshotResponse {
  capturedAt: string;
  source: string;
  tabs: BrowserTabSnapshot[];
}

export class BrowserTabsApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "BrowserTabsApiError";
    this.status = status;
  }
}

interface ApiSnapshotResponse {
  captured_at: string;
  source: string;
  tabs: Array<{
    id: number;
    url: string;
    title: string;
    active: boolean;
    window_id: number;
    index: number;
    pinned: boolean;
    last_accessed?: string;
    fav_icon_url?: string;
    audible?: boolean;
    muted?: boolean;
    incognito?: boolean;
  }>;
}

/**
 * Fetch the latest browser tabs snapshot from the server.
 * Requires authentication via access_token cookie.
 *
 * @returns Promise with snapshot data { capturedAt, source, tabs }
 * @throws BrowserTabsApiError with status 401 if not authenticated
 * @throws BrowserTabsApiError with status 404 if no snapshot found
 * @throws BrowserTabsApiError with status 500 on server error
 */
export async function getLatestTabsSnapshot(): Promise<LatestTabsSnapshotResponse> {
  const apiClient = getApiClient();

  if (!apiClient) {
    throw new BrowserTabsApiError("API client not initialized", 500);
  }

  try {
    const response = await apiClient.get("/api/v1/browser-tabs/latest");

    if (response.status === 401) {
      throw new BrowserTabsApiError("Authentication required", 401);
    }

    if (response.status === 404) {
      throw new BrowserTabsApiError("Snapshot not found", 404);
    }

    if (response.status >= 500) {
      throw new BrowserTabsApiError("Server error", response.status);
    }

    if (!response.ok) {
      throw new BrowserTabsApiError(
        `Unexpected error: ${response.statusText}`,
        response.status
      );
    }

    const data: ApiSnapshotResponse = await response.json();

    // Transform snake_case to camelCase
    return {
      capturedAt: data.captured_at,
      source: data.source,
      tabs: data.tabs.map((tab) => ({
        id: tab.id,
        url: tab.url,
        title: tab.title,
        active: tab.active,
        windowId: tab.window_id,
        index: tab.index,
        pinned: tab.pinned,
        lastAccessed: tab.last_accessed,
        favIconUrl: tab.fav_icon_url,
        audible: tab.audible,
        muted: tab.muted,
        incognito: tab.incognito,
      })),
    };
  } catch (error) {
    // Re-throw our custom errors
    if (error instanceof BrowserTabsApiError) {
      throw error;
    }

    // Handle AuthError from api-client (401/403)
    if (error instanceof AuthError) {
      throw new BrowserTabsApiError("Authentication required", error.status);
    }

    // Handle network errors
    if (error instanceof Error) {
      throw new BrowserTabsApiError(error.message, 500);
    }

    throw new BrowserTabsApiError("Unknown error", 500);
  }
}
