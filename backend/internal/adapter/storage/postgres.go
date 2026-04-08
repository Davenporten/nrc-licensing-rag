package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// DB wraps a pgxpool and is shared across all postgres repositories.
type DB struct {
	pool *pgxpool.Pool
}

// NewDB opens a connection pool and runs migrations.
func NewDB(ctx context.Context, dsn string) (*DB, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	db := &DB{pool: pool}
	if err := db.migrate(ctx); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	return db, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

func (db *DB) migrate(ctx context.Context) error {
	_, err := db.pool.Exec(ctx, schema)
	return err
}

// schema is the full idempotent schema — safe to run on every startup.
const schema = `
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
    id         TEXT        PRIMARY KEY,
    job_id     TEXT,
    user_id    TEXT,
    org_id     TEXT,
    data       JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_analysis_org_created ON analysis_results (org_id, created_at DESC);

CREATE TABLE IF NOT EXISTS strength_results (
    id         TEXT        PRIMARY KEY,
    job_id     TEXT,
    user_id    TEXT,
    org_id     TEXT,
    data       JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_strength_org_created ON strength_results (org_id, created_at DESC);

CREATE TABLE IF NOT EXISTS holistic_analysis_results (
    id         TEXT        PRIMARY KEY,
    job_id     TEXT,
    user_id    TEXT,
    org_id     TEXT,
    data       JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS holistic_strength_results (
    id         TEXT        PRIMARY KEY,
    job_id     TEXT,
    user_id    TEXT,
    org_id     TEXT,
    data       JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS organizations (
    id                  TEXT        PRIMARY KEY,
    name                TEXT        NOT NULL,
    name_lower          TEXT        NOT NULL UNIQUE,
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

CREATE TABLE IF NOT EXISTS org_invites (
    id          TEXT        PRIMARY KEY,
    org_id      TEXT        NOT NULL REFERENCES organizations(id),
    email       TEXT        NOT NULL,
    created_by  TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, email)
);
CREATE INDEX IF NOT EXISTS idx_org_invites_email ON org_invites (email);

CREATE TABLE IF NOT EXISTS usage_events (
    id          TEXT        PRIMARY KEY,
    org_id      TEXT        NOT NULL,
    user_id     TEXT        NOT NULL,
    job_id      TEXT,
    event_type  TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_usage_org_created ON usage_events (org_id, created_at DESC);

-- Idempotent column additions for schema evolution
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS name_lower TEXT;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS stripe_customer_id TEXT;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS seats_limit INT NOT NULL DEFAULT 5;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS analyses_per_month INT NOT NULL DEFAULT 100;
CREATE UNIQUE INDEX IF NOT EXISTS organizations_name_lower_key ON organizations (name_lower) WHERE name_lower IS NOT NULL;
`

// ── Job Repository ────────────────────────────────────────────────────────────

type PostgresJobRepository struct{ db *DB }

func NewPostgresJobRepository(db *DB) *PostgresJobRepository {
	return &PostgresJobRepository{db: db}
}

func (r *PostgresJobRepository) Save(ctx context.Context, job *domain.Job) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO jobs (id, type, status, input, result_id, error, user_id, org_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			status     = EXCLUDED.status,
			result_id  = EXCLUDED.result_id,
			error      = EXCLUDED.error,
			updated_at = EXCLUDED.updated_at
	`, job.ID, job.Type, job.Status, job.Input, job.ResultID, job.Error,
		job.UserID, job.OrgID, job.CreatedAt, job.UpdatedAt)
	return err
}

func (r *PostgresJobRepository) Get(ctx context.Context, id string) (*domain.Job, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id, type, status, input, result_id, error, user_id, org_id, created_at, updated_at
		FROM jobs WHERE id = $1
	`, id)
	return scanJob(row)
}

