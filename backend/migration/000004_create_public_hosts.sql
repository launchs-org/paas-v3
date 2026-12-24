-- 公開 URL の名前(host)の控え。runtime は host の重複を作るときにしか断らないので、
-- テンプレートを適用する前に、他のプロジェクトを含めて「使われているか」を調べられるようにする。
CREATE TABLE public_hosts (
    host       text        PRIMARY KEY,
    project_id uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
