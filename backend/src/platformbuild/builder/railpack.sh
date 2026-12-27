# Railpack の計画でビルドして、OCI の形で置く。利用者のコードが動くのはこの job で、秘密は何も持たない。
set -eu
cd /workspace/src
echo "== Railpack の計画でビルドします(フォルダ $BUILD_CONTEXT)"
buildctl --version
buildctl-daemonless.sh build --progress plain --frontend gateway.v0 \
  --opt "source=$RAILPACK_FRONTEND" \
  --local "context=$BUILD_CONTEXT" \
  --local "dockerfile=/workspace/plan" \
  --output type=oci,tar=false,dest=/workspace/out/image
# 次の step は別の Pod で読むので、書き込みをディスクまで出してから終わる。
sync
