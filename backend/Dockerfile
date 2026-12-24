# backend のイメージ。ステージは build、test、run の 3 つ。
# ベースイメージは、タグと digest の両方で固定する(同じソースから同じイメージを作るため)。

# ビルド用ステージ
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /app
# 依存を先にダウンロードしてキャッシュを効かせる
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build -trimpath -ldflags="-s -w" -o /backend ./src

# テスト用ステージ。通らないイメージを作らせない。DB を使うテスト(dbtest タグ)は、ここでは動かさない。
FROM build AS test
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go vet ./... && go test ./...

# 実行用ステージ(最小構成・非 root)
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS run
COPY --from=test /backend /backend
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 CMD ["/backend", "healthcheck"]
ENTRYPOINT ["/backend"]
