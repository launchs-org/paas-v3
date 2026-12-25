# launchs 画面デザイン 要求書(v0 向け)

## 0. この文書の使い方(v0 への依頼)

コンテナを動かす PaaS「launchs」の画面を、デザインし直してください。**機能と要素は、この文書に書いたものを 1 つも落とさないでください。** 見た目と配置は自由に改善してかまいません。

守ること:

1. 本文の「画面の仕様」と、付録 C「画面に出る全部の文言」の要素を、すべて画面に含める。
2. 文言は日本語のまま使う。言い換えない(改善案がある場合は、別に一覧で提案する)。
3. 空の状態、読み込み中、失敗、入力の誤り、操作できない(disabled)、確認の窓を、画面ごとに作る。
4. 明るい表示と暗い表示の両方。幅 1440px と 390px の両方。
5. 出力は Next.js(App Router)+ React + TypeScript。データは props かモックで受け取り、API の呼び出しは書かない。型は付録 B を使う。
6. ボタンと入力欄には、読み上げ用の名前(aria-label か label)を付ける。色だけで状態を伝えない(印か言葉を添える)。
7. ドメインは `example.com` を使う。公開 URL の形は `https://<名前>-run.example.com`。

## 1. 製品と利用者

- GitHub のリポジトリ、テンプレート、コンテナのイメージから、アプリを動かしてインターネットに公開できるサービス。
- 利用者は**初心者**(サークルや学生)。専門用語には「?〜とは」の説明を置く。ただし、画面が子供っぽくならないようにする。
- 階層: 利用者 → プロジェクト → ワークロード / spec / ボリューム / サービス / ルート / ジョブ。
  - **spec**: 何を動かすか(イメージ、環境変数、設定ファイル、ポート、データを置くパス)のひな形。版がある。
  - **ワークロード**: spec を、大きさ(CPU・メモリ)と台数を決めて起動したもの。
  - **ジョブ**: spec を、1 回だけ(手動か予定で)動かすもの。
  - **ボリューム**: 消えないデータの置き場所。専用(1 つのワークロードだけ)か、共有。
  - **サービス**: プロジェクトの中から呼ぶ窓口(ポート)。
  - **ルート**: 公開 URL(ホスト)と、パスごとの届け先。公開できるのは HTTP だけ。

## 2. デザインの方向

- 手本は、前の版(v2)。**Railway / Vercel のような、詰まった開発者向けの画面**。「使いやすかった」と評価されている。
- 今の版への不満: **全体的にダサい。らくらくフォンのように大きすぎる。** 文字、ボタン、余白を大きくしすぎない(本文 14px 前後、ボタンの高さ 32〜36px、入力欄 34px)。
- 中心は**構成図**。プロジェクトを開くと最初に出て、カードを押すと右にパネルが開く。
- v2 のカード(色つきアイコン、名前、補足、URL、下に状態)は良かったので活かす。
- 質問で進めるウィザード(GitHub から追加)は、今の形が良いと評価されている。流れは変えず、見た目をそろえる。
- v2 の色(参考): 下地 `#f7f7f5`、カード `#ffffff`、文字 `#1c1d24`、薄い文字 `#6b6f7b`、線 `#e4e4df`、主ボタン `#1c1d24`(墨色)、アクセント `#2563eb`、成功 `#15803d`、注意 `#b45309`、失敗 `#c2362b`。角丸: ボタン 8px、カード 14px。書体 Inter + Noto Sans JP、等幅 JetBrains Mono。
- 種類の色: インターネット=灰、公開 URL=青(アクセント)、ワークロード=青紫、ボリューム=黄。

## 3. 共通の部品

| 部品 | 中身と振る舞い |
|---|---|
| 状態の印 | 稼働中(緑の丸)、準備中(青の回る輪)、問題あり(橙の三角)、停止中(灰の四角)、削除中。必ず言葉を添える |
| 確認の窓 | 題、本文、「やめる」「(操作の名前)」。Esc と「やめる」で閉じる |
| お知らせの窓 | 題、本文、「閉じる」 |
| 用語の説明 | 「?〜とは」を押すと窓。題「〜とは」、説明、「なんで必要なの?」、「たとえば」、「閉じる」。全文は付録 A |
| コピー | 押すと 2 秒間「コピーしました」 |
| 読み込み中 | 回る印と「読み込んでいます...」 |
| 読み込みの失敗 | 「読み込めませんでした。」、理由、「もう一度読む」 |
| 入力の誤り | 入力欄の下に赤い文(role="alert") |
| 大きさの選択 | タイル 6 枚: `0.25 コア/256 MB`(小さなサイト、bot)、`0.5/512`(ふつうの Web アプリ、API)、`1/1024`(画像を扱うアプリ、WordPress)、`1/2048`(データベース、Java のアプリ)、`2/4096`(計算やメモリを多く使うもの)、「数字で決める」(CPU 0.05〜4 コア、メモリ 64〜8192 MB の入力欄が出る) |
| 台数の選択 | 1〜5 台(変更の画面では 0 台も。0 は停止) |
| 期間の選択 | 1 時間 / 6 時間 / 24 時間 / 7 日 |
| 差分の帯 | 「未反映の変更があります」+ 差分の行(`+ 追加` `~ 変更` `- 削除`、値は出さない)+「破棄」「反映する」 |
| 使用量の棒 | 上限に達すると色が変わる |
| 使い切った名前の払い出し | 公開 URL の名前は、最初から `元の名前-ランダム6文字` を入れ、「別のランダムな名前にする」で引き直せる |

## 4. 外枠

- 上の帯(高さ約 48px): 印とサービス名「launchs」(最初の画面へ)、ユーザー名、`/`、**プロジェクト名 ▾**(押すとプロジェクトの切り替えの一覧)、右に「暗い表示」⇔「明るい表示」の切り替え、丸いアイコン(頭文字)。
- アイコンのメニュー: ユーザー名、「プロジェクト一覧」「アカウント」「管理」(管理者だけ)「ログアウト」。
- タブ(帯の下):
  - プロジェクトの中: 構成図、ワークロード、spec、ボリューム、サービス、ルート、ジョブ、ログ、設定(それぞれアイコン付き)。
  - 外: プロジェクト、アカウント、管理(管理者だけ)。
- 「本文へ移る」のスキップリンク。幅 390px ではタブが横にスクロールする。

## 5. 画面の仕様

### 5.1 ログイン `/login`、登録 `/signup`
- 上の帯は「launchs」だけ。中央に狭いカード。
- 項目: ユーザー名(登録時は「3〜32 文字の英数字と - _ が使えます。」)、パスワード(登録時は「12 文字以上で入れてください。」)、招待コード(招待制の登録だけ)。
- ボタン「ログインする」/「登録する」(未入力と送信中は押せない)。誤り:「ユーザー名かパスワードが違います。」ほか。
- 下の案内: 「登録済みの方は ログイン」「はじめての方は 登録」「招待コードをお持ちの方は 登録」。

### 5.2 プロジェクト一覧 `/`
- 見出し、「＋ プロジェクトを作る」、「?プロジェクトとは」、説明文。
- 作る欄: プロジェクトの名前、「やめる」「作る」、誤り。
- 表: プロジェクト(リンク)、ワークロード(名前の並び、無ければ「なし」)、数、ようす(すべて稼働中 / 準備しています / 削除中 / 読み込んでいます / ▲ 問題あり / 準備中のものがあります / まだ何もありません)。
- 空: 「まだプロジェクトがありません。「プロジェクトを作る」から始めます。」
- GitHub の許可から戻ったときの知らせ(成功 / 許可されなかった / つなげなかった)。

### 5.3 構成図(プロジェクトの最初の画面)
- 画面いっぱいのキャンバス(点の格子、ドラッグで移動、拡大縮小、左下に ＋ / − / 全体表示)。
- 列: インターネット → 公開 URL → ワークロード → ボリューム。
- 線: 公開 URL → ワークロードの線にパス(`/`、`/api`)、ワークロード → ボリュームの線にマウント先。動いているつながりは点が流れる(動きを減らす設定では止める)。
- カード: 種類の色つきアイコン、名前、補足、URL や内部の名前、状態の印。
  - インターネット: 「外からのアクセス」。点線の枠、押せない。
  - 公開 URL: 名前、「パス N 件」、ホスト名(リンク)、状態。
  - ワークロード: 名前、「稼働数 / 台数 台・コア・MB・:ポート」、内部の名前かイメージ、状態。
  - ボリューム: 名前、「容量 MB・共有/専用」、状態(利用可能 / 準備中)。
- 左上: 題「構成図」。その下に「作成中」の枠(下書きとビルド中。5.9 と同じ中身)。
- 右上: 「＋ 追加」→ ワークロード(GitHub、テンプレート、イメージから、アプリを作る)/ ボリューム(消えないデータの置き場所)/ 公開 URL(インターネットに公開する入口)。ボリュームと公開 URL は、その場の窓で作る。
- 空: 「最初のワークロードを作りましょう」「GitHub のリポジトリを選ぶだけで、アプリを起動して、インターネットに公開できます。」「＋ ワークロードを追加する」。
- **右のパネル**: カードを押すと開く。幅 780px(左の端を引いて 420〜1100px)。×、Esc、何もない所で閉じる。開いているカードは強調し、図は全体が見えるように収め直す。狭い画面では全面。

### 5.4 ワークロードのパネル(`/workloads/[id]` の全画面も同じ中身)
見出し: アイコン、名前、状態の印、大きさ(「0.25 コア・256 MB」)、イメージ(等幅)、「止める」(停止中は「もう一度始める」)、「起動し直す」、「削除」、×。
全画面のときは「← ワークロードの一覧」。無いとき:「見つかりません」「このワークロードは、もうありません。」
状態が「問題あり」のとき: 「何が起きたか:…」「考えられる理由:…」「次にすること:…」の帯。

タブは 9 つ。

1. **概要**
   - スケール: − 台数(大きな数字) ＋、「0〜5 台(今は N 台が稼働中)」。変えると「A → B に変更」「戻す」「反映する」。
   - コンテナ: 1 行ずつ(名前、稼働中/起動中、再起動回数、始まった時刻)。押すとログのタブへ。空:「稼働中のコンテナはありません。」
   - 公開 URL(あるとき): リンク、コピー。稼働していないとき「まだ動き始めていないので、今は開けません。」
   - GitHub の結び付き(GitHub から作ったとき): 「GitHub と結び付いています」、リポジトリとブランチ、自動更新の説明、反映した commit、「自動更新を止める/始める」「結び付けを解除する」。
   - 詳しいこと: 中身、スペックの版(反映中の表示)、作成、環境変数 N 件、マウント N 件、内部の名前、spec(リンク)。
2. **起動設定**: 差分の帯。環境変数の表(名前、値、×、「＋ 追加」)。Command、Args。大きさの選択。反映の確認では、同じ spec を使う他のワークロードの名前を出す。
3. **マウント**: 差分の帯。行(ボリュームの選択、パス、×)、「＋ 追加」。「ワークロードを削除しても、ボリュームは残ります。」
4. **設定ファイル**: 差分の帯。ファイルごとに置き場所と中身(ドロップ可)、「このファイルを外す」「+ ファイルを追加する」。
5. **サービス**: 差分の帯。DNS(内部の名前)とコピー。公開ポートの表(名前、番号、HTTP/TCP/UDP、×、「＋ 追加」)。公開 URL の一覧と「ルートを開く」。「データベースにつなぐ」(データベースの一覧、「つなぐ」/「✓ つながっています」、無ければ「データベースを追加する」)。
6. **メトリクス**: 期間の選択。CPU と メモリのカード(今の値、期間の最大、折れ線グラフ、説明)。メモリは上限の点線。指すと時刻と値の吹き出し、左右の矢印キーでも読める。「数字の表で見る」(時刻、台数、CPU、CPU の最大、メモリ、メモリの最大)。空:「この期間の記録はありません。動き始めてから、1 分ほどで出ます。」
7. **ログ**: コンテナを選ぶ印(すべて / 各コンテナ)。「ログを検索」、「一時停止する/流れを再開する」。黒い端末風の表示(時刻、本文、エラーの行は赤く「エラー」)。空:「まだログはありません。」「当てはまる行はありません。」
8. **スケーリング**: 台数(0〜5 の印、「台数を変える」)。大きさの選択と「大きさを変える」。コンテナの表(名前、状態、版、起動し直した回数、始まった時刻)。「いつ落ちて、いつ直ったか」(時刻、状態、台数と版)。終わったコンテナ(時刻、名前、理由、終了コード)。
9. **更新履歴**: 版の一覧(v番号、いつ、変えた所、「✓ 今の版」か「この版に戻す」)。

