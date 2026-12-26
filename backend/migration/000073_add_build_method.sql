-- ビルドの組み立て方(利用者が選ぶ)。今ある登録は、Dockerfile でのビルド。
ALTER TABLE builds ADD COLUMN method text NOT NULL DEFAULT 'dockerfile' CHECK (method IN ('dockerfile', 'railpack'));
