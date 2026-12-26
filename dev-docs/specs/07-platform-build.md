# 段階 7: 基盤(runtime)でのビルド

状態: 承認済み(2026-12-27。利用者と決めた内容を書いたもの)。到達点 1 は実装済み。「実装で決めた細部」は、利用者の確認がまだ
依存: 段階 3(GitHub 連携)、段階 6(パイプライン)、runtime の段階 14(rootless_build、job の output、image_pull_auth、通信の許可先)と 15(パイプライン)

## 目的

ビルドを、利用者の GitHub Actions から、runtime のパイプラインに移す。イメージは PaaS 側で動かすレジストリ(zot)に置く。テストは引き続き GitHub Actions の役目で、PaaS は CI を持たない。

## 作る順番(2026-12-27、利用者の要望)

1. **到達点 1(実装済み)**: 画面で公開の GitHub のリポジトリの URL、ブランチ、Dockerfile の場所を入れる → fetch、build、push → digest から spec ができる → 起動できる。レジストリ(zot)の配置。
2. 後で: GitHub App の Webhook、古いイメージの掃除、タグ、段階 3 の結び付けからの移し方(下の該当の節は、まだ実装していない)。

到達点 1 では、ビルドは段階 3 の結び付け(GitHub の接続)を使わず、URL だけの「ビルドの登録」にする。GitHub Actions の結び付けには手を付けないので、今までのものは変わらない。Dockerfile の無いリポジトリの自動判定はしない。

## 到達点 1 の形

- API: `GET`、`POST /api/v1/projects/{id}/builds`、`DELETE /api/v1/projects/{id}/builds/{build_id}`。登録すると、すぐ 1 回ビルドする。
- 登録 1 つが、組み込みのパイプライン 1 つ(ID は同じ)。step は保存せず、実行のたびに組み立てる。パイプラインとしての変更と削除は 409。「登録を解除」で消える(作った spec と、動いているものは残る)。
- 同じブランチでもう一度ビルドするには、組み込みのパイプラインの「実行」を押す。
- 成功すると、登録の名前の spec ができる。2 回目からは新しい版を足し、その spec を使って追従するワークロードを入れ替える。
- 受け付ける URL は `https://github.com/<持ち主>/<名前>` だけ。認証の情報を含むものは受け付けない。

## 決まったこと(利用者)

- BuildKit を runtime の job(`profile: rootless_build`、`retries: 0`、`BUILDKITD_FLAGS=--oci-worker-no-process-sandbox`)で動かす。fetch、build、push は別の job で、workspace で渡す。利用者のコードが動く job に秘密を渡さない。
- 組み込みのビルドパイプラインは読み取り専用で、削除できない。秘密を持つ job の args とイメージは上書きできない。利用者のパイプラインで `rootless_build` は使わせない。
- レジストリは PaaS 側で動かす zot。push は PaaS が発行する短命の JWT(docker config の `registrytoken` を秘密のファイルで渡す)で、期限は制限時間+余裕。pull は `image_pull_auth`(ユーザー名とパスワード)を PaaS の token の口で JWT に替える。
- 起動は GitHub App の Webhook(`workflow_run` の成功か `push` を設定で選ぶ)。完了は PaaS が runtime の状態を確かめ、job の output の digest でデプロイする。runtime からの穴は開けない。
- 古いイメージの掃除は最初から。PaaS が使っていないものだけ消し、動作中と巻き戻し先は残す。
- タグは、PaaS の DB だけの論理的な印(組み込みの識別と絞り込み)。
- GitHub Actions でのビルド(段階 3)で作ったものは、黙って動かなくしない。

## 移し方(段階 3 の結び付けの扱い)

- 結び付けに「ビルドする場所」(`build_mode`)を持つ。`actions`(GitHub Actions。段階 3 のまま)か `platform`(この段階)。
- 今ある結び付けは、すべて `actions` のまま。何も変えなければ、今と同じに動く(workflow、知らせ、ghcr.io のイメージ)。
- 利用者が画面で切り替えると `platform` になる。PaaS は、自分が置いた workflow のファイルを消し(同じファイルを使う `actions` の結び付けが他にあれば残す)、選んだ起動の条件を記録して、ブランチの先頭をすぐ 1 回ビルドする。ビルドが成功するまで、今動いているイメージはそのまま動く。
- `actions` に戻すこともできる(workflow を置き直す)。
- 自動判定(Railpack)の結び付けは `actions` だけ(基盤でのビルドは Dockerfile だけ)。
- ghcr.io の古いイメージは、PaaS は消さない(履歴の古い版に戻すのに使う)。
- 基盤でのビルドは、下の設定がそろった PaaS でだけ選べる。そろっていなければ、今と同じ画面のまま。

