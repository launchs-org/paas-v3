# 段階 1: backend の土台

最終更新: 2026-12-25 04:15 JST

v2 の対応する仕様に合わせる。違う所だけをここに書く。

## 構成

- `backend/Dockerfile`、`backend/src/main.go`、`backend/migration/*.sql`、`backend/docs/openapi.yaml`。Go のモジュールは `github.com/launchs-org/paas-v3`。
- サブコマンド: 無し = API サーバー、`migrate` = マイグレーション、`admin create <名前>` = 最初の管理者(パスワードは標準入力)。
- `compose.yaml`(postgres、migrate、backend)と `Taskfile.yml`(up、down、test、lint、check)。backend は `127.0.0.1:18190`、postgres は `127.0.0.1:15440`。
- 設定は環境変数。`DATABASE_URL`、`RUNTIME_URL`、`RUNTIME_API_KEY`、`SECRET_ENCRYPTION_KEY`(base64 で 32 バイト)、`APP_DOMAIN`(公開 URL は `<名前>-run.<APP_DOMAIN>`)、`PUBLIC_ORIGIN`(画面の URL)、`SIGNUP_MODE`(open / invite)。秘密の値と必須の値には既定値を持たせず、無ければ起動しない。
- 登録とログインの前に、Cloudflare Turnstile で人の操作かを確かめる(`TURNSTILE_SITE_KEY` と `TURNSTILE_SECRET_KEY` を両方入れた環境だけ)。画面は `/auth/config` の `turnstile_site_key` で widget を出し、`turnstile_token` を送る。パスワードを確かめる前に断る(403 `verification_failed`)。Cloudflare に確かめられないときは通さない(503)。

## 認証(v2 と違う所)

- v2 は auth を別のコンテナにして JWT を配った。v3 は backend 1 つなので、DB に置くセッションと Cookie にする(`HttpOnly`、`SameSite=Lax`、https なら `Secure`、90 日)。DB にはセッションの値のハッシュだけを入れる。
- 変更の要求は `Origin` が `PUBLIC_ORIGIN` と同じことを確かめる(CSRF)。
- 規則は v2 と同じ: argon2id、12 文字以上、よくあるパスワードの拒否、ユーザー名ごとに 5 回失敗で 15 分ロック、IP ごとの制限、失敗の理由は区別せず同じ 401、招待コード(1 回だけ)、BAN(セッションを全部消す)、パスワードの一時発行と変更の強制、ログイン履歴。

## プロジェクトと上限

- 作ると runtime の Tenant を作る。削除は Tenant の削除を頼み、終わったら行を消す。途中で落ちても続きから進められるようにする(DB に `creating` / `active` / `deleting` を持ち、見回りが進める)。
- 上限の初期値は v2 と同じ(プロジェクト 10、ワークロード 20、ボリューム 10、合計 20480 MB、1 つ 5120 MB)。「スペックごとの数」の代わりに、CPU の合計 10 コア、メモリの合計 10240 MB。上限の行をロックしてから数える。

## ワークロード

- 作る元は、イメージの名前(詳しい人向け)とテンプレート。GitHub は段階 3。
- 大きさは種類から選ぶ(自由な数字は受け付けない)。small = 0.25 コア・256 MB、medium = 0.5 コア・512 MB、large = 1 コア・1024 MB。既定は small。
- 種類ができる前の大きさのワークロードは、停止、台数の変更、大きさ以外の編集ができる。大きさを変えるときは、種類から選ぶ。
- runtime は秘密の値を返さないので、送った Spec の中身を PaaS の DB に暗号化して持つ。環境変数と設定ファイルは runtime へ `secret: true` で送る。値を返すのは、値を読む専用の API だけ(`Cache-Control: no-store`)。
- 変更すると runtime に新しい Spec を送る。版の番号は runtime のものを使う。版の一覧、巻き戻し、止める(台数 0)、もう一度始める、起動し直す、台数(0 〜 5)、削除。
- 状態の理由の code を、初心者向けの文(何が起きたか、考えられる理由、次にすること)に直す。

## ボリューム、サービス、ルート

- ボリューム: 作る、つなぐ、外す、容量を増やす、削除。MB で受け、1024 の倍数だけ。つなぐと外すは、ワークロードの新しい Spec になる。
- サービス: runtime には独立して無い。ワークロードの Spec の `ports` の見え方。足すと消すは、新しい Spec になる。ルートが使っているポートは消せない(409)。
- ルート: runtime の Route は「host + path → ワークロードとポート」1 件ずつ。API では host ごとにまとめて返す。host は `<名前>-run.<APP_DOMAIN>` だけで、全体で一意。届け先の変更ができる。

## テンプレート

- v2 の 16 個を `backend/src/template/` 以下に移し、runtime の形(ワークロード、ボリューム、サービス、ルート)に直して埋め込む。項目、初期値、範囲は v2 と同じ。容量は 1024 の倍数に切り上げる(512 → 1024)。
- 一部だけできて止まったとき、できたものは残し、どこで止まったかと理由を返す。進み具合を読める API を付ける(画面の「準備中」に使う)。
- 自動で作ったパスワードは、暗号化して持ち、専用の API で読む。
- v2 の 16 個は、全部使える(nginx の favicon は、バイナリを置けないので HTML に埋め込む)。
- イメージは v2 と同じ版。runtime の利用者のコンテナの制限(root、書き込み)で動かないものは、無理に回避せず、使えない理由を書いて一覧から外す。

