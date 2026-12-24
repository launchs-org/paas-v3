-- プロジェクト(runtime の Tenant 1 つ)と、利用者ごとの上限、runtime に作ったものの控え。
-- 状態、ログ、履歴は runtime が正で、ここには写さない。控えは「持ち主の確認」と「上限の集計」のためだけに持つ。

CREATE TABLE projects (
    id          uuid        PRIMARY KEY,
    user_id     text        NOT NULL REFERENCES users (id),
    name        text        NOT NULL,
    -- Tenant を作る前は NULL(途中で落ちても、見回りが続きから進める)
    tenant_id   uuid,
    status      text        NOT NULL DEFAULT 'creating' CHECK (status IN ('creating', 'active', 'deleting')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX projects_user_name_idx ON projects (user_id, lower(name));

-- 全員の既定の上限。1 行だけ。
CREATE TABLE quota_defaults (
    id                  boolean PRIMARY KEY DEFAULT true CHECK (id),
    max_projects        integer NOT NULL CHECK (max_projects >= 0),
    max_workloads       integer NOT NULL CHECK (max_workloads >= 0),
    max_volumes         integer NOT NULL CHECK (max_volumes >= 0),
    max_volume_total_mb integer NOT NULL CHECK (max_volume_total_mb >= 0),
    max_volume_mb       integer NOT NULL CHECK (max_volume_mb >= 0),
    max_cpu_millis      integer NOT NULL CHECK (max_cpu_millis >= 0),
    max_memory_mb       integer NOT NULL CHECK (max_memory_mb >= 0)
);
INSERT INTO quota_defaults VALUES (true, 10, 20, 10, 20480, 5120, 10000, 10240);

-- 利用者ごとの上書き。NULL の列は既定を使う。この行を FOR UPDATE でロックしてから数える(同時の作成で上限を超えないため)。
CREATE TABLE account_quotas (
    user_id             text        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    max_projects        integer     CHECK (max_projects >= 0),
    max_workloads       integer     CHECK (max_workloads >= 0),
    max_volumes         integer     CHECK (max_volumes >= 0),
    max_volume_total_mb integer     CHECK (max_volume_total_mb >= 0),
    max_volume_mb       integer     CHECK (max_volume_mb >= 0),
    max_cpu_millis      integer     CHECK (max_cpu_millis >= 0),
    max_memory_mb       integer     CHECK (max_memory_mb >= 0),
    updated_at          timestamptz NOT NULL DEFAULT now()
);

-- runtime の Workload の控え(ID は runtime のもの)。
CREATE TABLE workloads (
    id           uuid        PRIMARY KEY,
    project_id   uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id      text        NOT NULL,
    name         text        NOT NULL,
    cpu_millis   integer     NOT NULL,
    memory_mb    integer     NOT NULL,
    count        integer     NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, name)
);
CREATE INDEX workloads_user_idx ON workloads (user_id);

-- 送った Spec の中身(暗号化)。runtime は秘密の値を返さないので、変更のときに元の値を送り直せるよう、ここに持つ。
CREATE TABLE workload_specs (
    workload_id uuid        NOT NULL REFERENCES workloads (id) ON DELETE CASCADE,
    version     integer     NOT NULL,
    ciphertext  bytea       NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workload_id, version)
);

-- runtime の Volume の控え。
CREATE TABLE volumes (
    id          uuid        PRIMARY KEY,
    project_id  uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id     text        NOT NULL,
    name        text        NOT NULL,
    size_mb     integer     NOT NULL,
    shared      boolean     NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, name)
);
CREATE INDEX volumes_user_idx ON volumes (user_id);
