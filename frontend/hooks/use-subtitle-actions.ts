import { useCallback } from "react";
import { fetchWithTimeout } from "@/lib/utils";
import { ContentFormat, SubtitleData } from "@/types";

export const useSubtitleActions = (apiHost: string) => {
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
      const res = await fetch(`${apiHost}/api/v1/view/${videoId}/${format}`);
      return res.text();
    },
    [apiHost]
  );

  const fetchSummaryContent = useCallback(
    async (videoId: string) => {
      const res = await fetch(`${apiHost}/api/v1/view/${videoId}/summary`);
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
