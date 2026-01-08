export type ContentFormat = "txt" | "srt" | "sum";

export type SummaryStatus = {
  status?: string;
  tokenCount?: number;
  cost?: number;
  processingTimeMs?: number;
  error?: string;
  provider?: string;
  model?: string;
};

export type SubtitleData = {
  subtitleId?: number;
  videoId: string;
  title?: string;
  url: string;
  authorUrl?: string;
  createdAt?: string;
  updatedAt?: string;
  thumbnail?: string;
  author: string;
  summary?: string;
  summaryId?: number;
  summaryStatus?: SummaryStatus;
  status?: SubtitleStatus;
};

export type SubtitleStatus = {
  state?: string;
  progress?: number; // 0–100 (equivalent of uint8)
};
