# ビルドの結果を push して、digest と commit を output に書く。利用者のコードは動かない。
set -eu
cd /workspace
# build の job で利用者のコードが置いた symbolic link をたどると、この job の秘密のファイルを読みうる。
if [ -n "$(find out -type l)" ] || [ -L commit ]; then
  echo "出力に symbolic link があるので、push しません" >&2
  exit 1
fi
commit="$(cat commit)"
echo "$commit" | grep -Eq '^[0-9a-f]{40}$' || { echo "commit の形が違います" >&2; exit 1; }
echo "== レジストリに保存します: $IMAGE:$commit(大きさ $(du -sh out/image | cut -f1))"
# CRANE_FLAGS は、PaaS が決める(HTTP のレジストリなら --insecure)。
reference="$(crane push $CRANE_FLAGS out/image "$IMAGE:$commit")"
echo "push しました: $reference"
echo "${reference##*@} $commit" > /dev/termination-log
