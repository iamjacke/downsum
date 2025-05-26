import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { viteStaticCopy } from 'vite-plugin-static-copy';
import { fileURLToPath } from 'url';
import { dirname, resolve } from 'path';
import fs from 'fs/promises';
import path from "path";

const __dirname = dirname(fileURLToPath(import.meta.url));

export default defineConfig({
  base: './',
  plugins: [
    react(),
    viteStaticCopy({
      targets: [
        { src: 'manifest.json', dest: '.' },
        { src: 'icon.png', dest: '.' }
      ]
    }),
    {
      name: 'rename-index-to-popup',
      closeBundle: async () => {
        const from = resolve(__dirname, '../extension/index.html');
        const to = resolve(__dirname, '../extension/popup.html');
        try {
          await fs.rename(from, to);
          console.log("✅ Renamed index.html → popup.html");
        } catch (err) {
          console.warn("⚠️ Could not rename index.html → popup.html:", err);
        }
      }
    }
  ],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./"),
    },
  },
  build: {
    outDir: '../extension',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        popup: resolve(__dirname, 'index.html')
      },
      output: {
        entryFileNames: 'script.js',
        assetFileNames: 'style.css',
        chunkFileNames: 'chunks/[name]-[hash].js'
      }
    }
  }
});