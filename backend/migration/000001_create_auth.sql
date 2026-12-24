-- 認証のテーブル。v2 の auth と同じ規則(ユーザー名ごとのロック、IP ごとの制限、招待、ログイン履歴)を、1 つの DB に置く。

CREATE TABLE users (
    id                   text        PRIMARY KEY,
    user_name            text        NOT NULL,
    -- 重複の判定は小文字にしたもので行う
    user_name_lower      text        NOT NULL UNIQUE,
    password_hash        text        NOT NULL,
    status               text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'banned')),
    role                 text        NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    -- 一時発行のパスワードのとき true。ログインした後、変更するまで他の操作をさせない
    must_change_password boolean     NOT NULL DEFAULT false,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

-- ログインのセッション。値そのものは持たず、ハッシュだけを入れる(DB が漏れても、Cookie を偽造できないようにするため)。
CREATE TABLE sessions (
    token_hash  text        PRIMARY KEY,
    user_id     text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    ip          text        NOT NULL DEFAULT '',
    user_agent  text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    expires_at  timestamptz NOT NULL
);
CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

CREATE TABLE login_failures (
    user_name_lower text        PRIMARY KEY,
    failed_count    integer     NOT NULL DEFAULT 0,
    locked_until    timestamptz,
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE rate_limit_events (
    id           bigserial   PRIMARY KEY,
    kind         text        NOT NULL CHECK (kind IN ('login', 'signup')),
    ip           text        NOT NULL,
    occurred_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX rate_limit_events_lookup_idx ON rate_limit_events (kind, ip, occurred_at);

CREATE TABLE invitations (
    code_hash   text        PRIMARY KEY,
    created_by  text,
    expires_at  timestamptz NOT NULL,
    used_by     text,
    used_at     timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE login_events (
    id               bigserial   PRIMARY KEY,
    user_id          text        REFERENCES users (id) ON DELETE CASCADE,
    user_name_lower  text        NOT NULL,
    kind             text        NOT NULL CHECK (kind IN ('signup', 'login')),
    result           text        NOT NULL CHECK (result IN ('success', 'failure')),
    -- 失敗の理由は本人にだけ見せる
    reason           text,
    ip               text        NOT NULL,
    user_agent       text        NOT NULL DEFAULT '',
    occurred_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX login_events_user_idx ON login_events (user_id, occurred_at DESC, id DESC);
