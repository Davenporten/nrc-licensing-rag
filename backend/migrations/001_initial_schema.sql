CREATE TABLE IF NOT EXISTS jobs (
    id          TEXT        PRIMARY KEY,
    type        TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'PENDING',
    input       JSONB,
    result_id   TEXT,
    error       TEXT,
    user_id     TEXT,
    org_id      TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jobs_org_created  ON jobs (org_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_jobs_user_created ON jobs (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_jobs_status       ON jobs (status) WHERE status IN ('PENDING', 'PROCESSING');
CREATE INDEX IF NOT EXISTS idx_jobs_type         ON jobs (type);

CREATE TABLE IF NOT EXISTS analysis_results (
    id          TEXT        PRIMARY KEY,
    job_id      TEXT,
    user_id     TEXT,
    org_id      TEXT,
    data        JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_analysis_org_created ON analysis_results (org_id, created_at DESC);

CREATE TABLE IF NOT EXISTS strength_results (
    id          TEXT        PRIMARY KEY,
    job_id      TEXT,
    user_id     TEXT,
    org_id      TEXT,
    data        JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_strength_org_created ON strength_results (org_id, created_at DESC);

CREATE TABLE IF NOT EXISTS holistic_analysis_results (
    id          TEXT        PRIMARY KEY,
    job_id      TEXT,
    user_id     TEXT,
    org_id      TEXT,
    data        JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS holistic_strength_results (
    id          TEXT        PRIMARY KEY,
    job_id      TEXT,
    user_id     TEXT,
    org_id      TEXT,
    data        JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
