"use client";
import React, { useEffect, useRef, useState } from "react";
import ReactMarkdown from "react-markdown";

const API_HOST = process.env.NEXT_PUBLIC_API_HOST || "http://localhost:8080";

function parseSRT(srt: string) {
  // Простой парсер SRT для форматирования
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
  // "00:00:00,160 --> 00:00:06,480" => [0.16, 6.48]
  const [start, end] = tc.split(' --> ');
  function toSec(str: string) {
    const [h, m, s] = str.replace(',', ':').split(':');
    return parseInt(h) * 3600 + parseInt(m) * 60 + parseFloat(s);
  }
  return [toSec(start), toSec(end)];
}

export function VideoTabs({ videoId, summary }: { videoId: string; summary?: string }) {
  // tab по умолчанию статично, чтобы SSR/CSR совпадали
  const [tab, setTab] = React.useState<'txt' | 'srt' | 'summary'>('txt');
  const [txt, setTxt] = React.useState<string | null>(null);
  const [srt, setSrt] = React.useState<string | null>(null);
  const [sum, setSum] = React.useState<string | null>(summary ?? null);
  const [loading, setLoading] = React.useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const srtRefs = useRef<(HTMLDivElement | null)[]>([]);
  const [activeSrtIdx, setActiveSrtIdx] = useState(-1);

  // Считать tab из URL только на клиенте
  useEffect(() => {
    function getTabFromUrl(): 'txt' | 'srt' | 'summary' {
      const params = new URLSearchParams(window.location.search);
      const tab = params.get('tab');
      if (tab === 'txt' || tab === 'srt' || tab === 'summary') return tab;
      return 'txt';
    }
    setTab(getTabFromUrl());
  }, []);

  // Синхронизировать tab с URL при изменении tab
  useEffect(() => {
    if (typeof window === 'undefined') return;
    const params = new URLSearchParams(window.location.search);
    if (params.get('tab') !== tab) {
      params.set('tab', tab);
      const newUrl = `${window.location.pathname}?${params.toString()}`;
      window.history.replaceState(null, '', newUrl);
    }
  }, [tab]);

  React.useEffect(() => {
    if (tab === 'txt' && txt === null) {
      setLoading(true);
      const url = `${API_HOST}/api/v1/view/${videoId}/txt`;
      fetch(url)
        .then(r => r.ok ? r.text() : '')
        .then(setTxt)
        .finally(() => setLoading(false));
    }
    if (tab === 'srt' && srt === null) {
      setLoading(true);
      const url = `${API_HOST}/api/v1/view/${videoId}/srt`;
      fetch(url)
        .then(r => r.ok ? r.text() : '')
        .then(setSrt)
        .finally(() => setLoading(false));
    }
    if (tab === 'summary' && sum === null) {
      setLoading(true);
      const url = `${API_HOST}/api/v1/view/${videoId}/summary`;
      fetch(url)
        .then(r => r.ok ? r.text() : '')
        .then(setSum)
        .finally(() => setLoading(false));
    }
    // eslint-disable-next-line
  }, [tab, videoId]);

  // --- YouTube time polling for SRT sync ---
  useEffect(() => {
    if (tab !== 'srt') return;
    let timer: NodeJS.Timeout;
    function poll() {
      const iframe = document.getElementById('yt-iframe') as HTMLIFrameElement | null;
      if (iframe && iframe.contentWindow) {
        console.log('[YT SYNC] Sending listening event');
        iframe.contentWindow.postMessage(
          JSON.stringify({ event: 'listening', id: 1 }),
          '*'
        );
        console.log('[YT SYNC] Sending getCurrentTime command');
        iframe.contentWindow.postMessage(
          JSON.stringify({ event: 'command', func: 'getCurrentTime', args: [] }),
          '*'
        );
      } else {
        console.log('[YT SYNC] iframe or contentWindow not ready');
      }
      timer = setTimeout(poll, 300);
    }
    poll();
    function onMsg(e: MessageEvent) {
      if (typeof e.data === 'string' && e.data.indexOf('infoDelivery') !== -1) {
        try {
          const d = JSON.parse(e.data);
          if (d.event === 'infoDelivery' && d.info && typeof d.info.currentTime === 'number') {
            console.log('[YT SYNC] Got currentTime:', d.info.currentTime);
            setCurrentTime(d.info.currentTime);
          } else {
            console.log('[YT SYNC] Got infoDelivery but no currentTime:', d);
          }
        } catch (err) {
          console.log('[YT SYNC] Error parsing message:', err, e.data);
        }
      } else {
        // console.log('[YT SYNC] Ignored message', e.data);
      }
    }
    window.addEventListener('message', onMsg);
    return () => {
      clearTimeout(timer);
      window.removeEventListener('message', onMsg);
    };
  }, [tab]);

  // --- Автоматическое переключение на SRT при клике на iframe ---
  useEffect(() => {
    function handleIframeClick() {
      setTab('srt');
    }
    const iframe = document.getElementById('yt-iframe');
    if (iframe) {
      iframe.addEventListener('focus', handleIframeClick);
      iframe.addEventListener('click', handleIframeClick);
    }
    return () => {
      if (iframe) {
        iframe.removeEventListener('focus', handleIframeClick);
        iframe.removeEventListener('click', handleIframeClick);
      }
    };
  }, []);

  // --- Новый useEffect: вычисление активного блока SRT ---
  useEffect(() => {
    if (tab !== 'srt' || !srt) {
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
  }, [currentTime, srt, tab]);

  // --- Новый useEffect: автоскролл к активному блоку ---
  useEffect(() => {
    if (tab === 'srt' && activeSrtIdx !== -1 && srtRefs.current[activeSrtIdx]) {
      srtRefs.current[activeSrtIdx]?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }
  }, [activeSrtIdx, tab, currentTime]);

  // --- Стили ---
  const tabBarStyle: React.CSSProperties = {
    display: 'flex',
    gap: 0,
    marginBottom: 0,
    borderRadius: 10,
    overflow: 'hidden',
    boxShadow: '0 1px 6px #0001',
    background: '#f3f4f6',
    border: '1px solid #e5e7eb',
    marginTop: 24,
    width: 'fit-content',
    minWidth: 0,
  };
  const tabBtn = (active: boolean): React.CSSProperties => ({
    flex: '0 0 auto',
    minWidth: 70,
    padding: '6px 0',
    fontSize: 13,
    fontWeight: active ? 700 : 500,
    color: active ? '#2563eb' : '#555',
    background: active ? '#fff' : 'transparent',
    border: 'none',
    outline: 'none',
    cursor: active ? 'default' : 'pointer',
    boxShadow: active ? '0 1px 4px #2563eb22' : 'none',
    borderBottom: active ? '2px solid #2563eb' : '2px solid transparent',
    borderRadius: 8,
    margin: '0 2px',
    transition: 'all 0.18s',
    letterSpacing: 0.2,
  });
  const contentBox: React.CSSProperties = {
    minHeight: 220,
    background: '#fff',
    borderRadius: 18,
    boxShadow: '0 2px 16px #0001',
    padding: 36,
    fontSize: 18,
    fontFamily: 'Inter, Poppins, Segoe UI, Arial, sans-serif',
    marginTop: 0,
    marginBottom: 32,
    lineHeight: 1.7,
    color: '#222',
    overflowX: 'auto',
  };
  // ---

  // --- TXT ---
  function splitParagraphs(text: string) {
    return text
      .replace(/\r\n/g, "\n")
      .split(/\n{2,}/)
      .map((p) => p.trim())
      .filter(Boolean);
  }

  function renderTXT(txt: string) {
    const paragraphs = splitParagraphs(txt);
    const blocks = paragraphs.length ? paragraphs : [txt];
    return (
      <div
        style={{
          background: "#f8fafc",
          borderRadius: 12,
          padding: 32,
          overflowX: "auto",
          fontSize: 16,
          fontFamily: "Georgia, 'Times New Roman', serif",
          color: "#1e293b",
          margin: 0,
          border: "1px solid #e5e7eb",
          boxShadow: "0 1px 8px #0001",
          lineHeight: 1.75,
          letterSpacing: 0.2,
        }}
      >
        {blocks.map((p, i) => (
          <p
            key={`${i}-${p.slice(0, 16)}`}
            style={{
              margin: i === blocks.length - 1 ? 0 : "0 0 16px",
              whiteSpace: "pre-wrap",
              wordBreak: "break-word",
            }}
          >
            {p}
          </p>
        ))}
      </div>
    );
  }

  // --- SRT форматирование ---
  function renderSRT(srt: string) {
    const blocks = parseSRT(srt);
    return (
      <div style={{ fontFamily: 'JetBrains Mono, Fira Mono, Menlo, monospace', fontSize: 15, color: '#1e293b', maxHeight: 600, overflowY: 'auto' }}>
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

  // --- Summary markdown ---
  function renderSummary(sum: string) {
    return (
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
      >{sum}</ReactMarkdown>
    );
  }

  return (
    <div style={{ maxWidth: 1200, margin: '40px auto', background: '#f8fafc', borderRadius: 32, boxShadow: '0 8px 48px #0002', padding: 48 }}>
      <div style={tabBarStyle}>
        <button onClick={() => setTab('txt')} style={tabBtn(tab === 'txt')}>TXT</button>
        <button onClick={() => setTab('srt')} style={tabBtn(tab === 'srt')}>SRT</button>
        <button onClick={() => setTab('summary')} style={tabBtn(tab === 'summary')}>Summary</button>
      </div>
      <div style={contentBox}>
        {tab === 'txt' && (loading ? 'Загрузка...' : (txt ? renderTXT(txt) : <span style={{ color: '#aaa' }}>Нет TXT</span>))}
        {tab === 'srt' && (loading ? 'Загрузка...' : (srt ? renderSRT(srt) : <span style={{ color: '#aaa' }}>Нет SRT</span>))}
        {tab === 'summary' && (loading ? 'Загрузка...' : (
          sum ? renderSummary(sum) : <button onClick={() => window.alert('Not implemented')} style={{padding:'16px 32px',fontSize:18,borderRadius:8,background:'#2563eb',color:'#fff',border:'none',fontWeight:600,boxShadow:'0 2px 8px #2563eb22',cursor:'pointer'}}>Generate</button>
        ))}
      </div>
    </div>
  );
} 
