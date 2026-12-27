#!/bin/sh
# レジストリ(zot)をクラスタに入れる。何度実行してもよい。鍵は、無ければ作る。
# 使い方: REALM=<ノードから届く PaaS の URL>/api/v1/registry/token KUBECTL="kubectl --context <名指し>" sh deploy/registry/apply.sh
#
# !! backend がクラスタの外(compose、手元の k3s など)なら、API_URL も必ず渡す !!
#    例: API_URL=http://k3s:30501
#    忘れると、クラスタの中の名前が REGISTRY_API_URL になり、古いイメージの掃除の削除が毎回失敗し続ける。
#    API_URL は「ホスト名[:ポート]」まで(パスを付けると backend が起動しない)。
#
# 適用の後、PaaS の backend に渡す値を KEY_DIR/paas.env に書く(秘密の鍵を含むので、commit しない)。
set -eu
cd "$(dirname "$0")"
: "${REALM:?REALM(ノードから届く token の URL)を渡してください}"
# 接続先を取り違えないように、kubectl の呼び方は必ず渡してもらう
: "${KUBECTL:?KUBECTL(例: kubectl --context <名指し>)を渡してください}"
SERVICE="${SERVICE:-paas-registry}"
NODE_PORT="${NODE_PORT:-30501}"
# 後から大きくはできるが、小さくはできない(増やすには、StorageClass が拡張に対応している必要がある)
SIZE="${SIZE:-50Gi}"
# backend から zot を呼ぶ URL(掃除に使う)。指定が無ければ、backend がクラスタの中にいる前提の値(後で知らせる)。
API_URL_GIVEN="${API_URL:-}"
API_URL="${API_URL:-http://registry.paas-registry.svc:5000}"
KEY_DIR="${KEY_DIR:-.keys}"

umask 077
mkdir -p "$KEY_DIR"
if [ ! -s "$KEY_DIR/key.pem" ]; then
  openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$KEY_DIR/key.pem"
fi
openssl req -x509 -new -key "$KEY_DIR/key.pem" -days 3650 -subj /CN=launchs-paas-registry -out "$KEY_DIR/cert.pem"

# 値は | を含まない(URL と数字)。証明書は、ConfigMap の字下げに合わせて差し込む。
certificate="$(sed 's/^/    /' "$KEY_DIR/cert.pem")"
awk -v certificate="$certificate" '$0 == "@CERT@" { print certificate; next } { print }' registry.yaml |
  sed "s|@REALM@|$REALM|g;s|@SERVICE@|$SERVICE|g;s|@NODE_PORT@|$NODE_PORT|g;s|@SIZE@|$SIZE|g" |
  $KUBECTL apply -f -
# 設定と証明書は、起動のときに読む。
$KUBECTL -n paas-registry rollout restart deployment/registry
$KUBECTL -n paas-registry rollout status deployment/registry --timeout=180s

{
  echo "REGISTRY_PUSH_HOST=registry.paas-registry.svc:5000"
  echo "REGISTRY_PULL_HOST=localhost:$NODE_PORT"
  echo "REGISTRY_INSECURE=true"
  echo "REGISTRY_API_URL=$API_URL"
  echo "REGISTRY_SERVICE=$SERVICE"
  echo "REGISTRY_TOKEN_KEY=$(base64 < "$KEY_DIR/key.pem" | tr -d '\n')"
} > "$KEY_DIR/paas.env"
echo "PaaS の backend に渡す値: $(cd "$KEY_DIR" && pwd)/paas.env"
echo "runtime の reconciler の環境変数 EGRESS_ALLOWED_DESTINATIONS に paas-registry:5000 を足し、ノードの準備(deploy/base/node-setup)を入れてください"
if [ -z "$API_URL_GIVEN" ]; then
  echo "注意: API_URL の指定が無いので、REGISTRY_API_URL=$API_URL にしました。backend がクラスタの外なら、掃除の削除が失敗し続けます。API_URL を渡して、もう一度流してください" >&2
fi
