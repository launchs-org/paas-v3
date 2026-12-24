-- GitHub の接続(利用者 1 人に 1 つ)と、OAuth の往復の state(1 回だけ使え、利用者のセッションに結び付ける)。

CREATE TABLE github_connections (
    user_id          text        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    -- つないだ GitHub のアカウント名(表示用)
    login            text        NOT NULL,
    -- 暗号化した access token(平文では持たない)
    token_ciphertext bytea       NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE github_oauth_states (
    -- state の値のハッシュ(値そのものは持たない)
    state_hash   text        PRIMARY KEY,
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- 始めたブラウザのセッションの値のハッシュ(別のセッションで戻ってきたものを断る)
    session_hash text        NOT NULL,
    expires_at   timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX github_oauth_states_expires_idx ON github_oauth_states (expires_at);
