# 画面(Next.js)のイメージ。ビルドで単独で動かせる形(standalone)にして、Node で動かす。
FROM node:24-slim AS build
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
RUN corepack enable
# 依存だけを先に入れる(ソースが変わっても、依存の層を使い回すため)
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm run build

FROM node:24-slim AS run
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0
COPY --from=build /app/.next/standalone ./
COPY --from=build /app/.next/static ./.next/static
# 非 root で動かす(node イメージの node ユーザー)
USER node
EXPOSE 3000
# /api は、起動のときの環境変数 BACKEND_URL の backend へ中継する
CMD ["node", "server.js"]
