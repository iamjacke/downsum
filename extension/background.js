// Background service worker for DownSum extension
// Coordinates between content scripts and popup

// Store Watch Later data in memory (and chrome.storage for persistence)
let watchLaterCache = null;
let likedVideosCache = null;

// Listen for messages from content scripts
chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  console.log('[DownSum Background] Received message:', message.type);

  switch (message.type) {
    case 'WATCH_LATER_DATA':
      // Content script auto-sent Watch Later data
      watchLaterCache = message.data;
      chrome.storage.local.set({ watchLater: message.data });
      console.log('[DownSum Background] Cached Watch Later data:', message.data?.totalCount, 'videos');
      sendResponse({ success: true });
      break;

    case 'LIKED_VIDEOS_DATA':
      // Content script auto-sent Liked Videos data
      likedVideosCache = message.data;
      chrome.storage.local.set({ likedVideos: message.data });
      sendResponse({ success: true });
      break;

    case 'GET_CACHED_WATCH_LATER':
      // Popup requests cached data
      if (watchLaterCache) {
        sendResponse({ success: true, data: watchLaterCache, source: 'memory_cache' });
      } else {
        // Try to get from storage
        chrome.storage.local.get(['watchLater'], (result) => {
          if (result.watchLater) {
            watchLaterCache = result.watchLater;
            sendResponse({ success: true, data: result.watchLater, source: 'storage_cache' });
          } else {
            sendResponse({ success: false, error: 'No cached data' });
          }
        });
        return true; // Keep channel open for async response
      }
      break;

    case 'GET_CACHED_LIKED_VIDEOS':
      if (likedVideosCache) {
        sendResponse({ success: true, data: likedVideosCache, source: 'memory_cache' });
      } else {
        chrome.storage.local.get(['likedVideos'], (result) => {
          if (result.likedVideos) {
            likedVideosCache = result.likedVideos;
            sendResponse({ success: true, data: result.likedVideos, source: 'storage_cache' });
          } else {
            sendResponse({ success: false, error: 'No cached data' });
          }
        });
        return true;
      }
      break;

    case 'FETCH_WATCH_LATER':
      // Popup requests to fetch Watch Later (needs to open/query the page)
      fetchWatchLaterData().then(result => {
        sendResponse(result);
      }).catch(error => {
        sendResponse({ success: false, error: error.message });
      });
      return true; // Async response
      break;

    case 'CLEAR_CACHE':
      watchLaterCache = null;
      likedVideosCache = null;
      chrome.storage.local.remove(['watchLater', 'likedVideos']);
      sendResponse({ success: true });
      break;

    default:
      sendResponse({ success: false, error: 'Unknown message type' });
  }

  return true;
});

// Fetch Watch Later by querying the YouTube tab or opening one
async function fetchWatchLaterData() {
  try {
    // First, try to find an existing YouTube tab with Watch Later
    const tabs = await chrome.tabs.query({ url: 'https://www.youtube.com/playlist?list=WL' });

    if (tabs.length > 0) {
      // Tab exists, query it
      const response = await chrome.tabs.sendMessage(tabs[0].id, { type: 'GET_WATCH_LATER' });
      if (response.success) {
        watchLaterCache = response.data;
        chrome.storage.local.set({ watchLater: response.data });
        return response;
      }
    }

    // Try to find any YouTube tab and navigate it, or check if we can inject into existing
    const youtubeTabs = await chrome.tabs.query({ url: 'https://www.youtube.com/*' });

    if (youtubeTabs.length > 0) {
      // Use existing YouTube tab
      const tab = youtubeTabs[0];

      // Navigate to Watch Later
      await chrome.tabs.update(tab.id, { url: 'https://www.youtube.com/playlist?list=WL' });

      // Wait for page to load
      await new Promise(resolve => setTimeout(resolve, 3000));

      // Query for data
      try {
        const response = await chrome.tabs.sendMessage(tab.id, { type: 'GET_WATCH_LATER' });
        if (response.success) {
          watchLaterCache = response.data;
          chrome.storage.local.set({ watchLater: response.data });
          return response;
        }
      } catch (e) {
        // Content script might not be ready
        console.log('[DownSum Background] Content script not ready, retrying...');
        await new Promise(resolve => setTimeout(resolve, 2000));
        const response = await chrome.tabs.sendMessage(tab.id, { type: 'GET_WATCH_LATER' });
        if (response.success) {
          watchLaterCache = response.data;
          chrome.storage.local.set({ watchLater: response.data });
          return response;
        }
      }
    }

    return {
      success: false,
      error: 'Could not fetch Watch Later. Please open youtube.com/playlist?list=WL and try again.'
    };
  } catch (error) {
    console.error('[DownSum Background] Error fetching Watch Later:', error);
    return { success: false, error: error.message };
  }
}

// Listen for tab updates to auto-capture Watch Later
chrome.tabs.onUpdated.addListener((tabId, changeInfo, tab) => {
  if (changeInfo.status === 'complete' && tab.url) {
    if (tab.url.includes('youtube.com/playlist?list=WL')) {
      // Auto-fetch Watch Later when user visits the page
      setTimeout(async () => {
        try {
          const response = await chrome.tabs.sendMessage(tabId, { type: 'GET_WATCH_LATER' });
          if (response.success) {
            watchLaterCache = response.data;
            chrome.storage.local.set({ watchLater: response.data });
            console.log('[DownSum Background] Auto-captured Watch Later:', response.data?.totalCount, 'videos');
          }
        } catch (e) {
          // Content script not ready yet
        }
      }, 2000);
    } else if (tab.url.includes('youtube.com/playlist?list=LL')) {
      // Auto-fetch Liked Videos
      setTimeout(async () => {
        try {
          const response = await chrome.tabs.sendMessage(tabId, { type: 'GET_LIKED_VIDEOS' });
          if (response.success) {
            likedVideosCache = response.data;
            chrome.storage.local.set({ likedVideos: response.data });
            console.log('[DownSum Background] Auto-captured Liked Videos:', response.data?.totalCount, 'videos');
          }
        } catch (e) {
          // Content script not ready yet
        }
      }, 2000);
    }
  }
});

console.log('[DownSum Background] Service worker started');
