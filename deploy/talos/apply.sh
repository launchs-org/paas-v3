#!/bin/sh
# 検証用の Talos に、PaaS をビルドして入れる(task talos:up)。何度実行してもよい(更新にもなる)。runtime は、先に入れておく。
# 使い方: DOMAIN=example.com sh deploy/talos/apply.sh   入口(公開)も変えるときは PUBLISH=yes を付ける
set -eu
cd "$(dirname "$0")/../.."
: "${DOMAIN:?DOMAIN(公開のドメイン)を渡してください}"
# 接続先を取り違えないよう、context は必ず名指しする
KUBECTL="kubectl --context admin@home-cluster"
registry=localhost:30500
regexp=$(printf '%s' "$DOMAIN" | sed 's/\./\\\\./g')

# fill は、環境ごとの値を入れる
fill() { sed "s/@DOMAIN_REGEXP@/$regexp/g;s/@DOMAIN@/$DOMAIN/g${edit:-}" "$1"; }

# create_secret <名前> は、標準入力の「名前=値」から Secret を作る。値は標準入力で渡す(引数に書くと、プロセスの一覧から見える)
create_secret() { $KUBECTL -n launchs-paas create secret generic "$1" --from-env-file=/dev/stdin; }
has_secret() { $KUBECTL -n launchs-paas get secret "$1" >/dev/null 2>&1; }
# read_secret <namespace> <Secret> <名前> は、値を読む。空なら止める
read_secret() {
  value=$($KUBECTL -n "$1" get secret "$2" -o "jsonpath={.data.$3}" | base64 -d)
  [ -n "$value" ] || { echo "$1/$2 の $3 を読めません" >&2; exit 1; }
  printf '%s' "$value"
}

echo "== namespace と秘密の値(すでにあれば変えない。DB と暗号化した値を読めなくしないため)"
$KUBECTL apply -f - <<'NAMESPACE'
{"apiVersion": "v1", "kind": "Namespace", "metadata": {"name": "launchs-paas", "labels": {"pod-security.kubernetes.io/enforce": "restricted"}}}
NAMESPACE
has_secret paas-db || { password=$(openssl rand -hex 24); echo "password=$password" | create_secret paas-db; }
if ! has_secret paas-backend; then
  password=$(read_secret launchs-paas paas-db password)
  runtime_key=$(read_secret launchs-system launchs-secrets PAAS_API_KEY)
  encryption_key=$(openssl rand -base64 32)
  {
    echo "DATABASE_URL=postgres://paas:$password@postgres.launchs-paas.svc:5432/paas?sslmode=disable"
    echo "RUNTIME_API_KEY=$runtime_key"
    echo "SECRET_ENCRYPTION_KEY=$encryption_key"
  } | create_secret paas-backend
fi

echo "== イメージ"
$KUBECTL -n launchs-infra port-forward service/registry 30500:5000 >/dev/null &
forward=$!
trap 'kill $forward 2>/dev/null || true' EXIT
curl -s -o /dev/null --retry 30 --retry-delay 1 --retry-all-errors --fail "http://$registry/v2/"
edit=""
for name in backend frontend; do
  docker build -q --target run -t "$registry/launchs/paas-$name:dev" "$name" >/dev/null
  docker push -q "$registry/launchs/paas-$name:dev" >/dev/null
  image=$(docker image inspect "$registry/launchs/paas-$name:dev" --format '{{range .RepoDigests}}{{println .}}{{end}}' | grep "^$registry/launchs/paas-$name@" | tail -n 1)
  [ -n "$image" ] || { echo "$name の digest が分かりません" >&2; exit 1; }
  echo "$image"
  edit="$edit;s#launchs\\.invalid/paas-$name\$#$image#"
done

echo "== PaaS"
fill deploy/talos/paas.yaml | $KUBECTL apply -f -
# 設定(ConfigMap)だけを変えたときも、新しい値で動くように作り直す
$KUBECTL -n launchs-paas rollout restart deployment/backend
$KUBECTL -n launchs-paas rollout status statefulset/postgres --timeout=300s
$KUBECTL -n launchs-paas rollout status deployment/backend --timeout=300s
$KUBECTL -n launchs-paas rollout status deployment/frontend --timeout=300s

echo "== どの公開 URL にも当たらないときの 404 のページ"
fill deploy/talos/notfound.yaml | $KUBECTL apply -f -
# ページは subPath で読むので、ConfigMap を変えただけでは反映されない。作り直す
$KUBECTL -n launchs-ingress rollout restart deployment/paas-notfound
$KUBECTL -n launchs-ingress rollout status deployment/paas-notfound --timeout=300s

if ! has_secret paas-admin; then
  echo "== 最初の管理者(名前とパスワードは、Secret launchs-paas/paas-admin に入れる)"
  password=$(openssl rand -hex 12)
  printf '%s\n' "$password" | $KUBECTL -n launchs-paas exec -i deployment/backend -c backend -- /backend admin create admin
  printf 'name=admin\npassword=%s\n' "$password" | create_secret paas-admin
fi

if [ "${PUBLISH:-}" = yes ]; then
  echo "== 入口"
  fill deploy/talos/routes.yaml | $KUBECTL apply -f -
fi