削除の確認:「ワークロードを削除しますか?」「消えるもの:…、そのサービス、スペックの履歴。残るもの:ボリュームのデータ。公開 URL がこのワークロードを向いていると、削除できません。」

### 5.5 公開 URL(ルート)のパネル ← **v2 の ingress パネルの形に作り直したい**
今は一覧と同じカードを入れているだけ。次の形にしてほしい。

- 見出し: 地球のアイコン、ホスト名(等幅)、状態、「削除」、×。
- 公開 URL のカード: リンクとコピー。
- **アクセスログ**のカード(表が主役):
  - 見出しに「アクセスログ」、「絞り込み」の開閉、「自動更新 5 秒」の切り替え、「↻ 更新」。
  - 絞り込み: 期間(1 時間 / 6 時間 / 24 時間 / 7 日)、結果(すべて / 成功(200 番台)/ 別の場所へ(300 番台)/ 呼びかけの間違い(400 番台)/ アプリのエラー(500 番台))、パスの始まり。
  - 表(等幅、詰める): 日時、メソッド(角の丸い印)、パス、ステータス(色つきの丸い印と言葉: 成功 / 別の場所へ / 見つからない / 呼びかけの間違い / アプリのエラー)、かかった時間、届け先のワークロード、相手の IP、サイズ。
  - 下: 件数、「もっと見る」(100 → 1000 件)、「新しい方から 1000 件までです。期間や条件を狭めると、古いものも見られます。」
  - 「URL の ? から後ろは、秘密の値が入ることがあるので、残していません。」
  - 空:「この期間に届いた呼びかけはありません。URL を開くと、数秒でここに出ます。」「当てはまる呼びかけはありません。」
- **ルール**のカード: 「＋ ルール追加」。行(パス、届け先のワークロードとポートの選択、×)。変えた行は色を変え、差分の帯で反映する。「パスごとに、届け先を決めます(HTTP のみ)。」
- 制約: メソッドや IP での絞り込みは、API に無い。パスの文字の変更は、削除と追加で行う。

### 5.6 ルート一覧 `/routes`
- 見出し、「＋ ルートを作る」、「?ルートとは」「?公開 URL とは」「?HTTP とは」、説明文。空:「ルートはまだありません。外には何も公開していません。」
- 公開 URL ごとのカード: URL(リンク)、コピー、「ルートを削除する」。タブ「パス(N)」「アクセスログ」。
  - パス: 表(パス、届け先のワークロードの選択、削除)、「＋ パスを追加する」。届け先の変更、パスの削除、ルートの削除は確認の窓。
  - アクセスログ: 5.5 と同じ。
- 作る窓「新しいルート」: 公開 URL の名前(ランダムが入る)、「別のランダムな名前にする」、最初のパス、届け先のワークロード、「やめる」「作る」。窓「パスを追加する」: パス、届け先、「追加する」。誤りと、届け先が無いときの案内。
- 一覧のページは、5.5 のパネルに寄せた形にしてよい(表にして、行を押すとパネル)。

### 5.7 ボリューム `/volumes` とボリュームのパネル
- 見出し、「＋ ボリュームを作る」、用語 3 つ、説明文。空:「ボリュームはまだありません。」
- 行(開閉): 名前、容量、共有/専用、つないでいる数、状態(作っています / 広げています / 削除しています)、「容量を増やす」。
- 開くと: つないでいるワークロード(名前のリンク、パス、「外す」)、「＋ ワークロードにつなぐ」、「ボリュームを削除する」(どこにもつないでいないときだけ)。
- 窓「新しいボリューム」: 名前、容量(MB)、使い方(1 つのワークロードだけで使う / 複数で一緒に使う)。
- 窓「容量を増やす」: 今の容量、新しい容量、「+1024 MB」「+2048 MB」「+4096 MB」、小さくできない注意。
- 窓「つなぐ」: ボリュームかワークロードを印で選ぶ、マウントするパス、起動し直す注意。
- **パネルは v2 の形にしたい**: 見出し(アイコン、名前、状態、×)、容量のカード(大きな数字と拡大の欄)、マウント先のカード、削除ボタン。名前の変更は API に無い。

### 5.8 サービス `/services`
- 見出し、「＋ サービスを作る」(ワークロードが無ければ押せない)、用語 3 つ、説明文。空:「サービスはまだありません。」
- 表: ワークロード(リンク)、内部の接続先(コピー)、種類、公開 URL(無ければ「なし」)、操作(削除)。ルートが使っていると削除できない窓。
- 窓「新しいサービス」: ワークロードの選択、ポート、通信の種類(HTTP/TCP/UDP)、注意 2 行。

### 5.9 spec `/specs`
- 見出し「spec」、「＋ 新しく作る」、説明文。空:「spec はまだありません。」
- **作成中**の枠(あるときだけ): ビルド中/失敗したもの(名前、状態、「状況を見る」)、入力の途中の下書き(名前、「入力の途中・N 分前」、「続きから」、「消す」)。
- spec のカード: 名前、版と更新の時刻、イメージ、ポート・環境変数の数・設定ファイルの数・データのパス、GitHub との結び付き(「…に push すると、新しい版になります。」「結び付けを解除する」)、使っているワークロード(リンク、「(自動の入れ替えは停止中)」)、「起動する」「ジョブにする」「適用する」「直す」「削除する」(使われていると押せない)。
- 窓「起動する」: ワークロードの名前、大きさ、台数(データを使うなら 1 台だけ)、データのパスごとのボリューム、公開 URL(空なら公開しない、「ランダムな公開 URL を入れる」)。
- 窓「直す」: イメージ、環境変数(1 行に「名前=値」)、設定ファイル、ポート、入れ替わるワークロードの知らせ、「閉じる」「新しい版にする」。
- 窓「適用する」: 説明、ワークロードの選択、「適用する」。

### 5.10 ジョブ `/jobs`
- 見出し、「＋ ジョブを作る」、「?ジョブとは」、説明文。空:「ジョブはまだありません。」
- ジョブのカード: 名前、印(手で動かす / 予定どおり動きます / 休み中)、いつ、次の回、spec と大きさ、コマンド、前の回の結果。「今すぐ動かす」「予定を休む/再開する」「変える」「削除」。spec が無いときの赤い文。
- 実行の記録の表: いつ、ジョブ、spec、きっかけ(手で/予定)、結果(待っています / 起動しています / 実行中 / ✓ 成功しました / ▲ 失敗しました / 飛ばしました / 止めました、理由と終了コード)、「ログ」「止める」。
- 窓「新しいジョブ / ジョブを変える」: 名前、動かす spec、大きさ、データのパスごとの共有ボリューム、コマンドと注意文、いつ(押したとき / 決めた日時に 1 回 / 決まった時間にくり返す)、日時(日本時間)、くり返し(1 時間ごと / 毎日 / 毎週 / cron)、曜日、時刻、毎時の分、cron の欄と説明、「前の回がまだ動いていたら、その回は飛ばします。」
- 窓「ログ」: 結果、ログ本文(エラー出力の印)、「長いので、最後の部分だけを出しています。」

### 5.11 ログ `/logs`
- 見出し、「?ログとは」、ワークロードを絞る印(すべて / 各名前、選択は ✓)、ログの表示(5.4 の 7 と同じ。行にワークロード名)。

### 5.12 プロジェクトの設定 `/settings`
- カード「プロジェクト」: 名前、注意文、「名前を変える」、「名前を変えました。」
- カード「プロジェクトを削除する」: 注意文、赤いボタン(削除中は「削除しています」)、確認の窓。

### 5.13 アカウント `/account`
- 一時パスワードのときの知らせ(他の画面は使えない)。
- 「(名前) さんの上限と使用量」: プロジェクト、ワークロード、ボリューム、ボリュームの合計、CPU の合計、メモリの合計(それぞれ「使用 / 上限 単位」と棒)、注意文。
- 「パスワード」: 今のパスワード、新しいパスワード(12 文字以上)、「パスワードを変える」、成功の文。
- 「ログインの履歴」: いつ、できごと(登録/ログイン)、結果(✓ 成功 / ▲ 失敗)、場所(IP)。空:「まだ記録はありません。」

### 5.14 管理 `/admin`(管理者だけ)
タブ 8 つ: 概要、ユーザー、招待、ログイン履歴、ワークロード、上限、セキュリティ、監査ログ。一覧は「もっと見る」で続きを読む。空:「まだありません。」
- **概要**: 表(ユーザー(使える・BAN・管理者の数)、プロジェクト、ワークロード、ボリューム(個と MB)、24 時間のジョブの実行、使える招待、ブロック中の IP)。
- **ユーザー**: 名前で探す。表(ユーザー名、役割(管理者/ふつう)、状態(使える/BAN、ロック中、パスワードの変更待ち)、プロジェクト/ワークロードの数、登録した日、操作: BAN する/解く、ロックを解く、パスワードを一時発行、管理者にする/外す、上限)。自分は BAN と役割の変更ができない。
  - 1 回だけ見せる秘密の窓(注意、値、コピー、「控えたので閉じる」)。
  - ユーザーの上限の窓(7 項目、空欄は既定、いま使っている量)。
- **招待**: 使える時間(1〜720)、メモ、「招待コードを作る」(コードは 1 回だけ表示)。表(メモ、状態(使えます/使われました/期限切れ/取り消しました)、作った日、期限、使った人、「取り消す」)。
- **ログイン履歴**: 結果と名前で絞る。表(いつ、ユーザー名、種類、結果と理由、IP)。
- **ワークロード**: 名前で探す。表(ユーザー、プロジェクト、ワークロード、CPU/メモリ、台数、作った日)。
- **上限**: 全員の既定(プロジェクトの数、ワークロードの数、ボリュームの数、ボリュームの合計、ボリューム 1 つの大きさ、CPU の合計(ミリコア)、メモリの合計)、「既定の上限を保存する」。
- **セキュリティ**: ブロックする(IP か範囲、理由、時間)、ブロック中の表(IP、理由、いつから、いつまで、解く)、怪しい IP の表(IP、失敗、成功、試した名前の数、最後、ブロックする)。
- **監査ログ**: 操作で絞る。表(いつ、操作した人、操作、相手、内容、IP)。操作の種類: BAN した、BAN を解いた、ロックを解いた、一時のパスワードを出した、役割を変えた、招待を作った、招待を取り消した、IP をブロックした、IP のブロックを解いた、既定の上限を変えた、ユーザーの上限を変えた。

### 5.15 ワークロード一覧 `/workloads`
- 見出し、「＋ ワークロードを追加する」、用語 2 つ、プロジェクト準備中の知らせ。空:「まだ何も動いていません」「自分のコードか、テンプレートから追加します。」
- 表: 名前、状態、公開 URL(無ければ「外には公開していません」)、中身(GitHub のリポジトリ / テンプレート名 / データベース / イメージ)、最後の反映(「3 分前」/「反映しています」)。

### 5.16 追加の入り口 `/add`
- 「← ワークロードの一覧」、見出し、説明。
- カード「自分のコード」(「リポジトリを選ぶ」。GitHub が未設定なら押せず、理由を出す)。
- カード「イメージの名前から」(「イメージを入れる」)。
- テンプレート: 説明、「?テンプレートとは」、分類の印(すべて / サイト / 道具 / データベース / 監視とグラフ / 開発)、検索(「名前や、やりたいことで探す」)、タイル(名前、説明、分類)。無いとき:「見つかりませんでした。言葉を短くするか、「すべて」を選んでください。」

