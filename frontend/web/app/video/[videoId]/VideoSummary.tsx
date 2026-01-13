"use client";
import React, { useCallback, useEffect, useState } from "react";
import ReactMarkdown from "react-markdown";
import { SummaryStatus } from "@/types";

const API_HOST = process.env.NEXT_PUBLIC_API_HOST || "http://localhost:8080";
const POLL_INTERVAL_MS = 4000;
const FINAL_STATES = new Set(["completed", "failed", "error"]);

const STATUS_BADGES: Record<string, { label: string; color: string; background: string }> = {
  pending: { label: "В очереди", color: "#92400e", background: "#fef3c7" },
  processing: { label: "Генерируется", color: "#0f766e", background: "#dcfce7" },
  completed: { label: "Готово", color: "#166534", background: "#d1fae5" },
  failed: { label: "Ошибка", color: "#991b1b", background: "#fee2e2" },
  error: { label: "Ошибка", color: "#991b1b", background: "#fee2e2" },
  unknown: { label: "Нет данных", color: "#475569", background: "#f1f5f9" },
};

type VideoSummaryProps = {
  videoId: string;
  subtitleId?: number | null;
  summary: string;
};

type RemoteSummary = {
  id: string;
  status?: string;
  error?: string;
  provider?: string;
  model?: string;
  token_count?: number;
  cost?: number;
  created_at?: string;
  updated_at?: string;
};

type SummaryStatusResponse = {
  summary_id?: string | number;
  status?: string;
  token_count?: number;
  cost?: number;
  processing_time_ms?: number;
  error?: string;
  provider?: string;
  model?: string;
};

