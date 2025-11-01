-- pgvector拡張を有効化
CREATE EXTENSION IF NOT EXISTS vector;

-- 拡張が正常にインストールされたか確認
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'vector') THEN
        RAISE NOTICE 'pgvector extension enabled successfully';
        RAISE NOTICE 'Extension version: %', (SELECT extversion FROM pg_extension WHERE extname = 'vector');
    ELSE
        RAISE EXCEPTION 'Failed to enable pgvector extension';
    END IF;
END $$;