### 5.17 イメージから追加 `/add/image`
- 項目: ワークロードの名前、イメージの名前(注意文)、待ち受けるポート(HTTP、空なら通信を受けない)、「外に公開する」、公開 URL、大きさ、環境変数、「戻る」「この内容で追加する」。

### 5.18 テンプレートの確認 `/add/template/[id]`
- 段の表示(選ぶ → 確かめる → 準備中 → 追加完了)。
- 「(名前) を追加します」、説明「…このまま追加できます。」、公開 URL(ランダム)か「外には公開しません。…」。
- テンプレートの質問(型ごと): 文字、数、選択(印)、はい/いいえ、パスワード(「自動で作る」「自分で決める」、12 文字以上)。
- 「詳しい設定」(要約と「変える/閉じる」): ワークロードごとの大きさ、環境変数(.env をドロップ可、自動で入る名前の表示)、設定ファイル、ボリュームの大きさ。
- 「作るもの」の表(ワークロード、ボリューム、サービス、ルート)。「戻る」「この内容で追加する」。

### 5.19 テンプレートの準備と完了 `/add/template/[id]/[applyId]`
- 準備中: 「プロビジョニングしています」、「?コンテナとは」「?プロビジョニングとは」、大きな「済み / 全部」の数、まとまり(準備: ボリュームを作る / 起動: 起動する / ネットワーク: 公開 URL をつなぐ)と各行の状態(終わりました / 実行中 / 失敗しました / 待っています / 受け付けられるようになるのを待っています)、問題があれば理由と「ログを見る」、「この画面を閉じても準備は続きます。」
- 失敗: 「何が起きたか:途中で止まりました。」、理由、次にすること、「ワークロードの一覧を見る」「追加の最初に戻る」。
- 完了: 「追加が終わりました」、公開 URL(コピー)、内部の接続先、プロジェクトの詳細 URL(コピー)、自動で作ったパスワード(「見る/隠す」)、テンプレートの注意書き、「ワークロードの一覧を見る」。

### 5.20 GitHub から追加(ウィザード)`/add/code`
上に 12 段の表示: リポジトリ、フォルダ、組み立て方、.env、設定ファイル、外への公開、内部の通信、データ、起動、確認、準備中、追加完了(済んだ段は ✓ と答え。押して戻れる)。
1 問 1 画面。カードの中に「質問 N / 10」と問い。下に「戻る」「次へ」(常に見える位置。答えが足りないと押せない)。**入力は自動で下書きに保存され、閉じても続きから再開できる。**

1. 動かすリポジトリ: 「?リポジトリとは」。GitHub 未設定の知らせ / 「GitHub につなぐ」の案内(許可の内容)/ 許可から戻った知らせ。一覧: 「リポジトリを探す」、所有者と言語の絞り込み、件数、スクロールする枠の中の行(名前、説明、言語、ブランチ、最後の更新、アーカイブは選べない)。ブランチの選択(複数あるとき)。「GitHub との接続を解除する」。
2. フォルダ: フォルダの木(「一番上(/)」、「Dockerfile あり」の印)。
3. 組み立て方: 「✓ … に Dockerfile が見つかりました」か無い知らせ。「Dockerfile を使う」「おまかせ(Railpack)」。
4. .env: 「ありません」「あります」。中身の欄(ドロップ可)。
5. 設定ファイル: 「ありません」「あります」。ファイルの入力。
6. 外への公開: 「はい、公開します」「いいえ」。HTTP の注意、ポート、公開 URL(ランダム、引き直し)。
7. 内部の通信: 「いいえ」「はい」。TCP/UDP、ポート。
8. データ: 「いいえ」「はい、残します」。行(容量(MB) → マウントするパス、外す)、「+ 行を追加する」。データベースは後でテンプレートで、の知らせ。
9. どう動かすか: 「起動する」「ジョブにする」「spec を保存するだけ」。ジョブならコマンド。大きさ。台数(起動のとき)。合計の使用量と残り、上限を超える赤い文。
10. 確認: ワークロードの名前、表(項目、内容、直す)、注意文、「この内容で追加する」。

### 5.21 GitHub のビルドと完了 `/add/code/[linkId]`
- ビルド中/起動中: 「ビルドしています」「起動しています」、リポジトリとブランチ、大きな「済み / 全部」、手順(ビルドする場所を用意する、コードを取り出す、イメージの置き場所にログインする、イメージを組み立てる、イメージを置く、終わったことを知らせる、起動する)。**最初から全部並べる。** 「GitHub のビルドの記録を開く」、「この画面を閉じても、準備は続きます。」起動できないときは理由、「ログを見る」「ポートを確かめる」。
- 失敗: 何が起きたか、失敗した手順、理由、次にすること、手順の一覧、「もう一度やる」「GitHub のビルドの記録を開く」「追加の最初に戻る」。
- 完了(起動した): 「追加が終わりました」、公開 URL、内部の接続先、プロジェクトの詳細 URL、GitHub の結び付き(自動更新、解除)、「ワークロードを開く」「ワークロードの一覧を見る」。**実際に受け付けられるようになるまで、完了と出さない。**
- 完了(起動しない): 「spec ができました」、説明、「spec を開く」「ジョブを開く」。

## 6. 状態と操作の決まり

- 画面は数秒ごとに読み直す。読み直し中に表示が飛ばないようにする(薄くするのは可)。
- 秘密の値(環境変数、設定ファイル)は、一覧や差分には出さない。直す画面でだけ出す。
- 消す、止める、起動し直す、反映する、は確認の窓を出す。
- 押せないボタンには、理由が分かるようにする。

## 7. v0 に出してほしいもの(順番)

1. デザインの土台(色、文字、余白、部品)と外枠。
2. 構成図と、右のパネル(ワークロード 9 タブ、公開 URL、ボリューム)。
3. 一覧の画面(プロジェクト、ワークロード、spec、ボリューム、サービス、ルート、ジョブ、ログ、設定、アカウント、管理)。
4. 追加の流れ(入り口、テンプレート、イメージ、GitHub のウィザード、準備と完了)。
5. ログインと登録。

## 付録 A: 用語の説明(「?〜とは」の窓の全文)

### ワークロード
動かすもの 1 つ分です。中では、アプリやデータベースのコンテナが動きます。
- なんで必要なの?: 画面と API とデータベースのように、役割ごとに分けて動かすと、1 つだけ直したり、起動し直したりできます。
- たとえば: サークルの出欠アプリなら、画面で 1 つ、データベースで 1 つ、合わせて 2 つのワークロードです。

### スペック
ワークロードの動かし方をまとめた設定です。イメージ、環境変数、設定ファイル、ポート、CPU とメモリ、つなぐボリュームが入ります。
- なんで必要なの?: 書きかえるたびに新しい版(v1、v2…)ができます。うまく動かないときは、前の版にすぐ戻せます。
- たとえば: 環境変数を 1 つ足して反映すると、v2 ができて、ワークロードが新しい内容で起動し直します。

### ルート
公開 URL を開いた人の呼びかけを、どのワークロードに届けるかを決めたものです。
- なんで必要なの?: コンテナはそのままでは外から開けません。1 つの URL の中で、パスごとに違うワークロードへ届けられます。届け先はあとから変えられます。
- たとえば: https://yui-diary-run.launchs.org の / を画面の yui-diary に、/api を API の diary-api に届けます。

### テンプレート
よく使うアプリを、すぐ動かせる形にまとめたものです。
- なんで必要なの?: WordPress のように、本体のほかにデータベースや保存場所が要るアプリがあります。テンプレートなら、それらを作ってつなぐところまで自動でします。
- たとえば: WordPress を選ぶと、サイト本体、記事を入れるデータベース、画像の保存場所ができます。

### プロジェクト
一緒に使うアプリやデータベースをまとめる箱のようなものです。GitHub のリポジトリが「コード」のまとまりなら、プロジェクトは「動いているもの」のまとまりです。
- なんで必要なの?: アプリが増えると、どれがどれと一緒に使うものか分からなくなります。まとめておくと状態をひと目で確認でき、同じプロジェクトのアプリ同士はインターネットを通さずに通信できます。
- たとえば: 「サークルの出欠アプリ」というプロジェクトに、画面のアプリ、API のアプリ、MySQL を入れます。

### リポジトリ
GitHub で、コードとその変更の記録を置いている場所です。
- なんで必要なの?: launchs はここからコードを受け取ってアプリを組み立てます。直したいときは、GitHub に push してから反映します。手元のパソコンにしかない変更は、アプリに入りません。
- たとえば: yui/attendance-app のように「ユーザー名/リポジトリ名」で表します。

### Dockerfile
アプリを動かす環境の作り方を、上から順に書いたファイルです。使う言語のバージョン、入れるライブラリ、起動するコマンドなどを書きます。
- なんで必要なの?: アプリはコンテナ(アプリと、動かすのに必要なものをまとめた箱)で実行されます。作り方がファイルにあると、自分のパソコンと違う場所でも、同じ環境を何度でも作れます。
- たとえば: FROM node:22 のような行から始まります。リポジトリに Dockerfile があれば、それを使えます。

### Railpack
コードや package.json などを見て、言語や起動のしかたを判断し、コンテナを自動で作るしくみです。
- なんで必要なの?: Dockerfile の書き方を知らなくても公開できるようにするためです。うまく判断できないときや、細かく決めたいときは Dockerfile を使います。
- たとえば: package.json があれば Node.js、requirements.txt があれば Python のアプリと判断します。

### .env と環境変数
アプリに外から渡す「名前=値」の組です。.env は、それを並べて書いておくファイルです。コードからは環境変数として読みます。
- なんで必要なの?: API の鍵やデータベースのパスワードをコードに書くと、GitHub で他の人に見られて悪用されることがあります。分けて渡せば、コードを公開しても秘密は残ります。.env は .gitignore に入れて push しないので、ここで別に渡します。
- たとえば: DATABASE_URL=mysql://… や OPENAI_API_KEY=… のような行です。

### 設定ファイル
アプリが読み込むファイルを、指定したパスに置くしくみです。Kubernetes の ConfigMap にあたります。
- なんで必要なの?: コードを組み立て直さずに、設定だけを変えたいことがあるためです。複数行の設定は .env では書きにくいので、ファイルのまま渡します。内容は秘密として扱われないので、パスワードや鍵は .env に入れてください。
- たとえば: nginx の設定ファイルを /etc/nginx/conf.d/default.conf に置きます。

### 公開 URL
インターネットからアプリを開くための住所です。
- なんで必要なの?: コンテナの中で動いているアプリは、そのままでは外から開けません。URL を作ると、入口が用意されます。URL を知っている人は誰でも開けるので、見せたくない情報があるときはアプリ側でログインを付けてください。
- たとえば: https://yui-attendance-run.launchs.org の yui-attendance の部分を自分で決められます。

### HTTP
ブラウザとサーバーが、ページやデータをやり取りするときの決まりです。
- なんで必要なの?: このサービスでインターネットに公開できるのは HTTP だけです。ブラウザから開くアプリや Web API は公開できます。データベースのように別の決まりで話すものは公開せず、プロジェクト内の通信で使います。
- たとえば: Express、Flask、Next.js で作った Web アプリは HTTP です。

### ポート
1 つのコンテナの中で、どのプログラムへの呼びかけかを区別する番号です。建物の部屋番号のようなものです。
- なんで必要なの?: アプリが待っている番号と、ここで入れる番号が違うと、呼びかけが届かず画面が開きません。起動時のログや、コードの listen の行で確かめられます。
- たとえば: app.listen(8000) と書いてあれば 8000 です。Next.js は何も指定しなければ 3000 です。

### サービス
同じプロジェクトの中からワークロードを呼ぶための、名前が変わらない窓口です。ワークロードにポートを決めると、自動でできます。
- なんで必要なの?: コンテナは起動し直しや更新で作り直され、そのたびに IP アドレスが変わります。IP を直接書いていると、つながらなくなります。サービスがあれば、同じ名前で呼び続けられ、台数を増やしたときは呼びかけが振り分けられます。
- たとえば: 画面のアプリから、API のアプリを http://api.….cluster.local:8000 のように呼びます。

