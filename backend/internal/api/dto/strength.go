package dto

import "time"

// AssessRequest is the HTTP request body for POST /api/v1/fsar/assess
type AssessRequest struct {
	SRPSection string `json:"srp_section"`
	Content    string `json:"content"`
	Depth      string `json:"depth"`
	Title      string `json:"title,omitempty"`
}

// AssessResponse is the 202 response for POST /api/v1/fsar/assess
type AssessResponse struct {
	JobID     string    `json:"job_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
