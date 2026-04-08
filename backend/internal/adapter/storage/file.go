package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ray-clinton/smc-backend/internal/domain"
)

// --- FileAnalysisRepository ---

// FileAnalysisRepository stores analysis results as JSON files
type FileAnalysisRepository struct {
	dir string
	mu  sync.RWMutex
}

func NewFileAnalysisRepository(dir string) (*FileAnalysisRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create results dir: %w", err)
	}
	return &FileAnalysisRepository{dir: dir}, nil
}

func (r *FileAnalysisRepository) Save(_ context.Context, result *domain.AnalysisResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return writeJSON(r.dir, result.ID, result)
}

func (r *FileAnalysisRepository) Get(_ context.Context, id string) (*domain.AnalysisResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result domain.AnalysisResult
	if err := readJSON(r.dir, id, &result); err != nil {
		return nil, domain.ErrAnalysisNotFound
	}
	return &result, nil
}

func (r *FileAnalysisRepository) List(_ context.Context, f ListFilter) ([]*domain.AnalysisResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries, err := listDir(r.dir)
	if err != nil {
		return nil, err
	}

	var out []*domain.AnalysisResult
	for _, id := range entries {
		var result domain.AnalysisResult
		if err := readJSON(r.dir, id, &result); err != nil {
			continue
		}
		if f.UserID != "" && result.UserID != f.UserID {
			continue
		}
		if f.OrgID != "" && result.OrgID != f.OrgID {
			continue
		}
		out = append(out, &result)
	}

	return applyPagination(out, f.Offset, f.Limit), nil
}

func (r *FileAnalysisRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return os.Remove(filepath.Join(r.dir, id+".json"))
}

// --- FileStrengthRepository ---

type FileStrengthRepository struct {
	dir string
	mu  sync.RWMutex
}

func NewFileStrengthRepository(dir string) (*FileStrengthRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create strength results dir: %w", err)
	}
	return &FileStrengthRepository{dir: dir}, nil
}

func (r *FileStrengthRepository) Save(_ context.Context, result *domain.StrengthAssessmentResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return writeJSON(r.dir, result.ID, result)
}

func (r *FileStrengthRepository) Get(_ context.Context, id string) (*domain.StrengthAssessmentResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result domain.StrengthAssessmentResult
	if err := readJSON(r.dir, id, &result); err != nil {
		return nil, domain.ErrAssessmentNotFound
	}
	return &result, nil
}

func (r *FileStrengthRepository) List(_ context.Context, f ListFilter) ([]*domain.StrengthAssessmentResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries, err := listDir(r.dir)
	if err != nil {
		return nil, err
	}

	var out []*domain.StrengthAssessmentResult
	for _, id := range entries {
		var result domain.StrengthAssessmentResult
		if err := readJSON(r.dir, id, &result); err != nil {
			continue
		}
		if f.UserID != "" && result.UserID != f.UserID {
			continue
		}
		if f.OrgID != "" && result.OrgID != f.OrgID {
			continue
		}
		out = append(out, &result)
	}

	return applyPagination(out, f.Offset, f.Limit), nil
}

func (r *FileStrengthRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return os.Remove(filepath.Join(r.dir, id+".json"))
}

// --- FileHolisticRepository ---

type FileHolisticRepository struct {
	dir string
	mu  sync.RWMutex
}

func NewFileHolisticRepository(dir string) (*FileHolisticRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create holistic results dir: %w", err)
	}
	return &FileHolisticRepository{dir: dir}, nil
}

func (r *FileHolisticRepository) Save(_ context.Context, result *domain.HolisticAnalysisResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return writeJSON(r.dir, result.ID, result)
}

func (r *FileHolisticRepository) Get(_ context.Context, id string) (*domain.HolisticAnalysisResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result domain.HolisticAnalysisResult
	if err := readJSON(r.dir, id, &result); err != nil {
		return nil, domain.ErrHolisticAnalysisNotFound
	}
	return &result, nil
}

func (r *FileHolisticRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return os.Remove(filepath.Join(r.dir, id+".json"))
}

// --- FileHolisticStrengthRepository ---

type FileHolisticStrengthRepository struct {
	dir string
	mu  sync.RWMutex
}

func NewFileHolisticStrengthRepository(dir string) (*FileHolisticStrengthRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create holistic strength results dir: %w", err)
	}
	return &FileHolisticStrengthRepository{dir: dir}, nil
}

func (r *FileHolisticStrengthRepository) Save(_ context.Context, result *domain.HolisticStrengthResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return writeJSON(r.dir, result.ID, result)
}

func (r *FileHolisticStrengthRepository) Get(_ context.Context, id string) (*domain.HolisticStrengthResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result domain.HolisticStrengthResult
	if err := readJSON(r.dir, id, &result); err != nil {
		return nil, domain.ErrHolisticAssessmentNotFound
	}
	return &result, nil
}

func (r *FileHolisticStrengthRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return os.Remove(filepath.Join(r.dir, id+".json"))
}

// --- FileJobRepository ---

type FileJobRepository struct {
	dir string
	mu  sync.RWMutex
}

func NewFileJobRepository(dir string) (*FileJobRepository, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create jobs dir: %w", err)
	}
	return &FileJobRepository{dir: dir}, nil
}

func (r *FileJobRepository) Save(_ context.Context, job *domain.Job) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return writeJSON(r.dir, job.ID, job)
}

func (r *FileJobRepository) Get(_ context.Context, id string) (*domain.Job, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var job domain.Job
	if err := readJSON(r.dir, id, &job); err != nil {
		return nil, domain.ErrJobNotFound
	}
	return &job, nil
}

func (r *FileJobRepository) List(_ context.Context, f domain.JobFilter) ([]*domain.Job, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries, err := listDir(r.dir)
	if err != nil {
		return nil, err
	}

	var out []*domain.Job
	for _, id := range entries {
		var job domain.Job
		if err := readJSON(r.dir, id, &job); err != nil {
			continue
		}
		if f.UserID != "" && job.UserID != f.UserID {
			continue
		}
		if f.OrgID != "" && job.OrgID != f.OrgID {
			continue
		}
		if f.Type != "" && job.Type != f.Type {
			continue
		}
		out = append(out, &job)
	}

	// Sort by created time descending
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})

	if f.Offset < len(out) {
		out = out[f.Offset:]
	} else {
		out = nil
	}
	if f.Limit > 0 && len(out) > f.Limit {
		out = out[:f.Limit]
	}
	return out, nil
}

func (r *FileJobRepository) UpdateStatus(_ context.Context, id string, status domain.JobStatus, resultID, errMsg string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var job domain.Job
	if err := readJSON(r.dir, id, &job); err != nil {
		return domain.ErrJobNotFound
	}

	job.Status = status
	job.UpdatedAt = time.Now()
	if resultID != "" {
		job.ResultID = resultID
	}
	if errMsg != "" {
		job.Error = errMsg
	}
	return writeJSON(r.dir, id, &job)
}

// --- helpers ---

func writeJSON(dir, id string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return os.WriteFile(filepath.Join(dir, id+".json"), data, 0644)
}

func readJSON(dir, id string, v any) error {
	data, err := os.ReadFile(filepath.Join(dir, id+".json"))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func listDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			ids = append(ids, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	return ids, nil
}

func applyPagination[T any](items []T, offset, limit int) []T {
	if offset >= len(items) {
		return nil
	}
	items = items[offset:]
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items
}
