import { PromptTemplate } from "@/types";
import { Button } from "./ui/button";
import { TemplateSelector } from "./TemplateSelector";
import { Alert, AlertDescription, AlertTitle } from "./ui/alert";
import { AlertCircle, CheckCircle } from "lucide-react";

interface SummaryCreateFormProps {
  language: string;
  onLanguageChange: (value: string) => void;
  onCreateSummary: () => void;
  disabled?: boolean;
  statusMessage?: string | null;
  isError?: boolean;

  templates: PromptTemplate[];
  selectedTemplateId: number | null;
  onSelectTemplate: (id: number) => void;
  templateSearch: string;
  onTemplateSearchChange: (value: string) => void;
  templateLanguage: string;
  onTemplateLanguageChange: (value: string) => void;
  templateIntent: string;
  onTemplateIntentChange: (value: string) => void;
  templateLanguageOptions: Array<{ value: string; label: string }>;
  templateIntentOptions: Array<{ value: string; label: string }>;
  templateLoading?: boolean;
  templateError?: string | null;
  onTemplateRetry?: () => void;
  selectedTemplate: PromptTemplate | null;
}

export const SummaryCreateForm = ({
  language,
  onLanguageChange,
  onCreateSummary,
  disabled = false,
  statusMessage = null,
  isError = false,
  templates,
  selectedTemplateId,
  onSelectTemplate,
  templateSearch,
  onTemplateSearchChange,
  templateLanguage,
  onTemplateLanguageChange,
  templateIntent,
  onTemplateIntentChange,
  templateLanguageOptions,
  templateIntentOptions,
  templateLoading = false,
  templateError = null,
  onTemplateRetry,
  selectedTemplate,
}: SummaryCreateFormProps) => {
  return (
    <div className="rounded-lg border border-border bg-background p-3">
      <p className="text-sm font-semibold">Create summary</p>
      <div className="mt-2 space-y-4">
        <label className="flex flex-col gap-1 text-xs">
          Language
          <select
            value={language}
            onChange={(e) => onLanguageChange(e.target.value)}
            className="h-8 rounded-md border border-border bg-background px-2 text-xs"
          >
            <option value="en">English</option>
            <option value="ru">Russian</option>
          </select>
        </label>

        <TemplateSelector
          templates={templates}
          selectedTemplateId={selectedTemplateId}
          onSelectTemplate={onSelectTemplate}
          search={templateSearch}
          onSearchChange={onTemplateSearchChange}
          language={templateLanguage}
          onLanguageChange={onTemplateLanguageChange}
          intent={templateIntent}
          onIntentChange={onTemplateIntentChange}
          languageOptions={templateLanguageOptions}
          intentOptions={templateIntentOptions}
          loading={templateLoading}
          error={templateError}
          onRetry={onTemplateRetry}
        />

        {selectedTemplate ? (
          <p className="text-[11px] text-muted-foreground">
            Selected template: #{selectedTemplate.id} · {selectedTemplate.name}
          </p>
        ) : (
          <p className="text-[11px] text-muted-foreground">
            Pick a template to see its description and metadata.
          </p>
        )}
      </div>

      <Button
        className="mt-3 h-8 w-full text-xs"
        onClick={onCreateSummary}
        disabled={disabled}
      >
        Create summary
      </Button>

      {statusMessage && (
        <Alert variant={isError ? "destructive" : "default"} className="mt-2">
          {isError ? (
            <AlertCircle className="h-4 w-4" />
          ) : (
            <CheckCircle className="h-4 w-4" />
          )}
          <AlertTitle>{isError ? "Error" : "Success"}</AlertTitle>
          <AlertDescription>{statusMessage}</AlertDescription>
        </Alert>
      )}
    </div>
  );
};
