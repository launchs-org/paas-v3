-- 公開 URL に、利用者が決めた追加の名前を付ける。追加の host にも、同じパスの Route を runtime に作る。
CREATE TABLE route_aliases (
    project_id  uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name        text        NOT NULL,
    host        text        NOT NULL UNIQUE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, name)
);
