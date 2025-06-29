import { cookies } from "next/headers";
import { parse } from "url";
import { truncateWithEllipsis } from "../utils";

// Тип данных для видео (локально)
type SubtitleData = {
  videoId: string;
  url?: string;
  title?: string;
  author?: string;
  authorUrl?: string;
  thumbnail?: string;
  status?: {
    state: string;
    progress: number;
  };
  summary?: string;
};

const API_HOST = process.env.API_HOST || "http://localhost:8080";
const PAGE_SIZE = 100;

async function getVideoList(page: number): Promise<{ videos: SubtitleData[]; total: number }> {
  try {
    const res = await fetch(`${API_HOST}/api/v1/list?page=${page}&limit=${PAGE_SIZE}`);
    const data = await res.json();
    // Новый формат: { limit, page, results, total }
    const videos: SubtitleData[] = Array.isArray(data.results) ? data.results : [];
    const total = typeof data.total === 'number' ? data.total : videos.length;
    return { videos, total };
  } catch {
    return { videos: [], total: 0 };
  }
}

function getCurrentPage(searchParams: string | undefined): number {
  if (!searchParams) return 1;
  const params = new URLSearchParams(searchParams);
  const page = parseInt(params.get("page") || "1", 10);
  return isNaN(page) || page < 1 ? 1 : page;
}

export default async function HomePage({ searchParams }: { searchParams?: { [key: string]: string } } = {}) {
  // SSR: получаем query из searchParams
  const resolvedParams = await searchParams;
  let pageParam = 1;
  if (resolvedParams && resolvedParams.page) {
    const parsed = parseInt(resolvedParams.page, 10);
    if (!isNaN(parsed) && parsed > 0) pageParam = parsed;
  }
  const { videos, total } = await getVideoList(pageParam);
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <main style={{ maxWidth: 600, margin: "40px auto", padding: 24 }}>
      <h1 style={{ fontSize: 24, fontWeight: 600, marginBottom: 24 }}>YouTube Summarizer</h1>
      {videos.length === 0 && <div>No subtitles</div>}
      <ul style={{ display: "flex", flexDirection: "column", gap: 16 }}>
        {videos.map((video) => (
          <li key={video.videoId} style={{ border: "1px solid #eee", borderRadius: 8, padding: 12, display: 'flex', alignItems: 'center', gap: 14 }}>
            {video.thumbnail && typeof video.thumbnail === 'string' && video.thumbnail.trim() !== '' && (
              <img src={video.thumbnail} alt="thumbnail" width={48} height={30} style={{ objectFit: 'cover', borderRadius: 4, flexShrink: 0 }} loading="lazy" />
            )}
            <div style={{ flex: 1, minWidth: 0 }}>
              <a href={`/video/${video.videoId}`} style={{ color: '#2563eb', fontWeight: 500, fontSize: 16, textDecoration: 'underline', display: 'block', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', maxWidth: 340 }}>
                {truncateWithEllipsis(video.title || video.videoId, 300)}
              </a>
              <div style={{ color: '#888', fontSize: 13, marginTop: 2 }}>ID: {video.videoId}</div>
              {video.author && (
                <div style={{ color: '#666', fontSize: 13, marginTop: 2 }}>
                  {video.authorUrl ? (
                    <a href={video.authorUrl} target="_blank" rel="noopener noreferrer" style={{ color: '#2563eb', textDecoration: 'underline' }}>
                      {truncateWithEllipsis(video.author, 80)}
                    </a>
                  ) : (
                    truncateWithEllipsis(video.author, 80)
                  )}
                </div>
              )}
              {video.url && (
                <a href={video.url} target="_blank" rel="noopener noreferrer" style={{ color: '#aaa', fontSize: 12, textDecoration: 'underline', marginTop: 2, display: 'inline-block' }}>
                  Оригинал
                </a>
              )}
            </div>
          </li>
        ))}
      </ul>
      {/* Пагинация */}
      <div style={{
        marginTop: 32,
        border: '1px solid #e5e7eb',
        background: '#f9fafb',
        borderRadius: 10,
        padding: '12px 0',
        boxShadow: '0 2px 8px #0001',
        minHeight: 56,
        maxWidth: 600,
        marginLeft: 'auto',
        marginRight: 'auto',
        overflowX: 'auto',
        whiteSpace: 'nowrap',
        display: 'block',
      }}>
        <nav>
          {Array.from({ length: totalPages }).map((_, i) => {
            const pageNum = i + 1;
            const isActive = pageNum === pageParam;
            return (
              <a
                key={pageNum}
                href={`/?page=${pageNum}`}
                style={{
                  display: 'inline-block',
                  marginRight: 4,
                  padding: '6px 14px',
                  borderRadius: 6,
                  border: isActive ? '2px solid #2563eb' : '1px solid #ddd',
                  background: isActive ? '#e0e7ff' : '#fff',
                  color: isActive ? '#2563eb' : '#222',
                  fontWeight: isActive ? 600 : 400,
                  textDecoration: 'none',
                  fontSize: 16,
                  cursor: isActive ? 'default' : 'pointer',
                  pointerEvents: isActive ? 'none' : 'auto',
                  minWidth: 36,
                  textAlign: 'center',
                }}
              >
                {pageNum}
              </a>
            );
          })}
        </nav>
      </div>
    </main>
  );
}
