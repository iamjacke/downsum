import { useEffect, useState } from "react";
import { useYouTube } from "@/hooks/use-youtube";
import { useWatchLaterExtension, WatchLaterVideo } from "@/hooks/use-watch-later-extension";
import { isChromeExtension } from "@/lib/utils";
import { Card, CardContent, CardHeader, CardTitle } from "./ui/card";
import { Badge } from "./ui/badge";
import { Button } from "./ui/button";
import { Skeleton } from "./ui/skeleton";
import { ScrollArea } from "./ui/scroll-area";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "./ui/collapsible";
import {
  Youtube,
  PlayCircle,
  Clock,
  Heart,
  List,
  ChevronDown,
  ChevronRight,
  ExternalLink,
  RefreshCw,
  AlertCircle,
  Puzzle,
} from "lucide-react";
import type { YouTubePlaylistItem } from "@/types";

interface VideoItemProps {
  item: YouTubePlaylistItem;
  onFetchSubtitles?: (videoId: string) => void;
}

function VideoItem({ item, onFetchSubtitles }: VideoItemProps) {
  const youtubeUrl = `https://www.youtube.com/watch?v=${item.video_id}`;

  return (
    <div className="flex gap-3 p-2 rounded-lg hover:bg-muted/50 transition-colors">
      <div className="relative flex-shrink-0">
        {item.thumbnail_url ? (
          <img
            src={item.thumbnail_url}
            alt={item.title}
            className="w-24 h-14 object-cover rounded"
          />
        ) : (
          <div className="w-24 h-14 bg-muted rounded flex items-center justify-center">
            <PlayCircle className="h-6 w-6 text-muted-foreground" />
          </div>
        )}
      </div>
      <div className="flex-1 min-w-0">
        <h4 className="text-sm font-medium truncate" title={item.title}>
          {item.title}
        </h4>
        <p className="text-xs text-muted-foreground truncate">
          {item.channel_title}
        </p>
        <div className="flex gap-2 mt-1">
          <a
            href={youtubeUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="text-xs text-primary hover:underline inline-flex items-center gap-1"
          >
            <ExternalLink className="h-3 w-3" />
            Watch
          </a>
          {onFetchSubtitles && (
            <button
              onClick={() => onFetchSubtitles(item.video_id)}
              className="text-xs text-primary hover:underline"
            >
              Get Subtitles
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

// Extension video item (slightly different data format)
interface ExtensionVideoItemProps {
  item: WatchLaterVideo;
  onFetchSubtitles?: (videoId: string) => void;
}

function ExtensionVideoItem({ item, onFetchSubtitles }: ExtensionVideoItemProps) {
  const youtubeUrl = `https://www.youtube.com/watch?v=${item.videoId}`;

  return (
    <div className="flex gap-3 p-2 rounded-lg hover:bg-muted/50 transition-colors">
      <div className="relative flex-shrink-0">
        {item.thumbnail ? (
          <img
            src={item.thumbnail}
            alt={item.title}
            className="w-24 h-14 object-cover rounded"
          />
        ) : (
          <div className="w-24 h-14 bg-muted rounded flex items-center justify-center">
            <PlayCircle className="h-6 w-6 text-muted-foreground" />
          </div>
        )}
        {item.duration && (
          <span className="absolute bottom-1 right-1 bg-black/80 text-white text-[10px] px-1 rounded">
            {item.duration}
          </span>
        )}
      </div>
      <div className="flex-1 min-w-0">
        <h4 className="text-sm font-medium truncate" title={item.title}>
          {item.title}
        </h4>
        <p className="text-xs text-muted-foreground truncate">
          {item.channel}
        </p>
        <div className="flex gap-2 mt-1">
          <a
            href={youtubeUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="text-xs text-primary hover:underline inline-flex items-center gap-1"
          >
            <ExternalLink className="h-3 w-3" />
            Watch
          </a>
          {onFetchSubtitles && (
            <button
              onClick={() => onFetchSubtitles(item.videoId)}
              className="text-xs text-primary hover:underline"
            >
              Get Subtitles
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

interface YouTubeSectionProps {
  onFetchSubtitles?: (videoId: string) => void;
}

export function YouTubeSection({ onFetchSubtitles }: YouTubeSectionProps) {
  const isExtension = isChromeExtension();

  // API-based YouTube hook (for web and playlists)
  const {
    status,
    playlists,
    watchLater: apiWatchLater,
    isLoading: apiLoading,
    error: apiError,
    fetchStatus,
    fetchPlaylists,
    fetchWatchLater,
  } = useYouTube();

  // Extension-based Watch Later hook (for Chrome extension)
  const {
    data: extensionWatchLater,
    isLoading: extensionLoading,
    error: extensionError,
    fetchFromCache: fetchExtensionCache,
    fetchFresh: fetchExtensionFresh,
    openWatchLaterPage,
  } = useWatchLaterExtension();

  const [isPlaylistsOpen, setIsPlaylistsOpen] = useState(false);
  const [isWatchLaterOpen, setIsWatchLaterOpen] = useState(true);
  const [initialized, setInitialized] = useState(false);

  // Determine which Watch Later data to use
  const useExtensionForWatchLater = isExtension && (extensionWatchLater || extensionLoading);
  const watchLaterLoading = useExtensionForWatchLater ? extensionLoading : apiLoading;
  const watchLaterError = useExtensionForWatchLater ? extensionError : apiError;

  useEffect(() => {
    if (!initialized) {
      fetchStatus().then((statusResult) => {
        // For extension, Watch Later is fetched by extension hook automatically
        // For web, try API (though it won't work due to YouTube deprecation)
        if (statusResult?.connected && !isExtension) {
          fetchWatchLater(20);
        }
      });
      setInitialized(true);
    }
  }, [initialized, fetchStatus, fetchWatchLater, isExtension]);

  const handleRefresh = async () => {
    await fetchStatus();
    if (isExtension && isWatchLaterOpen) {
      await fetchExtensionFresh();
    } else if (status?.connected) {
      if (isWatchLaterOpen) await fetchWatchLater(20);
    }
    if (status?.connected && isPlaylistsOpen) {
      await fetchPlaylists();
    }
  };

  const handleLoadPlaylists = async () => {
    if (!playlists) {
      await fetchPlaylists();
    }
    setIsPlaylistsOpen(!isPlaylistsOpen);
  };

  // Not connected state
  if (status && !status.connected) {
    return (
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-sm font-semibold flex items-center gap-2">
            <Youtube className="h-4 w-4 text-red-500" />
            YouTube
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex items-center gap-2 text-sm text-muted-foreground">
            <AlertCircle className="h-4 w-4" />
            <span>{status.message || "YouTube not connected"}</span>
          </div>
          <p className="text-xs text-muted-foreground mt-2">
            Re-login to grant YouTube access and see your playlists.
          </p>
        </CardContent>
      </Card>
    );
  }

  // Loading initial status
  if (!status) {
    return (
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-sm font-semibold flex items-center gap-2">
            <Youtube className="h-4 w-4 text-red-500" />
            YouTube
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-3/4" />
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader className="pb-3">
        <div className="flex items-center justify-between">
          <CardTitle className="text-sm font-semibold flex items-center gap-2">
            <Youtube className="h-4 w-4 text-red-500" />
            YouTube
            <Badge variant="outline" className="ml-1 text-xs">
              Connected
            </Badge>
          </CardTitle>
          <Button
            variant="ghost"
            size="sm"
            onClick={handleRefresh}
            disabled={apiLoading || extensionLoading}
          >
            <RefreshCw className={`h-4 w-4 ${(apiLoading || extensionLoading) ? "animate-spin" : ""}`} />
          </Button>
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        {apiError && !useExtensionForWatchLater && (
          <div className="text-sm text-destructive flex items-center gap-2">
            <AlertCircle className="h-4 w-4" />
            {apiError}
          </div>
        )}

        {/* Watch Later Section */}
        <Collapsible open={isWatchLaterOpen} onOpenChange={setIsWatchLaterOpen}>
          <CollapsibleTrigger asChild>
            <Button variant="ghost" className="w-full justify-between p-2 h-auto">
              <div className="flex items-center gap-2">
                <Clock className="h-4 w-4" />
                <span className="text-sm font-medium">Watch Later</span>
                {isExtension && (
                  <Puzzle className="h-3 w-3 text-muted-foreground" title="Via Extension" />
                )}
                {useExtensionForWatchLater && extensionWatchLater && (
                  <Badge variant="secondary" className="text-xs">
                    {extensionWatchLater.totalCount}
                  </Badge>
                )}
                {!useExtensionForWatchLater && apiWatchLater && (
                  <Badge variant="secondary" className="text-xs">
                    {apiWatchLater.total_results}
                  </Badge>
                )}
              </div>
              {isWatchLaterOpen ? (
                <ChevronDown className="h-4 w-4" />
              ) : (
                <ChevronRight className="h-4 w-4" />
              )}
            </Button>
          </CollapsibleTrigger>
          <CollapsibleContent>
            {watchLaterLoading ? (
              <div className="space-y-2 p-2">
                <Skeleton className="h-14 w-full" />
                <Skeleton className="h-14 w-full" />
                <Skeleton className="h-14 w-full" />
              </div>
            ) : useExtensionForWatchLater ? (
              // Extension-based Watch Later
              extensionWatchLater && extensionWatchLater.videos.length > 0 ? (
                <ScrollArea className="h-[200px]">
                  <div className="space-y-1">
                    {extensionWatchLater.videos.map((item) => (
                      <ExtensionVideoItem
                        key={item.videoId}
                        item={item}
                        onFetchSubtitles={onFetchSubtitles}
                      />
                    ))}
                  </div>
                </ScrollArea>
              ) : extensionError ? (
                <div className="p-2 space-y-2">
                  <p className="text-sm text-muted-foreground">
                    {extensionError}
                  </p>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={openWatchLaterPage}
                    className="text-xs"
                  >
                    <ExternalLink className="h-3 w-3 mr-1" />
                    Open Watch Later
                  </Button>
                  <p className="text-xs text-muted-foreground">
                    Open YouTube Watch Later page, then return here and refresh.
                  </p>
                </div>
              ) : (
                <p className="text-sm text-muted-foreground p-2">
                  No videos in Watch Later
                </p>
              )
            ) : (
              // API-based Watch Later (deprecated, but keeping for fallback)
              apiWatchLater && apiWatchLater.items.length > 0 ? (
                <ScrollArea className="h-[200px]">
                  <div className="space-y-1">
                    {apiWatchLater.items.map((item) => (
                      <VideoItem
                        key={item.id}
                        item={item}
                        onFetchSubtitles={onFetchSubtitles}
                      />
                    ))}
                  </div>
                </ScrollArea>
              ) : (
                <div className="p-2 space-y-2">
                  <p className="text-sm text-muted-foreground">
                    Watch Later API is deprecated by YouTube.
                  </p>
                  {!isExtension && (
                    <p className="text-xs text-muted-foreground">
                      Use the Chrome extension for Watch Later access.
                    </p>
                  )}
                </div>
              )
            )}
          </CollapsibleContent>
        </Collapsible>

        {/* Playlists Section */}
        <Collapsible open={isPlaylistsOpen} onOpenChange={handleLoadPlaylists}>
          <CollapsibleTrigger asChild>
            <Button variant="ghost" className="w-full justify-between p-2 h-auto">
              <div className="flex items-center gap-2">
                <List className="h-4 w-4" />
                <span className="text-sm font-medium">My Playlists</span>
                {playlists && (
                  <Badge variant="secondary" className="text-xs">
                    {playlists.total_results}
                  </Badge>
                )}
              </div>
              {isPlaylistsOpen ? (
                <ChevronDown className="h-4 w-4" />
              ) : (
                <ChevronRight className="h-4 w-4" />
              )}
            </Button>
          </CollapsibleTrigger>
          <CollapsibleContent>
            {apiLoading && !playlists ? (
              <div className="space-y-2 p-2">
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-12 w-full" />
              </div>
            ) : playlists && playlists.items.length > 0 ? (
              <ScrollArea className="h-[200px]">
                <div className="space-y-1">
                  {playlists.items.map((playlist) => (
                    <div
                      key={playlist.id}
                      className="flex gap-3 p-2 rounded-lg hover:bg-muted/50 transition-colors"
                    >
                      {playlist.thumbnail_url ? (
                        <img
                          src={playlist.thumbnail_url}
                          alt={playlist.title}
                          className="w-16 h-10 object-cover rounded"
                        />
                      ) : (
                        <div className="w-16 h-10 bg-muted rounded flex items-center justify-center">
                          <List className="h-4 w-4 text-muted-foreground" />
                        </div>
                      )}
                      <div className="flex-1 min-w-0">
                        <h4 className="text-sm font-medium truncate">
                          {playlist.title}
                        </h4>
                        <p className="text-xs text-muted-foreground">
                          {playlist.video_count} videos • {playlist.privacy_status}
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
              </ScrollArea>
            ) : (
              <p className="text-sm text-muted-foreground p-2">
                No playlists found
              </p>
            )}
          </CollapsibleContent>
        </Collapsible>
      </CardContent>
    </Card>
  );
}
