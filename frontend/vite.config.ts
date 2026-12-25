import { fileURLToPath, URL } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  // 開発のときは /api を backend へ中継する(本番は配信のサーバーが中継する)
  server: { proxy: { '/api': process.env.BACKEND_URL ?? 'http://127.0.0.1:18191' } },
})