## ビルドのパイプライン

ビルドの登録(到達点 1)ごと、後には結び付けごとに、読み取り専用のパイプラインを 1 つ持つ(段階 6 の一覧、実行の画面、中止、ログをそのまま使う)。名前は登録の名前で、画面に「組み込み」と出す。定義は保存せず、実行のたびに PaaS が組み立てる。削除と変更は 409。「実行」は、ブランチの今の先頭をビルドする。登録を解除すると消える。

| step | イメージ(既定。環境変数で変えられる) | 持つ秘密 | 仕事 |
|---|---|---|---|
| fetch | `alpine/git` | なし(公開のリポジトリだけ) | 指定の commit を取って `/workspace/src` に置く |
| build | `moby/buildkit:rootless`(`profile: rootless_build`) | なし | Dockerfile でビルドして、OCI の形で `/workspace/out/image` に置く。利用者のコードが動くのはここだけ |
| push | `gcr.io/go-containerregistry/crane:debug` | push の JWT(秘密のファイル) | `out` に symbolic link が無いことを確かめて push し、digest を output に書く |

- すべて `retries: 0`。workspace は実行のたびに作って消える。
- script は `backend/src/platformbuild/builder/` に置き、起動の引数として渡す(専用のイメージは作らない。後で別のリポジトリのイメージに分けられるように、イメージの名前は環境変数にする)。
- commit、フォルダ、Dockerfile のパス、イメージの名前は、環境変数で渡し、script の文字列に埋め込まない。
- build の step の大きさは `BUILD_CPU_MILLIS`(既定 1000 = 1 コア)、`BUILD_MEMORY_MB`(既定 2048)。利用者の上限には、ほかのパイプラインと同じに数える。

## 起動

- GitHub App の Webhook: `POST /api/v1/github/app/webhook`。`X-Hub-Signature-256` を確かめる(違えば 401)。
- `push` を選んだ結び付け: `ref` が結び付けのブランチの push(削除は除く)。
- `workflow_run` を選んだ結び付け: `action=completed`、`conclusion=success`、ブランチが一致し、実行したのが同じリポジトリ(fork でない)で、`pull_request` でないもの。workflow の名前を指定すれば、それだけ。
- 同じ commit は、自動では 1 度だけビルドする。ビルド中に次の commit が来たら、いちばん新しい 1 つだけを覚えて、終わった後にビルドする。
- 画面の「今すぐビルド」は、同じ commit でもビルドする。
- 自動更新がオフの結び付けは、知らせが来てもビルドしない(手で押せばビルドして入れ替える)。
- 基盤でのビルドを選べるのは、GitHub の接続の利用者がそのリポジトリに push できる場合だけ。

### GitHub App の登録(運用者)

1. GitHub の Settings → Developer settings → GitHub Apps → New。
2. Webhook URL: `<PaaS の公開の https の origin>/api/v1/github/app/webhook`。Webhook secret を決める。
3. Repository permissions: Contents = Read-only、Actions = Read-only。Subscribe to events: Push、Workflow run。
4. 作った後の slug と secret を `GITHUB_APP_SLUG`、`GITHUB_APP_WEBHOOK_SECRET` に入れる。
5. 利用者は、画面の「GitHub App を入れる」から、対象のリポジトリに入れる。

リポジトリの取得は公開のリポジトリを匿名で行うので、App の秘密鍵は使わない(非公開は段階 3 と同じく保留)。

## レジストリと認証

- zot を PaaS の側で動かす(`deploy/registry/`)。認証は bearer(PaaS の公開鍵の証明書を渡す)。匿名では何もできない。
- リポジトリ名は `<プロジェクトの ID>/<ビルドの登録の ID>`。
- push: ES256 の JWT。`access` はそのリポジトリの `pull,push` だけ。期限は、パイプラインの制限時間+10 分。
- pull: Spec を送るときに、PaaS が `image_pull_auth` を足す。足すのは、イメージが「送り先のプロジェクト」の下を指すときだけ。ユーザー名は `p-<プロジェクトの ID>`、パスワードは暗号化の鍵から作る HMAC(保存しない)。
- token の口: `GET /api/v1/registry/token`(Basic 認証)。そのプロジェクトの下の `pull` だけを、5 分の JWT で返す。
- runtime に送るイメージは、常に digest の形(`<pull の名前>/<リポジトリ>@sha256:…`)。runtime の API 側はレジストリに問い合わせない。

