# 計画

最終更新: 2026-12-25 09:10 JST

## 目指すもの

1. v2 と同じことができる。細かい仕様は、ここに書いていない限り v2 に合わせる。
2. プログラミング初心者が、説明書を読まずに最初のワークロードを公開できる。
3. Kubernetes には触らない。コンテナに関わることは、すべて runtime の API で行う。
4. runtime で実現できないものは、作らずに保留にする(下の「保留」)。

## 画面

`design/` の見本が正(Claude Design の書き出し。`Main.dc.html` に全部の画面と動きがある)。色、文字、部品、文言をそのまま使う。
プロジェクトの中は、ワークロード、ボリューム、サービス、ルート、ジョブ、ログ、設定のタブで分ける。

## 全体の形

```
ブラウザ → frontend(Next.js) → backend(Go) → runtime の API
                                   └→ PostgreSQL(PaaS の DB)
GitHub Actions(利用者のリポジトリ) → backend(OIDC で完了の知らせ)
```

- 画面の「プロジェクト」1 つが、runtime の Tenant 1 つ。
- 状態、ログ、履歴は runtime が正。PaaS の DB には写さず、読むたびに聞く。
- runtime の鍵は backend だけが持つ。

## 作る順番

| 段階 | 中身 | 仕様 |
|---|---|---|
| 1 | backend の土台: 認証、プロジェクト、上限、runtime との接続、ワークロード、ボリューム、サービス、ルート、ログ、テンプレート | `specs/01-backend.md` |
| 2 | frontend: 見本のとおりの画面(段階 1 の API を使う) | `specs/02-frontend.md` |
| 3 | GitHub 連携: 利用者のリポジトリの GitHub Actions でビルドし、push で入れ替える | `specs/03-github.md` |
| 4 | ジョブ(手で、日時を決めて、くり返し)、管理者の画面 | `specs/04-jobs-admin.md` |

## 今の状態(2026-12-25)

段階 1 〜 4 は実装して、ブランチ `dev/backend` にまとめた(main にはまだ何も無い)。`task check`、`task frontend:check`、画面の自動操作のテストが通っている。

残っていること:

- 本物の GitHub での確認(OAuth App の登録が要る。偽の GitHub でのテストは通っている)。
- 本番に近い環境への配置(マニフェスト、https、公開のドメイン)。
- 手元の環境では、公開 URL のリンクがそのままでは開かない(入口が 80 番でなく 18084 番のため。`http://<名前>-run.localtest.me:18084/` なら開く)。

## 保留

| もの | 理由 |
|---|---|
| 1024 MB の倍数でない容量 | runtime の Volume は GiB 単位。画面と API は MB で受け、倍数でなければ 400 で断る |
| アクセスログ | runtime が集めていない。画面のタブは出すが「まだ使えません」と書く |
| CPU とメモリの使用量 | runtime に無い |
| 非公開のイメージ、非公開のリポジトリ | runtime の `image_pull_auth` が未実装 |
| 独自ドメイン | runtime が証明書を扱わない |
| HTTP 以外のポートへの手元からの接続 | runtime に無い |
| API トークン、CLI、webhook のトークン | 利用者の指示で後にする |

### 保留(テンプレート)

runtime の利用者のコンテナの制限で動かせないため、v2 の 16 個のうち次の 3 つを一覧から外した(定義は `backend/src/template/templates/` に残してあり、runtime が対応したら使える)。

| テンプレート | 理由 |
|---|---|
| grafana | ボリュームの所有グループ(`fsGroup` 472)の指定が要るが、runtime に無い |
| n8n | 同上(`fsGroup` 1000) |
| nginx | バイナリのファイル(favicon.gif)を置く必要があるが、runtime の `files` は UTF-8 のテキストだけ |
