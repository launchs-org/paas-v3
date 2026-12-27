-- イメージの大きさ(圧縮後)と、消したイメージを作り直す「もう一度ビルド」の記録(dev-docs/specs/16-spec-versions.md)。
ALTER TABLE registry_images ADD COLUMN size_bytes bigint NOT NULL DEFAULT 0;
-- rebuild_version と rebuild_commit は、作り直している spec の版と commit。pin_commit は、始める間だけ入る、取る commit。
ALTER TABLE builds ADD COLUMN rebuild_version integer NOT NULL DEFAULT 0;
ALTER TABLE builds ADD COLUMN rebuild_commit text NOT NULL DEFAULT '';
ALTER TABLE builds ADD COLUMN pin_commit text NOT NULL DEFAULT '';
