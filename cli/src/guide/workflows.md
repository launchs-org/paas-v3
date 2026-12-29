# よくある作業の手順

以下は `--project <名前>` を省いている。`launchs projects use <名前>` で決めるか、毎回付ける。

## 公開されたイメージのアプリを、インターネットに公開する

```bash
launchs workloads create web --image nginxinc/nginx-unprivileged:1.29-alpine --port 8080 --wait --json
launchs publish web --json          # 出力の url が公開の URL
```

- `--port` は、コンテナの中でアプリが待っている番号。
- 公開できるのは HTTP のアプリだけ。
- 大きさは `--size small|medium|large`(0.25 コア・256 MB / 0.5 コア・512 MB / 1 コア・1024 MB)。

## 公開の GitHub のリポジトリから動かす

```bash
launchs builds create my-app https://github.com/持ち主/名前 --branch main --method railpack --port 8080 --publish --wait
launchs specs ls --json             # ビルドの結果は、同じ名前の spec になる
launchs specs launch my-app my-app --wait
```

`--method` は、Dockerfile があれば `dockerfile`、無ければ `railpack`。非公開のリポジトリは使えない。

## 環境変数を変える

```bash
launchs workloads env ls web
launchs workloads env set web LOG_LEVEL=debug --wait
launchs workloads env set web --file .env --secret --wait
launchs workloads env unset web LOG_LEVEL --wait
```

指定しなかった変数は、そのまま残る。パスワードや鍵は `--secret` を付ける。

## イメージ、台数、大きさを変える

```bash
launchs workloads image web nginxinc/nginx-unprivileged:1.29 --wait   # タグは毎回違うものにする
launchs workloads scale web 2 --wait
launchs workloads resize web --size medium --wait
launchs workloads rollback web 3 --wait                               # 版は launchs workloads versions web
```

## データを残す

```bash
launchs volumes create data 1024                  # MB。1024 の倍数
launchs workloads mount web data /data --wait
```

## 調べる

```bash
launchs workloads get web --json        # status、problems
launchs workloads logs web --tail 200
launchs routes access-logs web --range 24h --status 5xx
launchs quota
```

## テンプレート、ジョブ、パイプライン

```bash
launchs templates ls
launchs templates get redis --json                       # 入力する値(variables)
launchs templates apply redis my-redis --wait
launchs jobs create backup my-spec --command "sh backup.sh" --cron "0 3 * * *"
launchs jobs run backup --wait
launchs jobs logs backup
launchs pipelines run my-pipeline --wait
launchs pipelines logs my-pipeline build
```

## 専用のコマンドが無い操作

```bash
launchs api GET /projects
launchs api PATCH /projects/<id>/workloads/<id> --data '{"health_check":{"readiness":{"type":"tcp","port":"http"}}}'
```
