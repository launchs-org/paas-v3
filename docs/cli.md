# コマンドラインから操作する(CLI)

`launchs` コマンドで、画面の主な操作をターミナルからできます。Claude Code などの AI にも任せられます。

## 入れる

Linux と macOS:

```sh
curl -fsSL https://github.com/launchs-org/paas-v3/releases/latest/download/install.sh | sh
```

Windows は、[Releases](https://github.com/launchs-org/paas-v3/releases) の zip を取り、`launchs.exe` を PATH の通った場所に置きます。
v2 の CLI も同じ名前 `launchs` なので、入れると置き換わります(設定のファイルは別です)。

## ログインする

```sh
launchs login https://<あなたの launchs>
```

表示されたリンクをブラウザで開き、確認コードが同じことを確かめて「許可する」を押します。権限(全ての操作 / 読み取り専用)、対象のプロジェクト、期限(30 日、90 日、1 年、無期限)を選べます。ターミナルの無い機械では、リンクを手元のブラウザで開けます。

画面の「アカウント」で発行したトークンを使うこともできます。

```sh
launchs login https://<あなたの launchs> --token-stdin < token.txt
```

CI や AI には、環境変数 `LAUNCHS_URL` と `LAUNCHS_TOKEN` で渡します。保存したトークンは `~/.config/launchs/paas.json`(本人だけが読める)にあります。失効は画面の「アカウント」でします。

### Cloudflare Access の裏にある場合

管理者が Access の service token を発行し、そのポリシーで許可したうえで、環境変数に入れます。

```sh
export CF_ACCESS_CLIENT_ID=…
export CF_ACCESS_CLIENT_SECRET=…
```

## 使う

```sh
launchs projects use my-app
launchs workloads create web --image nginxinc/nginx-unprivileged:1.29-alpine --port 8080 --wait
launchs publish web
launchs workloads logs web
launchs help
```

すべてのコマンドに `--json` があります。削除は `--yes` を付けないと実行されません。

## AI に任せる

```sh
launchs skills install      # Claude Code のスキルを入れる
launchs guide               # ほかの AI には、最初にこれを読ませる
```

## できないこと

手元のポートをアプリにつなぐ(`forward`)、GitHub の接続、管理者の操作は、CLI ではできません。
