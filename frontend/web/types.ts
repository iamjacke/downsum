export type SummaryStatus = {
  status?: string;
  tokenCount?: number;
  cost?: number;
  processingTimeMs?: number;
  error?: string;
  provider?: string;
  model?: string;
};
