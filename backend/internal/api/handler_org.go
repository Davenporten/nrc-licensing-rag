package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ray-clinton/smc-backend/internal/auth"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// CreateOrg handles POST /api/v1/org
// Called when an authenticated user has no org yet and needs to create one.
func (h *Handler) CreateOrg(w http.ResponseWriter, r *http.Request) {
	if h.orgRepo == nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "dev mode"})
		return
	}

	claims := auth.GetClaims(r.Context())
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	nameLower := strings.ToLower(name)

	exists, err := h.orgRepo.NameExists(r.Context(), nameLower)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check org name")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "an organization with that name already exists")
		return
	}

	org := &domain.Organization{
		ID:               uuid.New().String(),
		Name:             name,
		NameLower:        nameLower,
		Plan:             "trial",
		SeatsLimit:       5,
		AnalysesPerMonth: 100,
		CreatedAt:        time.Now(),
	}
	if err := h.orgRepo.Save(r.Context(), org); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create org")
		return
	}

	member := &domain.OrgMember{
		OrgID:     org.ID,
		UserID:    claims.UserID,
		Email:     strings.ToLower(claims.Email),
		Role:      "admin",
		CreatedAt: time.Now(),
	}
	if err := h.orgRepo.AddMember(r.Context(), member); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to add member")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":   org.ID,
		"name": org.Name,
		"role": "admin",
	})
}

// GetOrg handles GET /api/v1/org
// Returns the current user's org and its members.
func (h *Handler) GetOrg(w http.ResponseWriter, r *http.Request) {
	if h.orgRepo == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"id":      "dev-org-001",
			"name":    "Dev Org",
			"plan":    "trial",
			"members": []any{},
		})
		return
	}

	claims := auth.GetClaims(r.Context())
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Authenticated but not yet in an org — tell frontend to show create-org page
	if auth.NeedsOrg(r.Context()) || claims.OrgID == "" {
		writeJSON(w, http.StatusOK, map[string]any{"needs_org": true})
		return
	}

	org, err := h.orgRepo.GetByID(r.Context(), claims.OrgID)
	if err != nil || org == nil {
		writeError(w, http.StatusNotFound, "org not found")
		return
	}

	members, err := h.orgRepo.ListMembers(r.Context(), claims.OrgID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list members")
		return
	}

	type memberResp struct {
		UserID string `json:"user_id"`
		Email  string `json:"email"`
		Role   string `json:"role"`
	}
	var memberList []memberResp
	for _, m := range members {
		memberList = append(memberList, memberResp{UserID: m.UserID, Email: m.Email, Role: m.Role})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":      org.ID,
		"name":    org.Name,
		"plan":    org.Plan,
		"members": memberList,
	})
}

// InviteMember handles POST /api/v1/org/invite
// Admin-only: invites an email address to join the org.
func (h *Handler) InviteMember(w http.ResponseWriter, r *http.Request) {
	if h.orgRepo == nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "dev mode"})
		return
	}

	claims := auth.GetClaims(r.Context())
	if claims == nil || claims.OrgID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	member, err := h.orgRepo.GetMemberByUserID(r.Context(), claims.UserID)
	if err != nil || member == nil || member.Role != "admin" {
		writeError(w, http.StatusForbidden, "only admins can invite members")
		return
	}

	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}

	invite := &domain.OrgInvite{
		ID:        uuid.New().String(),
		OrgID:     claims.OrgID,
		Email:     email,
		CreatedBy: claims.UserID,
		CreatedAt: time.Now(),
	}
	if err := h.orgRepo.CreateInvite(r.Context(), invite); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create invite")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"email": email, "status": "invited"})
}