### TCP と UDP
通信の決まりの種類です。TCP は届いたかを確かめながら送り、UDP は確かめずに速さを優先して送ります。
- なんで必要なの?: アプリが使っている種類と違うと通信できません。Web、API、データベースは TCP です。UDP は音声やゲームなど、少し欠けても速いほうがよい通信で使います。迷ったら TCP を選びます。
- たとえば: MySQL は TCP の 3306 番です。

### 内部の名前と IP
同じプロジェクトの中だけで使える呼び先の名前です。名前は .cluster.local で終わります。インターネットからは開けません。
- なんで必要なの?: IP アドレスは変わることがありますが、名前は変わりません。呼ぶ側のアプリの .env に書いておけば、作り直しのあともそのまま使えます。名前と IP は、準備が終わると決まります。
- たとえば: 呼ぶ側の .env に API_URL=http://(表示された名前):8000 と書きます。

### ボリューム
コンテナの外に用意する保存場所です。ボリュームは、コンテナを作り直しても残ります。
- なんで必要なの?: アプリはコンテナで実行されます。コンテナが消えると、中に書いたデータも消えます。起動し直しや更新のたびにコンテナは作り直されるので、昨日アップロードされた画像が今日は無い、ということが起きます。残したいデータはボリュームに保存します。
- たとえば: アップロードされた画像や SQLite のファイルは残します。一時ファイルのように、作り直せるものは不要です。

### マウント
ボリュームを、コンテナの中の指定したフォルダにつなぐことです。アプリからは、ふつうのフォルダに見えます。
- なんで必要なの?: ボリュームは用意しただけでは使われません。つないだフォルダの中に書いたファイルだけが残り、ほかの場所に書いたものは消えます。コードが保存している先と同じパスを指定してください。
- たとえば: コードが /app/uploads に画像を保存しているなら、/app/uploads にマウントします。

### 容量(MB)
ボリュームに入るデータの量の上限です。1024 MB は約 1 GB です。あとから増やせますが、減らせません。
- なんで必要なの?: 保存場所は、先に大きさを決めて用意します。いっぱいになると新しく書き込めず、アプリがエラーになることがあります。新規作成は 5120 MB までです。
- たとえば: スマートフォンの写真は 1 枚 3 MB ほどなので、1024 MB で約 300 枚です。

### プロビジョニング
アプリを動かすためのコンテナ、通信、保存場所などを、自動で用意することです。
- なんで必要なの?: コードを置いただけではアプリは動きません。組み立てて、起動して、呼びかけが届くようにつなぐ必要があります。自分でサーバーを設定する代わりに、ここで順に行います。
- たとえば: 数分かかることがあります。どこまで進んだかは、この画面で確認できます。

### CPU とメモリ
ワークロードが使える計算の力(CPU)と、作業中のデータを置く場所(メモリ)の上限です。1 コアは CPU 1 個ぶんで、1024 MB は約 1 GB です。
- なんで必要なの?: CPU が足りないと動きが遅くなり、メモリが足りないと途中で止まって起動し直します。多く取るほど、ほかのワークロードに回せる分が減ります。
- たとえば: 簡単なサイトなら 0.25 コア・256 MB、WordPress や小さなデータベースなら 0.5 コア・512 MB から始めて、足りなければ増やします。

### データベース
データを表などの形で整理して保存し、条件を指定して取り出せるソフトです。
- なんで必要なの?: データをアプリの中に置くと、コンテナと一緒に消えます。台数を増やしたときも、コンテナごとに中身がばらばらになります。データベースを別に用意すると、どのコンテナからも同じデータを使えます。
- たとえば: ユーザー、投稿、出欠の記録は MySQL などに入れます。

### ジョブ
ワークロードを、決めたタイミングで 1 回動かして、終わったら止める処理です。
- なんで必要なの?: テーブルを作る作業や、毎朝のメールのように、ずっと動かしておく必要の無いものがあります。いつものワークロードとは別に起動するので、公開中のアプリは止まりません。
- たとえば: 毎朝 7 時に python send_digest.py を動かして、まとめのメールを送ります。

### ログ
アプリが動きながら出力する文章の記録です。console.log や print で出した内容が、時刻の順に並びます。
- なんで必要なの?: コンテナの中の画面は直接見られないので、何が起きたかはログで確かめます。動かないときは、下のほうにある Error や error の行と、その少し前を読みます。
- たとえば: ポート番号が分からないときは「listening on」の行を探します。

### コンテナ
アプリと、それを動かすのに必要なもの(言語、ライブラリ、設定)をまとめた箱です。箱ごと動かすので、どの場所でも同じように動きます。
- なんで必要なの?: 自分のパソコンでは動くのに、ほかの場所では動かない、ということがよくあります。言語のバージョンや入っているライブラリが違うためです。コンテナにすると、その違いをなくせます。ただし、作り直すたびに中身は最初の状態に戻るので、残したいデータはボリュームに保存します。
- たとえば: お弁当箱のように、必要なものを詰めて、そのまま持っていくイメージです。Node.js のアプリなら、Node.js 本体とライブラリとコードが 1 つの箱に入ります。

## 付録 B: データの型(TypeScript)

