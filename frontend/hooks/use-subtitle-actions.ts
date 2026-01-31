import { useCallback, useRef } from "react";
import { useApiClient } from "@/contexts/AuthContext";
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

type SummaryItem = {
  id: number;
  status?: string;
  language?: string;
  prompt_template_id?: number;
  created_at?: string;
  updated_at?: string;
  error?: string;
  model?: string;
  provider?: string;
  revision_number?: number;
  subtitle_id?: number;
  token_count?: number;
  cost?: number;
  processing_time?: number;
};

type BulkFetchItemRequest = {
  url: string;
  template_id?: number;
  language?: string;
  skip_summary?: boolean;
};

type BulkFetchRequest = {
  items: BulkFetchItemRequest[];
  max_concurrency?: number;
  delay_ms?: number;
};

type BulkFetchResult = {
  url: string;
  video_id?: string;
  status?: string;
  error?: string;
  metadata?: Record<string, unknown>;
};

type BulkFetchResponse = {
  results: BulkFetchResult[];
};

export const useSubtitleActions = () => {
  const apiClient = useApiClient();
  const contentControllerRef = useRef<AbortController | null>(null);

  const fetchSubtitle = useCallback(
    async (url: string, _timeoutMs?: number) => {
      console.debug("[subtitle-actions] fetch subtitle", { url });
      const res = await apiClient.get(
        `/api/v1/fetch/${encodeURIComponent(url)}`
      );
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] fetch subtitle failed", {
          url,
          status: res.status,
          errorText,
        });
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as SubtitleData;
    },
    [apiClient]
  );

  const deleteSubtitle = useCallback(
    async (videoId: string) => {
      console.debug("[subtitle-actions] delete subtitle", { videoId });
      const res = await apiClient.delete(`/api/v1/delete/${videoId}`);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] delete subtitle failed", {
          videoId,
          status: res.status,
          errorText,
        });
      }
    },
    [apiClient]
  );

  const deleteSummary = useCallback(
    async (summaryId: number) => {
      console.debug("[subtitle-actions] delete summary", { summaryId });
      const res = await apiClient.delete(`/api/v1/summaries/${summaryId}`);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] delete summary failed", {
          summaryId,
          status: res.status,
          errorText,
        });
        throw new Error(errorText || `HTTP error! status: ${res.status}`);
      }
    },
    [apiClient]
  );

  const fetchSubtitleContent = useCallback(
    async (videoId: string, format: ContentFormat) => {
      if (contentControllerRef.current) {
        contentControllerRef.current.abort();
      }
      const controller = new AbortController();
      contentControllerRef.current = controller;
      console.debug("[subtitle-actions] fetch content", { videoId, format });
      const res = await apiClient.get(`/api/v1/view/${videoId}/${format}`, {
        signal: controller.signal,
      });
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] fetch content failed", {
          videoId,
          format,
          status: res.status,
          errorText,
        });
      }
      return res.text();
    },
    [apiClient]
  );

  const fetchLegacySummaryContent = useCallback(
    async (videoId: string) => {
      if (contentControllerRef.current) {
        contentControllerRef.current.abort();
      }
      const controller = new AbortController();
      contentControllerRef.current = controller;
      console.debug("[subtitle-actions] fetch legacy summary", { videoId });
      const res = await apiClient.get(`/api/v1/view/${videoId}/summary`, {
        signal: controller.signal,
      });
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] fetch legacy summary failed", {
          videoId,
          status: res.status,
          errorText,
        });
      }
      return res.text();
    },
    [apiClient]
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
      console.debug("[subtitle-actions] create summary", body);
      const res = await apiClient.post(`/api/v1/summaries/create`, body);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] create summary failed", {
          subtitleId,
          status: res.status,
          errorText,
        });
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as SummaryCreateResponse;
    },
    [apiClient]
  );

  const fetchSummaryStatus = useCallback(
    async (summaryId: number, signal?: AbortSignal) => {
      const res = await apiClient.get(`/api/v1/summaries/${summaryId}/status`, {
        signal,
      });
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] fetch summary status failed", {
          summaryId,
          status: res.status,
          errorText,
        });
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
    [apiClient]
  );

  const fetchSummaryContent = useCallback(
    async (summaryId: number) => {
      if (contentControllerRef.current) {
        contentControllerRef.current.abort();
      }
      const controller = new AbortController();
      contentControllerRef.current = controller;
      const res = await apiClient.get(`/api/v1/summaries/${summaryId}/content`, {
        signal: controller.signal,
      });
      if (res.status === 202) {
        const message = await res.text();
        const err = new Error(message);
        err.name = "SummaryNotReady";
        throw err;
      }
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] fetch summary content failed", {
          summaryId,
          status: res.status,
          errorText,
        });
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      const data = (await res.json()) as SummaryContentResponse;
      return data.content;
    },
    [apiClient]
  );

  const fetchSummariesForSubtitle = useCallback(
    async (subtitleId: number) => {
      const res = await apiClient.get(`/api/v1/summaries/subtitle/${subtitleId}`);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] fetch summaries failed", {
          subtitleId,
          status: res.status,
          errorText,
        });
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as SummaryItem[];
    },
    [apiClient]
  );

  const retrySummary = useCallback(
    async (summaryId: number) => {
      console.debug("[subtitle-actions] retry summary", { summaryId });
      const res = await apiClient.post(`/api/v1/summaries/${summaryId}/retry`);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] retry summary failed", {
          summaryId,
          status: res.status,
          errorText,
        });
        throw new Error(errorText || `HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as SummaryCreateResponse;
    },
    [apiClient]
  );

  const bulkFetchSubtitles = useCallback(
    async (request: BulkFetchRequest) => {
      console.debug("[subtitle-actions] bulk fetch", request);
      const res = await apiClient.post(`/api/v1/subtitles/bulk`, request);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        console.error("[subtitle-actions] bulk fetch failed", {
          status: res.status,
          errorText,
        });
        throw new Error(`HTTP error! status: ${res.status}`);
      }
      return (await res.json()) as BulkFetchResponse;
    },
    [apiClient]
  );

  return {
    fetchSubtitle,
    deleteSubtitle,
    fetchSubtitleContent,
    fetchLegacySummaryContent,
    createSummary,
    fetchSummaryStatus,
    fetchSummaryContent,
    fetchSummariesForSubtitle,
    deleteSummary,
    retrySummary,
    bulkFetchSubtitles,
  };
};
