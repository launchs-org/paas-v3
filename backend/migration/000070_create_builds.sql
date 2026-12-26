-- 基盤(runtime)でのビルド。1 つの登録が、読み取り専用の組み込みのパイプライン 1 つになる(実行の記録は pipeline_runs をそのまま使う)。

ALTER TABLE pipelines ADD COLUMN kind text NOT NULL DEFAULT 'user' CHECK (kind IN ('user', 'build'));

CREATE TABLE builds (
    pipeline_id      uuid        PRIMARY KEY REFERENCES pipelines (id) ON DELETE CASCADE,
    -- 公開のリポジトリの「持ち主/名前」、ブランチ、ビルドするフォルダと Dockerfile(リポジトリの直下からのパス)
    repository       text        NOT NULL,
    branch           text        NOT NULL,
    context          text        NOT NULL,
    dockerfile       text        NOT NULL,
    -- spec に書くポート(0 は、書かない)
    port             integer     NOT NULL DEFAULT 0,
    -- ビルドの結果で作った spec。消されたら NULL になり、次の成功で作り直す
    spec_id          uuid        REFERENCES specs (id) ON DELETE SET NULL,
    -- spec に反映した実行と、反映できなかった理由
    published_run_id uuid,
    publish_error    text        NOT NULL DEFAULT '',
    created_at       timestamptz NOT NULL DEFAULT now()
);