```ts
// --- lib/types.ts ---
/** すべてのエラーの形 */
export interface ErrorBody {
  error: { code: string; message: string; details?: { field: string; message: string }[] }
}
/** ログイン中の利用者 */
export interface User {
  id: string
  user_name: string
  role: "user" | "admin"
  must_change_password: boolean
}
/** ログインの履歴 1 件 */
export interface LoginEvent {
  kind: "signup" | "login"
  result: "success" | "failure"
  reason: string
  ip: string
  user_agent: string
  occurred_at: string
}
/** プロジェクト */
export interface Project {
  id: string
  name: string
  status: "creating" | "active" | "deleting"
  created_at: string
}
/** 上限(CPU は 1000 = 1 コア) */
export interface Limits {
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  cpu_millis: number
  memory_mb: number
  volume_mb: number
}
/** 使用量 */
export interface Usage {
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  cpu_millis: number
  memory_mb: number
}
/** 上限と使用量 */
export interface Quota {
  limits: Limits
  usage: Usage
}
/** ワークロードのポート */
export interface Port {
  name: string
  port: number
  protocol: "http" | "tcp" | "udp"
}
/** ボリュームのつなぎ先 */
export interface Mount {
  volume: string
  path: string
  read_only?: boolean
}
/** 状態の理由(初心者向けの文) */
export interface Problem {
  code: string
  title: string
  causes: string[]
  next_steps: string[]
}
/** ワークロードの画面向けの状態 */
export type WorkloadStatus = "preparing" | "running" | "problem" | "stopped" | "deleting"
/** ワークロード */
export interface Workload {
  id: string
  name: string
  image: string
  status: WorkloadStatus
  runtime_status: string
  count: number
  ready_count: number
  spec_version: number
  observed_spec_version: number | null
  reflected: boolean
  cpu: number
  memory_mb: number
  ports: Port[]
  mounts: Mount[]
  command: string[]
  args: string[]
  env_names: string[]
  file_paths: string[]
  urls: string[]
  internal_address: string
  problems: Problem[]
  created_at: string
  /** どこから作ったか(作ったときの記録で決まる) */
  origin: { kind: "image" | "template" | "github"; repository: string; template_id: string; template_name: string }
  /** テンプレートの定義でデータベースとされたワークロードか */
  database: boolean
  /** 最後に反映が済んだ版を送った時刻(まだ反映が済んでいなければ null) */
  last_reflected_at: string | null
}
/** 環境変数の入力(値を省くと今の値を残す) */
export interface EnvInput {
  name: string
  value?: string | null
}
/** 設定ファイルの入力(中身を省くと今の中身を残す) */
export interface FileInput {
  path: string
  content?: string | null
}
/** ワークロードを作る要求 */
export interface CreateWorkloadRequest {
  name: string
  image: string
  cpu?: number
  memory_mb?: number
  count?: number
  env?: EnvInput[]
  files?: FileInput[]
  ports?: Port[]
}
/** ワークロードを変える要求(送った項目だけが変わる) */
export interface UpdateWorkloadRequest {
  image?: string
  cpu?: number
  memory_mb?: number
  env?: EnvInput[]
  files?: FileInput[]
  ports?: Port[]
}
/** 環境変数と設定ファイルの値(秘密を含む) */
export interface WorkloadValues {
  env: { name: string; value: string; secret: boolean }[]
  files: { path: string; content: string; secret: boolean }[]
}
/** スペックの版 */
export interface WorkloadVersion {
  version: number
  image: string
  cpu: number
  memory_mb: number
  current: boolean
  created_at: string
  /** 1 つ前の版から何を変えたか(最初の版は空。値は含まない) */
  changes: { kind: string; text: string }[]
}
/** ログ 1 行 */
export interface LogEntry {
  partial: boolean
  time: string
  workload_id?: string
  instance: string
  spec_version: number
  stream: "stdout" | "stderr"
  message: string
}
/** ログの 1 ページ */
export interface LogPage {
  items: LogEntry[]
  next_cursor: string | null
}
/** ボリュームをつないでいるワークロード */
export interface Mounted {
  workload_id: string
  workload_name: string
  path: string
  read_only: boolean
}
/** ボリューム */
export interface Volume {
  id: string
  name: string
  size_mb: number
  shared: boolean
  status: "creating" | "ready" | "resizing" | "deleting"
  reason: string
  mounted_by: Mounted[]
  created_at: string
}
/** ルートがサービスを使っている印 */
export interface RouteUse {
  host: string
  path: string
}
/** サービス(ワークロードのポートの見え方) */
export interface Service {
  workload_id: string
  workload_name: string
  name: string
  port: number
  protocol: string
  address: string
  used_by_routes: RouteUse[]
}
/** 公開 URL の中のパス 1 つ */
export interface RoutePath {
  id: string
  path: string
  workload_id: string
  workload_name: string
  port: string
  status: "creating" | "ready" | "deleting"
  reason: string
}
/** 公開 URL(host ごとにまとめたルート) */
export interface Route {
  name: string
  host: string
  url: string
  paths: RoutePath[]
}
/** 使用量のグラフの 1 つの点(値は、動いていた全台の合計) */
export interface UsagePoint {
  time: string
  instances: number
  cpu_millis_avg: number
  cpu_millis_max: number
  memory_bytes_avg: number
  memory_bytes_max: number
  received_bytes: number | null
  sent_bytes: number | null
}
/** 使用量のグラフ */
export interface Usage {
  since: string
  until: string
  step_seconds: number
  /** 1 台に割り当てた量。CPU は確保した量(上限ではない)、メモリは上限 */
  resources: { cpu_millis: number; memory_mib: number }
  points: UsagePoint[]
}
/** 公開 URL に届いた呼びかけ 1 件 */
export interface AccessLogEntry {
  time: string
  workload_id: string
  method: string
  host: string
  path: string
  status: number
  duration_ms: number
  sent_bytes: number
  client_ip: string | null
}
/** アクセスログ(新しい順)。has_more は、件数の上限で切ったか */
export interface AccessLogs {
  items: AccessLogEntry[]
  has_more: boolean
}
/** テンプレートの選択肢 */
export interface TemplateOption {
  value: string
  label: string
}
/** テンプレートの入力項目 */
export interface TemplateVariable {
  name: string
  label: string
  type: "string" | "integer" | "password" | "choice" | "boolean"
  default: string | null
  pattern?: string
  min_length?: number
  max_length?: number
  min?: number
  max?: number
  generate: boolean
  length?: number
  options?: TemplateOption[]
}
/** テンプレートの中身の数 */
export interface TemplateSummary {
  workloads: number
  volumes: number
  routes: number
}
/** テンプレートの一覧の 1 件 */
export interface TemplateItem {
  id: string
  name: string
  description: string
  icon: string
  category: string
  version: string
  summary: TemplateSummary
}
/** テンプレートが作るワークロード 1 つ(既定の大きさ。環境変数は名前だけ) */
export interface TemplateWorkload {
  name: string
  cpu: number
  memory_mb: number
  env_names: string[]
  file_paths: string[]
  ports: Port[]
  database: boolean
}
/** テンプレートが作るボリューム 1 つ(既定の容量) */
export interface TemplateVolume {
  name: string
  size_mb: number
}
/** テンプレートの詳細 */
export interface TemplateDetail extends TemplateItem {
  variables: TemplateVariable[]
  notes: string
  readme: string
  needs_name: boolean
  workloads: TemplateWorkload[]
  volumes: TemplateVolume[]
}
/** 「詳しい設定」(ワークロードごと、ボリュームごと。キーはテンプレートの中の名前) */
export interface TemplateOverrides {
  workloads: Record<string, { cpu?: number; memory_mb?: number; env?: { name: string; value: string }[]; files?: { path: string; content: string }[] }>
  volumes: Record<string, { size_mb?: number }>
}
/** テンプレートを適用する要求 */
export interface ApplyTemplateRequest {
  template_id: string
  name?: string
  values?: Record<string, string>
  overrides?: TemplateOverrides
}
/** 適用の手順 1 つ */
export interface ApplyStep {
  kind: "volume" | "workload" | "route"
  name: string
  status: "pending" | "running" | "done" | "failed"
  error?: string
  resource_id?: string
}
/** テンプレートの適用 */
export interface TemplateApply {
  id: string
  template_id: string
  name: string
  status: "running" | "succeeded" | "failed"
  error: string
  steps: ApplyStep[]
  done: number
  total: number
  created_at: string
}
/** 適用で使った値と案内(自動で作ったパスワードを含む) */
export interface TemplateApplyValues {
  values: Record<string, string>
  notes: string
}
// --- features/specs/api.ts ---
/** spec 1 つ */
export interface SpecTemplate {
  id: string
  name: string
  version: number
  image: string
  command: string[]
  args: string[]
  ports: { name: string; port: number; protocol: "http" | "tcp" | "udp" }[]
  data_paths: string[]
  env_names: string[]
  file_paths: string[]
  workloads: { id: string; name: string; follow: boolean }[]
  updated_at: string
}
/** 環境変数と設定ファイル(値つき) */
export interface SpecValues {
  env: { name: string; value: string }[]
  files: { path: string; content: string }[]
}
// --- features/github/api.ts ---
/** GitHub の接続の状態。available が false なら、この PaaS に GitHub 連携の設定が無い */
export interface GithubStatus {
  available: boolean
  connected: boolean
  login: string
  permissions_url: string
}
/** 選べるリポジトリ */
export interface GithubRepo {
  id: number
  full_name: string
  default_branch: string
  /** 説明、主な言語、最後に push された時刻(無ければ null) */
  description: string | null
  language: string | null
  pushed_at: string | null
  private: boolean
  archived: boolean
}
/** リポジトリの中のフォルダ。kinds に「Dockerfile」があれば、そのフォルダに Dockerfile がある */
export interface GithubFolder {
  path: string
  kinds: string[]
}
/** リポジトリの構成(質問 2、3、6 の選択肢と初期値) */
export interface GithubSource {
  folders: GithubFolder[]
  dockerfiles: string[]
  image: string
  /** Dockerfile のパスごとの、EXPOSE のポート(分かるものだけ) */
  ports: Record<string, number>
  branch: string
  default_branch: string
  branches: string[]
}
/** ビルドの手順 1 つ */
export interface GithubBuildStep {
  name: string
  status: string
  conclusion: string
}
/** リポジトリとワークロードの結び付け */
export interface GithubLink {
  id: string
  project_id: string
  repository: string
  branch: string
  folder: string
  method: "dockerfile" | "railpack"
  dockerfile: string
  workload_name: string
  workload_id: string | null
  spec_id: string | null
  auto_update: boolean
  status: "building" | "deploying" | "live" | "failed"
  failed_stage: "" | "build" | "deploy"
  message: string
  build_status: "" | "running" | "success" | "failure"
  build_url: string
  build_steps: GithubBuildStep[]
  failed_step: string
  commit: string
  created_at: string
}
/** 質問の答え(結び付けを作る要求) */
export interface CreateLinkRequest {
  repository: string
  branch: string
  name: string
  folder: string
  method: "dockerfile" | "railpack"
  dockerfile?: string
  env: { name: string; value: string }[]
  files: { path: string; content: string }[]
  public: { port: number; host: string } | null
  internal: { port: number; protocol: "tcp" | "udp" } | null
  data: { path: string; size_mb: number }[]
  cpu: number
  memory_mb: number
  /** 最初に動かす台数 */
  count: number
  /** ビルドの後にすること。command は job のとき */
  launch: "workload" | "job" | "spec"
  command: string
  auto_update: boolean
}
// --- features/jobs/api.ts ---
/** 予定の種類(日本時間で動く) */
export type ScheduleKind = "manual" | "once" | "hourly" | "daily" | "weekly" | "cron"
/** 曜日(英字 3 文字) */
export type Weekday = "sun" | "mon" | "tue" | "wed" | "thu" | "fri" | "sat"
/** 予定。種類ごとに、使う項目だけが入る */
export interface JobSchedule {
  kind: ScheduleKind
  at: string | null
  minute: number | null
  time: string | null
  weekday: Weekday | null
  cron: string | null
  /** 画面に出す説明(日本語) */
  text: string
}
/** 実行の状態 */
export type RunState = "queued" | "starting" | "running" | "succeeded" | "failed" | "skipped" | "cancelled"
/** ジョブの、いちばん新しい実行(一覧に出す要約) */
export interface JobLastRun {
  id: string
  state: RunState
  reason: string
  exit_code: number | null
  created_at: string
}
/** ジョブの定義 */
export interface JobDef {
  id: string
  name: string
  spec_id: string
  spec_name: string
  spec_exists: boolean
  cpu: number
  memory_mb: number
  volumes: Record<string, string>
  command: string
  schedule: JobSchedule
  enabled: boolean
  next_run_at: string | null
  last_run: JobLastRun | null
  created_at: string
}
/** 作る、変えるときの入力。予定は、種類に合う項目だけを入れる */
export interface JobInput {
  name: string
  spec_id: string
  command: string
  cpu: number
  memory_mb: number
  volumes: Record<string, string>
  schedule: { kind: ScheduleKind; at?: string; minute?: number; time?: string; weekday?: Weekday; cron?: string }
}
/** 実行の記録 1 件 */
export interface JobRun {
  id: string
  job_id: string
  job_name: string
  spec_name: string
  command: string
  trigger: "manual" | "schedule"
  scheduled_for: string | null
  state: RunState
  reason: string
  exit_code: number | null
  cpu: number
  memory_mb: number
  created_at: string
  started_at: string | null
  finished_at: string | null
  logs_saved: boolean
}
/** 実行のログの 1 行 */
export interface JobLogLine {
  time: string
  stream: string
  message: string
}
/** 実行のログ。source が live なら動いている最中の分で、saved なら終わったあとに保存した分 */
export interface JobLogs {
  items: JobLogLine[]
  truncated: boolean
  source: "saved" | "live"
}
// --- features/admin/api.ts ---
/** 管理者の画面のタブ */
export interface AdminTab {
  key: string
  label: string
}
/** 概要の数 */
export interface AdminOverview {
  users: number
  active_users: number
  banned_users: number
  admins: number
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  job_runs_24h: number
  active_invitations: number
  blocked_ips: number
}
/** ユーザー 1 人 */
export interface AdminUser {
  id: string
  user_name: string
  role: "user" | "admin"
  status: "active" | "banned"
  locked: boolean
  locked_until: string | null
  must_change_password: boolean
  projects: number
  workloads: number
  created_at: string
}
/** 上限の値(無いものは、既定の値を使う) */
export interface QuotaValues {
  projects: number | null
  workloads: number | null
  volumes: number | null
  volume_total_mb: number | null
  volume_mb: number | null
  cpu_millis: number | null
  memory_mb: number | null
}
/** 既定の上限 */
export type QuotaDefaults = { [key in keyof QuotaValues]: number }
/** 1 人の上限と、使っている量 */
export interface UserQuota {
  limits: QuotaDefaults
  usage: Omit<QuotaDefaults, "volume_mb">
  overrides: QuotaValues
}
/** 招待 1 件(コードは含まない) */
export interface AdminInvitation {
  id: string
  note: string
  status: "active" | "used" | "expired" | "revoked"
  created_by: string | null
  created_at: string
  expires_at: string
  used_by: string | null
  used_at: string | null
  revoked_at: string | null
}
/** 作ったばかりの招待(コードは、このときだけ読める) */
export interface NewInvitation {
  id: string
  code: string
  expires_at: string
}
/** ログイン履歴 1 件 */
export interface AdminLoginEvent {
  id: number
  user_id: string | null
  user_name: string
  kind: "signup" | "login"
  result: "success" | "failure"
  reason: string | null
  ip: string
  user_agent: string
  occurred_at: string
}
/** 全ユーザーのワークロード 1 件 */
export interface AdminWorkload {
  id: string
  name: string
  project_id: string
  project_name: string
  user_id: string
  user_name: string
  cpu: number
  memory_mb: number
  count: number
  created_at: string
}
/** 怪しい IP */
export interface SuspiciousIp {
  ip: string
  failures: number
  successes: number
  user_names: number
  last_seen: string
  blocked: boolean
}
/** ブロック 1 件 */
export interface AdminBlock {
  id: string
  network: string
  reason: string
  created_by: string
  created_by_name: string
  created_at: string
  expires_at: string | null
}
/** 監査ログ 1 件 */
export interface AdminAuditLog {
  id: number
  time: string
  actor_id: string
  actor_name: string
  action: string
  target: string
  detail: string
  ip: string
}
/** ページ送りの応答 */
export interface Page<Item> {
  items: Item[]
  next_cursor: string | null
}
```

## 付録 C: 画面に出る全部の文言(抜けの確認用)

ファイルごとに、画面や読み上げに使う日本語をコードから取り出したものです。`+` でつなぐ文は、間に値が入ります。

### app/layout.tsx

- コンテナを、かんたんに公開できます。

### components/AuthForm.tsx

- ユーザー名かパスワードが違います。
- 登録する
- ログイン
- ユーザー名
- 3〜32 文字の英数字と - _ が使えます。
- パスワード
- 12 文字以上で入れてください。
- 招待コード
- ログインする
- 登録済みの方は
- はじめての方は
- 登録
- 招待コードをお持ちの方は

### components/Dialog.tsx

- 閉じる
- やめる
- DialogProvider の中で使ってください
- とは
- なんで必要なの?
- たとえば

### components/PeriodSelect.tsx

- 1 時間
- 6 時間
- 24 時間
- 7 日
- 期間

### components/Shell.tsx

- 明るい表示
- 暗い表示
- 構成図
- ワークロード
- ボリューム
- サービス
- ルート
- ジョブ
- ログ
- 設定
- プロジェクトを切り替え
- サーバーにつながりません。しばらくしてから、画面を読み直してください。
- 読み込んでいます...
- プロジェクト
- アカウント
- 管理
- 本文へ移る
- さんのメニュー
- プロジェクト一覧
- ログアウト
- メニュー

### components/SizeBox.tsx

- 小さなサイト、bot
- ふつうの Web アプリ、API
- 画像を扱うアプリ、WordPress
- データベース、Java のアプリ
- 計算やメモリを多く使うもの
- 1 台の CPU とメモリ
- コア
- 数字で決める
- CPU 0.05 〜 4 コア、メモリ 64 〜 8192 MB
- CPU(コア)
- メモリ(MB)
- CPU は 0.05 〜 4 の数字で入れてください。
- メモリは 64 〜 8192 の数字で入れてください。

### components/ui.tsx

- コピー
- コピーしました
- 読み込んでいます...
- 読み込めませんでした。
- もう一度読む
- は準備中です。

### features/account/Account.tsx

