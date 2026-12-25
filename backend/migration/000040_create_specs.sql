-- spec は「何を動かすか」のひな形(PaaS だけが持つ)。大きさ、台数、ボリュームは、起動するワークロードの側が持つ。
-- 版の中身は、runtime に送る Spec と同じ形の JSON を暗号化したもの(workload_specs と同じ)。起動のときに、大きさとボリュームを上書きする。

CREATE TABLE specs (
    id          uuid        PRIMARY KEY,
    project_id  uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id     text        NOT NULL,
    name        text        NOT NULL,
    version     integer     NOT NULL CHECK (version >= 1),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, name)
);

CREATE TABLE spec_versions (
    spec_id     uuid        NOT NULL REFERENCES specs (id) ON DELETE CASCADE,
    version     integer     NOT NULL,
    image       text        NOT NULL,
    ciphertext  bytea       NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (spec_id, version)
);

-- ワークロードが使っている spec。follow は、spec が新しい版になったら自動で入れ替えるか(古い版に戻したら止める)。
ALTER TABLE workloads ADD COLUMN spec_id uuid REFERENCES specs (id) ON DELETE SET NULL;
ALTER TABLE workloads ADD COLUMN follow boolean NOT NULL DEFAULT true;
CREATE INDEX workloads_spec_idx ON workloads (spec_id);
-- runtime の何版が、spec の何版から作られたか(ワークロードごとに版の番号がずれるため)。
ALTER TABLE workload_specs ADD COLUMN template_version integer;

-- 今あるワークロードごとに、今の版の控えから spec を 1 つ作る。秘密の値は、暗号化したまま写す。
-- イメージは控えの中(暗号化)にしか無いので、一覧用の image は空にしておく。
INSERT INTO specs (id, project_id, user_id, name, version, created_at, updated_at)
SELECT workloads.id, workloads.project_id, workloads.user_id, workloads.name, 1, workloads.created_at, workloads.created_at
FROM workloads
WHERE EXISTS (SELECT 1 FROM workload_specs WHERE workload_specs.workload_id = workloads.id);

INSERT INTO spec_versions (spec_id, version, image, ciphertext, created_at)
SELECT DISTINCT ON (workload_id) workload_id, 1, '', ciphertext, created_at
FROM workload_specs
ORDER BY workload_id, version DESC;

UPDATE workloads SET spec_id = id WHERE id IN (SELECT id FROM specs);
UPDATE workload_specs SET template_version = 1
WHERE (workload_id, version) IN (SELECT workload_id, max(version) FROM workload_specs GROUP BY workload_id);
