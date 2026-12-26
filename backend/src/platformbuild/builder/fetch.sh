# 公開のリポジトリの、指定のブランチの先頭を取る。値は環境変数で受け取る(script に埋め込まない)。
set -eu
cd /workspace
git init -q src
cd src
git remote add origin "$REPOSITORY_URL"
git fetch -q --depth 1 origin "refs/heads/$BRANCH"
git checkout -q FETCH_HEAD
git rev-parse HEAD > ../commit
echo "取得しました: $(cat ../commit)"
git log -1 --format='%s'
rm -rf .git
# build は root でない利用者で動くので、出力の置き場所を書き込めるようにする。
mkdir -p ../out
chmod 777 ../out
