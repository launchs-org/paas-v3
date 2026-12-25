-- 利用者がワークロードに付けるラベル。システムのラベル(中身の種類など)は、読むときに決めるので、ここには持たない。
ALTER TABLE workloads ADD COLUMN labels jsonb NOT NULL DEFAULT '[]';
