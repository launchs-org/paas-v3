---
name: launchs
description: launchs(アプリをコンテナで動かして、インターネットに公開するサービス)を、`launchs` CLI で操作する。アプリのデプロイ、公開(URL)、環境変数の変更、イメージの更新、台数の変更、ログやエラーの調査、ボリューム、テンプレート、ジョブ、パイプライン、GitHub のリポジトリからのビルドを頼まれたときに使う。Use when the user asks to deploy, publish, configure or debug an app running on launchs.
---

# launchs CLI(AI エージェント向け)

launchs の操作は、`launchs` コマンドで行う。利用者は、インフラの知識が無いかもしれない。専門用語は短く説明し、返事は利用者の言葉で書く。

## 守ること(最初に)

1. **結果は `--json` で受け取る**。失敗は、標準エラーの `{"error":{"kind","message","exitCode"}}` と終了コードで分かる。
2. **元に戻せない操作(削除)は、実行の前に、必ず利用者に確認する**。確認が取れるまで `--yes` を付けない。対象: `projects rm`、`workloads rm`、`volumes rm`、`routes rm`、`routes rm-path`、`specs rm`、`jobs rm`、`pipelines rm`、`builds rm`、`launchs api DELETE …`。
3. **秘密を、会話にも、ファイルにも、コミットにも書かない**。API トークン(`lkt_…`)、環境変数の値、テンプレートが作ったパスワード。`workloads env ls --show` は、利用者が値を見たいと言ったときだけ使う。
4. どのプロジェクトか、どのイメージかが分からないときは、推測せず利用者に聞く。変える前に、何をするかを短く説明する。
5. ログインは利用者にしてもらう。`launchs login <URL>` はリンクを出して待つので、利用者がブラウザで許可する。**トークンの値を聞き出さない**。

## 準備

```bash
launchs version
launchs whoami --json     # ログインしているか。権限(read/write)と期限も分かる
launchs projects ls --json
```

終了コード 3 は、ログインしていないか、トークンの権限が足りない。`kind` が `cloudflare_access` なら、環境変数 `CF_ACCESS_CLIENT_ID` と `CF_ACCESS_CLIENT_SECRET` が要る(値は利用者が設定する)。

## くわしく

- 作業の手順: `launchs guide workflows`(このスキルでは `references/workflows.md`)
- 困ったとき: `launchs guide troubleshooting`(`references/troubleshooting.md`)
- コマンドの一覧(機械向け): `launchs commands --json`
