-- テンプレートの適用の記録。進み具合(どこまでできたか、どこで止まったか)と、自動で作ったパスワードを持つ。

CREATE TABLE template_applies (
    id               uuid        PRIMARY KEY,
    project_id       uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    template_id      text        NOT NULL,
    template_version text        NOT NULL,
    name             text        NOT NULL,
    status           text        NOT NULL CHECK (status IN ('running', 'succeeded', 'failed')),
    -- 手順ごとの状態(JSON)
    steps            jsonb       NOT NULL DEFAULT '[]',
    error            text        NOT NULL DEFAULT '',
    -- 入力した値と自動で作った値(暗号化した JSON)。パスワードを含む
    values_ciphertext bytea      NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX template_applies_project_idx ON template_applies (project_id, created_at DESC);
