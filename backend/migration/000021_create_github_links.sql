-- GitHub のリポジトリと、PaaS のワークロードの結び付け。最初のビルドを待ち、ワークロードを作り、以降は push のたびにイメージを入れ替える。
-- 状態を進めるのは、backend の中の見回り(DB のロックで 1 つだけが動く)。

CREATE TABLE github_links (
    id                 uuid        PRIMARY KEY,
    user_id            text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id         uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    -- 対象のリポジトリ(「所有者/名前」と、GitHub の中の番号)、ビルドするブランチ、公開先のイメージ名(タグを除く)
    repository         text        NOT NULL,
    repository_id      bigint      NOT NULL,
    branch             text        NOT NULL,
    image_name         text        NOT NULL,
    -- ビルドの方法
    method             text        NOT NULL CHECK (method IN ('dockerfile', 'railpack')),
    context            text        NOT NULL,
    dockerfile         text        NOT NULL DEFAULT '',
    -- 9 つの質問の答え(環境変数と設定ファイルの値を含むので暗号化)。ワークロードを作ったら NULL にする
    setup_ciphertext   bytea,
    workload_name      text        NOT NULL,
    -- 作ったワークロード。ワークロードが消されたら NULL になり、見回りが結び付けも消す
    workload_id        uuid        REFERENCES workloads (id) ON DELETE SET NULL,
    auto_update        boolean     NOT NULL DEFAULT true,
    -- building: 最初のビルドを待つ / deploying: ワークロードなどを作っている / live: 作り終えた / failed: 失敗(failed_stage が段階)
    status             text        NOT NULL CHECK (status IN ('building', 'deploying', 'live', 'failed')),
    failed_stage       text        NOT NULL DEFAULT '' CHECK (failed_stage IN ('', 'build', 'deploy')),
    message            text        NOT NULL DEFAULT '',
    -- 直近のビルド
    build_requested_at timestamptz NOT NULL,
    build_run_id       bigint      NOT NULL DEFAULT 0,
    build_status       text        NOT NULL DEFAULT '',
    build_url          text        NOT NULL DEFAULT '',
    build_steps        jsonb       NOT NULL DEFAULT '[]',
    -- 公開されたイメージを、取得できなかった回数
    pull_attempts      integer     NOT NULL DEFAULT 0,
    -- 作る途中の記録(できたボリューム、ワークロード、ルート)
    progress           jsonb       NOT NULL DEFAULT '{}',
    -- 反映済みの commit
    deployed_commit    text        NOT NULL DEFAULT '',
    -- workflow から最後に知らせが届いた時刻、最後に見回りを始めた時刻、次に見回る時刻
    notified_at        timestamptz,
    checked_at         timestamptz,
    next_check_at      timestamptz NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);
-- 同じ利用者は、同じリポジトリを 1 つだけ(workflow のファイルが 1 つのため)
CREATE UNIQUE INDEX github_links_user_repository_idx ON github_links (user_id, repository_id);
-- 同じプロジェクトで、同じ名前のワークロードを 2 つ作らせない
CREATE UNIQUE INDEX github_links_project_name_idx ON github_links (project_id, workload_name);
CREATE INDEX github_links_project_idx ON github_links (project_id, created_at DESC);
CREATE INDEX github_links_next_check_idx ON github_links (next_check_at);
CREATE INDEX github_links_repository_idx ON github_links (repository_id);
