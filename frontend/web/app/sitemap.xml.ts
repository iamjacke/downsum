import { NextRequest } from "next/server";

const API_HOST = process.env.API_HOST || "http://localhost:8080";

export async function GET() {
  let urls: string[] = [];
  try {
    const res = await fetch(`${API_HOST}/api/v1/list`, { next: { revalidate: 600 } });
    if (res.ok) {
      const data = await res.json();
      if (Array.isArray(data)) {
        if (typeof data[0] === 'string') {
          urls = data;
        } else if (typeof data[0] === 'object' && data[0].videoId) {
          urls = data.map((v: { videoId: string }) => v.videoId);
        }
      }
    }
  } catch {}
  if (urls.length === 0) {
    urls = ["dQw4w9WgXcQ", "9bZkp7q19f0", "3JZ_D3ELwOQ"];
  }
  const base = "https://downsum.app";
  const xml = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.map(id => `<url><loc>${base}/video/${id}</loc></url>`).join("\n")}\n</urlset>`;
  return new Response(xml, { headers: { "Content-Type": "application/xml" } });
} 