- 今のパスワード
- 新しいパスワード(12 文字以上)
- ✓ パスワードを変えました。ほかの場所のログインは切れました。
- パスワードを変える
- アカウント
- パスワードを変えてください。
- 一時のパスワードでログインしています。新しいパスワードを決めるまで、ほかの画面は使えません。
- さんの上限と使用量
- プロジェクト
- 個
- ワークロード
- ボリューム
- ボリュームの合計
- CPU の合計
- コア
- メモリの合計
- ボリューム 1 つは、
- MB までです。台数が 2 台以上のときは、1 台分 × 台数で数えます。
- パスワード
- ログインの履歴
- いつ
- できごと
- 結果
- 場所(IP)
- 登録
- ログイン
- ✓ 成功
- ▲ 失敗
- まだ記録はありません。

### features/admin/AdminPanel.tsx

- 控えたので閉じる
- もっと見る
- プロジェクトの数
- 個
- ワークロードの数
- ボリュームの数
- ボリュームの合計
- ボリューム 1 つの大きさ
- CPU の合計
- ミリコア
- メモリの合計
- const rows: [string, string][] = [     ["ユーザー", data.users + " 人(使える " + data.active_users + "、BAN " + data.banned_users + "、管理者 " + data.admins + ")"],     ["プロジェクト", String(data.projects)],     ["ワークロード", String(data.workloads)],     ["ボリューム", data.volumes + " 個・合計 " + data.volume_total_mb + " MB"],     ["この 24 時間のジョブの実行", String(data.job_runs_24h)],     ["使える招待", String(data.active_invitations)],     ["ブロック中の IP", String(data.blocked_ips)],   ]   return (
- 項目
- 数
- の上限
- 空欄のままなら、既定の上限を使います。
- 既定
- いま使っている量:
- やめる
- 保存する
- ユーザー名で探す
- 探す
- の一時のパスワード
- 一時のパスワード
- このパスワードは、いま見せるだけで、もう一度は見られません。本人に伝えてください。本人は、最初のログインで新しいパスワードを決めます。
- ユーザー名
- 役割
- 状態
- プロジェクト / ワークロード
- 登録した日
- 操作
- 管理者
- ふつう
- 使える
- ・ロック中
- ・パスワードの変更待ち
- の BAN を解く
- BAN を解けませんでした
- BAN を解く
- を BAN する
- を BAN しますか?
- ログインできなくなり、いまのログインも切れます。動いているワークロードは、そのままです。
- BAN する
- BAN できませんでした
- のロックを解く
- ロックを解けませんでした
- ロックを解く
- に一時のパスワードを出す
- に一時のパスワードを出しますか?
- いまのパスワードは使えなくなり、いまのログインも切れます。一時のパスワードは、1 回だけ見せます。
- 出す
- 出せませんでした
- パスワードを一時発行
- の管理者を外す
- を管理者にする
- 役割を変えられませんでした
- 管理者を外す
- 管理者にする
- の上限を変える
- 上限
- 見つかりませんでした。
- 使えます
- 使われました
- 期限切れ
- 取り消しました
- 招待コードを作りました
- 招待コード
- この招待コードは、いま見せるだけで、もう一度は見られません。控えてから、招待する人に伝えてください。
- 使える時間(1 〜 720)
- メモ(誰に渡すか)
- 招待コードを作る
- 使える時間は、1 〜 720 の数字で入れてください。
- メモ
- 作った日
- 期限
- 使った人
- 招待(
- )を取り消す
- この招待を取り消しますか?
- このコードでは、登録できなくなります。
- 取り消す
- 取り消せませんでした
- まだありません。
- 結果で絞る
- すべての結果
- 成功
- 失敗
- ユーザー名で絞る
- 絞る
- いつ
- 種類
- 結果
- 登録
- ログイン
- 名前で探す
- ワークロードの名前
- ユーザー
- プロジェクト
- ワークロード
- CPU / メモリ
- 台数
- コア・
- ここは、全員に使う既定の上限です。1 人だけ変えるときは、「ユーザー」の「上限」から。
- 保存しました。
- 保存できませんでした
- 既定の上限を保存する
- ブロックする
- IP か範囲(203.0.113.5 や 203.0.113.0/24)
- 理由
- 時間(空なら、解くまで)
- ブロック中
- ブロック中の IP はありません。
- いつから
- いつまで
- 解くまで
- のブロックを解く
- 解けませんでした
- 解く
- 怪しい IP(この 24 時間に、ログインの失敗が多いもの)
- いまはありません。
- 試したユーザー名の数
- 最後
- をブロックする
- ログインの失敗が多い
- BAN した
- BAN を解いた
- ロックを解いた
- 一時のパスワードを出した
- 役割を変えた
- 招待を作った
- 招待を取り消した
- IP をブロックした
- IP のブロックを解いた
- 既定の上限を変えた
- ユーザーの上限を変えた
- 操作で絞る
- すべての操作
- 操作した人
- 相手
- 内容
- 管理
- 管理のメニュー

### features/admin/api.ts

- 概要
- ユーザー
- 招待
- ログイン履歴
- ワークロード
- 上限
- セキュリティ
- 監査ログ

### features/diagram/Diagram.tsx

- 公開 URL
- ワークロード
- ボリューム
- ＋ 追加
- GitHub、テンプレート、イメージから、アプリを作る
- 消えないデータの置き場所
- インターネットに公開する入口
- 構成図
- 最初のワークロードを作りましょう
- GitHub のリポジトリを選ぶだけで、アプリを起動して、インターネットに公開できます。
- ＋ ワークロードを追加する

### features/diagram/Panel.tsx

- 閉じる

### features/diagram/layout.ts

- インターネット
- 外からのアクセス
- パス
- 件
- 台
- 共有
- 専用
- 利用可能

### features/github/CodeWizard.tsx

- 動かすリポジトリはどれですか?
- どこで組み立てますか?
- どうやって組み立てますか?
- .env はありますか?
- 設定ファイルはありますか?
- 外に公開する必要はありますか?
- 同じプロジェクトのほかのワークロードから通信する必要はありますか?
- データを残す必要はありますか?
- どう動かしますか?
- この設定で大丈夫ですか?
- リポジトリ
- フォルダ
- 組み立て方
- 設定ファイル
- 外への公開
- 内部の通信
- データ
- 起動
- 確認
- GitHub につながりました。リポジトリを選んでください。
- GitHub で許可されませんでした。つなぐには、GitHub の画面で「許可」を押してください。
- GitHub につなげませんでした。もう一度試してください。直らないときは、時間をおいてからやり直してください。
- メモリ
- と
- が、使える残りを超えます。小さくするか、使っていないワークロードを止めてください。
- ワークロードを追加する
- 準備中
- 追加完了
- 質問
- この PaaS では、GitHub との連携が設定されていません。
- 管理する人が、GitHub の OAuth の設定(GITHUB_CLIENT_ID など)を入れると使えるようになります。それまでは、イメージの名前かテンプレートから追加してください。
- GitHub のリポジトリを選ぶには、まず GitHub とつなぎます。GitHub の画面で、このサービスに許可を出してください。
- 許可すると、公開のリポジトリの一覧を読み、自動更新用のファイルを 1 つ追加できます。許可は、あとから GitHub の設定で取り消せます。
- GitHub につなぐ
- GitHub の
- 書き込める公開のリポジトリが見つかりませんでした。
- リポジトリの中を読んでいます...
- どのブランチを動かしますか?
- このブランチへ push するたびに、自動で入れ替わります。
- GitHub との接続を解除しますか?
- 作ったワークロードは、そのまま動き続けます。自動更新は、つなぎ直すまで止まります。
- 解除する
- 解除できませんでした
- GitHub との接続を解除する
- アプリのコードがあるフォルダを選びます。
- 一番上(/)
- Dockerfile あり
- に Dockerfile が見つかりました
- Dockerfile を使う
- このフォルダの Dockerfile のとおりに組み立てます。
- おまかせ(Railpack)
- コードを見て、組み立て方を自動で決めます。
- .env と環境変数とは
- .env は、秘密の値を書いておくファイルです。
- ありません
- このまま進めます
- あります
- API の鍵などの秘密の値を読み込みます
- .env の中身
- ここにドロップするか、貼り付けます
- 「名前=値」の形になっていない行があります。
- コードを変えずに差し替えたいファイルです。指定した場所に置きます。秘密の値は .env に入れてください。
- config.yaml などを置きます
- はい、公開します
- URL を知っている人が開けるように、ルートを作ります。
- いいえ
- 公開 URL は作りません。
- 公開できるのは HTTP だけです。
- どのポートで待ち受けていますか?
- 1 〜 65535 の数字を入れてください。
- 公開 URL
- ドメインの前の部分
- 別のランダムな名前にする
- 小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)
- 内部の名前と IPとは
- ほかのワークロードからは呼びません
- はい
- ほかのワークロードから呼べるように、サービスを作ります
- 通信の種類
- ポート
- 起動し直すと、アプリの中に書いたファイルは消えます。
- はい、残します
- 投稿や画像などを、消えないようにします。
- アプリがデータを保存するフォルダパスを入れてください。絶対パス(/ で始まるパス)をおすすめします。
- 容量(MB)
- マウントするパス
- この行を外す
- 外す
- / で始まるフォルダの場所を入れてください。
- + 行を追加する
- データベースは、別のワークロードとして、あとからテンプレートで追加します。
- ビルドの後、どうしますか?
- 起動する
- ワークロードとして、動かし続けます。
- ジョブにする
- 押したときに 1 回動かします。予定は、ジョブの画面で決められます。
- spec を保存するだけ
- あとで、spec の画面から起動します。
- 実行するコマンド
- 台数
- 台
- データを残すワークロードは、1 台で動かします。
- 2 台以上にすると、1 台が止まっても開けます。同じものが並んで動くので、台数の分だけ CPU とメモリを使います。
- 合わせて
- コア・
- 使える残りは
- MB です。
- ワークロードの名前
- 小文字の英字で始めて、英数字とハイフンで入れてください。
- 項目
- 内容
- 直す
- (ブランチ
- 件
- なし
- (HTTP・ポート
- 公開しない
- 残さない
- ビルドの後
- 起動する(
- 台)
- ジョブにする(
- を直す
- この内容で、スペックの最初の版(v1)を作ります。GitHub のリポジトリには自動更新用のファイルを 1 つ追加します。
- 戻る
- 次へ
- この内容で追加する

### features/github/GithubProgress.tsx

- リポジトリ
- フォルダ
- 組み立て方
- 設定ファイル
- 外への公開
- 内部の通信
- データ
- 起動
- 確認
- 準備中
- 追加完了
- ビルドする場所を用意する
- コードを取り出す
- イメージの置き場所にログインする
- イメージを組み立てる
- イメージを置く
- 終わったことを知らせる
- 終わりました
- 失敗しました
- 実行中
- 待っています
- ワークロードを追加する
- 何が起きたか:ビルドは終わりましたが、起動の準備で止まりました。
- 何が起きたか:ビルドに失敗しました。
- 失敗した手順:
- 理由は分かりません。
- 次にすること:
- 内容を確かめて、「もう一度やる」を押してください。
- GitHub のビルドの記録で理由を見て、コードを直して push するか、「もう一度やる」を押してください。
- ビルドの手順
- もう一度やる
- GitHub のビルドの記録を開く
- 追加の最初に戻る
- ビルドしています
- 起動しています
- ビルド
- GitHub が始めるのを待っています
- を起動する
- 受け付けられるようになるのを待っています
- ログを見る
- ポートを確かめる
- 。この画面を閉じても、準備は続きます。
- この画面を閉じても、準備は続きます。
- spec ができました
- push するたびに、spec が新しい版になります。起動は spec の画面から、ジョブはジョブの画面から行います。
- spec を開く
- ジョブを開く
- 追加が終わりました
- 内部の名前とは
- 公開 URL
- 外には公開していません。
- 内部の接続先
- プロジェクトの詳細 URL(自分用。ログインが必要です)
- ワークロードを開く
- ワークロードの一覧を見る
- GitHub との結び付け
- GitHub と結び付いています
- (ブランチ
- )に push すると、
- 自動で新しい版に入れ替わります。
- いまは自動では入れ替えません。
- 反映した commit:
- 自動更新を止める
- 自動更新を始める
- GitHub との結び付けを解除しますか?
- ワークロードは、そのまま動き続けます。push しても、入れ替わらなくなります。リポジトリに追加した自動更新用のファイルは、残ります。
- 解除する
- 結び付けを解除する

### features/github/RepoList.tsx

- すべて
- リポジトリを探す
- 名前か説明
- 所有者
- 言語
- 件
- 件のうち
- 当てはまるリポジトリはありません。
- リポジトリの一覧
- アーカイブされているので選べません
- ブランチ
- に更新

### features/jobs/JobList.tsx

- 月
- 火
- 水
- 木
- 金
- 土
- 日
- 待っています
- 起動しています
- 実行中
- ✓ 成功しました
- ▲ 失敗しました
- 飛ばしました
- 止めました
- 終了コード
- ジョブを変える
- 新しいジョブ
- 名前
- 朝のまとめメール
- 動かす spec
- このプロジェクトには、まだ spec がありません。先に spec を作ってください。
- に使う共有のボリューム(無ければ、つなぎません)
- つなぎません
- 実行するコマンド
- 選んだ spec の中身と環境変数で起動して動かします。空白で区切って書きます(シェルは通らないので、「&&」や「|」は使えません)。
- いつ動かしますか?
- 押したとき
- 決めた日時に 1 回
- 決まった時間にくり返す
- 日時(日本時間)
- くり返し
- 1 時間ごと
- 毎日
- 毎週
- 自分で書く(cron)
- 曜日
- 時刻(日本時間)
- 毎時 何分
- 0 〜 59 の数字で入れてください。
- cron の書き方
- 分、時、日、月、曜日の順に、空白で区切ります。間隔は 5 分以上にしてください。
- 5 つに区切って入れてください。
- 前の回がまだ動いていたら、その回は飛ばします。
- やめる
- 保存する
- 作る
- のログ
- まだ出力がありません。
- 出力はありませんでした。
- ログ
- [エラー出力]
- 長いので、最後の部分だけを出しています。
- 閉じる
- ジョブ
- ＋ ジョブを作る
- spec を、押したときや決まった時間に 1 回動かして、終わったら止めます。専有のボリュームは、ジョブにはつなげません(共有のボリュームはつなげます)。
- ジョブはまだありません。
- 手で動かす
- 予定どおり動きます
- 休み中
- いつ
- 次の回
- (もうありません)
- コア・
- コマンド
- 前の回
- spec が無いので、動かせません。「変える」から、別の spec を選んでください。
- を今すぐ動かす
- を今すぐ動かしますか?
- の中身で 1 回動かします。予定はそのままです。
- 動かす
- 動かせませんでした
- 今すぐ動かす
- の予定を
- 休む
- 再開する
- 変えられませんでした
- 予定を休む
- 予定を再開する
- を変える
- 変える
- を削除
- を削除しますか?
- これからは動かなくなります。実行の記録は残ります。動いている回があるときは、止めてから削除してください。
- 削除する
- 削除できませんでした
- 削除
- 実行の記録
- まだありません。
- 読み込んでいます...
- きっかけ
- 結果
- 操作
- 手で
- 予定
- のログを見る
- の実行を止める
- 止められませんでした
- 止める

### features/jobs/api.ts

- 前の回がまだ動いています。終わるのを待つか、下の「実行の記録」で止めてから、もう一度試してください。
- 前の回の後片付けがまだ終わっていません。少し待ってから、もう一度試してください。
- ジョブは 1 つのプロジェクトに 50 個までです。使わないジョブを削除してから、作ってください。
- 同じ名前のジョブがあります。別の名前にしてください。
- 使っていないものを減らしてから、もう一度試してください。
- ジョブの spec が見つかりません。「変える」から、別の spec を選んで保存してください。
- 環境変数や設定ファイルの値を読めませんでした。spec の画面で入れ直してから試してください。
- この実行は、もう終わっています。「実行の記録」を読み込み直して、結果を確かめてください。

### features/logs/ProjectLogs.tsx

- ログ
- すべて

### features/panel/ConfigTab.tsx

- 環境変数
- ＋ 追加
- 環境変数はありません。
- 環境変数の名前
- 新しい環境変数
- の値
- 値
- この行
- を外す
- ~ コマンド
- ~ 引数
- ~ 大きさ
- 環境変数の名前は英数字と _ で、重ならないように入れてください。
- イメージのデフォルト
- スペース区切り
- ファイル

### features/panel/LogsTab.tsx

- コンテナ
- すべて

### features/panel/MountsTab.tsx

- ボリューム
- 反映しますか?
- 。起動し直します。ボリュームのデータは残ります。
- 反映する
- 反映できませんでした
- ボリュームマウント
- ＋ 追加
- マウントはありません。
- ボリュームを選ぶ
- マウントするパス
- このマウントを外す
- ボリュームを選び、/ で始まる場所を、重ならないように入れてください。
- ワークロードを削除しても、ボリュームは残ります。

### features/panel/OverviewTab.tsx

- 台数を変えられませんでした
- スケール
- 台数を減らす
- 台
- 台数を増やす
- 台(今は
- 台が稼働中)
- に変更
- 戻す
- 反映する
- コンテナ
- ● 稼働中
- ● 起動中
- 再起動
- 回
- 稼働中のコンテナはありません。
- 中身
- スペックの版
- (反映中)
- 作成
- 環境変数
- 件
- マウント
- 内部の名前
- なし
- 公開 URL
- まだ動き始めていないので、今は開けません。

### features/panel/ServiceTab.tsx

- ポート
- DNS(プロジェクトの中からの呼び先)
- 公開ポート
- ＋ 追加
- ポートを公開すると、プロジェクトの中で使える名前が払い出されます。
- ポートの名前
- の番号
- の種類
- を外す
- 名前は英小文字で始めて 15 文字まで、番号は 1〜65535 で入れてください。
- 公開 URL
- ルートを開く
- 外には公開していません。

### features/panel/apply.ts

- 同じ spec を使っている
- used.name).join("、") + " も変わります。" : ""     const ok = await dialogs.confirm(
- 反映しますか?
- 。起動し直します。
- 反映する
- 反映できないものがありました
- 反映できませんでした

### features/panel/parts.tsx

- 未反映の変更があります
- 破棄
- 反映する

### features/projects/ProjectList.tsx

- workload.status === "preparing")   let note = "すべて稼働中"   let cls = ""   if (project.status === "creating") note = "準備しています"   else if (project.status === "deleting") note = "削除中"   else if (!data) note = "読み込んでいます"   else if (bad)
- ▲ 問題あり
- 準備中のものがあります
- まだ何もありません
- なし
- プロジェクト一覧
- ＋ プロジェクトを作る
- プロジェクトは、一緒に使うワークロード(動かすもの)のまとまりです。
- GitHub につながりました。プロジェクトを開いて、「ワークロードを追加する」から、リポジトリを選べます。
- GitHub で許可されませんでした。もう一度つなぐときは、GitHub の画面で「許可」を押してください。
- GitHub につなげませんでした。もう一度試してください。
- プロジェクトの名前
- サークルの出欠アプリ
- やめる
- 作る
- プロジェクト
- ワークロード
- 数
- ようす
- まだプロジェクトがありません。「プロジェクトを作る」から始めます。

### features/routes/AccessLogs.tsx

- アプリのエラー
- 見つからない
- 呼びかけの間違い
- 別の場所へ
- 成功
- = 1000) return (milliseconds / 1000).toFixed(1) + " 秒"   return (milliseconds
- ミリ秒
- 時刻
- 結果
- 呼びかけ
- かかった時間
- 届け先
- 相手の IP
- 今は無いワークロード
- すべて
- 成功(200 番台)
- 別の場所へ(300 番台)
- 呼びかけの間違い(400 番台)
- アプリのエラー(500 番台)
- パスの始まり
- 当てはまる呼びかけはありません。
- この期間に届いた呼びかけはありません。URL を開くと、数秒でここに出ます。
- もっと見る
- 新しい方から
- 件までです。期間や条件を狭めると、古いものも見られます。
- URL の ? から後ろは、秘密の値が入ることがあるので、残していません。

### features/routes/RouteList.tsx

- (ポート
- / で始めて、英数字と - . _ ~ / で入れてください。
- 同じ URL とパスのルートがもうあります。
- 小文字の英数字とハイフンで入れてください。
- この公開 URL はもう使われています。
- item.key === target)   const bad = !!hostError || !!pathText || !chosen || (!host && !hostName)   const title = host ? "パスを追加する" : "新しいルート"   return (
- に足します。
- 公開 URL
- 公開 URL の名前
- 別のランダムな名前にする
- パス
- 最初のパス
- /api にすると、/api で始まる呼びかけが、この届け先に届きます。
- ふつうは / のままで大丈夫です。パスはあとから足せます。
- 届け先のワークロード
- 届け先にできるワークロードがありません。HTTP のポートが要ります。サービスのタブで足してください。
- やめる
- 追加する
- 作る
- ルートを削除しますか?
- と、その中の
- 件のパスを消します。この URL は開けなくなります。ワークロードは動いたままです。
- 削除する
- 削除できませんでした
- をコピー
- を削除
- ルートを削除する
- の表示
- パス(
- アクセスログ
- の届け先
- 届け先を変えますか?
- への呼びかけが、これからは
- に届きます。
- 変える
- 変えられませんでした
- このパスを削除しますか?
- 最後のパスなので、
- は開けなくなります。
- への呼びかけは、残りのパスに合うものがあれば、そちらに届きます。
- 削除
- にパスを追加する
- ＋ パスを追加する
- ルート
- ＋ ルートを作る
- 公開 URL ごとに、どのパスをどのワークロードに届けるかを決めます。
- ルートはまだありません。外には何も公開していません。

### features/services/ServiceList.tsx

- 1 〜 65535 の数字で入れてください。
- service.workload_id === workloadId && service.port === Number(port)) ? "このポートのサービスがもうあります。" : ""   return (
- 新しいサービス
- どのワークロードを呼べるようにしますか?
- を呼べるようにします。
- ポート(アプリが待っている番号)
- 通信の種類
- ブラウザや Web API なら HTTP です。公開 URL をつなげるのは HTTP だけです。
- 作るとスペックの新しい版ができて、ワークロードが起動し直します。
- やめる
- 作る
- まだ削除できません
- がこのサービスを使っています。先にルートのタブで、そのパスを削除するか、届け先を変えてください。
- を削除しますか?
- ほかのワークロードから呼べなくなります。スペックの新しい版ができて、起動し直します。
- 削除する
- 削除できませんでした
- サービス
- ＋ サービスを作る
- 内部の名前とは
- 同じプロジェクトの中から、ワークロードを呼ぶための窓口です。インターネットからは開けません。
- サービスはまだありません。
- ワークロード
- 内部の接続先
- 種類
- 公開 URL
- 操作
- なし
- の接続先をコピー
- を削除
- 削除

### features/settings/ProjectSettings.tsx

- 設定
- プロジェクト
- プロジェクトの名前
- 画面に出す名前だけが変わります。ワークロードごとの CPU とメモリや環境変数は、ワークロードの画面で変えます。
- 名前を変えました。
- 名前を変える
- プロジェクトを削除する
- 中のワークロード、ボリューム(データも)、サービス、ルートが、すべて消えます。元には戻せません。
- 」を削除しますか?
- 削除する
- 削除できませんでした
- 削除しています

### features/specs/EditDialog.tsx

- 保存しました。次のワークロードは入れ替えられませんでした:
- spec を直す
- を直す
- イメージ
- 環境変数(1 行に「名前=値」)
- 「名前=値」の形になっていない行があります。
- ポート
- ポートは 1 〜 65535 の数字で入れてください。
- 保存すると、
- が新しい版に入れ替わります。
- この spec から自動で入れ替わるワークロードはありません。
- 閉じる
- 新しい版にする
- 適用する
- を適用する
- 選んだワークロードの中身が、この spec の v
- になります。大きさと台数は、そのままです。
- ワークロード
- 選んでください
- やめる

### features/specs/LaunchDialog.tsx

- 起動する
- を起動する
- ワークロードの名前
- 小文字の英字で始めて、英数字とハイフンで入れてください。
- 台数
- 台
- に使うボリューム
- 選んでください
- 先に、ボリュームのタブでボリュームを作ってください。
- ランダムな公開 URL を入れる
- 公開 URL(空なら公開しない)
- 公開 URL の名前
- やめる

### features/specs/Pending.tsx

- 下書きを消しますか?
- の入力した内容を消します。
- 消す
- 消せませんでした
- 作成中
- 失敗しました
- ビルド中
- 状況を見る
- 入力の途中・
- 続きから
- の下書きを消す
- GitHub との結び付けを解除しますか?
- push しても、新しい版にならなくなります。spec とワークロードは残ります。
- 解除する
- 解除できませんでした
- (ブランチ
- )に push すると、新しい版になります。
- 結び付けを解除する

### features/specs/SpecList.tsx

- を削除しますか?
- すべての版を消します。元に戻せません。
- 削除する
- 削除できませんでした
- ポート
- 環境変数
- 件
- 設定ファイル
- 0 ? "データ " + spec.data_paths.join("、") : "",   ].filter(Boolean)   return (
- に更新
- (イメージは中身に保存されています)
- 使っているワークロード:
- なし
- (自動の入れ替えは停止中)
- 起動する
- ジョブにする
- 適用する
- 直す
- 使っているワークロードがあるので、削除できません
- ＋ 新しく作る
- 何を動かすか(イメージ、環境変数、ポートなど)をまとめたものです。大きさと台数は、起動するときに決めます。
- spec はまだありません。

### features/volumes/VolumeList.tsx

- 小文字の英字で始めて、英数字とハイフンで入れてください。
- item.name === name)       ? "この名前のボリュームがもうあります。"       : ""   const sizeBad = !sizeOk(size, 1024, max)   return (
- 新しいボリューム
- 名前
- 容量(MB)
- の、1024 の倍数で入れてください。
- 使い方
- 1 つのワークロードだけで使う
- 複数で一緒に使う
- やめる
- 作る
- を外しますか?
- から
- が見えなくなり、起動し直します。ボリュームのデータは残ります。
- 外す
- 外せませんでした
- を削除しますか?
- 中のデータも消えます。元には戻せません。
- 削除する
- 削除できませんでした
- ボリューム
- ＋ ボリュームを作る
- データを残しておく場所です。押すと、つないでいるワークロードが見られます。
- ボリュームはまだありません。
- 共有
- 専用
- つないでいません
- 件につないでいます
- 作っています
- 広げています
- 削除しています
- の容量を増やす
- 容量を増やす
- つないでいるワークロード
- まだどこにもつないでいません。
- を
- から外す
- をワークロードにつなぐ
- ＋ ワークロードにつなぐ
- を削除
- ボリュームを削除する

### features/volumes/dialogs.tsx

- の容量を増やす
- 今の容量は
- MB です。増やしたあと、小さくすることはできません。
- 新しい容量(MB)
- の、1024 の倍数で入れてください。小さくはできません。
- やめる
- 増やす
- mount.path === path) ?? false   const bad = !pickedVolume || !pickedWorkload || !pathOk(path) || dup   const title = workload ? workload.name + " にボリュームをつなぐ" : (volume?.name ?? "") + " をワークロードにつなぐ"   return (
- つなぐボリューム
- つなげるボリュームがありません。先にボリュームのタブで作ってください。
- つなぐワークロード
- マウントするパス
- / で始まるフォルダの場所を入れてください。
- このワークロードは、同じ場所に別のボリュームをつないでいます。
- つなぐとスペックの新しい版ができて、ワークロードが起動し直します。
- つなぐ

### features/workloads/Choose.tsx

- すべて
- サイト
- 道具
- データベース
- 監視とグラフ
- 開発
- ← ワークロードの一覧
- ワークロードを追加する
- 選んだ内容から、スペック(動かし方の設定)を作って動かします。
- 自分のコード
- GitHub のリポジトリを選んで、質問に答えながら公開します。
- この PaaS には GitHub との連携が設定されていないため、いまは使えません。イメージの名前かテンプレートから追加してください。
- リポジトリを選ぶ(使えません)
- リポジトリを選ぶ
- イメージの名前から
- コンテナのイメージの名前(例: nginx:1.27)を入れて動かします。詳しい人向けです。
- イメージを入れる
- テンプレート
- できあがったアプリを選ぶだけで使えます。要るワークロード、ボリューム、サービス、ルートをまとめて作ります。
- テンプレートを探す
- 名前や、やりたいことで探す
- 見つかりませんでした。言葉を短くするか、「すべて」を選んでください。

### features/workloads/ImageForm.tsx

- 小文字の英字で始めて、英数字とハイフンで入れてください
- この名前はもう使われています
- 小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)
- この名前はすでに使われています
- ワークロードは作れましたが、公開 URL は作れませんでした。ルートのタブで作り直してください。
- ← 追加の最初に戻る
- イメージから追加する
- ワークロードの名前
- イメージの名前
- 公開されているイメージだけ使えます。タグ(:1.27 など)を付けると、版が決まります。
- 待ち受けるポート(HTTP)
- 1 〜 65535 の数字を入れてください。
- 空のままなら、ポートを持たない(通信を受けない)ワークロードになります。
- 外に公開する
- 公開 URL
- 公開 URL の名前
- 環境変数
- 名前=値 を 1 行ずつ
- 「名前=値」の形になっていない行があります。
- 戻る
- この内容で追加する

### features/workloads/ScaleTab.tsx

- 起動中
- 稼働中
- 失敗しました
- 終わりました
- 台数
- 稼働中:
- 台。0 台にすると止まります。
- 台
- ボリュームをつないでいるときは、2 台以上にできないことがあります。
- 台数を変える
- 大きさを変えますか?
- 。ワークロードは起動し直します。
- 変える
- 大きさ
- 大きさを変える
- コンテナ
- 動いているコンテナはありません。
- 名前
- 状態
- 版
- 起動し直した回数
- 始まった時刻
- 回
- いつ落ちて、いつ直ったか
- まだ記録はありません。
- 台・v
- 終わったコンテナ
- (終了コード

### features/workloads/SpecFields.tsx

- 設定ファイル
- 置き場所(アプリの中のパス)
- / で始まるファイルの場所を入れてください。
- 同じ場所のファイルがあります。
- 中身
- 貼り付けるか、ファイルをドロップします
- このファイルを外す
- + ファイルを追加する

### features/workloads/Stepper.tsx

- 公開までの流れ
- 選ぶ
- 確かめる
- 準備中
- 追加完了

### features/workloads/TemplateForm.tsx

- の数字で入れてください。
- 使えない文字か、形が合いません。
- 文字以上で入れてください。
- 文字以内で入れてください。
- 入れてください。
- 12 文字以上で入れてください。
- はい
- いいえ
- 自動で作る
- 自分で決める
- 12 文字以上
- 小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)
- この名前はすでに使われています
- ワークロード
- ボリューム
- サービス
- ルート
- total + draftOf(workload.name).files.length, 0)   const moreText = (template.workloads[0] ? sizeText(Number(draftOf(template.workloads[0].name).cpu) || 0, Number(draftOf(template.workloads[0].name).memory) || 0) + "、" : "") + "環境変数 " + envCount + " 件、追加の設定ファイル " + fileCount + " 件"   return (
- ワークロードを追加する
- を追加します
- 。このまま追加できます。
- 公開 URL
- 公開 URL の名前
- 別のランダムな名前にする
- 外には公開しません。同じプロジェクトのアプリから、サービスの接続先でつなげます。
- 詳しい設定
- 閉じる
- 変える
- の詳しい設定
- 環境変数
- 名前=値 を 1 行ずつ。.env をドロップしても読み込みます
- 「名前=値」の形になっていない行があります。
- パスワードやデータベースの接続先は自動で入るので、ここに書かなくて大丈夫です。
- 自動で入る環境変数:
- ボリュームの大きさ
- 1024 の倍数で、1024 〜 5120 の数字で入れてください。
- 作るもの
- 戻る
- この内容で追加する

### features/workloads/TemplateProgress.tsx

- 準備
- ボリューム
- を作る
- 起動
- を起動する
- ネットワーク
- 公開 URL をつなぐ(
- 終わりました
- 実行中
- 失敗しました
- 待っています
- ワークロードを追加する
- 何が起きたか:途中で止まりました。
- 理由は分かりません。
- 次にすること:できたものは残っています。ワークロードの一覧で確かめて、足りないものは手で足してください。
- ワークロードの一覧を見る
- 追加の最初に戻る
- プロビジョニングしています
- ・テンプレート
- 受け付けられるようになるのを待っています
- ログを見る
- この画面を閉じても準備は続きます。
- 追加が終わりました
- 内部の名前とは
- 公開 URL
- 外には公開していません。
- 内部の接続先
- プロジェクトの詳細 URL(自分用。ログインが必要です)
- 自動で作ったパスワード
- 隠す
- 見る

### features/workloads/UsageTab.tsx

- 0.0001 コア未満
- コア
- いちばん多いとき
- 台の合計
- 今
- この期間の最大
- の使用量のグラフ。左右の矢印キーで値を読めます
- 数字の表で見る
- 時刻
- 台数
- CPU の最大
- メモリ
- メモリの最大
- 1 ? "(1 台 " + data?.resources.memory_mib + " MB × " + last.instances + " 台)" : ""   return (
- この期間の記録はありません。動き始めてから、1 分ほどで出ます。
- 1 台に
- を確保しています。空きがあれば、それより多く使うこともあります。
- 上限を超えると、ワークロードは止められて、起動し直します。上限に近いときは、スペックのタブで増やしてください。
- 上限

### features/workloads/WorkloadDetail.tsx

- 概要
- 起動設定
- マウント
- 設定ファイル
- サービス
- メトリクス
- ログ
- スケーリング
- 更新履歴
- 見つかりません
- このワークロードは、もうありません。
- ワークロードの一覧へ
- うまくいきませんでした
- ワークロードを削除しますか?
- 消えるもの:
- 、そのサービス、スペックの履歴。残るもの:ボリュームのデータ。公開 URL がこのワークロードを向いていると、削除できません。
- 削除する
- まだ削除できません
- 削除できませんでした
- ← ワークロードの一覧
- ワークロードを止めますか?
- 止めている間は URL を開けません。いつでも、もう一度始められます。
- 止める
- 起動し直しますか?
- 少しの間、URL を開けなくなります。データは消えません。
- 起動し直す
- もう一度始める
- 削除
- 閉じる
- 何が起きたか:
- 考えられる理由:
- 次にすること:
- ワークロードの中のメニュー

### features/workloads/WorkloadList.tsx

- ワークロード
- ＋ ワークロードを追加する
- プロジェクトを準備しています。終わるまで、ワークロードは作れません。
- まだ何も動いていません
- 自分のコードか、テンプレートから追加します。
- 名前
- 状態
- 公開 URL
- 中身
- 最後の反映
- 外には公開していません
- 反映しています

### features/workloads/tabs.tsx

- データベースにつなぐ
- このプロジェクトには、まだデータベースがありません。
- データベースを追加する
- ✓ つながっています
- につなぐ
- につなぎますか?
- 接続先(DATABASE_HOST と DATABASE_PORT)を環境変数に足して、
- を起動し直します。
- つなぐ
- つなげませんでした
- ログを検索
- 流れを再開する
- 一時停止する
- 当てはまる行はありません。
- まだログはありません。
- ログ
- エラー
- スペックの履歴
- 最初の版
- 設定は変わっていません
- の変更
- ✓ 今の版
- に戻しますか?
- スペックを v
- の内容に戻して、起動し直します。ボリュームのデータはそのままです。
- この版に戻す
- 戻せませんでした

### lib/api.ts

- サーバーにつながりません。ネットワークを確かめて、もう一度試してください。
- うまくいきませんでした。しばらくしてから、もう一度試してください。

### lib/format.ts

- たった今
- 1 分前
- 分前
- 時間前
- 日前
- コア・
- 稼働中
- 準備中
- 問題あり
- 停止中
- 削除中
- データベース(
- 用)
- テンプレート

