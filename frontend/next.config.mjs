/** @type {import('next').NextConfig} */
const nextConfig = {
  // 単独で動かせる形で出力する(本番のイメージを小さくする)
  output: "standalone",
  poweredByHeader: false,
  // 開発サーバーに、127.0.0.1 のブラウザからつなぐことを許す(Playwright と手元の確認用)
  allowedDevOrigins: ["127.0.0.1"],
  async headers() {
    return [
      {
        source: "/(.*)",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          { key: "X-Frame-Options", value: "SAMEORIGIN" },
        ],
      },
    ]
  },
}

export default nextConfig
