import { useCallback, useRef } from "react";
import { fetchWithTimeout } from "@/lib/utils";
import { ContentFormat, SubtitleData, SummaryStatus } from "@/types";

type SummaryCreateRequest = {
  subtitleId: number;
  templateId?: number;
  language?: string;
  provider?: string;
  model?: string;
};

type SummaryCreateResponse = {
  summary_id: number;
  status: string;
  cached: boolean;
  message?: string;
};

type SummaryStatusResponse = {
  summary_id: number;
  status: string;
  token_count?: number;
  cost?: number;
  processing_time_ms?: number;
  error?: string;
  provider?: string;
  model?: string;
};

type SummaryContentResponse = {
  summary_id: number;
  content: string;
  metadata?: Record<string, unknown>;
};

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

  const fetchSubtitleRecord = useCallback(
    async (videoId: string) => {
      const urls = [
        `${apiHost}/api/v1/subtitles/${videoId}`,
        `${apiHost}/api/subtitles/${videoId}`,
        `${apiHost}/api/v1/view/${videoId}`,
      ];
      let lastError: Error | null = null;
      for (const url of urls) {
        try {
          const res = await fetch(url);
          if (!res.ok) {
            lastError = new Error(`HTTP error! status: ${res.status}`);
            continue;
          }
          const data = (await res.json()) as {
            id?: number;
            subtitleId?: number;
            subtitle_id?: number;
          };
          const subtitleId = data.subtitleId ?? data.subtitle_id ?? data.id;
          if (!subtitleId) {
            lastError = new Error("Subtitle ID is missing in response");
            continue;
          }
          return subtitleId;
        } catch (err) {
          lastError = err as Error;
        }
      }
      throw lastError || new Error("Failed to load subtitle record");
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

  const fetchLegacySummaryContent = useCallback(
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

  const createSummary = useCallback(
    async ({
      subtitleId,
      templateId = 1,
      language = "en",
      provider,
      model,
    }: SummaryCreateRequest) => {
      const body = {
        subtitle_id: subtitleId,
        template_id: templateId,
        language,
        provider,
        model,
      };
      const res = await fetch(`${apiHost}/api/v1/summaries/create`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(body),
      });
      if (!res.ok) {
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as SummaryCreateResponse;
    },
    [apiHost]
  );

  const fetchSummaryStatus = useCallback(
    async (summaryId: number, signal?: AbortSignal) => {
      const res = await fetch(`${apiHost}/api/v1/summaries/${summaryId}/status`, {
        signal,
      });
      if (!res.ok) {
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as SummaryStatusResponse;
      const status: SummaryStatus = {
        status: data.status,
        tokenCount: data.token_count,
        cost: data.cost,
        processingTimeMs: data.processing_time_ms,
        error: data.error,
        provider: data.provider,
        model: data.model,
      };
      return status;
    },
    [apiHost]
  );

  const fetchSummaryContent = useCallback(
    async (summaryId: number) => {
      if (contentControllerRef.current) {
        contentControllerRef.current.abort();
      }
      const controller = new AbortController();
      contentControllerRef.current = controller;
      const res = await fetch(`${apiHost}/api/v1/summaries/${summaryId}/content`, {
        signal: controller.signal,
      });
      if (res.status === 202) {
        const message = await res.text();
        const err = new Error(message);
        err.name = "SummaryNotReady";
        throw err;
      }
      if (!res.ok) {
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as SummaryContentResponse;
      return data.content;
    },
    [apiHost]
  );

  return {
    fetchSubtitle,
    fetchSubtitleRecord,
    deleteSubtitle,
    fetchSubtitleContent,
    fetchLegacySummaryContent,
    createSummary,
    fetchSummaryStatus,
    fetchSummaryContent,
  };
};
