package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/ray-clinton/smc-backend/internal/adapter/storage"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// JobService manages job lifecycle (create, query)
type JobService struct {
	repo      storage.JobRepository
	processor *JobProcessor
}

// NewJobService creates a new job service
func NewJobService(repo storage.JobRepository, processor *JobProcessor) *JobService {
	return &JobService{repo: repo, processor: processor}
}

// EnqueueAnalysis creates and enqueues a gap analysis job
func (s *JobService) EnqueueAnalysis(ctx context.Context, req domain.AnalysisRequest) (*domain.Job, error) {
	return s.enqueue(ctx, domain.JobTypeAnalysis, req, req.UserID, req.OrgID)
}

// EnqueueAssessment creates and enqueues a strength assessment job
func (s *JobService) EnqueueAssessment(ctx context.Context, req domain.StrengthAssessmentRequest) (*domain.Job, error) {
	return s.enqueue(ctx, domain.JobTypeAssessment, req, req.UserID, req.OrgID)
}

// EnqueueHolisticAnalysis creates and enqueues a holistic gap analysis job
func (s *JobService) EnqueueHolisticAnalysis(ctx context.Context, req domain.HolisticAnalysisRequest) (*domain.Job, error) {
	return s.enqueue(ctx, domain.JobTypeHolisticAnalysis, req, req.UserID, req.OrgID)
}

// EnqueueHolisticAssessment creates and enqueues a holistic strength assessment job
func (s *JobService) EnqueueHolisticAssessment(ctx context.Context, req domain.HolisticStrengthRequest) (*domain.Job, error) {
	return s.enqueue(ctx, domain.JobTypeHolisticAssessment, req, req.UserID, req.OrgID)
}

// EnqueueDeepDive creates and enqueues a Sonnet deep-dive analysis job
func (s *JobService) EnqueueDeepDive(ctx context.Context, req domain.DeepDiveRequest) (*domain.Job, error) {
	return s.enqueue(ctx, domain.JobTypeDeepDive, req, req.UserID, req.OrgID)
}

func (s *JobService) enqueue(ctx context.Context, jobType domain.JobType, payload any, userID, orgID string) (*domain.Job, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	job := &domain.Job{
		ID:        uuid.New().String(),
		Type:      jobType,
		Status:    domain.JobStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
		Input:     raw,
		UserID:    userID,
		OrgID:     orgID,
	}

	if err := s.repo.Save(ctx, job); err != nil {
		return nil, err
	}

	s.processor.Enqueue(job)
	return job, nil
}

// GetJob retrieves a job by ID
func (s *JobService) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	return s.repo.Get(ctx, id)
}

// ListJobs lists jobs for a user with optional filters
func (s *JobService) ListJobs(ctx context.Context, filter domain.JobFilter) ([]*domain.Job, error) {
	return s.repo.List(ctx, filter)
}
