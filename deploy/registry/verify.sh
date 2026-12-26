#!/bin/sh
# 掃除が、実物の zot で、消すものだけを消し、GC が中身を回収することを確かめる。
# 配備と同じイメージと設定(registry.yaml)を使い、GC の間隔だけを短くした zot を、127.0.0.1 の空いているポートで起動して、終わったら消す。
set -eu
cd "$(dirname "$0")"
work="$(mktemp -d)"
name="paas-zot-verify-$$"
trap 'docker rm -f "$name" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT

openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$work/key.pem"
openssl req -x509 -new -key "$work/key.pem" -days 1 -subj /CN=launchs-paas-registry -out "$work/cert.pem"
# registry.yaml の config.json を取り出して、realm と service を入れ、GC の時間を短くする。
awk '/^  config.json: \|$/ { inside = 1; next } /^  cert.pem: \|$/ { inside = 0 } inside' registry.yaml |
  sed 's|@REALM@|http://127.0.0.1/unused|;s|@SERVICE@|paas-registry|;s|"gcDelay": "2h"|"gcDelay": "1s"|;s|"gcInterval": "1h"|"gcInterval": "5s"|' >"$work/config.json"
grep -q '"gcDelay": "1s"' "$work/config.json"
image="$(sed -n 's|^ *image: \(ghcr.io/project-zot/.*\)$|\1|p' registry.yaml)"
mkdir "$work/data"
chmod 755 "$work"
chmod 644 "$work/config.json" "$work/cert.pem"
docker run -d --name "$name" --user "$(id -u):$(id -g)" -p 127.0.0.1::5000 \
  -v "$work/config.json:/etc/zot/config.json:ro" -v "$work/cert.pem:/etc/zot/cert.pem:ro" -v "$work/data:/var/lib/registry" \
  "$image" serve /etc/zot/config.json >/dev/null
port="$(docker port "$name" 5000/tcp | sed 's/.*://')"
curl -s -o /dev/null --retry 30 --retry-delay 1 --retry-all-errors "http://127.0.0.1:$port/v2/"
if ! (cd ../../backend && ZOT_URL="http://127.0.0.1:$port" ZOT_KEY="$work/key.pem" ZOT_DATA="$work/data" go test -tags zot -count=1 -v ./zottest/...); then
  docker logs --tail 50 "$name"
  exit 1
fi
