-- +goose Up
-- Phase 1 CHAOS LAB control-plane schema.
-- Kept strictly scoped to projects, authorised targets, service boundaries, minimal ownership auth, and audit logs.

CREATE TABLE IF NOT EXISTS users (
    id              UUID PRIMARY KEY,
    email           TEXT NOT NULL UNIQUE,
    api_token_hash  BYTEA NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS projects (
    id            UUID PRIMARY KEY,
    owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    name          TEXT NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
    description   TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (owner_user_id, name)
);

CREATE TABLE IF NOT EXISTS targets (
    id                 UUID PRIMARY KEY,
    project_id         UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name               TEXT NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
    environment        TEXT NOT NULL CHECK (environment IN ('local', 'test', 'staging')),
    integration_mode   TEXT NOT NULL CHECK (integration_mode IN ('docker_compose', 'direct_url')),
    base_url           TEXT NOT NULL,
    health_path        TEXT NOT NULL DEFAULT '/healthz',
    description        TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
    last_health_status TEXT NOT NULL DEFAULT 'unknown' CHECK (last_health_status IN ('unknown', 'healthy', 'degraded', 'unhealthy')),
    last_checked_at    TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, name)
);

CREATE INDEX IF NOT EXISTS idx_targets_project_id ON targets(project_id);

CREATE TABLE IF NOT EXISTS target_services (
    id                 UUID PRIMARY KEY,
    target_id          UUID NOT NULL REFERENCES targets(id) ON DELETE CASCADE,
    name               TEXT NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
    service_type       TEXT NOT NULL CHECK (service_type IN ('api', 'database', 'cache', 'payment', 'other')),
    protocol           TEXT NOT NULL CHECK (protocol IN ('http', 'https', 'tcp')),
    host               TEXT NOT NULL CHECK (char_length(host) BETWEEN 1 AND 255),
    port               INTEGER NOT NULL CHECK (port BETWEEN 1 AND 65535),
    health_path        TEXT NOT NULL DEFAULT '',
    integration_mode   TEXT NOT NULL CHECK (integration_mode IN ('docker_compose', 'direct_url', 'health_only')),
    capabilities_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_health_status TEXT NOT NULL DEFAULT 'unknown' CHECK (last_health_status IN ('unknown', 'healthy', 'degraded', 'unhealthy')),
    last_checked_at    TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (target_id, name)
);

CREATE INDEX IF NOT EXISTS idx_target_services_target_id ON target_services(target_id);

CREATE TABLE IF NOT EXISTS audit_events (
    id            UUID PRIMARY KEY,
    project_id    UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action        TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id   UUID,
    outcome       TEXT NOT NULL CHECK (outcome IN ('allowed', 'denied', 'failed')),
    request_id    TEXT NOT NULL DEFAULT '',
    metadata_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_events_project_created ON audit_events(project_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS audit_events;
DROP TABLE IF EXISTS target_services;
DROP TABLE IF EXISTS targets;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS users;
