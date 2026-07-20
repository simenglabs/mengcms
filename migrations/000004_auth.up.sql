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
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
