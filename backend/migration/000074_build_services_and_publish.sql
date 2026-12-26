-- ビルドの登録に、サービス(複数のポート)と、できたら公開するかを持つ。今までの 1 つのポートは、http のサービスに移す。
ALTER TABLE builds ADD COLUMN ports jsonb NOT NULL DEFAULT '[]';
ALTER TABLE builds ADD COLUMN publish boolean NOT NULL DEFAULT false;
ALTER TABLE builds ADD COLUMN alias text NOT NULL DEFAULT '';
UPDATE builds SET ports = jsonb_build_array(jsonb_build_object('name', 'http', 'port', port, 'protocol', 'http')) WHERE port > 0;
ALTER TABLE builds DROP COLUMN port;
