// Content script for YouTube - parses Watch Later and other playlists
// Runs on youtube.com pages

(function() {
  'use strict';

  // Check if we're on a playlist page
  function isPlaylistPage() {
    return window.location.pathname === '/playlist';
  }

  // Check if it's Watch Later playlist
  function isWatchLaterPage() {
    const params = new URLSearchParams(window.location.search);
    return params.get('list') === 'WL';
  }

  // Check if it's Liked Videos playlist
  function isLikedVideosPage() {
    const params = new URLSearchParams(window.location.search);
    return params.get('list') === 'LL';
  }

  // Parse playlist data from ytInitialData (YouTube's initial page data)
  function parsePlaylistFromInitialData() {
    try {
      // YouTube stores initial data in window.ytInitialData
      const ytData = window.ytInitialData;
      if (!ytData) {
        console.log('[DownSum] ytInitialData not found');
        return null;
      }

      // Navigate to playlist contents
      const contents = ytData?.contents?.twoColumnBrowseResultsRenderer?.tabs?.[0]
        ?.tabRenderer?.content?.sectionListRenderer?.contents?.[0]
        ?.itemSectionRenderer?.contents?.[0]?.playlistVideoListRenderer?.contents;

      if (!contents || !Array.isArray(contents)) {
        console.log('[DownSum] Playlist contents not found in ytInitialData');
        return null;
      }

      // Parse video items
      const videos = contents
        .filter(item => item.playlistVideoRenderer)
        .map(item => {
          const renderer = item.playlistVideoRenderer;
          return {
            videoId: renderer.videoId,
            title: renderer.title?.runs?.[0]?.text || '',
            channel: renderer.shortBylineText?.runs?.[0]?.text || '',
            channelUrl: renderer.shortBylineText?.runs?.[0]?.navigationEndpoint?.browseEndpoint?.canonicalBaseUrl || '',
            thumbnail: renderer.thumbnail?.thumbnails?.slice(-1)[0]?.url || '',
            duration: renderer.lengthText?.simpleText || '',
            index: renderer.index?.simpleText || ''
          };
        });

      // Get playlist info
      const header = ytData?.header?.playlistHeaderRenderer;
      const playlistInfo = {
        title: header?.title?.simpleText || 'Playlist',
        videoCount: header?.numVideosText?.runs?.[0]?.text || videos.length.toString(),
        privacy: header?.privacy || 'private'
      };

      return {
        playlist: playlistInfo,
        videos: videos,
        totalCount: videos.length
      };
    } catch (error) {
      console.error('[DownSum] Error parsing ytInitialData:', error);
      return null;
    }
  }

  // Parse playlist from DOM (fallback if ytInitialData doesn't work)
  function parsePlaylistFromDOM() {
    try {
      const videoElements = document.querySelectorAll('ytd-playlist-video-renderer');

      if (!videoElements.length) {
        console.log('[DownSum] No video elements found in DOM');
        return null;
      }

      const videos = Array.from(videoElements).map((el, index) => {
        const titleEl = el.querySelector('#video-title');
        const channelEl = el.querySelector('#channel-name a, #channel-name yt-formatted-string');
        const thumbnailEl = el.querySelector('img');
        const durationEl = el.querySelector('ytd-thumbnail-overlay-time-status-renderer span');

        // Extract video ID from href
        const href = titleEl?.getAttribute('href') || '';
        const videoIdMatch = href.match(/[?&]v=([^&]+)/);

        return {
          videoId: videoIdMatch ? videoIdMatch[1] : '',
          title: titleEl?.textContent?.trim() || '',
          channel: channelEl?.textContent?.trim() || '',
          thumbnail: thumbnailEl?.src || '',
          duration: durationEl?.textContent?.trim() || '',
          index: (index + 1).toString()
        };
      }).filter(v => v.videoId);

      // Get playlist title
      const titleEl = document.querySelector('yt-formatted-string.ytd-playlist-header-renderer');
      const countEl = document.querySelector('yt-formatted-string.byline-item');

      return {
        playlist: {
          title: titleEl?.textContent?.trim() || 'Playlist',
          videoCount: countEl?.textContent?.trim() || videos.length.toString(),
          privacy: 'unknown'
        },
        videos: videos,
        totalCount: videos.length
      };
    } catch (error) {
      console.error('[DownSum] Error parsing DOM:', error);
      return null;
    }
  }

  // Get current video info if on watch page
  function getCurrentVideoInfo() {
    if (window.location.pathname !== '/watch') {
      return null;
    }

    try {
      const ytData = window.ytInitialPlayerResponse || window.ytInitialData;
      const videoDetails = ytData?.videoDetails;

      if (videoDetails) {
        return {
          videoId: videoDetails.videoId,
          title: videoDetails.title,
          channel: videoDetails.author,
          thumbnail: videoDetails.thumbnail?.thumbnails?.slice(-1)[0]?.url || '',
          duration: videoDetails.lengthSeconds
        };
      }

      // Fallback to DOM
      const titleEl = document.querySelector('h1.ytd-video-primary-info-renderer yt-formatted-string');
      const channelEl = document.querySelector('#channel-name yt-formatted-string a');

      return {
        videoId: new URLSearchParams(window.location.search).get('v') || '',
        title: titleEl?.textContent?.trim() || '',
        channel: channelEl?.textContent?.trim() || '',
        thumbnail: '',
        duration: ''
      };
    } catch (error) {
      console.error('[DownSum] Error getting current video:', error);
      return null;
    }
  }

  // Main function to get playlist data
  function getPlaylistData() {
    // Try ytInitialData first (more reliable)
    let data = parsePlaylistFromInitialData();

    // Fallback to DOM parsing
    if (!data || data.videos.length === 0) {
      console.log('[DownSum] Falling back to DOM parsing');
      data = parsePlaylistFromDOM();
    }

    return data;
  }

  // Listen for messages from popup/background
  chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
    console.log('[DownSum] Content script received message:', message.type);

    switch (message.type) {
      case 'GET_WATCH_LATER':
        if (isWatchLaterPage()) {
          const data = getPlaylistData();
          sendResponse({ success: true, data: data, source: 'watch_later_page' });
        } else {
          sendResponse({ success: false, error: 'Not on Watch Later page' });
        }
        break;

      case 'GET_LIKED_VIDEOS':
        if (isLikedVideosPage()) {
          const data = getPlaylistData();
          sendResponse({ success: true, data: data, source: 'liked_videos_page' });
        } else {
          sendResponse({ success: false, error: 'Not on Liked Videos page' });
        }
        break;

      case 'GET_PLAYLIST':
        if (isPlaylistPage()) {
          const data = getPlaylistData();
          const params = new URLSearchParams(window.location.search);
          sendResponse({
            success: true,
            data: data,
            playlistId: params.get('list'),
            source: 'playlist_page'
          });
        } else {
          sendResponse({ success: false, error: 'Not on a playlist page' });
        }
        break;

      case 'GET_CURRENT_VIDEO':
        const videoInfo = getCurrentVideoInfo();
        if (videoInfo) {
          sendResponse({ success: true, data: videoInfo, source: 'watch_page' });
        } else {
          sendResponse({ success: false, error: 'Not on a video page or could not parse video info' });
        }
        break;

      case 'GET_PAGE_INFO':
        sendResponse({
          success: true,
          data: {
            url: window.location.href,
            isPlaylist: isPlaylistPage(),
            isWatchLater: isWatchLaterPage(),
            isLikedVideos: isLikedVideosPage(),
            isWatch: window.location.pathname === '/watch'
          }
        });
        break;

      case 'PING':
        sendResponse({ success: true, message: 'Content script is active' });
        break;

      default:
        sendResponse({ success: false, error: 'Unknown message type' });
    }

    return true; // Keep channel open for async response
  });

  // Notify that content script is ready
  console.log('[DownSum] Content script loaded on:', window.location.href);

  // Auto-send data if on Watch Later page (for eager loading)
  if (isWatchLaterPage()) {
    // Wait for page to fully load
    setTimeout(() => {
      const data = getPlaylistData();
      if (data) {
        chrome.runtime.sendMessage({
          type: 'WATCH_LATER_DATA',
          data: data
        }).catch(() => {
          // Background might not be listening yet, that's ok
        });
      }
    }, 1500);
  }
})();
