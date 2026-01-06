import { useCallback, useRef } from "react";
import { fetchWithTimeout } from "@/lib/utils";
import { ContentFormat, SubtitleData } from "@/types";

export const useSubtitleActions = (apiHost: string) => {
  const contentControllerRef = useRef<AbortController | null>(null);
  const fetchSubtitle = useCallback(
    async (url: string, timeoutMs: number) => {
      const res = await fetchWithTimeout(
        `${apiHost}/api/v1/fetch/${encodeURIComponent(url)}`,
        {},
        timeoutMs
      );
      if (!res.ok) {
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as SubtitleData;
    },
    [apiHost]
  );

  const deleteSubtitle = useCallback(
    async (videoId: string) => {
      await fetch(`${apiHost}/api/v1/delete/${videoId}`, {
        method: "DELETE",
      });
    },
    [apiHost]
  );

  const fetchSubtitleContent = useCallback(
    async (videoId: string, format: ContentFormat) => {
      if (contentControllerRef.current) {
        contentControllerRef.current.abort();
      }
      const controller = new AbortController();
      contentControllerRef.current = controller;
      const res = await fetch(`${apiHost}/api/v1/view/${videoId}/${format}`, {
        signal: controller.signal,
      });
      return res.text();
    },
    [apiHost]
  );

  const fetchSummaryContent = useCallback(
    async (videoId: string) => {
      if (contentControllerRef.current) {
        contentControllerRef.current.abort();
      }
      const controller = new AbortController();
      contentControllerRef.current = controller;
      const res = await fetch(`${apiHost}/api/v1/view/${videoId}/summary`, {
        signal: controller.signal,
      });
      return res.text();
    },
    [apiHost]
  );

  return {
    fetchSubtitle,
    deleteSubtitle,
    fetchSubtitleContent,
    fetchSummaryContent,
  };
};
