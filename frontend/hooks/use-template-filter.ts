import { useCallback, useEffect, useMemo, useState } from "react";
import { useApiClient } from "@/contexts/AuthContext";
import { PromptTemplate } from "@/types";
import { LANGUAGE_LABELS, normalizeValue, formatIntentLabel } from "@/lib/summary-utils";

export const useTemplateFilter = () => {
  const apiClient = useApiClient();
  const [templates, setTemplates] = useState<PromptTemplate[]>([]);
  const [selectedTemplateId, setSelectedTemplateId] = useState<number | null>(null);
  const [templateSearch, setTemplateSearch] = useState("");
  const [templateLanguage, setTemplateLanguage] = useState("all");
  const [templateIntent, setTemplateIntent] = useState("all");
  const [loadingTemplates, setLoadingTemplates] = useState(false);
  const [templateError, setTemplateError] = useState<string | null>(null);

  const refreshTemplates = useCallback(async () => {
    setLoadingTemplates(true);
    setTemplateError(null);
    try {
      // Use getPublic - templates can be viewed by guests
      const res = await apiClient.getPublic(`/api/v1/prompt-templates`);
      if (!res.ok) {
        const errorText = await res.text().catch(() => "");
        throw new Error(errorText || `HTTP error! status: ${res.status}`);
      }
      const data = await res.json();
      setTemplates(Array.isArray(data) ? data : []);
    } catch (error) {
      console.error("[use-template-filter] failed to load prompt templates", { error });
      setTemplateError("Failed to load templates.");
      setTemplates([]);
    } finally {
      setLoadingTemplates(false);
    }
  }, [apiClient]);

  useEffect(() => {
    refreshTemplates();
  }, [refreshTemplates]);

  useEffect(() => {
    if (!templates.length) {
      setSelectedTemplateId(null);
      return;
    }
    if (selectedTemplateId && templates.some((template) => template.id === selectedTemplateId)) {
      return;
    }
    setSelectedTemplateId(templates[0].id);
  }, [templates, selectedTemplateId]);

  const templateIntentOptions = useMemo(() => {
    const intents = Array.from(
      new Set(
        templates
          .map((template) => normalizeValue(template.intent || "overview"))
          .filter(Boolean)
      )
    ).sort();
    return [
      { value: "all", label: "All intents" },
      ...intents.map((intent) => ({
        value: intent,
        label: formatIntentLabel(intent),
      })),
    ];
  }, [templates]);

  const templateLanguageOptions = useMemo(() => {
    const languages = Array.from(
      new Set(templates.map((template) => normalizeValue(template.language)).filter(Boolean))
    ).sort();
    return [
      { value: "all", label: "All languages" },
      ...languages.map((language) => ({
        value: language,
        label: LANGUAGE_LABELS[language] || language.toUpperCase(),
      })),
    ];
  }, [templates]);

  const filteredTemplates = useMemo(() => {
    const query = templateSearch.trim().toLowerCase();
    return templates.filter((template) => {
      const templateLanguageValue = normalizeValue(template.language);
      const templateIntentValue = normalizeValue(template.intent || "overview");
      if (templateLanguage !== "all" && templateLanguageValue !== templateLanguage) return false;
      if (templateIntent !== "all" && templateIntentValue !== templateIntent) return false;
      if (!query) return true;
      return (
        template.name.toLowerCase().includes(query) ||
        (template.description || "").toLowerCase().includes(query)
      );
    });
  }, [templateIntent, templateLanguage, templateSearch, templates]);

  const selectedTemplate = useMemo(() => {
    if (!selectedTemplateId) return null;
    return templates.find((template) => template.id === selectedTemplateId) ?? null;
  }, [selectedTemplateId, templates]);

  return {
    templates,
    selectedTemplateId,
    setSelectedTemplateId,
    templateSearch,
    setTemplateSearch,
    templateLanguage,
    setTemplateLanguage,
    templateIntent,
    setTemplateIntent,
    loadingTemplates,
    templateError,
    refreshTemplates,
    templateIntentOptions,
    templateLanguageOptions,
    filteredTemplates,
    selectedTemplate,
  };
};
