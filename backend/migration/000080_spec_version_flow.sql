-- spec の版の由来と、自動の入れ替えの途中と失敗(dev-docs/specs/16-spec-versions.md)。
-- source は版ができたきっかけ(manual、build)。from_version は、古い版を元に作ったときの元の番号。
ALTER TABLE spec_versions ADD COLUMN source text NOT NULL DEFAULT 'manual';
ALTER TABLE spec_versions ADD COLUMN commit_sha text NOT NULL DEFAULT '';
ALTER TABLE spec_versions ADD COLUMN from_version integer;
-- rolling_version は、自動で入れ替えている途中の spec の版(0 は無し)。failed_version は、起動に失敗した版。
ALTER TABLE workloads ADD COLUMN rolling_version integer NOT NULL DEFAULT 0;
ALTER TABLE workloads ADD COLUMN failed_version integer NOT NULL DEFAULT 0;
