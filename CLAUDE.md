# launchs PaaS(v3)

runtime(github.com/launchs-org/runtime)の上で動く PaaS。計画は `dev-docs/plan.md`、段階ごとの仕様は `dev-docs/specs/`、画面の見本は `design/`。

## 決まり

- 1 文字の変数名は禁止(レシーバー、引数、テストの引数も)。コメントは日本語で、何をするかに加えて、なぜそうするかも書く。すべての型、関数、パッケージに付ける(テストは除く)。
- 層は controller → service → repository(DB)と runtime(runtime の API)。間は、使う側に置いた interface で結ぶ。値の検証と状態の判断は `model`。
- `src/` は機能ごとのフォルダに分ける(例: `workload/controller`、`workload/service`)。`internal/` は作らない。依存は `NewXxx()` の引数で受け取り、組み立ては `wire.go`。グローバルな状態と `init()` は使わない。テストの偽物は手書き。
- DB は GORM。スキーマは番号付きの SQL(`backend/migration/`)。
- 秘密の値(環境変数の値、設定ファイルの中身、パスワード、鍵、GitHub のトークン)を、ログ、エラーの文、一覧の応答に出さない。DB には暗号化して入れる。
- 利用者が他人のものを指したら、有無にかかわらず 404。
- main に直接 commit、push しない。ブランチは `サービス名/機能名`。`--no-verify` は使わない。
- `.env`、kubeconfig、鍵を commit しない。
- 公開するポートは `127.0.0.1` だけ。
- 画面は `frontend/`(Next.js)。GitHub、ジョブ、管理者の API を呼ぶ所は、`frontend/src/features/{github,jobs,admin}/api.ts` だけ。確認は `task frontend:check`、`task frontend:e2e`。
