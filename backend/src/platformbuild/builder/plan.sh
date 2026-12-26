# Railpack で、ソースを調べてビルドの計画を作る。利用者のコードはビルドしないが、設定は読むので、秘密は何も持たない。
set -eu
cd /workspace
# CLI は、版と中身を固定して取る(専用のイメージを作らないため)。
case "$(uname -m)" in
  x86_64) arch=x86_64; sum=95342c705a29a0bed31108d03726dbdfb9d4e128464926e13430ce2cf3ebca6c ;;
  aarch64) arch=arm64; sum=0b78b33ae8c3331a8442a0956959dea3b5febda0de1525d8c088c7544c779984 ;;
  *) echo "このノードの CPU には対応していません: $(uname -m)" >&2; exit 1 ;;
esac
echo "== Railpack を取得します"
wget -q -O /tmp/railpack.tar.gz "https://github.com/railwayapp/railpack/releases/download/v0.46.2/railpack-v0.46.2-$arch-unknown-linux-musl.tar.gz"
echo "$sum  /tmp/railpack.tar.gz" | sha256sum -c - >/dev/null
# /tmp/railpack は CLI が作業に使うので、別のフォルダに展開する
mkdir -p /tmp/cli
tar -xzf /tmp/railpack.tar.gz -C /tmp/cli railpack
mkdir -p plan
echo "== ソースを調べて、組み立て方を決めます: $BUILD_CONTEXT"
exec /tmp/cli/railpack prepare "src/$BUILD_CONTEXT" --plan-out /workspace/plan/railpack-plan.json
