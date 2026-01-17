import { useState, useCallback } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import type {
  YouTubeStatus,
  YouTubePlaylistsResponse,
  YouTubePlaylistItemsResponse,
} from "@/types";

export function useYouTube() {
  const apiClient = useApiClient();
  const [status, setStatus] = useState<YouTubeStatus | null>(null);
  const [playlists, setPlaylists] = useState<YouTubePlaylistsResponse | null>(null);
  const [watchLater, setWatchLater] = useState<YouTubePlaylistItemsResponse | null>(null);
  const [likedVideos, setLikedVideos] = useState<YouTubePlaylistItemsResponse | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchStatus = useCallback(async () => {
    try {
      const res = await apiClient.get("/api/v1/youtube/status");
      if (!res.ok) {
        if (res.status === 401) {
          setStatus({ connected: false, message: "Please login first" });
          return;
        }
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as YouTubeStatus;
      setStatus(data);
      return data;
    } catch (err) {
      console.error("Failed to fetch YouTube status:", err);
      setStatus({ connected: false, message: "Failed to check YouTube status" });
      return null;
    }
  }, [apiClient]);

  const fetchPlaylists = useCallback(async (pageToken?: string) => {
    setIsLoading(true);
    setError(null);
    try {
      const params = new URLSearchParams();
      if (pageToken) params.set("page_token", pageToken);
      params.set("max_results", "25");

      const res = await apiClient.get(`/api/v1/youtube/playlists?${params}`);
      if (!res.ok) {
        if (res.status === 403) {
          setError("YouTube not connected. Please re-login to grant access.");
          return null;
        }
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as YouTubePlaylistsResponse;
      setPlaylists(data);
      return data;
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to fetch playlists";
      setError(message);
      console.error("Failed to fetch playlists:", err);
      return null;
    } finally {
      setIsLoading(false);
    }
  }, [apiClient]);

  const fetchPlaylistItems = useCallback(async (playlistId: string, pageToken?: string, maxResults = 20) => {
    setIsLoading(true);
    setError(null);
    try {
      const params = new URLSearchParams();
      if (pageToken) params.set("page_token", pageToken);
      params.set("max_results", maxResults.toString());

      const res = await apiClient.get(`/api/v1/youtube/playlists/${playlistId}/items?${params}`);
      if (!res.ok) {
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as YouTubePlaylistItemsResponse;
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to fetch playlist items";
      setError(message);
      console.error("Failed to fetch playlist items:", err);
      return null;
    } finally {
      setIsLoading(false);
    }
  }, [apiClient]);

  const fetchWatchLater = useCallback(async (maxResults = 20) => {
    setIsLoading(true);
    setError(null);
    try {
      const params = new URLSearchParams();
      params.set("max_results", maxResults.toString());

      const res = await apiClient.get(`/api/v1/youtube/watch-later?${params}`);
      if (!res.ok) {
        if (res.status === 403) {
          setError("YouTube not connected. Please re-login to grant access.");
          return null;
        }
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as YouTubePlaylistItemsResponse;
      setWatchLater(data);
      return data;
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to fetch Watch Later";
      setError(message);
      console.error("Failed to fetch Watch Later:", err);
      return null;
    } finally {
      setIsLoading(false);
    }
  }, [apiClient]);

  const fetchLikedVideos = useCallback(async (pageToken?: string, maxResults = 20) => {
    setIsLoading(true);
    setError(null);
    try {
      const params = new URLSearchParams();
      if (pageToken) params.set("page_token", pageToken);
      params.set("max_results", maxResults.toString());

      const res = await apiClient.get(`/api/v1/youtube/liked?${params}`);
      if (!res.ok) {
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as YouTubePlaylistItemsResponse;
      setLikedVideos(data);
      return data;
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to fetch Liked Videos";
      setError(message);
      console.error("Failed to fetch Liked Videos:", err);
      return null;
    } finally {
      setIsLoading(false);
    }
  }, [apiClient]);

  return {
    status,
    playlists,
    watchLater,
    likedVideos,
    isLoading,
    error,
    fetchStatus,
    fetchPlaylists,
    fetchPlaylistItems,
    fetchWatchLater,
    fetchLikedVideos,
  };
}
