-- 同じリポジトリを、何件でも結び付けられるようにする。workflow のファイルはインスタンスごとに 1 つで、結び付けは全員で同じファイルを使う。
DROP INDEX github_links_user_repository_idx;
