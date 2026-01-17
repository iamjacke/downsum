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

export type SummaryItem = {
  id: number;
  status?: string;
  language?: string;
  prompt_template_id?: number;
  created_at?: string;
  updated_at?: string;
  error?: string;
  model?: string;
  provider?: string;
  revision_number?: number;
};

export type PromptTemplate = {
  id: number;
  name: string;
  description?: string;
  language?: string;
  intent?: string;
};

export interface UserStats {
  total_subtitles: number;
  total_summaries: number;
  pending_subtitles: number;
  completed_today: number;
  last_activity_at?: string;
}

export interface UserProfile {
  id: number;
  email: string;
  name: string;
  picture: string;
  role: string;
  created_at: string;
  updated_at: string;
  stats: UserStats;
}

export type AuthState = "loading" | "authenticated" | "unauthenticated";

export interface LoginResponse {
  url: string;
}

// YouTube API Types
export interface YouTubeStatus {
  connected: boolean;
  message?: string;
}

export interface YouTubePlaylist {
  id: string;
  title: string;
  description: string;
  thumbnail_url: string;
  video_count: number;
  privacy_status: string;
}

export interface YouTubePlaylistItem {
  id: string;
  video_id: string;
  title: string;
  description: string;
  thumbnail_url: string;
  position: number;
  channel_title: string;
  published_at: string;
}

export interface YouTubePlaylistsResponse {
  items: YouTubePlaylist[];
  next_page_token?: string;
  total_results: number;
}

export interface YouTubePlaylistItemsResponse {
  items: YouTubePlaylistItem[];
  next_page_token?: string;
  total_results: number;
}
