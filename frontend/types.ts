export type ContentFormat = "txt" | "srt" | "sum";

export type SubtitleData = {
  videoId: string;
  title?: string;
  url: string;
  authorUrl?: string;
  createdAt?: string;
  thumbnail?: string;
  author: string;
  summary?: string;
  status?: SubtitleStatus;
};

export type SubtitleStatus = {
  state?: string;
  progress?: number; // 0–100 (equivalent of uint8)
};
