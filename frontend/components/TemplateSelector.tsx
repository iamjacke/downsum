import { PromptTemplate } from "@/types";
import { Alert, AlertDescription, AlertTitle } from "./ui/alert";
import { Skeleton } from "./ui/skeleton";
import { Button } from "./ui/button";
import { AlertCircle } from "lucide-react";
import { cn } from "@/lib/utils";
import { normalizeValue, formatIntentLabel } from "@/lib/summary-utils";

interface TemplateSelectorProps {
  templates: PromptTemplate[];
  selectedTemplateId: number | null;
  onSelectTemplate: (id: number) => void;

  search: string;
  onSearchChange: (value: string) => void;
  language: string;
  onLanguageChange: (value: string) => void;
  intent: string;
  onIntentChange: (value: string) => void;

  languageOptions: Array<{ value: string; label: string }>;
  intentOptions: Array<{ value: string; label: string }>;

  loading?: boolean;
  error?: string | null;
  onRetry?: () => void;
}

export const TemplateSelector = ({
  templates,
  selectedTemplateId,
  onSelectTemplate,
  search,
  onSearchChange,
  language,
  onLanguageChange,
  intent,
  onIntentChange,
  languageOptions,
  intentOptions,
  loading = false,
  error = null,
  onRetry,
}: TemplateSelectorProps) => {
  return (
    <div className="space-y-4">
      <div className="grid gap-2 sm:grid-cols-[1fr_180px_180px] lg:grid-cols-1">
        <label className="flex flex-col gap-1 text-xs">
          Template language
          <select
            value={language}
            onChange={(e) => onLanguageChange(e.target.value)}
            className="h-8 rounded-md border border-border bg-background px-2 text-xs"
          >
            {languageOptions.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-xs">
          Intent
          <select
            value={intent}
            onChange={(e) => onIntentChange(e.target.value)}
            className="h-8 rounded-md border border-border bg-background px-2 text-xs"
          >
            {intentOptions.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </label>
      </div>

      <label className="flex flex-col gap-1 text-xs">
        Search template
        <input
          value={search}
          onChange={(e) => onSearchChange(e.target.value)}
          placeholder="Filter by name, description, or keywords"
          className="h-8 rounded-md border border-border bg-background px-2 text-xs"
        />
      </label>

      <div className="rounded-md border border-border bg-muted/20 p-2">
        <div className="flex items-center justify-between text-[11px] text-muted-foreground">
          <span>Templates</span>
          <span>{templates.length} found</span>
        </div>

        {loading && (
          <div className="mt-2 space-y-2">
            <Skeleton className="h-20 w-full" />
            <Skeleton className="h-20 w-full" />
            <Skeleton className="h-20 w-full" />
          </div>
        )}

        {error && (
          <Alert variant="destructive" className="mt-2">
            <AlertCircle className="h-4 w-4" />
            <AlertTitle>Failed to load templates</AlertTitle>
            <AlertDescription className="flex items-center justify-between">
              <span>{error}</span>
              {onRetry && (
                <Button variant="ghost" size="sm" onClick={onRetry}>
                  Retry
                </Button>
              )}
            </AlertDescription>
          </Alert>
        )}

        {!loading && !error && (
          <div className="mt-2 grid gap-2">
            {templates.map((template) => {
              const intentValue = normalizeValue(template.intent || "overview");
              const intentLabel = formatIntentLabel(intentValue || "overview");
              return (
                <button
                  key={template.id}
                  type="button"
                  onClick={() => onSelectTemplate(template.id)}
                  className={cn(
                    "flex flex-col gap-1 rounded-md border px-3 py-2 text-left text-xs transition",
                    selectedTemplateId === template.id
                      ? "border-primary bg-background shadow-sm"
                      : "border-border bg-background/70 hover:border-primary/60"
                  )}
                >
                  <div className="flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                    {template.language && (
                      <span className="rounded-full border border-border px-2 py-0.5">
                        {template.language.toUpperCase()}
                      </span>
                    )}
                    <span className="rounded-full border border-border px-2 py-0.5">
                      {intentLabel || "Overview"}
                    </span>
                    <span>Template #{template.id}</span>
                  </div>
                  <div className="text-sm font-semibold text-foreground">
                    {template.name}
                  </div>
                  {template.description && (
                    <div className="text-[12px] text-muted-foreground">
                      {template.description}
                    </div>
                  )}
                </button>
              );
            })}
            {!templates.length && !loading && !error && (
              <p className="px-2 py-4 text-center text-xs text-muted-foreground">
                No templates match the current filters.
              </p>
            )}
          </div>
        )}
      </div>
    </div>
  );
};
