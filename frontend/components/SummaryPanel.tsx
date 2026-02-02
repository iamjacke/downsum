"use client";

import { useEffect, useState } from "react";
import { SubtitleData } from "@/types";
import { useSubtitleActions } from "@/hooks/use-subtitle-actions";
import { useSummaryList } from "@/hooks/use-summary-list";
import { useTemplateFilter } from "@/hooks/use-template-filter";
import { useSummaryPolling } from "@/hooks/use-summary-polling";
import { Button } from "./ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "./ui/tabs";
import { Alert, AlertDescription } from "./ui/alert";
import { RefreshCw, AlertCircle, Loader2 } from "lucide-react";
import { SummaryListTable } from "./SummaryListTable";
import { SummaryCreateForm } from "./SummaryCreateForm";
import { SummaryContentViewer } from "./SummaryContentViewer";
import { RagPanel } from "./rag";

type SummaryPanelProps = {
  video: SubtitleData | null;
};

export const SummaryPanel = ({ video }: SummaryPanelProps) => {
  const {
    fetchSummariesForSubtitle,
    createSummary,
    fetchSummaryContent,
    deleteSummary,
    retrySummary,
  } = useSubtitleActions();

  const [subtitleId, setSubtitleId] = useState<number | null>(video?.subtitleId ?? null);
  const [language, setLanguage] = useState("en");
  const [summaryContent, setSummaryContent] = useState<string | null>(null);
  const [loadingContent, setLoadingContent] = useState(false);
  const [contentError, setContentError] = useState<string | null>(null);

  const summaryList = useSummaryList({
    subtitleId,
    fetchSummariesForSubtitle,
    fetchSummaryContent,
    deleteSummary,
    retrySummary,
  });

  const templateFilter = useTemplateFilter();

  const {
    pollingDisabled,
    pollingMessage,
    hasActiveSummaries,
    resetPolling,
  } = useSummaryPolling({
    summaries: summaryList.summaries,
    refreshSummaries: summaryList.refreshSummaries,
    enabled: true,
  });

  const handleManualRefresh = async () => {
    resetPolling();
    await summaryList.refreshSummaries();
  };

  useEffect(() => {
    setSubtitleId(video?.subtitleId ?? null);
    summaryList.setSummaries([]);
    summaryList.setSelectedSummary(null);
    setSummaryContent(video?.summary ?? null);
    summaryList.setStatusMessage(null);
    setContentError(null);
    resetPolling();
  }, [video?.subtitleId, video?.summary, video?.videoId]);

  useEffect(() => {
    if (!subtitleId) return;
    summaryList.refreshSummaries();
  }, [subtitleId]);

  const handleCreateSummary = async () => {
    if (!subtitleId) {
      summaryList.setStatusMessage("Subtitle ID is missing in the list response.");
      return;
    }
    const parsedTemplateId = templateFilter.selectedTemplateId ?? undefined;
    summaryList.setStatusMessage(null);
    try {
      const result = await createSummary({
        subtitleId,
        templateId: parsedTemplateId,
        language,
      });
      summaryList.setStatusMessage(
        result.status === "completed" ? "Summary created." : "Summary queued."
      );
      summaryList.refreshSummaries();
    } catch (error) {
      console.error("[summary-panel] failed to create summary", {
        subtitleId,
        error,
      });
      summaryList.setStatusMessage("Failed to create summary.");
    }
  };

  const handleOpenSummary = async (summary: { id: number; status?: string }) => {
    summaryList.setSelectedSummary(summary as any);
    setSummaryContent(null);
    setContentError(null);
    summaryList.setStatusMessage(null);
    setLoadingContent(true);
    try {
      const content = await fetchSummaryContent(summary.id);
      setSummaryContent(content);
    } catch (error) {
      if (error instanceof Error && error.name === "SummaryNotReady") {
        setContentError("Summary is still processing.");
      } else {
        console.error("[summary-panel] failed to load summary content", {
          summaryId: summary.id,
          error,
        });
        setContentError("Failed to load summary content.");
      }
    } finally {
      setLoadingContent(false);
    }
  };

  const handleRetryContent = () => {
    if (summaryList.selectedSummary) {
      handleOpenSummary(summaryList.selectedSummary);
    }
  };

  if (!video) {
    return <div className="p-4 text-sm text-muted-foreground">No video selected.</div>;
  }

  return (
    <div className="space-y-4 p-4">
      <Tabs defaultValue="summary" className="w-full">
        <TabsList className="grid w-full grid-cols-2">
          <TabsTrigger value="summary">Summary</TabsTrigger>
          <TabsTrigger value="rag">RAG Analysis</TabsTrigger>
        </TabsList>

        <TabsContent value="summary" className="mt-4 space-y-4">
          <div className="flex flex-col gap-4 lg:flex-row">
            <div className="min-w-0 flex-1 lg:flex-[2]">
              <div className="rounded-lg border border-border bg-background p-3">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm font-semibold">Summaries</p>
                    <p className="text-xs text-muted-foreground">
                      {subtitleId ? `Subtitle ID: ${subtitleId}` : "Subtitle ID unavailable"}
                    </p>
                  </div>
                  <div className="flex items-center gap-2">
                    {hasActiveSummaries && !pollingDisabled && (
                      <span className="flex items-center gap-1.5 text-xs text-blue-600">
                        <Loader2 className="h-3 w-3 animate-spin" />
                        Watching...
                      </span>
                    )}
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={handleManualRefresh}
                      disabled={summaryList.loadingList || !subtitleId}
                    >
                      <RefreshCw className="h-3.5 w-3.5 mr-1.5" />
                      Refresh
                    </Button>
                  </div>
                </div>
                {pollingMessage && hasActiveSummaries && (
                  <Alert variant="default" className="mt-3 border-amber-200 bg-amber-50">
                    <AlertCircle className="h-4 w-4 text-amber-600" />
                    <AlertDescription className="text-amber-700 text-xs">
                      {pollingMessage}
                    </AlertDescription>
                  </Alert>
                )}
                <div className="mt-3">
                  <SummaryListTable
                    summaries={summaryList.sortedSummaries}
                    selectedSummary={summaryList.selectedSummary}
                    onOpenSummary={handleOpenSummary}
                    onDeleteSummary={summaryList.handleDeleteSummary}
                    onRetrySummary={summaryList.handleRetrySummary}
                    deletingSummaryId={summaryList.deletingSummaryId}
                    retryingSummaryId={summaryList.retryingSummaryId}
                    deleteErrors={summaryList.deleteErrors}
                    deleteMessages={summaryList.deleteMessages}
                    retryErrors={summaryList.retryErrors}
                    loading={summaryList.loadingList}
                  />
                </div>
              </div>
            </div>

            <div className="flex w-full flex-col gap-4 lg:w-[360px] lg:flex-none">
              <SummaryCreateForm
                language={language}
                onLanguageChange={setLanguage}
                onCreateSummary={handleCreateSummary}
                disabled={summaryList.loadingList || !subtitleId}
                statusMessage={summaryList.statusMessage}
                isError={summaryList.statusMessage?.includes("Failed") ?? false}
                templates={templateFilter.filteredTemplates}
                selectedTemplateId={templateFilter.selectedTemplateId}
                onSelectTemplate={templateFilter.setSelectedTemplateId}
                templateSearch={templateFilter.templateSearch}
                onTemplateSearchChange={templateFilter.setTemplateSearch}
                templateLanguage={templateFilter.templateLanguage}
                onTemplateLanguageChange={templateFilter.setTemplateLanguage}
                templateIntent={templateFilter.templateIntent}
                onTemplateIntentChange={templateFilter.setTemplateIntent}
                templateLanguageOptions={templateFilter.templateLanguageOptions}
                templateIntentOptions={templateFilter.templateIntentOptions}
                templateLoading={templateFilter.loadingTemplates}
                templateError={templateFilter.templateError}
                onTemplateRetry={templateFilter.refreshTemplates}
                selectedTemplate={templateFilter.selectedTemplate}
              />
            </div>
          </div>

          <SummaryContentViewer
            content={summaryContent}
            loading={loadingContent}
            statusMessage={contentError}
            onRetry={handleRetryContent}
          />
        </TabsContent>

        <TabsContent value="rag" className="mt-4">
          <RagPanel subtitleId={subtitleId} />
        </TabsContent>
      </Tabs>
    </div>
  );
};
