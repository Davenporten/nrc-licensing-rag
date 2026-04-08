package service

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/ray-clinton/smc-backend/internal/adapter/storage"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// jobWork carries a job through the worker pool
type jobWork struct {
	job *domain.Job
}

// JobProcessor runs a configurable pool of workers that execute queued jobs
type JobProcessor struct {
	jobRepo              storage.JobRepository
	analysisRepo         storage.AnalysisRepository
	strengthRepo         storage.StrengthRepository
	holisticRepo         storage.HolisticRepository
	holisticStrengthRepo storage.HolisticStrengthRepository
	analysisSvc          *AnalysisService
	strengthSvc          *StrengthAssessmentService

	workers int
	queue   chan jobWork
	wg      sync.WaitGroup
}

// NewJobProcessor creates a processor with the given worker count
func NewJobProcessor(
	workers int,
	jobRepo storage.JobRepository,
	analysisRepo storage.AnalysisRepository,
	strengthRepo storage.StrengthRepository,
	holisticRepo storage.HolisticRepository,
	holisticStrengthRepo storage.HolisticStrengthRepository,
	analysisSvc *AnalysisService,
	strengthSvc *StrengthAssessmentService,
) *JobProcessor {
	if workers <= 0 {
		workers = 4
	}
	return &JobProcessor{
		jobRepo:              jobRepo,
		analysisRepo:         analysisRepo,
		strengthRepo:         strengthRepo,
		holisticRepo:         holisticRepo,
		holisticStrengthRepo: holisticStrengthRepo,
		analysisSvc:          analysisSvc,
		strengthSvc:          strengthSvc,
		workers:              workers,
		queue:                make(chan jobWork, workers*4),
	}
}

// Start launches the worker pool; it returns when ctx is cancelled
func (p *JobProcessor) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(ctx)
	}
}

// Wait blocks until all workers have exited
func (p *JobProcessor) Wait() { p.wg.Wait() }

// Enqueue submits a job for async processing
func (p *JobProcessor) Enqueue(job *domain.Job) {
	p.queue <- jobWork{job: job}
}

func (p *JobProcessor) worker(ctx context.Context) {
	defer p.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case work, ok := <-p.queue:
			if !ok {
				return
			}
			p.process(ctx, work.job)
		}
	}
}

func (p *JobProcessor) process(ctx context.Context, job *domain.Job) {
	// Mark as processing
	if err := p.jobRepo.UpdateStatus(ctx, job.ID, domain.JobStatusProcessing, "", ""); err != nil {
		log.Printf("job %s: failed to mark processing: %v", job.ID, err)
		return
	}

	var resultID string
	var processErr error

	switch job.Type {
	case domain.JobTypeAnalysis:
		resultID, processErr = p.runAnalysis(ctx, job)
	case domain.JobTypeAssessment:
		resultID, processErr = p.runAssessment(ctx, job)
	case domain.JobTypeHolisticAnalysis:
		resultID, processErr = p.runHolisticAnalysis(ctx, job)
	case domain.JobTypeHolisticAssessment:
		resultID, processErr = p.runHolisticAssessment(ctx, job)
	case domain.JobTypeDeepDive:
		resultID, processErr = p.runDeepDive(ctx, job)
	default:
		processErr = domain.ErrNotImplemented
	}

	if processErr != nil {
		log.Printf("job %s (%s) failed: %v", job.ID, job.Type, processErr)
		_ = p.jobRepo.UpdateStatus(ctx, job.ID, domain.JobStatusFailed, "", processErr.Error())
		return
	}

	_ = p.jobRepo.UpdateStatus(ctx, job.ID, domain.JobStatusDone, resultID, "")
	log.Printf("job %s (%s) completed, result=%s", job.ID, job.Type, resultID)
}

func (p *JobProcessor) runAnalysis(ctx context.Context, job *domain.Job) (string, error) {
	var req domain.AnalysisRequest
	if err := json.Unmarshal(job.Input, &req); err != nil {
		return "", err
	}
	req.JobID = job.ID
	req.UserID = job.UserID
	req.OrgID = job.OrgID

	// Give LLM enough time
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	result, err := p.analysisSvc.Analyze(ctx, req)
	if err != nil {
		return "", err
	}

	if err := p.analysisRepo.Save(ctx, result); err != nil {
		log.Printf("job %s: failed to save analysis result: %v", job.ID, err)
	}

	return result.ID, nil
}

func (p *JobProcessor) runHolisticAnalysis(ctx context.Context, job *domain.Job) (string, error) {
	var req domain.HolisticAnalysisRequest
	if err := json.Unmarshal(job.Input, &req); err != nil {
		return "", err
	}
	req.JobID = job.ID
	req.UserID = job.UserID
	req.OrgID = job.OrgID

	// Holistic analysis vectorizes + queries; give it plenty of time
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	result, err := p.analysisSvc.AnalyzeHolistic(ctx, req)
	if err != nil {
		return "", err
	}

	if err := p.holisticRepo.Save(ctx, result); err != nil {
		log.Printf("job %s: failed to save holistic result: %v", job.ID, err)
	}

	return result.ID, nil
}

func (p *JobProcessor) runDeepDive(ctx context.Context, job *domain.Job) (string, error) {
	var req domain.DeepDiveRequest
	if err := json.Unmarshal(job.Input, &req); err != nil {
		return "", err
	}
	req.JobID = job.ID
	req.UserID = job.UserID
	req.OrgID = job.OrgID

	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	result, err := p.analysisSvc.AnalyzeDeepDive(ctx, req)
	if err != nil {
		return "", err
	}

	if err := p.analysisRepo.Save(ctx, result); err != nil {
		log.Printf("job %s: failed to save deep-dive result: %v", job.ID, err)
	}

	return result.ID, nil
}

func (p *JobProcessor) runHolisticAssessment(ctx context.Context, job *domain.Job) (string, error) {
	var req domain.HolisticStrengthRequest
	if err := json.Unmarshal(job.Input, &req); err != nil {
		return "", err
	}
	req.JobID = job.ID
	req.UserID = job.UserID
	req.OrgID = job.OrgID

	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	result, err := p.strengthSvc.AssessHolistic(ctx, req)
	if err != nil {
		return "", err
	}

	if err := p.holisticStrengthRepo.Save(ctx, result); err != nil {
		log.Printf("job %s: failed to save holistic strength result: %v", job.ID, err)
	}

	return result.ID, nil
}

func (p *JobProcessor) runAssessment(ctx context.Context, job *domain.Job) (string, error) {
	var req domain.StrengthAssessmentRequest
	if err := json.Unmarshal(job.Input, &req); err != nil {
		return "", err
	}
	req.JobID = job.ID
	req.UserID = job.UserID
	req.OrgID = job.OrgID

	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	result, err := p.strengthSvc.Assess(ctx, req)
	if err != nil {
		return "", err
	}

	if err := p.strengthRepo.Save(ctx, result); err != nil {
		log.Printf("job %s: failed to save strength result: %v", job.ID, err)
	}

	return result.ID, nil
}
