-- PaaS が push したイメージの記録(古いイメージの掃除に使う)。
-- 登録やプロジェクトを消した後も、消す手がかりが残るように、外部キーは張らない。

CREATE TABLE registry_images (
    -- zot のリポジトリ(<プロジェクトの ID>/<ビルドの登録の ID>)と、manifest の digest
    repository text        NOT NULL,
    digest     text        NOT NULL,
    -- push した実行が終わった時刻(猶予と、新しい順に使う)
    pushed_at  timestamptz NOT NULL,
    -- zot から消した時刻(まだ消していなければ NULL)
    deleted_at timestamptz,
    PRIMARY KEY (repository, digest)
);
CREATE INDEX registry_images_alive_idx ON registry_images (repository, pushed_at DESC) WHERE deleted_at IS NULL;
