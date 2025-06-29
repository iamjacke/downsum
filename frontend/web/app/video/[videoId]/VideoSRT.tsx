"use client";
import React, { useEffect, useRef, useState } from "react";

function parseSRT(srt: string) {
  return srt.split(/\n{2,}/).map(block => {
    const lines = block.split('\n');
    if (lines.length < 3) return null;
    return {
      index: lines[0],
      time: lines[1],
      text: lines.slice(2).join('\n'),
    };
  }).filter(Boolean);
}

function parseSrtTimecodeToSeconds(tc: string) {
  const [start, end] = tc.split(' --> ');
  function toSec(str: string) {
    const [h, m, s] = str.replace(',', ':').split(':');
    return parseInt(h) * 3600 + parseInt(m) * 60 + parseFloat(s);
  }
  return [toSec(start), toSec(end)];
}

export function VideoSRT({ videoId, srt }: { videoId: string; srt: string | null }) {
  const [currentTime, setCurrentTime] = useState(0);
  const srtRefs = useRef<(HTMLDivElement | null)[]>([]);
  const [activeSrtIdx, setActiveSrtIdx] = useState(-1);

  // YouTube time polling
  useEffect(() => {
    if (!srt) return;
    let timer: NodeJS.Timeout;
    function poll() {
      const iframe = document.getElementById('yt-iframe') as HTMLIFrameElement | null;
      if (iframe && iframe.contentWindow) {
        iframe.contentWindow.postMessage(
          JSON.stringify({ event: 'listening', id: 1 }),
          '*'
        );
        iframe.contentWindow.postMessage(
          JSON.stringify({ event: 'command', func: 'getCurrentTime', args: [] }),
          '*'
        );
      }
      timer = setTimeout(poll, 300);
    }
    poll();
    function onMsg(e: MessageEvent) {
      if (typeof e.data === 'string' && e.data.indexOf('infoDelivery') !== -1) {
        try {
          const d = JSON.parse(e.data);
          if (d.event === 'infoDelivery' && d.info && typeof d.info.currentTime === 'number') {
            setCurrentTime(d.info.currentTime);
          }
        } catch {}
      }
    }
    window.addEventListener('message', onMsg);
    return () => {
      clearTimeout(timer);
      window.removeEventListener('message', onMsg);
    };
  }, [srt]);

  // Вычисление активного блока
  useEffect(() => {
    if (!srt) {
      setActiveSrtIdx(-1);
      return;
    }
    const blocks = parseSRT(srt);
    let idx = -1;
    if (currentTime && Array.isArray(blocks)) {
      for (let i = 0; i < blocks.length; ++i) {
        const [start, end] = parseSrtTimecodeToSeconds(blocks[i].time);
        if (currentTime >= start && currentTime < end) {
          idx = i;
          break;
        }
      }
    }
    setActiveSrtIdx(idx);
  }, [currentTime, srt]);

  // Автоскролл
  useEffect(() => {
    if (activeSrtIdx !== -1 && srtRefs.current[activeSrtIdx]) {
      srtRefs.current[activeSrtIdx]?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }
  }, [activeSrtIdx, currentTime]);

  if (!srt) return <span style={{ color: '#aaa' }}>Нет SRT</span>;
  const blocks = parseSRT(srt);
  return (
    <div style={{ fontFamily: 'JetBrains Mono, Fira Mono, Menlo, monospace', fontSize: 15, color: '#1e293b', maxHeight: 400, overflowY: 'auto' }}>
      {blocks.map((b, i) => {
        const isActive = i === activeSrtIdx;
        return (
          <div
            key={i}
            ref={el => { srtRefs.current[i] = el; }}
            style={{
              marginBottom: 14,
              padding: '8px 0',
              borderBottom: '1px solid #f1f1f1',
              background: isActive ? '#dbeafe' : 'transparent',
              borderRadius: isActive ? 8 : 0,
              boxShadow: isActive ? '0 2px 12px #2563eb22' : 'none',
              transition: 'background 0.2s',
            }}
          >
            <div style={{ color: '#2563eb', fontWeight: 600, fontSize: 13, marginBottom: 2, letterSpacing: 0.5 }}>
              {b.time}
            </div>
            <div style={{ fontSize: 16, color: '#222', marginLeft: 8, whiteSpace: 'pre-line', fontWeight: 500 }}>{b.text}</div>
          </div>
        );
      })}
    </div>
  );
} 