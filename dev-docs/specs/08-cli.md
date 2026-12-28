# 段階 8: API トークンと CLI

状態: 承認済み(2026-12-28。「無期限」と「CLI 用の認可ページ」を求める利用者の返事を受けて直した)
依存: 段階 1〜7

## 目的

画面でできることを、ターミナルと AI(Claude Code など)からできるようにする。形は v2 の `launchs` CLI に合わせる。

## 利用者が決めたこと(2026-12-28)

- コマンドは v2 と同じ一式。`forward` は、runtime に機能が無いので今回は外す。
- トークンの権限は「読み取り」と「全操作」の 2 種類。プロジェクトを絞れて、有効期限を付けられる。
- コードはこのリポジトリの `cli/`。配布は GitHub Releases と `install.sh`。

## 作る順番

1. `backend/api-token`: API トークン(backend と画面)
2. `cli/basic`: CLI の本体とコマンド
3. `cli/guide`: AI 向けの `guide`、`skills`、利用者向けの文書、配布

## 1. API トークン

### トークン

- 形は `lkt_` + 32 バイトの乱数。発行のときに 1 回だけ表示し、DB には SHA-256 と先頭の数文字だけを残す。
- 表 `api_tokens`: 持ち主、名前、ハッシュ、先頭、権限(`read` か `write`)、対象のプロジェクト(空は全部)、期限(空は無期限)、最後に使った時刻、作った時刻、失効した時刻。
- 1 人 20 個まで。期限は 30 日、90 日(既定)、365 日、**無期限**から選ぶ。画面で発行するときも、CLI の認可のときも同じ。

### 認証

- `Authorization: Bearer lkt_…` を受ける。このヘッダーがある要求は、Cookie を見ない。
- ヘッダーの要求は Origin の確認をしない。ブラウザは、他のサイトからこのヘッダーを勝手に付けられない(CORS を許していない)ので、CSRF にならない。
- 失効、期限切れ、持ち主の利用停止は 401。失敗は接続元ごとに回数を制限する。

### できないこと

| 対象 | 読み取り | 全操作 |
|---|---|---|
| 一覧、状態、ログ、使用量の参照(GET) | 可 | 可 |
| 環境変数などの秘密の値の参照(`…/values`) | 不可 | 可 |
| 作成、変更、削除 | 不可 | 可 |
| トークンの発行と失効、パスワード、ログアウト、GitHub の接続、管理者の API | 不可 | 不可 |

- プロジェクトを絞ったトークンは、ほかのプロジェクトを 404 にする。一覧にも出さず、プロジェクトは作れない。
- 管理者がパスワードを再設定したら、その人のトークンをすべて失効させる。本人の変更では残す。

### API と画面

- `GET`、`POST /api/v1/api-tokens`、`DELETE /api/v1/api-tokens/{id}`(ログインした画面からだけ)。`GET /api/v1/auth/me` は、トークンのときに権限、対象、期限も返す。
- アカウントの画面に「API トークン」(発行、一覧、失効)。

### CLI の認可ページ

`launchs login <URL>` がリンクと確認コードを出し、ブラウザで許可すると、CLI が自動でトークンを受け取る。

1. CLI が `POST /api/v1/cli/authorizations`(認証なし)。`device_code`(CLI だけが持つ)、`user_code`(`XXXX-XXXX`)、リンク、期限 10 分を受け取る。
2. 利用者がリンク `/cli-login?code=…` を開く(未ログインならログインしてから戻る)。端末の名前、接続元、確認コードを見て、権限(既定は全操作)、対象のプロジェクト、期限(既定は 90 日、無期限も)を選び、「許可する」か「拒否する」。
3. CLI は `POST /api/v1/cli/authorizations/token` を 3 秒ごとに呼び、許可されたらトークンを受け取る。受け取れるのは 1 回だけ。

- DB には `device_code` のハッシュだけを残し、トークンは受け取りのときに作る(平文を保存しない)。
- 認証の無い 2 つの口は、接続元ごとに回数を制限し、Origin の確認から外す。
- ブラウザの使えない端末でも、リンクを別の機械で開けばよい。画面で発行したトークンを `--token-stdin` で渡す方法も残す。

## 2. CLI

- Go の単一のバイナリ `launchs`。外部の依存は持たない。Linux、macOS、Windows の amd64 と arm64。
- 接続先とトークンは `~/.config/launchs/paas.json`(権限 0600)。v2 の CLI の `config.json` とは分ける。環境変数 `LAUNCHS_URL`、`LAUNCHS_TOKEN` が優先。
- shconn.org のように Cloudflare Access の裏にある場所は、`CF_ACCESS_CLIENT_ID`、`CF_ACCESS_CLIENT_SECRET` があれば、ヘッダーに付けて送る。無いときに Access のログイン画面が返ったら、そう分かるエラーにする。
- `--json`、終了コード(0〜8)、元に戻せない操作は `--yes` が必須、質問で止まらない、は v2 と同じ。
- プロジェクトと部品は、名前でも ID でも指せる。

| コマンド | 操作 |
|---|---|
| `login` `logout` `whoami` | 接続 |
| `projects` | ls、get、create、rename、rm、use |
| `workloads` | ls、get、create、rm、image、scale、stop、start、restart、versions、rollback、logs、usage、history、mount、unmount |
| `workloads env` | ls、set、unset(`.env` のファイルも読む) |
| `volumes` | ls、create、resize、rm |
| `routes` | ls、get、create、add-path、rm-path、rm、alias、access-logs |
| `publish` | ポートの追加とルートの作成をまとめる |
| `templates` | ls、get、apply、status |
| `specs` | ls、get、create、update、launch、apply、versions、restore、rm |
| `jobs` | ls、get、create、run、pause、resume、runs、logs、rm |
| `pipelines` | ls、get、create、run、runs、logs、cancel、rm |
| `builds` | ls、create、rm |
| `quota` | 上限と使用量 |
| `api` | 任意の API |
| `guide` `commands` `help` `skills` | 使い方(3 で作る) |

- サービスは、ワークロードのポートなので、専用のコマンドは作らない。
- `--wait` は、ワークロードの反映、ジョブ、パイプライン、ビルドの終わりを待つ。

## 3. AI 向けと配布

- `guide`(agent、workflows、troubleshooting)、`commands --json`、`skills install`(v2 と同じ置き方)。
- 利用者向けの文書 `docs/cli.md`。アカウントの画面に、インストールの方法と AI に渡す指示。
- タグ `cli-v<版>` で GitHub Actions がビルドし、チェックサム付きで Releases に置く。最初のリリースは、出す前に利用者に確認する。

## 作らないもの

`forward`、GitHub の接続の操作、管理者の操作、イメージの更新だけの権限。

## テスト

- backend: 認証(失効、期限、利用停止、権限、プロジェクトの絞り込み、秘密の値、Origin)を API のテストで。
- CLI: 偽の API に対して、コマンドを通しで実行する(終了コード、JSON、`--yes`、`--wait`、env の合成)。
- 検証用の Talos で、本物の API に対して一通り実行する。
