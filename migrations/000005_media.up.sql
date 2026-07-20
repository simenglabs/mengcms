CREATE TABLE media (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename   TEXT NOT NULL,
    mime       TEXT NOT NULL,
    size       BIGINT NOT NULL,
    url        TEXT,
    metadata   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
