# Dockerfile でビルドして、OCI の形で置く。利用者のコードが動くのはこの job だけで、秘密は何も持たない。
set -eu
cd /workspace/src
if [ ! -f "$DOCKERFILE" ]; then
  echo "Dockerfile がありません: $DOCKERFILE" >&2
  exit 1
fi
echo "== Dockerfile でビルドします: $DOCKERFILE(フォルダ $BUILD_CONTEXT)"
buildctl --version
buildctl-daemonless.sh build --progress plain --frontend dockerfile.v0 \
  --local "context=$BUILD_CONTEXT" \
  --local "dockerfile=$(dirname "$DOCKERFILE")" \
  --opt "filename=$(basename "$DOCKERFILE")" \
  --output type=oci,tar=false,dest=/workspace/out/image
# 次の step は別の Pod で読むので、書き込みをディスクまで出してから終わる。
sync
