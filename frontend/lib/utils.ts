import { FETCH_TIMEOUT_MS } from "@/constants";

export function cn(...inputs: (string | false | null | undefined)[]): string {
  return inputs.filter(Boolean).join(" ");
}

export function extractYouTubeVideoId(url: string): string | null {
  try {
    const parsed = new URL(url);
    if (parsed.hostname.includes("youtube.com") || parsed.hostname === "youtu.be") {
      if (parsed.hostname === "youtu.be") {
        // короткий формат
        return parsed.pathname.slice(1);
      }

      const videoId = parsed.searchParams.get("v");
      if (videoId && videoId.length === 11) return videoId;

      // поддержка /embed/VIDEO_ID и т.д.
      const match = parsed.pathname.match(/\/(embed|v|shorts|live)\/([a-zA-Z0-9_-]{11})/);
      if (match) return match[2];
    }
  } catch {
    return null;
  }
  return null;
}

export async function fetchWithTimeout(
  url,
  options = {},
  timeout = FETCH_TIMEOUT_MS
) {
  const controller = new AbortController();
  const id = setTimeout(() => controller.abort(), timeout);
  try {
    const response = await fetch(url, {
      ...options,
      signal: controller.signal,
    });
    clearTimeout(id);
    return response;
  } catch (error) {
    clearTimeout(id);
    throw error;
  }
}


export const isExtensionPopup = () => {
  return window.innerWidth <= 400 && window.innerHeight <= 700;
};

export const isChromeExtension = (): boolean => {
  return typeof window !== "undefined" &&
    typeof (window as any).chrome !== "undefined" &&
    typeof (window as any).chrome.runtime !== "undefined";
};

export const isLocalEnv =
  typeof window !== "undefined" &&
  (
    window.location.hostname === "localhost" ||
    window.location.hostname === "127.0.0.1" ||
    window.location.protocol === "chrome-extension:"

  );