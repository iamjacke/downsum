export type ContentFormat = "txt" | "srt" | "sum";

// YouTube Error Types
export type YouTubeErrorType =
  | "video_unavailable"
  | "video_private"
  | "age_restricted"
  | "geo_blocked"
  | "copyright_claim"
  | "live_stream"
  | "no_captions"
  | "rate_limited"
  | "network_error"
  | "unknown";

export const YOUTUBE_ERROR_MESSAGES: Record<YouTubeErrorType, string> = {
  video_unavailable: "This video is no longer available",
  video_private: "This video is private",
  age_restricted: "Age-restricted content",
  geo_blocked: "Not available in your region",
  copyright_claim: "Blocked due to copyright claim",
  live_stream: "Live stream – no captions available",
  no_captions: "This video has no captions",
  rate_limited: "Too many requests – please try again later",
  network_error: "Network error – please try again",
  unknown: "Unknown error",
};

export const YOUTUBE_ERROR_RETRYABLE: Record<YouTubeErrorType, boolean> = {
  video_unavailable: false,
  video_private: false,
  age_restricted: false,
  geo_blocked: false,
  copyright_claim: false,
  live_stream: false,
  no_captions: true,  // downsub can be wrong (ASR captions) — allow retry
  rate_limited: true,
  network_error: true,
  unknown: true,
};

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
  error?: string;
  errorType?: YouTubeErrorType;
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
  error_type?: string;
  is_terminal?: boolean;
  is_retryable?: boolean;
  model?: string;
  provider?: string;
  revision_number?: number;
  subtitle_id?: number;
  token_count?: number;
  cost?: number;
  processing_time_ms?: number;
  retry_count?: number;
};

export type SummaryStatusType = "pending" | "processing" | "completed" | "failed" | "error";

export const SUMMARY_STATUS_CONFIG: Record<SummaryStatusType, {
  label: string;
  color: string;
  bgColor: string;
  icon: "clock" | "loader" | "check" | "x" | "alert";
}> = {
  pending: {
    label: "Pending",
    color: "text-slate-600",
    bgColor: "bg-slate-100",
    icon: "clock",
  },
  processing: {
    label: "Processing",
    color: "text-blue-600",
    bgColor: "bg-blue-100",
    icon: "loader",
  },
  completed: {
    label: "Completed",
    color: "text-emerald-600",
    bgColor: "bg-emerald-100",
    icon: "check",
  },
  failed: {
    label: "Failed",
    color: "text-rose-600",
    bgColor: "bg-rose-100",
    icon: "x",
  },
  error: {
    label: "Error",
    color: "text-rose-600",
    bgColor: "bg-rose-100",
    icon: "alert",
  },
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

// RAG Types
export interface SubtitleChunk {
  id: string;
  subtitle_id: number;
  chunk_index: number;
  content: string;
  token_count: number;
  start_time?: string;
  end_time?: string;
  speaker?: string;
  chunk_summary?: string;
}

export interface HybridSearchResult {
  chunk_id: string;
  content: string;
  context?: string;
  score: number;
  semantic_score: number;
  bm25_score: number;
  semantic_rank: number;
  bm25_rank: number;
  start_time?: string;
  end_time?: string;
  speaker?: string;
}

export interface SearchResponse {
  results: HybridSearchResult[];
  total_found: number;
  query: string;
}

export interface ChunksResponse {
  subtitle_id: number;
  chunks: SubtitleChunk[];
  total_count: number;
}

export interface Citation {
  chunk_id: string;
  start_time?: string;
  end_time?: string;
  text_preview: string;
  relevance_score: number;
}

export interface DeepSummaryRequest {
  subtitle_id: number;
  focus_areas?: string[];
  custom_query?: string;
  tone_style?: "formal" | "casual" | "academic" | "bullet_points" | "executive" | "technical";
  include_timestamps?: boolean;
  include_citations?: boolean;
  max_length?: "brief" | "medium" | "comprehensive";
  language?: string;
}

export interface DeepSummaryResponse {
  id: string;
  subtitle_id: number;
  tier: string;
  status: string;
  content: string;
  sections?: {
    overview?: string;
    key_decisions?: string[];
    action_items?: { item: string; assignee?: string; deadline?: string }[];
    technical_details?: string;
    topics?: string[];
  };
  citations?: Citation[];
  metadata?: {
    token_count?: number;
    cost?: number;
    model?: string;
    chunks_retrieved?: number;
    processing_time_ms?: number;
  };
}

export const FOCUS_AREAS = [
  "key_decisions",
  "action_items",
  "technical_details",
  "timeline",
  "speakers",
  "questions_answers",
  "controversies",
  "recommendations",
  "statistics",
  "quotes",
] as const;

export const TONE_STYLES = [
  "formal",
  "casual",
  "academic",
  "bullet_points",
  "executive",
  "technical",
] as const;

export type FocusArea = (typeof FOCUS_AREAS)[number];
export type ToneStyle = (typeof TONE_STYLES)[number];

// Chat Types
export interface ChatMessage {
  role: "user" | "assistant";
  content: string;
  timestamp?: string;
  citations?: Citation[];
}

export interface ChatRequest {
  subtitle_id: number;
  message: string;
  history?: ChatMessage[];
  provider?: string;
  model?: string;
  top_k?: number;
  language?: string;
}

export interface ChatResponse {
  message: string;
  citations?: Citation[];
  metadata?: ChatMetadata;
}

export interface ChatMetadata {
  token_count?: number;
  cost?: number;
  model?: string;
  provider?: string;
  chunks_retrieved?: number;
  processing_ms?: number;
}

// Phase 2: Streaming types
export interface ChatStreamChunk {
  type: "content" | "citations" | "done" | "error";
  content?: string;
  citations?: Citation[];
  metadata?: ChatMetadata;
  error?: string;
}

// ============================================================================
// Notebook Types
// ============================================================================

export type NotebookSourceStatus =
  | "pending"
  | "processing"
  | "completed"
  | "failed";

export interface NotebookSettings {
  default_language?: string;
  chunk_size?: number;
  chunk_overlap?: number;
  auto_summarize?: boolean;
  summary_style?: string;
}

export interface Notebook {
  id: string;
  name: string;
  description?: string;
  owner_id: number;
  vector_namespace: string;
  settings?: NotebookSettings;
  source_count: number;
  chunk_count: number;
  created_at: string;
  updated_at: string;
}

export interface NotebookSource {
  id: string;
  notebook_id: string;
  source_type: "youtube" | "pdf" | "txt" | "url";
  input: string;
  title?: string;
  status: NotebookSourceStatus;
  content_id?: string;
  error?: string;
  created_at: string;
  updated_at: string;
}

export interface NotebookContent {
  id: string;
  notebook_id: string;
  source_id: string;
  source_type: string;
  title: string;
  char_count: number;
  word_count: number;
  chunk_count: number;
  embedding_count: number;
  language?: string;
  created_at: string;
  updated_at: string;
}

export interface NotebookSummary {
  id: string;
  notebook_id: string;
  content_id?: string;
  summary_type: string;
  summary: string;
  provider: string;
  model: string;
  language?: string;
  token_count: number;
  cost: number;
  created_at: string;
}

export interface NotebookCitation {
  chunk_id: string;
  content_id: string;
  title?: string;
  text_preview: string;
  score: number;
  start_time?: string;
  end_time?: string;
  page_number?: number;
}

export interface NotebookQueryResult {
  answer: string;
  citations?: NotebookCitation[];
  token_count: number;
  cost: number;
  model: string;
  provider: string;
}
