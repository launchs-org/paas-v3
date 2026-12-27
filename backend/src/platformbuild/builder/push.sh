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
# 大きさは、圧縮した後(レジストリに置く形)で数える。
size="$(find out/image/blobs -type f -exec cat {} + | wc -c | tr -d ' ')"
if [ "$size" -gt "$MAX_IMAGE_BYTES" ]; then
  echo "イメージが大きすぎます: $((size / 1048576)) MB(上限は $((MAX_IMAGE_BYTES / 1048576)) MB、圧縮後)。Dockerfile の段を分けるなどして、小さくしてください" >&2
  exit 1
fi
if [ ! -f out/image/index.json ]; then
  echo "ビルドの出力に index.json がありません。出力の中身:" >&2
  ls -laR out >&2
  exit 1
fi
echo "== レジストリに保存します: $IMAGE:$commit(圧縮後 $((size / 1048576)) MB)"
# CRANE_FLAGS は、PaaS が決める(HTTP のレジストリなら --insecure)。
reference="$(crane push $CRANE_FLAGS out/image "$IMAGE:$commit")"
echo "push しました: $reference"
echo "${reference##*@} $commit $size" > /dev/termination-log
