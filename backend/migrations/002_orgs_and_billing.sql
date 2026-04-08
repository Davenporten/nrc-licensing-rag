CREATE TABLE IF NOT EXISTS organizations (
    id                  TEXT        PRIMARY KEY,
    name                TEXT        NOT NULL,
    stripe_customer_id  TEXT,
    plan                TEXT        NOT NULL DEFAULT 'trial',
    seats_limit         INT         NOT NULL DEFAULT 5,
    analyses_per_month  INT         NOT NULL DEFAULT 100,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS org_members (
    org_id      TEXT        NOT NULL REFERENCES organizations(id),
    user_id     TEXT        NOT NULL,
    email       TEXT,
    role        TEXT        NOT NULL DEFAULT 'member',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_org_members_user ON org_members (user_id);

CREATE TABLE IF NOT EXISTS usage_events (
    id          TEXT        PRIMARY KEY,
    org_id      TEXT        NOT NULL,
    user_id     TEXT        NOT NULL,
    job_id      TEXT,
    event_type  TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_usage_org_created ON usage_events (org_id, created_at DESC);
