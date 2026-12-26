-- パイプライン(定義)と、その実行の記録。
-- runtime の pipeline は「1 回の実行」だけなので、定義は PaaS が持つ。起動のたびに spec の中身を写して、runtime に送る。

CREATE TABLE pipelines (
    id              uuid        PRIMARY KEY,
    project_id      uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id         text        NOT NULL,
    name            text        NOT NULL,
    timeout_seconds integer     NOT NULL,
    -- 作業用の領域。使わないときは 0 と空。
    workspace_mb    integer     NOT NULL DEFAULT 0,
    workspace_path  text        NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, name)
);

-- 定義の step(position の順に実行する)。使っている spec は消せない(参照を外部キーで守る)。
CREATE TABLE pipeline_steps (
    pipeline_id     uuid        NOT NULL REFERENCES pipelines (id) ON DELETE CASCADE,
    position        integer     NOT NULL,
    name            text        NOT NULL,
    spec_id         uuid        NOT NULL REFERENCES specs (id),
    command         text        NOT NULL,
    cpu_millis      integer     NOT NULL,
    memory_mb       integer     NOT NULL,
    retries         integer     NOT NULL,
    timeout_seconds integer     NOT NULL,
    volumes         jsonb       NOT NULL DEFAULT '{}',
    PRIMARY KEY (pipeline_id, position)
);
CREATE INDEX pipeline_steps_spec_idx ON pipeline_steps (spec_id);

-- 回の番号。定義を消しても残すので、同じ名前で作り直しても番号が戻らない(runtime の名前が、前の回の消し残りと重ならない)。
CREATE TABLE pipeline_counters (
    project_id  uuid    NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name        text    NOT NULL,
    last_number integer NOT NULL,
    PRIMARY KEY (project_id, name)
);

CREATE TABLE pipeline_runs (
    id                  uuid        PRIMARY KEY,
    pipeline_id         uuid        NOT NULL REFERENCES pipelines (id) ON DELETE CASCADE,
    project_id          uuid        NOT NULL,
    user_id             text        NOT NULL,
    -- 実行の時点の名前(後で変えても、記録は変わらない)と、回の番号。runtime の名前は「名前-番号」。
    pipeline_name       text        NOT NULL,
    number              integer     NOT NULL,
    state               text        NOT NULL CHECK (state IN ('queued', 'starting', 'running', 'succeeded', 'failed', 'cancelled')),
    reason              text        NOT NULL DEFAULT '',
    -- 確保する量(step の中で最大の CPU とメモリと、作業用の領域)。starting と running の間だけ、利用者の上限に数える。
    cpu_millis          integer     NOT NULL,
    memory_mb           integer     NOT NULL,
    workspace_mb        integer     NOT NULL,
    -- runtime に送る内容(秘密の値を含むので暗号化する)。起動の時点の spec を写したもの。runtime に作った後と、終わった後は消す。
    request             bytea,
    runtime_pipeline_id uuid,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    started_at          timestamptz,
    finished_at         timestamptz,
    -- runtime のパイプラインを消し終わったか(結果を記録してから消す)
    cleaned             boolean     NOT NULL DEFAULT false,
    UNIQUE (pipeline_id, number)
);
-- 定義ごとに、動いている(動かし始める)回は 1 つだけ。
CREATE UNIQUE INDEX pipeline_runs_inflight_idx ON pipeline_runs (pipeline_id) WHERE state IN ('queued', 'starting', 'running');
CREATE INDEX pipeline_runs_project_idx ON pipeline_runs (project_id, pipeline_id, number DESC);
CREATE INDEX pipeline_runs_usage_idx ON pipeline_runs (user_id) WHERE state IN ('starting', 'running');
CREATE INDEX pipeline_runs_open_idx ON pipeline_runs (updated_at) WHERE state IN ('queued', 'starting', 'running') OR NOT cleaned;

CREATE TABLE pipeline_run_steps (
    run_id              uuid        NOT NULL REFERENCES pipeline_runs (id) ON DELETE CASCADE,
    position            integer     NOT NULL,
    name                text        NOT NULL,
    spec_name           text        NOT NULL,
    command             text        NOT NULL,
    state               text        NOT NULL CHECK (state IN ('pending', 'running', 'succeeded', 'failed', 'skipped', 'cancelled')),
    reason              text        NOT NULL DEFAULT '',
    exit_code           integer,
    output              text        NOT NULL DEFAULT '',
    -- runtime の step の Workload の ID(ログは、この ID で Tenant のログから読む)
    runtime_workload_id uuid,
    finished_at         timestamptz,
    PRIMARY KEY (run_id, position)
);