### 設定(すべてそろうと、基盤でのビルドが選べる)

| 環境変数 | 中身 |
|---|---|
| `REGISTRY_PUSH_HOST` | build の job から見た zot の名前(例: `paas-registry.paas.svc:5000`) |
| `REGISTRY_PULL_HOST` | ノードから見た zot の名前(例: `localhost:30501`) |
| `REGISTRY_API_URL` | backend から zot を呼ぶ URL(掃除に使う) |
| `REGISTRY_INSECURE` | push を HTTP で行うなら `true` |
| `REGISTRY_TOKEN_KEY` | 署名の鍵(EC P-256 の PEM を base64 にしたもの。秘密) |
| `GITHUB_APP_SLUG`、`GITHUB_APP_WEBHOOK_SECRET` | 上の App |

ほかに、zot の `realm` は `<PaaS の URL>/api/v1/registry/token`(ノードから届くこと)、runtime の運用者は `EGRESS_ALLOWED_DESTINATIONS` に zot を足し、ノードの準備(node-setup)を入れる。

## デプロイ

- パイプラインが成功したら、push の step の output(`sha256:…`。形を確かめる)を読む。
- 最初のビルド: 段階 3 と同じに、ボリューム、ワークロード、ルートを作る。
- 2 回目から(自動更新がオン): spec に新しい版を足す(起動中のワークロードは追従する)。
- 失敗したら、結び付けは失敗(ビルド)になり、画面から実行のログを開ける。動いているイメージは変わらない。

## 掃除

- PaaS が push したイメージを記録する。1 時間ごとに、次のどれにも当たらないものを zot から消す(manifest を digest で削除し、中身は zot の GC が消す)。
  - 各ワークロードの、今の版と、新しい方から `REGISTRY_KEEP`(既定 5)版が指す
  - 各 spec の今の版が指す
  - その結び付けの、新しい方から `REGISTRY_KEEP` 個
- ビルドが実行中の結び付けは、その回は掃除しない。
- 消したイメージを指す古い版に「戻す」のは 409(理由を出す)。

## タグ

- パイプラインにタグ(PaaS の DB だけ。5 個まで、各 20 文字まで)を付けられる。一覧で絞り込める。
- 組み込みには「組み込み」が付く。利用者は「組み込み」を付けられない。

## 受け入れ条件

- 今ある結び付けは、切り替えるまで段階 3 と同じに動く。
- Webhook の署名が違えば何も起きない。fork の workflow_run ではビルドしない。同じ commit の知らせが重なっても 1 回。
- 秘密(push の JWT、pull のパスワード、Webhook の secret)が、ログ、エラー、応答、利用者のコードが動く job に出ない。
- token の口は、他のプロジェクトのリポジトリと push を許さない。
- 組み込みのパイプラインは、変更も削除もできない。
- 本物の zot と BuildKit と runtime で、ビルド → push → digest でデプロイが通る。

## やらないこと

- Railpack(自動判定)の基盤でのビルド、非公開のリポジトリ、ビルドのキャッシュ、起動時の args の上書き、イメージの署名。
- builder 専用のイメージと、そのリポジトリ。
- GitHub App の登録そのもの、本番(Talos)への zot の配備。

## 実装で決めた細部

- レジストリは `deploy/registry/apply.sh` でクラスタに入れる(namespace `paas-registry`、NodePort 30501)。鍵は無ければ作り、backend に渡す値を `paas.env` に書く。
- token の口は、containerd が先に送る `POST` に 405 を返す(403 だと `GET` に切り替えないので、Origin の確認から外した)。
- tag は commit の ID。push の job は、`out` に symbolic link があれば止める(build の job のコードが、push の job の秘密のファイルを指せないように)。
- ビルドの step のイメージは、確かめた版の digest に固定した。
- 成功したビルドを spec やワークロードに反映できないときは、理由を登録の `publish_error` に出し、30 秒から倍々に間隔を空けて、5 回まで試す。反映済みのワークロードには重ねて送らない。
- 確かめたこと(2026-12-27、手元の k3s。runtime は origin/main): 本物の zot(v2.1.24)、BuildKit(v0.35.2)、crane で、公開のリポジトリのビルド → push → spec → 起動まで。zot は匿名の要求と、他のリポジトリへの push、期限切れの token を断る。BuildKit は `registrytoken` をそのまま送る。
- 確かめていないこと: Talos(AppArmor、Longhorn、複数ノード)、大きいイメージ(build の job のディスクと、workspace の 2 GiB)、https の realm。
