-- GitHub の結び付けは spec に持たせる(ワークロードを作らない spec も、push で新しい版になる)。
ALTER TABLE github_links ADD COLUMN spec_id uuid REFERENCES specs (id) ON DELETE SET NULL;
UPDATE github_links SET spec_id = workloads.spec_id FROM workloads WHERE workloads.id = github_links.workload_id;

-- ウィザードの途中の内容。環境変数と設定ファイルの値を含むので、暗号化して入れる。
CREATE TABLE wizard_drafts (
    id          uuid        PRIMARY KEY,
    project_id  uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id     text        NOT NULL,
    title       text        NOT NULL,
    ciphertext  bytea       NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX wizard_drafts_project_idx ON wizard_drafts (project_id, updated_at DESC);
