-- Branding + platform settings: a single JSONB row (singleton).
CREATE TABLE settings (
    id         BOOLEAN PRIMARY KEY DEFAULT true,
    data       JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT settings_singleton CHECK (id)
);
INSERT INTO settings (id, data) VALUES (true, '{}'::jsonb);

-- Delivery access level per content-type: public (open) or authenticated (token).
ALTER TABLE content_types
    ADD COLUMN delivery_access TEXT NOT NULL DEFAULT 'public'
        CHECK (delivery_access IN ('public', 'authenticated'));

-- Long-lived API tokens for the authenticated Delivery API. Only the SHA-256
-- hash is stored; the plaintext is shown once at creation.
CREATE TABLE api_tokens (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL,
    token_hash   TEXT UNIQUE NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ
);