## 確かめ方

- 単体テストと、偽の runtime での API のテスト。
- 検証用の k3s(`http://127.0.0.1:18080`)の本物の runtime に対して、登録 → プロジェクト → WordPress → 公開 URL(`Host` を付けて `127.0.0.1:18084`)で開ける → 環境変数の変更 → 巻き戻し → ボリュームの容量 → 削除まで通すスクリプト(`task e2e`)。
- 他人のプロジェクトのものを、全部の API で触れないことのテスト。

## 実装での決めごと(仕様との違い)

- プロジェクトの runtime の Tenant の name は、プロジェクトの ID にする(作りかけを見回りが探せるように)。
- API のポートは、画面向けに、変更の要求に Origin の一致を求める(CSRF 対策)。登録の既定は、compose では open、設定を省くと invite。
- ワークロードの作成と変更は 202 を返す。反映したかは `reflected`(spec_version と observed_spec_version の一致と状態)で読む。ボリュームの拡大も 202。
- テンプレートの `service.<名前>.dns` は、同じ Tenant の中から届くワークロードの名前に展開する。v2 の ConfigMap は、つなぐワークロードの `files` にする。
- テンプレートの適用の入力の `name` は、公開 URL の名前(`<name>-run.<APP_DOMAIN>`)。公開しないテンプレートでは使わない。
- 使えないテンプレート(3 つ)は一覧に出さない。理由は plan.md の「保留」に書いた。
- 変更(Spec)の読む、変える、送る、保存するは、利用者の上限の行のロックの中で行う。送る前に、暗号化した控えを別の接続で残し(送った後の保存が失敗しても、次の変更ができる)、送った後の保存は、ロックのトランザクションの中で行う。作成では、保存に失敗したら、作ったものを取り消す。
- 環境変数と設定ファイルは、すべて `secret: true` で送る(値は runtime が返さず、PaaS が暗号化して持つ)。一覧と詳細は、名前と場所だけを返す(`env_names`、`file_paths`)。
- runtime が「無い」(404)と答えたワークロードとボリュームは、読んだときに台帳から消す(上限を使い続けないため)。通信の失敗では消さない。
- テンプレートの適用は、何かを作る前に、公開名(全プロジェクトで一意。`public_hosts` に控える)、ワークロードとボリュームの名前、全部の合計が上限に入るかを調べ、だめなら 409 で断る。同じプロジェクトに同じテンプレートを 2 回入れると、名前が重なるので、2 回目は全部の名前の前に「<公開名>-」を付ける(v2 は名前に印を付けていた)。
- テンプレートの適用は、「詳しい設定」(`overrides`: ワークロードごとの CPU、メモリ、環境変数、設定ファイル、ボリュームごとの容量)を受ける。design の「詳しい設定」は、1 つのアプリ向けだったので、複数のワークロードのテンプレートにあわせて、名前ごとに受ける形にした。
- 適用が止まった記録(3 分更新が無い `running`)は、見回りが `failed`(途中で止まりました)にする。続きから進めることはしない(できたものは残り、残りは手で足す)。条件つきの UPDATE で、進行中のものと、2 つ目の backend は壊さない。
- ファイルは、ボリュームをつなぐ場所の下に置けない(runtime が断る)。テンプレートは、読み込みのときに検査する。
- 確かめ方: `task check`(build、vet、lint、単体テスト、API のテスト)。API のテスト(`task test:api`)は、偽の runtime と、paas-db の中に作る使い捨ての DB で、認証、上限の同時実行、他人の持ち物が全 API で 404、秘密の値、`docs/openapi.yaml` との一致(すべての応答を文書と突き合わせる)を見る。`task e2e` は WordPress の通し、`task e2e:templates` は使えるテンプレートを 1 つずつ本物の runtime で動かす。

## 画面をつなぐための追加(frontend/connect)

画面から使う項目を、API に足した(`openapi.yaml` は、追加だけ)。秘密の値は、どれにも出さない。

- `GET /templates/{id}`(TemplateDetail): `workloads`(名前、CPU、メモリ、環境変数の名前、設定ファイルの場所、ポート、データベースか)と `volumes`(名前、大きさ)。
- `GET /auth/config`: `app_domain` と `url_scheme`。画面は、これを読む(画面側の環境変数は、やめた)。
- `PATCH /projects/{id}`: プロジェクトの名前を変える。同じ名前は 409(`name_taken`)、削除中は 409(`deleting`)。
- ワークロードの `origin`(`github` / `template` / `image`)、`database`、`last_reflected_at`。出どころは、`github_links` とテンプレートの適用の記録で決め、イメージの名前からは推測しない。`database` は、テンプレートの `deploy.yaml` の `database: true` で決める。
- スペックの版の `changes`: 前の版との違い(イメージ、CPU、メモリ、環境変数の名前、ポート、ボリューム)。値は出さず、「値を書きかえた: NAME」のように名前だけ。値の書きかえは、PaaS が持つ暗号化したスペックの写しとの比べで見つける。
