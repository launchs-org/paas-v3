# 段階 3: GitHub 連携

最終更新: 2026-12-25 04:15 JST

v2 の仕組みを、そのまま移す(`github/`、`shared/github/`)。

- 利用者が GitHub の OAuth で許可する。トークンは暗号化して持つ。
- 選んだリポジトリのブランチに、`.github/workflows/<ID>-launchs.yml` を commit する。利用者のほかの workflow とは別のファイルなので、同居できる。
- そのブランチへの push で、GitHub Actions がビルドして `ghcr.io` に置く(タグは commit の ID)。Dockerfile か、自動の判定(Railpack)。
- 終わったら workflow が GitHub の OIDC のトークンで backend に知らせる。backend は署名、発行元、`audience`、リポジトリの ID、workflow のパス、ブランチを確かめる。知らせが届かないときのために見回りもする。
- 最初のビルドの後にワークロードを作り、2 回目からは新しい Spec を送る。自動更新は切り替えられる。ビルドの状態と、失敗した手順の名前を画面に出す。
- 公開のリポジトリだけ。非公開は保留。
- テストは偽の GitHub で行う。本物の GitHub には触らない。
