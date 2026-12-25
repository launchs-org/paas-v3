-- ジョブは、ワークロードを写すのをやめて、spec から起動する。大きさと、データの場所に使うボリュームは、ジョブが持つ。
ALTER TABLE jobs ADD COLUMN spec_id uuid REFERENCES specs (id) ON DELETE SET NULL;
ALTER TABLE jobs ADD COLUMN cpu_millis integer NOT NULL DEFAULT 250;
ALTER TABLE jobs ADD COLUMN memory_mb integer NOT NULL DEFAULT 256;
ALTER TABLE jobs ADD COLUMN volumes jsonb NOT NULL DEFAULT '{}';
UPDATE jobs SET spec_id = workloads.spec_id, cpu_millis = workloads.cpu_millis, memory_mb = workloads.memory_mb
FROM workloads WHERE workloads.id = jobs.workload_id;
-- 写す元が消えているものは、止めた状態で残す。
UPDATE jobs SET enabled = false, next_run_at = NULL WHERE spec_id IS NULL;
ALTER TABLE jobs RENAME COLUMN workload_name TO spec_name;
ALTER TABLE jobs DROP COLUMN workload_id;
ALTER TABLE job_runs RENAME COLUMN workload_name TO spec_name;
CREATE INDEX jobs_spec_idx ON jobs (spec_id);
