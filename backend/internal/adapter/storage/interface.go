package storage

import (
	"context"

	"github.com/ray-clinton/smc-backend/internal/domain"
)

// AnalysisRepository persists gap analysis results
type AnalysisRepository interface {
	Save(ctx context.Context, result *domain.AnalysisResult) error
	Get(ctx context.Context, id string) (*domain.AnalysisResult, error)
	List(ctx context.Context, filter ListFilter) ([]*domain.AnalysisResult, error)
	Delete(ctx context.Context, id string) error
}

// StrengthRepository persists strength assessment results
type StrengthRepository interface {
	Save(ctx context.Context, result *domain.StrengthAssessmentResult) error
	Get(ctx context.Context, id string) (*domain.StrengthAssessmentResult, error)
	List(ctx context.Context, filter ListFilter) ([]*domain.StrengthAssessmentResult, error)
	Delete(ctx context.Context, id string) error
}

// HolisticRepository persists holistic analysis results
type HolisticRepository interface {
	Save(ctx context.Context, result *domain.HolisticAnalysisResult) error
	Get(ctx context.Context, id string) (*domain.HolisticAnalysisResult, error)
	Delete(ctx context.Context, id string) error
}

// HolisticStrengthRepository persists holistic strength assessment results
type HolisticStrengthRepository interface {
	Save(ctx context.Context, result *domain.HolisticStrengthResult) error
	Get(ctx context.Context, id string) (*domain.HolisticStrengthResult, error)
	Delete(ctx context.Context, id string) error
}

// JobRepository persists async job records
type JobRepository interface {
	Save(ctx context.Context, job *domain.Job) error
	Get(ctx context.Context, id string) (*domain.Job, error)
	List(ctx context.Context, filter domain.JobFilter) ([]*domain.Job, error)
	UpdateStatus(ctx context.Context, id string, status domain.JobStatus, resultID, errMsg string) error
}

// ListFilter configures result listing
type ListFilter struct {
	UserID string
	OrgID  string
	Limit  int
	Offset int
}
