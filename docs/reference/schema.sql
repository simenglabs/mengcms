-- GoCMS — Referensi skema database Postgres
-- Pecah menjadi file migration terpisah per fase saat implementasi.
-- Butuh extension pgcrypto untuk gen_random_uuid().
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ============ META LAYER (Fase 1) ============
CREATE TABLE content_types (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug        TEXT UNIQUE NOT NULL,
    name        TEXT NOT NULL,
    icon        TEXT,
    is_single   BOOLEAN DEFAULT false,
    config      JSONB DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE fields (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_type_id UUID NOT NULL REFERENCES content_types(id) ON DELETE CASCADE,
    key             TEXT NOT NULL,
    label           TEXT NOT NULL,
    type            TEXT NOT NULL,
    config          JSONB DEFAULT '{}'::jsonb,
    validation      JSONB DEFAULT '{}'::jsonb,
    sort_order      INT DEFAULT 0,
    UNIQUE (content_type_id, key)
);

-- ============ CONTENT LAYER (Fase 2) ============
CREATE TABLE entries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_type_id UUID NOT NULL REFERENCES content_types(id) ON DELETE CASCADE,
    status          TEXT NOT NULL DEFAULT 'draft',
    data            JSONB NOT NULL DEFAULT '{}'::jsonb,
    slug            TEXT GENERATED ALWAYS AS (data->>'slug') STORED,
    created_by      UUID,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now(),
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
    sort_order    INT DEFAULT 0
);
CREATE INDEX idx_relations_from ON entry_relations (from_entry_id, field_key);
CREATE INDEX idx_relations_to   ON entry_relations (to_entry_id, field_key);

CREATE TABLE entry_versions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entry_id   UUID NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
    data       JSONB NOT NULL,
    status     TEXT NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- ============ PERMISSION (Fase 5) ============
CREATE TABLE roles (
    id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name  TEXT UNIQUE NOT NULL,
    rules JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role_id       UUID REFERENCES roles(id),
    created_at    TIMESTAMPTZ DEFAULT now()
);

-- ============ MEDIA (Fase 6) ============
CREATE TABLE media (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename   TEXT NOT NULL,
    mime       TEXT NOT NULL,
    size       BIGINT NOT NULL,
    url        TEXT NOT NULL,
    metadata   JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ DEFAULT now()
);
