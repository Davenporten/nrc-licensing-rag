package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/ray-clinton/smc-backend/internal/adapter/storage"
	"github.com/ray-clinton/smc-backend/internal/api/dto"
	"github.com/ray-clinton/smc-backend/internal/auth"
	"github.com/ray-clinton/smc-backend/internal/domain"
	"github.com/ray-clinton/smc-backend/internal/service"
)

// Handler holds the HTTP handlers and their dependencies
type Handler struct {
	ingestion            *service.IngestionService
	retrieval            *service.RetrievalService
	analysis             *service.AnalysisService
	strength             *service.StrengthAssessmentService
	jobs                 *service.JobService
	analysisRepo         storage.AnalysisRepository
	strengthRepo         storage.StrengthRepository
	holisticRepo         storage.HolisticRepository
	holisticStrengthRepo storage.HolisticStrengthRepository
	orgRepo              auth.OrgRepository
}

// NewHandler creates a new Handler
func NewHandler(
	ingestion *service.IngestionService,
	retrieval *service.RetrievalService,
	analysis *service.AnalysisService,
	strength *service.StrengthAssessmentService,
	jobs *service.JobService,
	analysisRepo storage.AnalysisRepository,
	strengthRepo storage.StrengthRepository,
	holisticRepo storage.HolisticRepository,
	holisticStrengthRepo storage.HolisticStrengthRepository,
	orgRepo auth.OrgRepository,
) *Handler {
	return &Handler{
		ingestion:            ingestion,
		retrieval:            retrieval,
		analysis:             analysis,
		strength:             strength,
		jobs:                 jobs,
		analysisRepo:         analysisRepo,
		strengthRepo:         strengthRepo,
		holisticRepo:         holisticRepo,
		holisticStrengthRepo: holisticStrengthRepo,
		orgRepo:              orgRepo,
	}
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ----- Auth stubs -----

// Login handles POST /auth/login (stub)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, dto.StubResponse{
		Message: "auth not yet implemented",
		Stub:    true,
	})
}

// RefreshToken handles POST /auth/refresh (stub)
func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, dto.StubResponse{
		Message: "auth not yet implemented",
		Stub:    true,
	})
}

// ----- Ingestion -----

