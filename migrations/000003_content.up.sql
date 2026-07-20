CREATE TABLE entries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_type_id UUID NOT NULL REFERENCES content_types(id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'draft',
    data            JSONB NOT NULL DEFAULT '{}'::jsonb,
    slug            TEXT GENERATED ALWAYS AS (data->>'slug') STORED,
    created_by      UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ
);
CREATE INDEX idx_entries_ct_status ON entries (content_type_id, status);
CREATE INDEX idx_entries_data_gin  ON entries USING GIN (data);
CREATE INDEX idx_entries_slug      ON entries (content_type_id, slug);

CREATE TABLE entry_relations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_entry_id UUID NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
    to_entry_id   UUID NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
    field_key     TEXT NOT NULL,
    sort_order    INT NOT NULL DEFAULT 0
);
CREATE INDEX idx_relations_from ON entry_relations (from_entry_id, field_key);
CREATE INDEX idx_relations_to   ON entry_relations (to_entry_id, field_key);
CREATE UNIQUE INDEX idx_relations_uniq ON entry_relations (from_entry_id, field_key, to_entry_id);

CREATE TABLE entry_versions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entry_id   UUID NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
    data       JSONB NOT NULL,
    status     TEXT NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_versions_entry ON entry_versions (entry_id, created_at DESC);
