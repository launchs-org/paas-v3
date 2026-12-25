# 画面(React + Vite)のイメージ。ビルドした静的なファイルを nginx が配る。
FROM node:24-slim AS build
WORKDIR /app
RUN corepack enable
# 依存だけを先に入れる(ソースが変わっても、依存の層を使い回すため)
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm run typecheck && pnpm run build

# unprivileged の版は、非 root(uid 101)で動き、/etc/nginx/templates を環境変数で展開する
FROM nginxinc/nginx-unprivileged:1.29-alpine AS run
ENV BACKEND_URL=http://backend:8080
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 3000
