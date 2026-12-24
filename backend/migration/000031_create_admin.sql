-- 管理者の機能: 招待の管理、IP のブロック、管理操作の監査ログ(v2 の auth/000002 と 000003 に当たる)。

-- 招待に、管理 API で扱うための ID と、メモ、取り消しの日時を足す。
ALTER TABLE invitations ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE invitations ADD CONSTRAINT invitations_id_key UNIQUE (id);
ALTER TABLE invitations ADD COLUMN note text NOT NULL DEFAULT '';
ALTER TABLE invitations ADD COLUMN revoked_at timestamptz;
CREATE INDEX invitations_created_idx ON invitations (created_at DESC, id DESC);

-- ブロックする IP(1 つの IP か、範囲)。ログインと登録だけを断る。期限が無ければ、解除するまで続く。
CREATE TABLE blocked_ips (
    id              uuid        PRIMARY KEY,
    -- 範囲(1 つの IP は /32 か /128)
    network         cidr        NOT NULL,
    reason          text        NOT NULL DEFAULT '',
    created_by      text        NOT NULL,
    created_by_name text        NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz
);
CREATE INDEX blocked_ips_expires_idx ON blocked_ips (expires_at);

-- 管理操作の監査ログ(誰が、いつ、何を、何に対して)。追記だけで、更新も削除もしない。
CREATE TABLE admin_audit_logs (
    id          bigserial   PRIMARY KEY,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    actor_id    text        NOT NULL,
    actor_name  text        NOT NULL DEFAULT '',
    -- 操作の名前(user_ban、ip_block など)
    action      text        NOT NULL,
    -- 操作の対象(利用者の ID、招待の ID、IP など)
    target      text        NOT NULL DEFAULT '',
    -- 補足(変更の内容など。秘密の値は入れない)
    detail      text        NOT NULL DEFAULT '',
    ip          text        NOT NULL DEFAULT ''
);
CREATE INDEX admin_audit_logs_occurred_idx ON admin_audit_logs (occurred_at DESC, id DESC);
CREATE INDEX admin_audit_logs_action_idx ON admin_audit_logs (action, id DESC);

-- 追記だけにするため、更新と削除を DB でも断る。
CREATE FUNCTION admin_audit_logs_append_only() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION '監査ログは追記だけです';
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER admin_audit_logs_no_change BEFORE UPDATE OR DELETE ON admin_audit_logs
    FOR EACH ROW EXECUTE FUNCTION admin_audit_logs_append_only();
