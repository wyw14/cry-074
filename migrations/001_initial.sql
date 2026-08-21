CREATE TABLE IF NOT EXISTS campaigns (
    id text PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    state text NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    owner_id text NOT NULL,
    window_start timestamptz NOT NULL,
    window_end timestamptz NOT NULL,
    payload jsonb NOT NULL,
    idempotency_key text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CHECK (window_end > window_start)
);

CREATE TABLE IF NOT EXISTS campaign_templates (
    id text PRIMARY KEY,
    name text NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    archived boolean NOT NULL DEFAULT false,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS assets (
    id text PRIMARY KEY,
    name text NOT NULL,
    status text NOT NULL,
    media_type text NOT NULL,
    authorized_to timestamptz NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS export_tasks (
    id text PRIMARY KEY,
    campaign_id text NOT NULL REFERENCES campaigns(id),
    state text NOT NULL,
    idempotency_key text NOT NULL UNIQUE,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS version_snapshots (
    id text PRIMARY KEY,
    campaign_id text NOT NULL REFERENCES campaigns(id),
    revision bigint NOT NULL,
    checksum text NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE (campaign_id, revision, checksum)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id text PRIMARY KEY,
    actor_id text NOT NULL,
    action text NOT NULL,
    resource text NOT NULL,
    resource_id text NOT NULL,
    request_id text NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS todos (
    id text PRIMARY KEY,
    assignee_id text NOT NULL,
    completed boolean NOT NULL DEFAULT false,
    due_at timestamptz NOT NULL,
    payload jsonb NOT NULL
);

CREATE TABLE IF NOT EXISTS release_reminders (
    id text PRIMARY KEY,
    campaign_id text NOT NULL REFERENCES campaigns(id),
    recipient text NOT NULL,
    remind_at timestamptz NOT NULL,
    release_at timestamptz NOT NULL,
    sent_at timestamptz,
    payload jsonb NOT NULL,
    CHECK (release_at > remind_at)
);
