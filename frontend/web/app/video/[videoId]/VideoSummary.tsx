"use client";
import React from "react";
import ReactMarkdown from "react-markdown";

export function VideoSummary({ summary }: { summary: string }) {
  return (
    <div style={{ fontFamily: 'Inter, Poppins, Segoe UI, Arial, sans-serif', fontSize: 16, color: '#222', lineHeight: 1.7 }}>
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
      >{summary}</ReactMarkdown>
    </div>
  );
} 