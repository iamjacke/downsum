import { useCallback, useMemo, useState } from "react";
import { SummaryItem } from "@/types";

interface UseSummaryListArgs {
  subtitleId: number | null;
  fetchSummariesForSubtitle: (subtitleId: number) => Promise<SummaryItem[]>;
  fetchSummaryContent: (summaryId: number) => Promise<string>;
  deleteSummary: (summaryId: number) => Promise<void>;
  retrySummary?: (summaryId: number) => Promise<{ summary_id: string; status: string; message?: string }>;
}

export const useSummaryList = ({
  subtitleId,
  fetchSummariesForSubtitle,
  fetchSummaryContent,
  deleteSummary,
  retrySummary,
}: UseSummaryListArgs) => {
  const [summaries, setSummaries] = useState<SummaryItem[]>([]);
  const [selectedSummary, setSelectedSummary] = useState<SummaryItem | null>(null);
  const [loadingList, setLoadingList] = useState(false);
  const [statusMessage, setStatusMessage] = useState<string | null>(null);
  const [deletingSummaryId, setDeletingSummaryId] = useState<number | null>(null);
  const [retryingSummaryId, setRetryingSummaryId] = useState<number | null>(null);
  const [deleteErrors, setDeleteErrors] = useState<Record<number, string>>({});
  const [deleteMessages, setDeleteMessages] = useState<Record<number, string>>({});
  const [retryErrors, setRetryErrors] = useState<Record<number, string>>({});

  const refreshSummaries = useCallback(async () => {
    if (!subtitleId) return;
    setLoadingList(true);
    try {
      const data = await fetchSummariesForSubtitle(subtitleId);
      setSummaries(Array.isArray(data) ? data : []);
      setDeleteErrors({});
      setDeleteMessages({});
      setStatusMessage(null);
    } catch (error) {
      console.error("[use-summary-list] failed to list summaries", {
        subtitleId,
        error,
      });
      setStatusMessage("Failed to load summaries.");
    } finally {
      setLoadingList(false);
    }
  }, [fetchSummariesForSubtitle, subtitleId]);

  const handleDeleteSummary = useCallback(
    async (summaryId: number) => {
      setDeletingSummaryId(summaryId);
      setDeleteErrors((prev) => {
        const next = { ...prev };
        delete next[summaryId];
        return next;
      });
      setDeleteMessages((prev) => {
        const next = { ...prev };
        delete next[summaryId];
        return next;
      });
      try {
        await deleteSummary(summaryId);
        setDeleteMessages((prev) => ({
          ...prev,
          [summaryId]: "Суммаризация удалена.",
        }));
        if (selectedSummary?.id === summaryId) {
          setSelectedSummary(null);
        }
        setStatusMessage("Суммаризация удалена.");
        await refreshSummaries();
      } catch (error) {
        console.error("[use-summary-list] delete summary failed", {
          summaryId,
          error,
        });
        setDeleteErrors((prev) => ({
          ...prev,
          [summaryId]:
            error instanceof Error
              ? error.message
              : "Не удалось удалить суммаризацию.",
        }));
      } finally {
        setDeletingSummaryId(null);
      }
    },
    [deleteSummary, refreshSummaries, selectedSummary]
  );

  const sortedSummaries = useMemo(() => {
    return [...summaries].sort((a, b) => {
      const aDate = a.updated_at || a.created_at;
      const bDate = b.updated_at || b.created_at;
      return (bDate || "").localeCompare(aDate || "");
    });
  }, [summaries]);

  const handleRetrySummary = useCallback(
    async (summaryId: number) => {
      if (!retrySummary) return;
      setRetryingSummaryId(summaryId);
      setRetryErrors((prev) => {
        const next = { ...prev };
        delete next[summaryId];
        return next;
      });
      try {
        const result = await retrySummary(summaryId);
        setStatusMessage(result.message || "Summary retry queued successfully.");
        await refreshSummaries();
      } catch (error) {
        console.error("[use-summary-list] retry summary failed", {
          summaryId,
          error,
        });
        setRetryErrors((prev) => ({
          ...prev,
          [summaryId]:
            error instanceof Error
              ? error.message
              : "Failed to retry summary.",
        }));
      } finally {
        setRetryingSummaryId(null);
      }
    },
    [retrySummary, refreshSummaries]
  );

  return {
    summaries,
    setSummaries,
    sortedSummaries,
    selectedSummary,
    setSelectedSummary,
    loadingList,
    statusMessage,
    setStatusMessage,
    deletingSummaryId,
    retryingSummaryId,
    deleteErrors,
    deleteMessages,
    retryErrors,
    refreshSummaries,
    handleDeleteSummary,
    handleRetrySummary,
  };
};
