-- ジョブ(予定)と、その実行の記録。
-- runtime の job は「1 回の実行」だけなので、予定は PaaS が持つ。時刻になったら、選んだワークロードの今の Spec を写して、runtime に job を作る。

CREATE TABLE jobs (
    id              uuid        PRIMARY KEY,
    project_id      uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id         text        NOT NULL,
    name            text        NOT NULL,
    -- 写す元のワークロード。ワークロードが消えても行は残し(実行が失敗として記録される)、外部キーは張らない。
    workload_id     uuid        NOT NULL,
    workload_name   text        NOT NULL,
    -- ユーザーが書いたコマンド(空白区切り、引用符つき)。実行のときに引数の並びに分ける。
    command         text        NOT NULL,
    schedule_kind   text        NOT NULL CHECK (schedule_kind IN ('manual', 'once', 'hourly', 'daily', 'weekly', 'cron')),
    -- 予定の中身(種類によって使う列が違う)。once は run_at、hourly は minute、daily は hour と minute、weekly は weekday と hour と minute、cron は cron。
    run_at          timestamptz,
    hour            smallint    CHECK (hour BETWEEN 0 AND 23),
    minute          smallint    CHECK (minute BETWEEN 0 AND 59),
    weekday         smallint    CHECK (weekday BETWEEN 0 AND 6),
    cron            text        NOT NULL DEFAULT '',
    -- 一時停止中は false。
    enabled         boolean     NOT NULL DEFAULT true,
    -- 次に実行する予定の時刻。無い(手で動かすだけ、一時停止、1 回が済んだ)ときは NULL。見回りが、これが来たものを取る。
    next_run_at     timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX jobs_project_name_idx ON jobs (project_id, lower(name));
CREATE INDEX jobs_user_idx ON jobs (user_id);
CREATE INDEX jobs_due_idx ON jobs (next_run_at) WHERE enabled AND next_run_at IS NOT NULL;

-- ジョブの実行 1 回。id は、runtime に作る job の名前の元になる(runtime に作った後、DB に書く前に落ちても、名前から見つけて、二重に作らない)。
CREATE TABLE job_runs (
    id                  uuid        PRIMARY KEY,
    job_id              uuid        NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    project_id          uuid        NOT NULL,
    user_id             text        NOT NULL,
    -- 実行の時点の名前とワークロードとコマンド(後で変えても、記録は変わらない)
    job_name            text        NOT NULL,
    workload_name       text        NOT NULL,
    command             text        NOT NULL,
    -- きっかけ。manual は「今すぐ実行」、schedule は予定の時刻。
    trigger             text        NOT NULL CHECK (trigger IN ('manual', 'schedule')),
    -- 予定の時刻(schedule のとき)。(job_id, scheduled_for) が一意なので、backend が 2 つ動いても同じ回を 2 度作らない。
    scheduled_for       timestamptz,
    -- queued: 記録だけ(上限はまだ確保していない)、starting: 上限を確保した(runtime に作る前後)、running、succeeded、failed、skipped(前の回が動いていた、止まっていた間の分)、cancelled。
    state               text        NOT NULL CHECK (state IN ('queued', 'starting', 'running', 'succeeded', 'failed', 'skipped', 'cancelled')),
    reason              text        NOT NULL DEFAULT '',
    exit_code           integer,
    -- 確保した CPU とメモリ(starting と running の間だけ、利用者の上限に数える)
    cpu_millis          integer     NOT NULL DEFAULT 0,
    memory_mb           integer     NOT NULL DEFAULT 0,
    -- runtime に作った job の ID(作る前は NULL)。名前は run の id から決まる。
    runtime_workload_id uuid,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    started_at          timestamptz,
    finished_at         timestamptz,
    -- 終わった後に、runtime のログを写したもの(JSON の配列。行数と大きさに上限がある)。runtime がログを消す(既定 7 日)より長く見られるようにする。
    logs                text,
    logs_truncated      boolean     NOT NULL DEFAULT false,
    logs_saved_at       timestamptz,
    -- runtime の job を消し終わったか(終わった job は、結果とログを写してから消す)
    cleaned             boolean     NOT NULL DEFAULT false
);
-- 同じ予定の回は 1 つだけ。
CREATE UNIQUE INDEX job_runs_scheduled_idx ON job_runs (job_id, scheduled_for) WHERE scheduled_for IS NOT NULL;
-- ジョブごとに、動いている(動かし始める)回は 1 つだけ。前の回が動いている間は、次の回を作らず飛ばす。
CREATE UNIQUE INDEX job_runs_inflight_idx ON job_runs (job_id) WHERE state IN ('queued', 'starting', 'running');
CREATE INDEX job_runs_job_idx ON job_runs (job_id, created_at DESC, id DESC);
CREATE INDEX job_runs_project_idx ON job_runs (project_id, created_at DESC, id DESC);
-- 上限の集計(starting と running)
CREATE INDEX job_runs_usage_idx ON job_runs (user_id) WHERE state IN ('starting', 'running');
-- 見回りが片付けるもの(動いている、または runtime の job がまだ残っている)
CREATE INDEX job_runs_open_idx ON job_runs (updated_at) WHERE state IN ('queued', 'starting', 'running') OR NOT cleaned;
