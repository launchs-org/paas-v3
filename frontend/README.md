# 画面(React + Vite)

backend の `/api/v1` を呼ぶ SPA。本番は nginx が配信して、`/api/` を backend へ中継する(`nginx.conf.template`)。

- 開発: `pnpm install && BACKEND_URL=http://127.0.0.1:18190 pnpm dev`
- 確認: `task frontend:check`(型の検査、lint、本番のビルド)
- API を呼ぶ所は `src/api/`。画面は `src/pages/`、部品は `src/components/`。