func (r *PostgresJobRepository) List(ctx context.Context, f domain.JobFilter) ([]*domain.Job, error) {
	query := `
		SELECT id, type, status, input, result_id, error, user_id, org_id, created_at, updated_at
		FROM jobs WHERE 1=1`
	args := []any{}
	n := 1

	if f.OrgID != "" {
		query += fmt.Sprintf(" AND org_id = $%d", n)
		args = append(args, f.OrgID)
		n++
	}
	if f.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", n)
		args = append(args, f.UserID)
		n++
	}
	if f.Type != "" {
		query += fmt.Sprintf(" AND type = $%d", n)
		args = append(args, f.Type)
		n++
	}

	query += " ORDER BY created_at DESC"

	if f.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", n)
		args = append(args, f.Limit)
		n++
	}
	if f.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", n)
		args = append(args, f.Offset)
	}

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*domain.Job
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (r *PostgresJobRepository) UpdateStatus(ctx context.Context, id string, status domain.JobStatus, resultID, errMsg string) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE jobs SET status = $2, result_id = $3, error = $4, updated_at = $5 WHERE id = $1
	`, id, status, resultID, errMsg, time.Now())
	return err
}

func scanJob(row pgx.Row) (*domain.Job, error) {
	var j domain.Job
	err := row.Scan(&j.ID, &j.Type, &j.Status, &j.Input, &j.ResultID, &j.Error,
		&j.UserID, &j.OrgID, &j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrJobNotFound
		}
		return nil, err
	}
	return &j, nil
}

// ── Analysis Repository ───────────────────────────────────────────────────────

type PostgresAnalysisRepository struct{ db *DB }

func NewPostgresAnalysisRepository(db *DB) *PostgresAnalysisRepository {
	return &PostgresAnalysisRepository{db: db}
}

func (r *PostgresAnalysisRepository) Save(ctx context.Context, result *domain.AnalysisResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = r.db.pool.Exec(ctx, `
		INSERT INTO analysis_results (id, job_id, user_id, org_id, data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data
	`, result.ID, result.JobID, result.UserID, result.OrgID, data, result.CreatedAt)
	return err
}

func (r *PostgresAnalysisRepository) Get(ctx context.Context, id string) (*domain.AnalysisResult, error) {
	var data []byte
	err := r.db.pool.QueryRow(ctx,
		`SELECT data FROM analysis_results WHERE id = $1`, id,
	).Scan(&data)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAnalysisNotFound
		}
		return nil, err
	}
	var result domain.AnalysisResult
	return &result, json.Unmarshal(data, &result)
}

func (r *PostgresAnalysisRepository) List(ctx context.Context, f ListFilter) ([]*domain.AnalysisResult, error) {
	query := `SELECT data FROM analysis_results WHERE 1=1`
	args := []any{}
	n := 1

	if f.OrgID != "" {
		query += fmt.Sprintf(" AND org_id = $%d", n)
		args = append(args, f.OrgID)
		n++
	}
	if f.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", n)
		args = append(args, f.UserID)
		n++
	}
	query += " ORDER BY created_at DESC"
	if f.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", n)
		args = append(args, f.Limit)
		n++
	}
	if f.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", n)
		args = append(args, f.Offset)
	}

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.AnalysisResult
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var result domain.AnalysisResult
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, err
		}
		results = append(results, &result)
	}
	return results, rows.Err()
}

func (r *PostgresAnalysisRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM analysis_results WHERE id = $1`, id)
	return err
}

// ── Strength Repository ───────────────────────────────────────────────────────

type PostgresStrengthRepository struct{ db *DB }

func NewPostgresStrengthRepository(db *DB) *PostgresStrengthRepository {
	return &PostgresStrengthRepository{db: db}
}

func (r *PostgresStrengthRepository) Save(ctx context.Context, result *domain.StrengthAssessmentResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = r.db.pool.Exec(ctx, `
		INSERT INTO strength_results (id, job_id, user_id, org_id, data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data
	`, result.ID, result.JobID, result.UserID, result.OrgID, data, result.CreatedAt)
	return err
}

