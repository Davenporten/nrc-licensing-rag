package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ray-clinton/smc-backend/internal/api/middleware"
	"github.com/ray-clinton/smc-backend/internal/auth"
	"github.com/ray-clinton/smc-backend/internal/config"
)

// NewRouter creates and configures the HTTP router.
// authProvider is the token validator — pass auth.DevAuthProvider{} for local dev,
// or *auth.Auth0Provider for production.
// orgRepo is used to look up / provision orgs on first login; pass nil to skip org middleware.
func NewRouter(h *Handler, cfg *config.Config, logger *slog.Logger, authProvider auth.AuthProvider, orgRepo auth.OrgRepository) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(logger))
	r.Use(middleware.Recoverer(logger))
	r.Use(middleware.CORS)
	r.Use(middleware.RateLimiter(
		middleware.RateLimitConfig{
			Enabled:           cfg.RateLimit.Enabled,
			RequestsPerMinute: cfg.RateLimit.RequestsPerMinute,
		}, logger,
	))

	// Health check (no auth)
	r.Get("/health", h.HealthCheck)

	// Auth stubs
	r.Post("/auth/login", h.Login)
	r.Post("/auth/refresh", h.RefreshToken)

	jwtMiddleware := auth.JWTMiddleware(authProvider, cfg.Auth.DevMode)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(jwtMiddleware)
		if orgRepo != nil {
			r.Use(auth.OrgMiddleware(orgRepo))
		}

		// Ingestion
		r.Post("/regulations", h.IngestRegulation)
		r.Post("/precedents", h.IngestPrecedent)

		// Gap analysis
		r.Post("/analyze", h.Analyze)
		r.Get("/analysis/{id}", h.GetAnalysis)
		r.Get("/holistic-analysis/{id}", h.GetHolisticAnalysis)
		r.Post("/deep-dive", h.DeepDive)

		// Requirements search
		r.Get("/requirements", h.ListRequirements)
		r.Post("/requirements/search", h.SearchRequirements)

		// FSAR strength assessment
		r.Post("/fsar/assess", h.AssessFSAR)
		r.Get("/fsar/assess/{id}", h.GetStrengthAssessment)
		r.Get("/fsar/holistic-assess/{id}", h.GetHolisticStrengthAssessment)

		// Org
		r.Post("/org", h.CreateOrg)
		r.Get("/org", h.GetOrg)
		r.Post("/org/invite", h.InviteMember)

		// Jobs
		r.Get("/jobs", h.ListJobs)
		r.Get("/jobs/{id}", h.GetJob)
	})

	return r
}