export function VideoSummary({ videoId, subtitleId, summary }: VideoSummaryProps) {
  const [currentSummary, setCurrentSummary] = useState(summary);
  const [deleteState, setDeleteState] = useState<"idle" | "deleting" | "deleted">("idle");
  const [error, setError] = useState<string | null>(null);

  const [summaries, setSummaries] = useState<RemoteSummary[]>([]);
  const [listError, setListError] = useState<string | null>(null);
  const [listLoading, setListLoading] = useState(false);
  const [activeSummary, setActiveSummary] = useState<RemoteSummary | null>(null);
  const [pollTargetId, setPollTargetId] = useState<string | null>(null);
  const [summaryStatus, setSummaryStatus] = useState<SummaryStatus | null>(null);
  const [pollError, setPollError] = useState<string | null>(null);

  useEffect(() => {
    setCurrentSummary(summary);
    setDeleteState("idle");
    setError(null);
  }, [summary]);

  useEffect(() => {
    if (!subtitleId) {
      setSummaries([]);
      setActiveSummary(null);
      setPollTargetId(null);
      setSummaryStatus(null);
      setPollError(null);
      setListError("Subtitle ID отсутствует, статус недоступен.");
      setListLoading(false);
      return;
    }
    const controller = new AbortController();
    setListLoading(true);
    setListError(null);
    fetch(`${API_HOST}/api/v1/summaries/subtitle/${subtitleId}`, {
      signal: controller.signal,
    })
      .then(async (res) => {
        if (!res.ok) {
          const fallback = await res.text().catch(() => "");
          throw new Error(fallback || `HTTP ${res.status}`);
        }
        return res.json();
      })
      .then((data) => {
        const list: RemoteSummary[] = Array.isArray(data) ? data : [];
        setSummaries(list);
      })
      .catch((err) => {
        if (err && (err as Error).name === "AbortError") return;
        setListError(err instanceof Error ? err.message : "Не удалось загрузить список summary.");
        setSummaries([]);
      })
      .finally(() => {
        setListLoading(false);
      });
    return () => {
      controller.abort();
    };
  }, [subtitleId, summary]);

  useEffect(() => {
    if (!summaries.length) {
      setActiveSummary(null);
      setPollTargetId(null);
      setSummaryStatus(null);
      return;
    }
    const sorted = [...summaries].sort((a, b) => {
      const aDate = a.updated_at || a.created_at || "";
      const bDate = b.updated_at || b.created_at || "";
      return bDate.localeCompare(aDate);
    });
    const active = sorted.find((entry) => {
      const status = entry.status?.toLowerCase();
      return status && !FINAL_STATES.has(status);
    });
    const target = active || sorted[0] || null;
    setActiveSummary(target);
    setPollTargetId(target?.id ?? null);
    if (target) {
      setSummaryStatus({
        status: target.status,
        error: target.error,
        provider: target.provider,
        model: target.model,
        tokenCount: target.token_count,
        cost: target.cost,
      });
    } else {
      setSummaryStatus(null);
    }
  }, [summaries]);

  useEffect(() => {
    if (!pollTargetId) {
      return;
    }
    let cancelled = false;
    let controller: AbortController | null = null;
    let intervalId: ReturnType<typeof setInterval> | null = null;

    const pollStatus = async () => {
      controller?.abort();
      controller = new AbortController();
      try {
        const res = await fetch(`${API_HOST}/api/v1/summaries/${encodeURIComponent(pollTargetId)}/status`, {
          signal: controller.signal,
        });
        if (!res.ok) {
          const fallback = await res.text().catch(() => "");
          throw new Error(fallback || `HTTP ${res.status}`);
        }
        const data = (await res.json()) as SummaryStatusResponse;
        if (cancelled) return;
        const nextStatus: SummaryStatus = {
          status: data.status,
          tokenCount: data.token_count,
          cost: data.cost,
          processingTimeMs: data.processing_time_ms,
          error: data.error,
          provider: data.provider,
          model: data.model,
        };
        setSummaryStatus(nextStatus);
        setPollError(null);
        if (data.status && FINAL_STATES.has(data.status.toLowerCase())) {
          if (intervalId) {
            clearInterval(intervalId);
            intervalId = null;
          }
        }
      } catch (err) {
        if (cancelled) return;
        if (err instanceof Error && err.name === "AbortError") return;
        setPollError(err instanceof Error ? err.message : "Не удалось получить статус.");
      }
    };

    pollStatus();
    intervalId = setInterval(pollStatus, POLL_INTERVAL_MS);

    return () => {
      cancelled = true;
      controller?.abort();
      if (intervalId) {
        clearInterval(intervalId);
      }
    };
  }, [pollTargetId]);

  const handleDelete = useCallback(async () => {
    if (!currentSummary || deleteState === "deleting") return;
    setDeleteState("deleting");
    setError(null);
    try {
      const res = await fetch(`${API_HOST}/api/v1/view/${encodeURIComponent(videoId)}/summary`, {
        method: "DELETE",
      });
      if (!res.ok) {
        const text = await res.text().catch(() => "");
        throw new Error(text || `HTTP ${res.status}`);
      }
      setCurrentSummary("");
      setDeleteState("deleted");
      setSummaries([]);
      setActiveSummary(null);
      setPollTargetId(null);
      setSummaryStatus(null);
      setPollError(null);
      setListError(null);
    } catch (err) {
      setDeleteState("idle");
      setError(err instanceof Error ? err.message : "Не удалось удалить суммаризацию");
    }
  }, [videoId, currentSummary, deleteState]);

  const isDeleted = deleteState === "deleted";
  const hasContent = Boolean(currentSummary) && !isDeleted;

  const statusKey = (summaryStatus?.status ?? activeSummary?.status ?? "unknown").toLowerCase();
  const badge = STATUS_BADGES[statusKey] ?? STATUS_BADGES.unknown;
  const statusLabel = summaryStatus?.status ?? activeSummary?.status ?? "Нет данных";

  const metricParts = [
    summaryStatus?.tokenCount ? `Токенов: ${summaryStatus.tokenCount}` : null,
    summaryStatus?.cost != null ? `Стоимость: $${summaryStatus.cost.toFixed(2)}` : null,
    summaryStatus?.processingTimeMs ? `Время: ${summaryStatus.processingTimeMs}ms` : null,
  ].filter(Boolean);
  const metricLine = metricParts.join(" · ");

  return (
    <div style={{ fontFamily: 'Inter, Poppins, Segoe UI, Arial, sans-serif', fontSize: 16, color: '#222', lineHeight: 1.7, display: 'flex', flexDirection: 'column', gap: 12 }}>
      {error && (
        <div style={{ color: '#b91c1c', fontSize: 14 }}>
          {error}
        </div>
      )}
      <div style={{ display: 'flex', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap', alignItems: 'flex-start' }}>
        <div style={{ flex: '1 1 0', minWidth: 220 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <span
              style={{
                background: badge.background,
                color: badge.color,
                fontWeight: 600,
                fontSize: 12,
                borderRadius: 999,
                padding: '4px 10px',
              }}
            >
              {badge.label}
            </span>
            <span style={{ fontSize: 12, color: '#475569' }}>
              Summary ID: {activeSummary?.id ?? "—"}
            </span>
          </div>
          <div style={{ fontSize: 13, color: '#475569', marginTop: 4 }}>
            Subtitle ID: {subtitleId ?? "—"} · Статус: {statusLabel}
          </div>
          {metricLine && (
            <div style={{ fontSize: 13, color: '#475569', marginTop: 2 }}>
              {metricLine}
            </div>
          )}
          {listLoading && (
            <div style={{ fontSize: 12, color: '#475569', marginTop: 2 }}>
              Обновляю статус…
            </div>
          )}
          {listError && (
            <div style={{ fontSize: 12, color: '#b91c1c', marginTop: 2 }}>
              {listError}
            </div>
          )}
          {pollError && (
            <div style={{ fontSize: 12, color: '#b91c1c', marginTop: 2 }}>
              {pollError}
            </div>
          )}
        </div>
        <div style={{ display: 'flex', justifyContent: 'flex-end', width: '100%' }}>
          {hasContent && (
            <button
              type="button"
              onClick={handleDelete}
              disabled={deleteState === "deleting"}
              style={{
                border: '1px solid #f87171',
                background: '#fff',
                color: '#dc2626',
                borderRadius: 8,
                padding: '6px 12px',
                fontWeight: 600,
                cursor: deleteState === "deleting" ? 'not-allowed' : 'pointer',
                boxShadow: '0 1px 3px rgba(0,0,0,0.1)',
              }}
            >
              {deleteState === "deleting" ? "Удаляю..." : "Удалить суммаризацию"}
            </button>
          )}
        </div>
      </div>
      {isDeleted && (
        <div style={{ color: '#475569', fontSize: 15 }}>
          Суммаризация удалена и больше не отображается.
        </div>
      )}
      {hasContent && (
        <ReactMarkdown
          components={{
            h1: (props: React.PropsWithChildren<object>) => <h1 style={{fontSize:28,margin:'20px 0 10px',fontWeight:700,color:'#2563eb'}} {...props} />,
            h2: (props: React.PropsWithChildren<object>) => <h2 style={{fontSize:22,margin:'16px 0 8px',fontWeight:600,color:'#2563eb'}} {...props} />,
            h3: (props: React.PropsWithChildren<object>) => <h3 style={{fontSize:18,margin:'12px 0 6px',fontWeight:600,color:'#2563eb'}} {...props} />,
            p: (props: React.PropsWithChildren<object>) => <p style={{margin:'8px 0',fontSize:16,lineHeight:1.7}} {...props} />,
            ul: (props: React.PropsWithChildren<object>) => <ul style={{margin:'8px 0 8px 20px',fontSize:16}} {...props} />,
            ol: (props: React.PropsWithChildren<object>) => <ol style={{margin:'8px 0 8px 20px',fontSize:16}} {...props} />,
            li: (props: React.PropsWithChildren<object>) => <li style={{margin:'4px 0'}} {...props} />,
            code: (props: React.PropsWithChildren<object>) => <code style={{background:'#f3f4f6',borderRadius:4,padding:'2px 6px',fontSize:15}} {...props} />,
            pre: (props: React.PropsWithChildren<object>) => <pre style={{background:'#f3f4f6',borderRadius:8,padding:14,overflowX:'auto',fontSize:15}} {...props} />,
            blockquote: (props: React.PropsWithChildren<object>) => <blockquote style={{borderLeft:'4px solid #2563eb',margin:'10px 0',padding:'6px 14px',background:'#f8fafc',color:'#555'}} {...props} />,
            a: (props: React.PropsWithChildren<object>) => <a style={{color:'#2563eb',textDecoration:'underline'}} {...props} />,
          }}
        >{currentSummary}</ReactMarkdown>
      )}
      {!isDeleted && !currentSummary && (
        <div style={{ color: '#64748b', fontSize: 15 }}>
          Суммаризация пока недоступна.
        </div>
      )}
    </div>
  );
}
