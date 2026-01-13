export const STATUS_LABELS: Record<string, string> = {
  pending: "Pending",
  processing: "Processing",
  completed: "Completed",
  failed: "Failed",
  error: "Error",
};

export const LANGUAGE_LABELS: Record<string, string> = {
  en: "English",
  ru: "Russian",
};

export const formatDate = (value?: string) => {
  if (!value) return "";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  return d.toLocaleString();
};

export const normalizeValue = (value?: string) => (value ?? "").trim().toLowerCase();

export const formatIntentLabel = (value: string) => {
  return value
    .replace(/[_-]+/g, " ")
    .replace(/\s+/g, " ")
    .trim()
    .replace(/\b\w/g, (char) => char.toUpperCase());
};
