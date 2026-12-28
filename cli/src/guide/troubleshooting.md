# 困ったとき

## 終了コード

| コード | 意味 | すること |
|---|---|---|
| 1 | その他の失敗 | 文を読む |
| 2 | 使い方の間違い(何も送っていない) | `launchs <コマンド> --help` |
| 3 | 認証・権限 | `launchs whoami`。必要なら `launchs login` |
| 4 | 対象が無い | 名前と `--project` を確かめる |
| 5 | いまの状態に合わない(反映中、重複、上限) | `get` で状態を見て、少し待つ。上限は `launchs quota` |
| 6 | つながらない | URL とネットワーク |
| 7 | 待っていた操作が失敗か時間切れ | ログと `get` の `problems` |
| 8 | 入力が不正 | 文を読んで直す |

## 起動しない

1. `launchs workloads get <名前> --json` の `status` と `problems`。
2. `launchs workloads logs <名前> --tail 200`。
3. よくある原因: イメージの名前やタグの間違い、アプリが待つ番号と `--port` の違い、必要な環境変数が無い、メモリが足りない(`workloads resize --memory`)、root でないと動かないイメージ。

## 公開の URL が開かない

- `launchs routes get <名前>` のパスの状態と、届け先のポート。
- アプリが `0.0.0.0` で待っているか(`127.0.0.1` だけだと届かない)。

## Cloudflare Access の裏にある launchs

`kind: cloudflare_access` が出たら、管理者が発行した service token を `CF_ACCESS_CLIENT_ID` と `CF_ACCESS_CLIENT_SECRET` に入れる。
