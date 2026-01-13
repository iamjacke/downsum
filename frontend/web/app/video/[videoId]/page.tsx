import React from "react";
import { VideoSRT } from "./VideoSRT";
import { VideoSummary } from "./VideoSummary";
import Link from "next/link";

type SubtitleData = {
  id?: number;
  subtitleId?: number;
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

async function getVideo(videoId: string): Promise<SubtitleData | null> {
  try {
    const url = `${API_HOST}/api/v1/view/${videoId}`;
    console.log('[getVideo] fetch', url);
    const res = await fetch(url, { next: { revalidate: 60 } });
    console.log('[getVideo] status', res.status);
    if (!res.ok) {
      console.log('[getVideo] not ok', res.status, await res.text());
      return null;
    }
    const data = await res.json();
    console.log('[getVideo] data', data);
    return data;
  } catch (e) {
    console.log('[getVideo] error', e);
    return null;
  }
}

async function getTextFile(videoId: string, ext: "txt" | "srt"): Promise<string | null> {
  try {
    const url = `${API_HOST}/api/v1/view/${videoId}/${ext}`;
    const res = await fetch(url, { next: { revalidate: 60 } });
    if (!res.ok) return null;
    return await res.text();
  } catch {
    return null;
  }
}

function getYoutubeEmbedUrl(videoId: string) {
  return `https://www.youtube.com/embed/${videoId}?enablejsapi=1`;
}

function splitParagraphs(text: string) {
  return text
    .replace(/\r\n/g, "\n")
    .split(/\n{2,}/)
    .map((p) => p.trim())
    .filter(Boolean);
}

export default async function Page({ params }: { params: Promise<{ videoId: string }> }) {
  const { videoId } = await params;
  const video = await getVideo(videoId);
  if (!video) return (
    <div style={{ padding: 32 }}>
      <div style={{ marginBottom: 16 }}>Видео не найдено</div>
      <Link href="/" style={{ color: '#2563eb', textDecoration: 'underline', fontSize: 15 }}>← На главную</Link>
    </div>
  );

  // Получаем TXT, SRT, Summary
  const [txt, srt, summary] = await Promise.all([
    getTextFile(video.videoId, 'txt'),
    getTextFile(video.videoId, 'srt'),
    (async () => video.summary || null)()
  ]);

  const txtParagraphs = txt ? splitParagraphs(txt) : [];

  return (
    <main style={{ maxWidth: 1600, margin: "0 auto", padding: 0, position: 'relative' }}>
      <Link href="/" style={{ color: '#2563eb', textDecoration: 'underline', fontSize: 15, display: 'inline-block', margin: 24 }}>← На главную</Link>
      {/* Fixed video */}
      <div style={{ position: 'fixed', top: 24, left: '50%', transform: 'translateX(-50%)', zIndex: 10, width: 480, background: '#f8fafc', borderRadius: 16, boxShadow: '0 4px 32px #0002', padding: 8 }}>
        <iframe
          src={getYoutubeEmbedUrl(video.videoId)}
          width={480}
          height={270}
          style={{ border: 0, borderRadius: 12, width: '100%', maxWidth: 480, display: 'block' }}
          allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
          allowFullScreen
          title="YouTube video player"
          id="yt-iframe"
        />
      </div>
      {/* Контент с отступом сверху под видео */}
      <div style={{ display: 'flex', gap: 32, marginTop: 340, alignItems: 'flex-start', padding: 32 }}>
        {/* Левая колонка: TXT */}
        <div style={{ flex: '0 0 420px', maxWidth: 420, minWidth: 320, background: '#fff', borderRadius: 16, boxShadow: '0 2px 16px #0001', padding: 24, fontFamily: 'JetBrains Mono, Fira Mono, Menlo, monospace', fontSize: 15, color: '#1e293b', border: '1px solid #e5e7eb', height: 'calc(100vh - 380px)', overflow: 'auto', position: 'sticky', top: 340 }}>
          <h2 style={{ fontSize: 18, fontWeight: 700, marginBottom: 12 }}>TXT</h2>
          {txt ? (
            <div
              style={{
                fontFamily: "Georgia, 'Times New Roman', serif",
                fontSize: 15,
                lineHeight: 1.75,
                color: "#1e293b",
              }}
            >
              {(txtParagraphs.length ? txtParagraphs : [txt]).map((p, i, arr) => (
                <p
                  key={`${i}-${p.slice(0, 16)}`}
                  style={{
                    margin: i === arr.length - 1 ? 0 : "0 0 12px",
                    whiteSpace: "pre-wrap",
                    wordBreak: "break-word",
                  }}
                >
                  {p}
                </p>
              ))}
            </div>
          ) : (
            <span style={{ color: "#aaa" }}>Нет TXT</span>
          )}
        </div>
        {/* Вертикальный разделитель */}
        <div style={{ width: 2, background: '#e5e7eb', borderRadius: 1, alignSelf: 'stretch' }} />
        {/* Правая колонка: SRT + Summary */}
        <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', gap: 32 }}>
          {/* SRT */}
          <div style={{ background: '#fff', borderRadius: 16, boxShadow: '0 2px 16px #0001', padding: 24, border: '1px solid #e5e7eb', maxHeight: '60vh', overflowY: 'auto' }}>
            <h2 style={{ fontSize: 18, fontWeight: 700, marginBottom: 12 }}>SRT</h2>
            {/* SRT компонент будет вставлен здесь (VideoSRT) */}
            <VideoSRT srt={srt} />
          </div>
          {/* Summary (если есть) */}
          {summary && (
            <div style={{ background: '#fff', borderRadius: 16, boxShadow: '0 2px 16px #0001', padding: 24, border: '1px solid #e5e7eb' }}>
              <h2 style={{ fontSize: 18, fontWeight: 700, marginBottom: 12 }}>Summary</h2>
              <VideoSummary videoId={video.videoId} subtitleId={video.subtitleId ?? video.id} summary={summary} />
            </div>
          )}
        </div>
      </div>
    </main>
  );
}