// IngestRegulation handles POST /api/v1/regulations
// Accepts application/json or multipart/form-data (with optional file upload)
func (h *Handler) IngestRegulation(w http.ResponseWriter, r *http.Request) {
	req, reader, err := parseIngestRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var result *domain.IngestResult
	if reader != nil {
		result, err = h.ingestion.IngestPDF(r.Context(), "regulations", reader, req)
	} else {
		result, err = h.ingestion.IngestRegulation(r.Context(), req)
	}
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

// IngestPrecedent handles POST /api/v1/precedents
func (h *Handler) IngestPrecedent(w http.ResponseWriter, r *http.Request) {
	req, reader, err := parseIngestRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var result *domain.IngestResult
	if reader != nil {
		result, err = h.ingestion.IngestPDF(r.Context(), "precedents", reader, req)
	} else {
		result, err = h.ingestion.IngestPrecedent(r.Context(), req)
	}
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

// ----- Gap analysis -----

// Analyze handles POST /api/v1/analyze → returns 202 with job_id
func (h *Handler) Analyze(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	var req dto.AnalyzeRequest
	if isMultipart(contentType) {
		text, formReq, err := h.parseAnalyzeMultipart(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		req = formReq
		req.Content = text
	} else {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	if req.Content == "" {
		writeError(w, http.StatusBadRequest, domain.ErrMissingContent.Error())
		return
	}
	if req.Depth == "" {
		req.Depth = "standard"
	}

	claims := auth.GetClaims(r.Context())

	var job *domain.Job
	var err error

	// Always route through holistic pipeline — specified sections become SRPHints
	// so each section gets its own result tab instead of a single merged result.
	hints := append(req.SRPHints, req.SRPSections...)
	holisticReq := domain.HolisticAnalysisRequest{
		Content:  req.Content,
		SRPHints: hints,
		Depth:    req.Depth,
		Title:    req.Title,
	}
	if claims != nil {
		holisticReq.UserID = claims.UserID
		holisticReq.OrgID = claims.OrgID
	}
	job, err = h.jobs.EnqueueHolisticAnalysis(r.Context(), holisticReq)

	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusAccepted, dto.AnalyzeResponse{
		JobID:     job.ID,
		Status:    string(job.Status),
		CreatedAt: job.CreatedAt,
	})
}

// GetAnalysis handles GET /api/v1/analysis/{id} (direct result lookup)
func (h *Handler) GetAnalysis(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing analysis ID")
		return
	}

	result, err := h.analysisRepo.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// DeepDive handles POST /api/v1/deep-dive
// Fetches the original submission content from the holistic job, then enqueues
// a single-section Sonnet analysis job.
func (h *Handler) DeepDive(w http.ResponseWriter, r *http.Request) {
	var body struct {
		HolisticJobID string `json:"holistic_job_id"`
		SRPSection    string `json:"srp_section"`
		Depth         string `json:"depth"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.HolisticJobID == "" {
		writeError(w, http.StatusBadRequest, "holistic_job_id is required")
		return
	}
	if body.SRPSection == "" {
		writeError(w, http.StatusBadRequest, "srp_section is required")
		return
	}
	if body.Depth == "" {
		body.Depth = "detailed"
	}

	// Fetch holistic job to extract original submission content
	holisticJob, err := h.jobs.GetJob(r.Context(), body.HolisticJobID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	if holisticJob.Type != domain.JobTypeHolisticAnalysis {
		writeError(w, http.StatusBadRequest, "job is not a holistic analysis")
		return
	}

	var holisticReq domain.HolisticAnalysisRequest
	if err := json.Unmarshal(holisticJob.Input, &holisticReq); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read holistic job input")
		return
	}

	claims := auth.GetClaims(r.Context())
	req := domain.DeepDiveRequest{
		HolisticJobID: body.HolisticJobID,
		SRPSection:    body.SRPSection,
		Content:       holisticReq.Content,
		Depth:         body.Depth,
	}
	if claims != nil {
		req.UserID = claims.UserID
		req.OrgID = claims.OrgID
	}

	job, err := h.jobs.EnqueueDeepDive(r.Context(), req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusAccepted, dto.AnalyzeResponse{
		JobID:     job.ID,
		Status:    string(job.Status),
		CreatedAt: job.CreatedAt,
	})
}

// GetHolisticAnalysis handles GET /api/v1/holistic-analysis/{id}
func (h *Handler) GetHolisticAnalysis(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing holistic analysis ID")
		return
	}

	result, err := h.holisticRepo.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ----- Requirements search -----

// ListRequirements handles GET /api/v1/requirements
func (h *Handler) ListRequirements(w http.ResponseWriter, r *http.Request) {
	collections, err := h.retrieval.ListCollections(r.Context())
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"collections": collections})
}

// SearchRequirements handles POST /api/v1/requirements/search
func (h *Handler) SearchRequirements(w http.ResponseWriter, r *http.Request) {
	var req dto.SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	if req.TopK <= 0 {
		req.TopK = 10
	}

	results, err := h.retrieval.RetrieveRegulations(r.Context(), req.Query, req.TopK)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results, "count": len(results)})
}

// ----- FSAR strength assessment -----

// AssessFSAR handles POST /api/v1/fsar/assess → returns 202 with job_id
func (h *Handler) AssessFSAR(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	var req dto.AssessRequest
	if isMultipart(contentType) {
		text, formReq, err := h.parseAssessMultipart(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		req = formReq
		req.Content = text
	} else {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	if req.Content == "" {
		writeError(w, http.StatusBadRequest, domain.ErrMissingContent.Error())
		return
	}
	if req.Depth == "" {
		req.Depth = "standard"
	}

	claims := auth.GetClaims(r.Context())

	var job *domain.Job
	var err error

	if req.SRPSection == "" {
		// No section — route through holistic pipeline
		holisticReq := domain.HolisticStrengthRequest{
			Content: req.Content,
			Depth:   req.Depth,
			Title:   req.Title,
		}
		if claims != nil {
			holisticReq.UserID = claims.UserID
			holisticReq.OrgID = claims.OrgID
		}
		job, err = h.jobs.EnqueueHolisticAssessment(r.Context(), holisticReq)
	} else {
		domainReq := domain.StrengthAssessmentRequest{
			SRPSection: req.SRPSection,
			Content:    req.Content,
			Depth:      req.Depth,
			Title:      req.Title,
		}
		if claims != nil {
			domainReq.UserID = claims.UserID
			domainReq.OrgID = claims.OrgID
		}
		job, err = h.jobs.EnqueueAssessment(r.Context(), domainReq)
	}

	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusAccepted, dto.AssessResponse{
		JobID:     job.ID,
		Status:    string(job.Status),
		CreatedAt: job.CreatedAt,
	})
}

// GetHolisticStrengthAssessment handles GET /api/v1/fsar/holistic-assess/{id}
func (h *Handler) GetHolisticStrengthAssessment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing holistic assessment ID")
		return
	}
	result, err := h.holisticStrengthRepo.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// GetStrengthAssessment handles GET /api/v1/fsar/assess/{id}
func (h *Handler) GetStrengthAssessment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing assessment ID")
		return
	}

	result, err := h.strengthRepo.Get(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ----- Jobs -----

// GetJob handles GET /api/v1/jobs/{id}
// When the job is DONE it inline-embeds the result to avoid extra round-trips.
func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing job ID")
		return
	}

	job, err := h.jobs.GetJob(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	resp := dto.JobFromDomain(job)

	// Inline result if done
	if job.Status == domain.JobStatusDone && job.ResultID != "" {
		switch job.Type {
		case domain.JobTypeAnalysis:
			if result, err := h.analysisRepo.Get(r.Context(), job.ResultID); err == nil {
				resp.Result = result
			}
		case domain.JobTypeAssessment:
			if result, err := h.strengthRepo.Get(r.Context(), job.ResultID); err == nil {
				resp.Result = result
			}
		case domain.JobTypeDeepDive:
			if result, err := h.analysisRepo.Get(r.Context(), job.ResultID); err == nil {
				resp.Result = result
			}
		case domain.JobTypeHolisticAnalysis:
			if result, err := h.holisticRepo.Get(r.Context(), job.ResultID); err == nil {
				resp.Result = result
			}
		case domain.JobTypeHolisticAssessment:
			if result, err := h.holisticStrengthRepo.Get(r.Context(), job.ResultID); err == nil {
				resp.Result = result
			}
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// ListJobs handles GET /api/v1/jobs
func (h *Handler) ListJobs(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}

	filter := domain.JobFilter{Limit: limit, Offset: offset}
	if claims != nil {
		filter.UserID = claims.UserID
		filter.OrgID = claims.OrgID
	}
	if t := r.URL.Query().Get("type"); t != "" {
		filter.Type = domain.JobType(t)
	}

	jobs, err := h.jobs.ListJobs(r.Context(), filter)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	responses := make([]*dto.JobResponse, len(jobs))
	for i, j := range jobs {
		responses[i] = dto.JobFromDomain(j)
	}

	writeJSON(w, http.StatusOK, dto.JobListResponse{
		Jobs:   responses,
		Total:  len(responses),
		Limit:  limit,
		Offset: offset,
	})
}

// ----- helpers -----

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrMissingSections), errors.Is(err, domain.ErrMissingContent),
		errors.Is(err, domain.ErrInvalidDepth), errors.Is(err, domain.ErrInvalidSource):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrAnalysisNotFound), errors.Is(err, domain.ErrHolisticAnalysisNotFound),
		errors.Is(err, domain.ErrAssessmentNotFound),
		errors.Is(err, domain.ErrJobNotFound), errors.Is(err, domain.ErrSectionNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrLLMUnavailable):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, domain.ErrLLMRateLimited):
		writeError(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, domain.ErrPDFExtractionFailed):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func isMultipart(ct string) bool {
	return len(ct) >= 19 && ct[:19] == "multipart/form-data"
}

// parseIngestRequest parses either JSON or multipart/form-data for ingestion
func parseIngestRequest(r *http.Request) (domain.IngestRequest, io.Reader, error) {
	ct := r.Header.Get("Content-Type")

	if isMultipart(ct) {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			return domain.IngestRequest{}, nil, fmt.Errorf("parse multipart: %w", err)
		}

		req := domain.IngestRequest{
			Source:    r.FormValue("source"),
			SectionID: r.FormValue("section_id"),
			Title:     r.FormValue("title"),
			Content:   r.FormValue("content"),
		}

		file, _, err := r.FormFile("file")
		if err == nil {
			// PDF upload path
			defer file.Close()
			buf := new(bytes.Buffer)
			if _, err := io.Copy(buf, file); err != nil {
				return domain.IngestRequest{}, nil, fmt.Errorf("read file: %w", err)
			}
			return req, bytes.NewReader(buf.Bytes()), nil
		}

		if req.Content == "" {
			return domain.IngestRequest{}, nil, fmt.Errorf("content or file required")
		}
		return req, nil, nil
	}

	// JSON path
	var req domain.IngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return domain.IngestRequest{}, nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return req, nil, nil
}

func (h *Handler) parseAnalyzeMultipart(r *http.Request) (string, dto.AnalyzeRequest, error) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return "", dto.AnalyzeRequest{}, fmt.Errorf("parse multipart: %w", err)
	}

	req := dto.AnalyzeRequest{
		Content: r.FormValue("content"),
		Depth:   r.FormValue("depth"),
		Title:   r.FormValue("title"),
	}
	if sections := r.Form["srp_sections"]; len(sections) > 0 {
		req.SRPSections = sections
	}

	text := req.Content
	file, hdr, err := r.FormFile("file")
	if err == nil {
		defer file.Close()
		text, err = extractFileText(r.Context(), h.ingestion, file, hdr.Header.Get("Content-Type"))
		if err != nil {
			return "", req, err
		}
	}

	return text, req, nil
}

func (h *Handler) parseAssessMultipart(r *http.Request) (string, dto.AssessRequest, error) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return "", dto.AssessRequest{}, fmt.Errorf("parse multipart: %w", err)
	}

	req := dto.AssessRequest{
		SRPSection: r.FormValue("srp_section"),
		Content:    r.FormValue("content"),
		Depth:      r.FormValue("depth"),
		Title:      r.FormValue("title"),
	}

	text := req.Content
	file, hdr, err := r.FormFile("file")
	if err == nil {
		defer file.Close()
		text, err = extractFileText(r.Context(), h.ingestion, file, hdr.Header.Get("Content-Type"))
		if err != nil {
			return "", req, err
		}
	}

	return text, req, nil
}

// extractFileText reads a file upload and returns plain text.
// PDF files are extracted via pdfcpu; all other files are read as-is.
func extractFileText(ctx context.Context, svc *service.IngestionService, f io.Reader, contentType string) (string, error) {
	// Detect PDF by sniffing the first 4 bytes (%PDF magic) since browsers
	// sometimes send content-type as application/octet-stream for PDFs.
	buf := &bytes.Buffer{}
	if _, err := io.Copy(buf, f); err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	data := buf.Bytes()

	isPDF := contentType == "application/pdf" ||
		(len(data) >= 4 && string(data[:4]) == "%PDF")

	if isPDF {
		return svc.ExtractText(ctx, bytes.NewReader(data))
	}
	return string(data), nil
}

