"use client";

import { useState, useCallback } from "react";
import { useDeepSummary } from "@/hooks/use-deep-summary";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Alert, AlertDescription } from "@/components/ui/alert";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Loader2 } from "lucide-react";
import { FOCUS_AREAS, TONE_STYLES, FocusArea, ToneStyle, Citation } from "@/types";

interface DeepSummaryFormProps {
  subtitleId: number;
}

const FOCUS_AREA_LABELS: Record<FocusArea, string> = {
  key_decisions: "Key Decisions",
  action_items: "Action Items",
  technical_details: "Technical Details",
  timeline: "Timeline",
  speakers: "Speakers",
  questions_answers: "Q&A",
  controversies: "Controversies",
  recommendations: "Recommendations",
  statistics: "Statistics",
  quotes: "Quotes",
};

export const DeepSummaryForm = ({ subtitleId }: DeepSummaryFormProps) => {
  const [focusAreas, setFocusAreas] = useState<FocusArea[]>([]);
  const [customQuery, setCustomQuery] = useState("");
  const [toneStyle, setToneStyle] = useState<ToneStyle>("formal");
  const { summary, loading, error, generate, clearSummary } = useDeepSummary();

  const toggleFocusArea = useCallback((area: FocusArea) => {
    setFocusAreas((prev) =>
      prev.includes(area) ? prev.filter((a) => a !== area) : [...prev, area]
    );
  }, []);

  const handleGenerate = useCallback(async () => {
    try {
      await generate({
        subtitle_id: subtitleId,
        focus_areas: focusAreas.length > 0 ? focusAreas : undefined,
        custom_query: customQuery || undefined,
        tone_style: toneStyle,
        include_citations: true,
      });
    } catch {
      // Error is handled by the hook
    }
  }, [subtitleId, focusAreas, customQuery, toneStyle, generate]);

  const handleClear = useCallback(() => {
    setFocusAreas([]);
    setCustomQuery("");
    setToneStyle("formal");
    clearSummary();
  }, [clearSummary]);

  return (
    <div className="space-y-4">
      {/* Focus Areas */}
      <div>
        <Label className="mb-2 block">Focus Areas</Label>
        <div className="flex flex-wrap gap-2">
          {FOCUS_AREAS.map((area) => (
            <Badge
              key={area}
              variant={focusAreas.includes(area) ? "default" : "outline"}
              className="cursor-pointer transition-colors"
              onClick={() => toggleFocusArea(area)}
            >
              {FOCUS_AREA_LABELS[area]}
            </Badge>
          ))}
        </div>
      </div>

      {/* Custom Query */}
      <div>
        <Label htmlFor="customQuery" className="mb-2 block">
          Custom Question (optional)
        </Label>
        <Input
          id="customQuery"
          value={customQuery}
          onChange={(e) => setCustomQuery(e.target.value)}
          placeholder="What specific question do you want answered?"
        />
      </div>

      {/* Tone Style */}
      <div>
        <Label htmlFor="toneStyle" className="mb-2 block">
          Tone Style
        </Label>
        <Select value={toneStyle} onValueChange={(v) => setToneStyle(v as ToneStyle)}>
          <SelectTrigger id="toneStyle">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {TONE_STYLES.map((style) => (
              <SelectItem key={style} value={style} className="capitalize">
                {style.replace("_", " ")}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {/* Actions */}
      <div className="flex gap-2">
        <Button onClick={handleGenerate} disabled={loading}>
          {loading ? (
            <>
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              Generating...
            </>
          ) : (
            "Generate Deep Summary"
          )}
        </Button>
        {summary && (
          <Button variant="outline" onClick={handleClear}>
            Clear
          </Button>
        )}
      </div>

      {error && (
        <Alert variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {/* Summary Result */}
      {summary && (
        <div className="space-y-4 rounded-md border border-border bg-card p-4">
          <div className="flex items-center justify-between">
            <h4 className="font-semibold">Summary Result</h4>
            {summary.metadata && (
              <div className="flex gap-2 text-xs text-muted-foreground">
                {summary.metadata.model && <span>{summary.metadata.model}</span>}
                {summary.metadata.processing_time_ms && (
                  <span>{(summary.metadata.processing_time_ms / 1000).toFixed(1)}s</span>
                )}
              </div>
            )}
          </div>

          <div className="prose prose-sm max-w-none dark:prose-invert">
            <p className="whitespace-pre-wrap">{summary.content}</p>
          </div>

          {/* Sections */}
          {summary.sections && (
            <div className="space-y-3 border-t pt-3">
              {summary.sections.key_decisions && summary.sections.key_decisions.length > 0 && (
                <div>
                  <h5 className="mb-1 text-sm font-medium">Key Decisions</h5>
                  <ul className="list-inside list-disc space-y-1 text-sm">
                    {summary.sections.key_decisions.map((decision, i) => (
                      <li key={i}>{decision}</li>
                    ))}
                  </ul>
                </div>
              )}

              {summary.sections.action_items && summary.sections.action_items.length > 0 && (
                <div>
                  <h5 className="mb-1 text-sm font-medium">Action Items</h5>
                  <ul className="list-inside list-disc space-y-1 text-sm">
                    {summary.sections.action_items.map((item, i) => (
                      <li key={i}>
                        {item.item}
                        {item.assignee && (
                          <span className="text-muted-foreground"> ({item.assignee})</span>
                        )}
                        {item.deadline && (
                          <span className="text-muted-foreground"> - {item.deadline}</span>
                        )}
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {summary.sections.topics && summary.sections.topics.length > 0 && (
                <div>
                  <h5 className="mb-1 text-sm font-medium">Topics</h5>
                  <div className="flex flex-wrap gap-1">
                    {summary.sections.topics.map((topic, i) => (
                      <Badge key={i} variant="secondary">
                        {topic}
                      </Badge>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Citations */}
          {summary.citations && summary.citations.length > 0 && (
            <div className="space-y-2 border-t pt-3">
              <h5 className="text-sm font-medium">
                Citations ({summary.citations.length})
              </h5>
              <div className="max-h-[200px] space-y-2 overflow-y-auto">
                {summary.citations.map((citation, i) => (
                  <CitationCard key={i} citation={citation} />
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
};

interface CitationCardProps {
  citation: Citation;
}

const CitationCard = ({ citation }: CitationCardProps) => {
  return (
    <div className="rounded border border-border bg-muted/50 p-2 text-sm">
      <div className="flex items-center justify-between gap-2">
        <span className="font-mono text-xs text-muted-foreground">
          {citation.start_time && citation.end_time
            ? `${citation.start_time} - ${citation.end_time}`
            : citation.chunk_id.slice(0, 8)}
        </span>
        <span className="text-xs text-muted-foreground">
          {(citation.relevance_score * 100).toFixed(0)}% relevant
        </span>
      </div>
      <p className="mt-1 line-clamp-2">{citation.text_preview}</p>
    </div>
  );
};
