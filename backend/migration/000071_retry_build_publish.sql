-- ビルドの結果を spec に反映できなかったときの、やり直しの記録。回数と間隔を限るため(限らないと、見回りのたびに無限にやり直す)。

ALTER TABLE builds
    -- publish_attempt_run_id の実行の反映に、失敗した回数
    ADD COLUMN publish_attempts       integer     NOT NULL DEFAULT 0,
    ADD COLUMN publish_attempt_run_id uuid,
    -- 次にやり直してよい時刻(新しい成功した実行は、待たずに反映する)
    ADD COLUMN publish_retry_at       timestamptz;