func (r *PostgresStrengthRepository) Get(ctx context.Context, id string) (*domain.StrengthAssessmentResult, error) {
	var data []byte
	err := r.db.pool.QueryRow(ctx,
		`SELECT data FROM strength_results WHERE id = $1`, id,
	).Scan(&data)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAssessmentNotFound
		}
		return nil, err
	}
	var result domain.StrengthAssessmentResult
	return &result, json.Unmarshal(data, &result)
}

func (r *PostgresStrengthRepository) List(ctx context.Context, f ListFilter) ([]*domain.StrengthAssessmentResult, error) {
	query := `SELECT data FROM strength_results WHERE 1=1`
	args := []any{}
	n := 1

	if f.OrgID != "" {
		query += fmt.Sprintf(" AND org_id = $%d", n)
		args = append(args, f.OrgID)
		n++
	}
	if f.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", n)
		args = append(args, f.UserID)
		n++
	}
	query += " ORDER BY created_at DESC"
	if f.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", n)
		args = append(args, f.Limit)
		n++
	}
	if f.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", n)
		args = append(args, f.Offset)
	}

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.StrengthAssessmentResult
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var result domain.StrengthAssessmentResult
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, err
		}
		results = append(results, &result)
	}
	return results, rows.Err()
}

func (r *PostgresStrengthRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM strength_results WHERE id = $1`, id)
	return err
}

// ── Holistic Analysis Repository ─────────────────────────────────────────────

type PostgresHolisticRepository struct{ db *DB }

func NewPostgresHolisticRepository(db *DB) *PostgresHolisticRepository {
	return &PostgresHolisticRepository{db: db}
}

func (r *PostgresHolisticRepository) Save(ctx context.Context, result *domain.HolisticAnalysisResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = r.db.pool.Exec(ctx, `
		INSERT INTO holistic_analysis_results (id, job_id, user_id, org_id, data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data
	`, result.ID, result.JobID, result.UserID, result.OrgID, data, result.CreatedAt)
	return err
}

func (r *PostgresHolisticRepository) Get(ctx context.Context, id string) (*domain.HolisticAnalysisResult, error) {
	var data []byte
	err := r.db.pool.QueryRow(ctx,
		`SELECT data FROM holistic_analysis_results WHERE id = $1`, id,
	).Scan(&data)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrHolisticAnalysisNotFound
		}
		return nil, err
	}
	var result domain.HolisticAnalysisResult
	return &result, json.Unmarshal(data, &result)
}

func (r *PostgresHolisticRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM holistic_analysis_results WHERE id = $1`, id)
	return err
}

// ── Holistic Strength Repository ─────────────────────────────────────────────

type PostgresHolisticStrengthRepository struct{ db *DB }

func NewPostgresHolisticStrengthRepository(db *DB) *PostgresHolisticStrengthRepository {
	return &PostgresHolisticStrengthRepository{db: db}
}

func (r *PostgresHolisticStrengthRepository) Save(ctx context.Context, result *domain.HolisticStrengthResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = r.db.pool.Exec(ctx, `
		INSERT INTO holistic_strength_results (id, job_id, user_id, org_id, data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data
	`, result.ID, result.JobID, result.UserID, result.OrgID, data, result.CreatedAt)
	return err
}

func (r *PostgresHolisticStrengthRepository) Get(ctx context.Context, id string) (*domain.HolisticStrengthResult, error) {
	var data []byte
	err := r.db.pool.QueryRow(ctx,
		`SELECT data FROM holistic_strength_results WHERE id = $1`, id,
	).Scan(&data)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrHolisticAssessmentNotFound
		}
		return nil, err
	}
	var result domain.HolisticStrengthResult
	return &result, json.Unmarshal(data, &result)
}

func (r *PostgresHolisticStrengthRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM holistic_strength_results WHERE id = $1`, id)
	return err
}

// ── Org Repository ────────────────────────────────────────────────────────────

type PostgresOrgRepository struct{ db *DB }

func NewPostgresOrgRepository(db *DB) *PostgresOrgRepository {
	return &PostgresOrgRepository{db: db}
}

func (r *PostgresOrgRepository) Save(ctx context.Context, org *domain.Organization) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO organizations (id, name, name_lower, stripe_customer_id, plan, seats_limit, analyses_per_month, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			name               = EXCLUDED.name,
			name_lower         = EXCLUDED.name_lower,
			stripe_customer_id = EXCLUDED.stripe_customer_id,
			plan               = EXCLUDED.plan,
			seats_limit        = EXCLUDED.seats_limit,
			analyses_per_month = EXCLUDED.analyses_per_month
	`, org.ID, org.Name, org.NameLower, org.StripeCustomerID, org.Plan, org.SeatsLimit, org.AnalysesPerMonth, org.CreatedAt)
	return err
}

func (r *PostgresOrgRepository) NameExists(ctx context.Context, nameLower string) (bool, error) {
	var exists bool
	err := r.db.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM organizations WHERE name_lower = $1)`, nameLower,
	).Scan(&exists)
	return exists, err
}

func (r *PostgresOrgRepository) GetByID(ctx context.Context, id string) (*domain.Organization, error) {
	var org domain.Organization
	err := r.db.pool.QueryRow(ctx, `
		SELECT id, name, name_lower, COALESCE(stripe_customer_id,''), plan, seats_limit, analyses_per_month, created_at
		FROM organizations WHERE id = $1
	`, id).Scan(&org.ID, &org.Name, &org.NameLower, &org.StripeCustomerID, &org.Plan, &org.SeatsLimit, &org.AnalysesPerMonth, &org.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &org, nil
}

func (r *PostgresOrgRepository) GetMemberByUserID(ctx context.Context, userID string) (*domain.OrgMember, error) {
	var m domain.OrgMember
	err := r.db.pool.QueryRow(ctx, `
		SELECT org_id, user_id, email, role, created_at
		FROM org_members WHERE user_id = $1 LIMIT 1
	`, userID).Scan(&m.OrgID, &m.UserID, &m.Email, &m.Role, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *PostgresOrgRepository) ListMembers(ctx context.Context, orgID string) ([]*domain.OrgMember, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT org_id, user_id, email, role, created_at
		FROM org_members WHERE org_id = $1 ORDER BY created_at ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []*domain.OrgMember
	for rows.Next() {
		var m domain.OrgMember
		if err := rows.Scan(&m.OrgID, &m.UserID, &m.Email, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, &m)
	}
	return members, rows.Err()
}

func (r *PostgresOrgRepository) AddMember(ctx context.Context, member *domain.OrgMember) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO org_members (org_id, user_id, email, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (org_id, user_id) DO NOTHING
	`, member.OrgID, member.UserID, member.Email, member.Role, member.CreatedAt)
	return err
}

func (r *PostgresOrgRepository) CreateInvite(ctx context.Context, invite *domain.OrgInvite) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO org_invites (id, org_id, email, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (org_id, email) DO NOTHING
	`, invite.ID, invite.OrgID, invite.Email, invite.CreatedBy, invite.CreatedAt)
	return err
}

func (r *PostgresOrgRepository) GetInviteByEmail(ctx context.Context, email string) (*domain.OrgInvite, error) {
	var inv domain.OrgInvite
	err := r.db.pool.QueryRow(ctx, `
		SELECT id, org_id, email, created_by, created_at
		FROM org_invites WHERE email = $1 LIMIT 1
	`, email).Scan(&inv.ID, &inv.OrgID, &inv.Email, &inv.CreatedBy, &inv.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

func (r *PostgresOrgRepository) DeleteInvite(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM org_invites WHERE id = $1`, id)
	return err
}
