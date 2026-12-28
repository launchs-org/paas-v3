-- CLI と AI が使う API トークン。値そのものは持たず、ハッシュだけを入れる(DB が漏れても、使えないようにするため)。
CREATE TABLE api_tokens (
    id           text        PRIMARY KEY,
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text        NOT NULL,
    token_hash   text        NOT NULL UNIQUE,
    -- 一覧で見分けるための、先頭の数文字
    prefix       text        NOT NULL,
    scope        text        NOT NULL CHECK (scope IN ('read', 'write')),
    -- 対象のプロジェクトの ID の並び。空は全部
    project_ids  jsonb       NOT NULL DEFAULT '[]',
    -- NULL は無期限
    expires_at   timestamptz,
    last_used_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    revoked_at   timestamptz
);
CREATE INDEX api_tokens_user_idx ON api_tokens (user_id);

-- CLI の認可(端末がリンクを出し、利用者がブラウザで許可すると、端末がトークンを受け取る)の、途中の状態。
CREATE TABLE cli_authorizations (
    device_hash text        PRIMARY KEY,
    user_code   text        NOT NULL UNIQUE,
    client_name text        NOT NULL DEFAULT '',
    ip          text        NOT NULL DEFAULT '',
    status      text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'denied')),
    user_id     text        REFERENCES users (id) ON DELETE CASCADE,
    scope       text        NOT NULL DEFAULT '',
    project_ids jsonb       NOT NULL DEFAULT '[]',
    -- トークンの有効な日数。0 は無期限
    token_days  integer     NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL
);

-- 認証の無い口と、間違ったトークンにも、接続元ごとの回数の制限をかける。
ALTER TABLE rate_limit_events DROP CONSTRAINT rate_limit_events_kind_check;
ALTER TABLE rate_limit_events ADD CONSTRAINT rate_limit_events_kind_check CHECK (kind IN ('login', 'signup', 'token', 'cli'));
