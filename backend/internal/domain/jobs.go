package domain

import (
	"encoding/json"
	"time"
)

// JobStatus represents the lifecycle state of an async job
type JobStatus string

const (
	JobStatusPending    JobStatus = "PENDING"
	JobStatusProcessing JobStatus = "PROCESSING"
	JobStatusDone       JobStatus = "DONE"
	JobStatusFailed     JobStatus = "FAILED"
)

// JobType identifies what kind of work the job performs
type JobType string

const (
	JobTypeAnalysis           JobType = "analysis"
	JobTypeAssessment         JobType = "assessment"
	JobTypeHolisticAnalysis   JobType = "holistic_analysis"
	JobTypeHolisticAssessment JobType = "holistic_assessment"
	JobTypeDeepDive           JobType = "deep_dive"
)

// Job represents an async unit of work submitted by a user
type Job struct {
	ID        string          `json:"id"`
	Type      JobType         `json:"type"`
	Status    JobStatus       `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Input     json.RawMessage `json:"input"`      // serialised request payload
	ResultID  string          `json:"result_id,omitempty"` // set when DONE
	Error     string          `json:"error,omitempty"`     // set when FAILED
	UserID    string          `json:"user_id,omitempty"`
	OrgID     string          `json:"org_id,omitempty"`
}

// JobSummary is a lightweight view used in list responses
type JobSummary struct {
	ID        string    `json:"id"`
	Type      JobType   `json:"type"`
	Status    JobStatus `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ResultID  string    `json:"result_id,omitempty"`
	Error     string    `json:"error,omitempty"`
}

// JobFilter configures listing behaviour
type JobFilter struct {
	UserID string
	OrgID  string
	Type   JobType
	Limit  int
	Offset int
}
