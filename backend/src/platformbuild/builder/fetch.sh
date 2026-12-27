# 公開のリポジトリの、指定のブランチの先頭を取る。値は環境変数で受け取る(script に埋め込まない)。
set -eu
cd /workspace
echo "== リポジトリを取得します: $REPOSITORY_URL(ブランチ $BRANCH)"
git --version
git init -q src
cd src
git remote add origin "$REPOSITORY_URL"
# COMMIT があるのは「もう一度ビルド」のとき。ブランチの先頭ではなく、その commit を取る。
if [ -n "${COMMIT:-}" ]; then
  git fetch --depth 1 origin "$COMMIT"
else
  git fetch --depth 1 origin "refs/heads/$BRANCH"
fi
echo "== 取り出します"
git checkout -q FETCH_HEAD
git rev-parse HEAD > ../commit
echo "取得しました: $(cat ../commit)"
git log -1 --format='作者: %an%n日時: %ad%n件名: %s'
echo "ファイル: $(git ls-files | wc -l) 個、大きさ: $(du -sh . | cut -f1)(.git を含む)"
echo "== 直下のファイル"
ls -lA
rm -rf .git
# build は root でない利用者で動くので、出力の置き場所を書き込めるようにする。
mkdir -p ../out
chmod 777 ../out
