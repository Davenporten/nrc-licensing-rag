package dto

import (
	"time"

	"github.com/ray-clinton/smc-backend/internal/domain"
)

// JobResponse is the response shape for GET /api/v1/jobs/{id}
type JobResponse struct {
	ID        string          `json:"id"`
	Type      domain.JobType  `json:"type"`
	Status    domain.JobStatus `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	ResultID  string          `json:"result_id,omitempty"`
	Error     string          `json:"error,omitempty"`
	// Result is populated inline when status=DONE (avoids a separate round-trip)
	Result any `json:"result,omitempty"`
}

// JobListResponse is the paginated list response
type JobListResponse struct {
	Jobs   []*JobResponse `json:"jobs"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// FromDomain converts a domain.Job to JobResponse
func JobFromDomain(j *domain.Job) *JobResponse {
	return &JobResponse{
		ID:        j.ID,
		Type:      j.Type,
		Status:    j.Status,
		CreatedAt: j.CreatedAt,
		UpdatedAt: j.UpdatedAt,
		ResultID:  j.ResultID,
		Error:     j.Error,
	}
}
