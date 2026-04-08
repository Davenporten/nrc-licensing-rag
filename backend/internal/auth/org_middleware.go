package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/ray-clinton/smc-backend/internal/domain"
)

// OrgRepository is the subset of storage needed by OrgMiddleware.
type OrgRepository interface {
	GetMemberByUserID(ctx context.Context, userID string) (*domain.OrgMember, error)
	GetInviteByEmail(ctx context.Context, email string) (*domain.OrgInvite, error)
	DeleteInvite(ctx context.Context, id string) error
	Save(ctx context.Context, org *domain.Organization) error
	AddMember(ctx context.Context, member *domain.OrgMember) error
	NameExists(ctx context.Context, nameLower string) (bool, error)
	GetByID(ctx context.Context, id string) (*domain.Organization, error)
	ListMembers(ctx context.Context, orgID string) ([]*domain.OrgMember, error)
	CreateInvite(ctx context.Context, invite *domain.OrgInvite) error
}

// needsOrgKey is set in context when the user is authenticated but has no org yet.
type needsOrgKey struct{}

// NeedsOrg returns true if the request context indicates the user needs to create an org.
func NeedsOrg(ctx context.Context) bool {
	v, _ := ctx.Value(needsOrgKey{}).(bool)
	return v
}

// OrgMiddleware runs after JWTMiddleware.
//
// Happy path: looks up user's org and sets claims.OrgID.
//
// First login with invite: user has a pending invite → join that org.
//
// First login without invite: set needsOrg flag so the frontend can show
// the create-org page. Only the org-creation endpoint will work; all others
// return 403.
//
// Dev mode: claims.OrgID already set by devClaims — skip entirely.
func OrgMiddleware(repo OrgRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaims(r.Context())
			if claims == nil {
				next.ServeHTTP(w, r)
				return
			}

			// Dev mode — org already set
			if claims.OrgID != "" {
				next.ServeHTTP(w, r)
				return
			}

			// Check if user is already a member of an org
			member, err := repo.GetMemberByUserID(r.Context(), claims.UserID)
			if err != nil {
				writeUnauthorized(w, "org lookup failed")
				return
			}

			if member != nil {
				claims.OrgID = member.OrgID
				next.ServeHTTP(w, r.WithContext(ContextWithClaims(r.Context(), claims)))
				return
			}

			// No org — check for a pending invite using their email
			email := strings.ToLower(claims.Email)
			invite, err := repo.GetInviteByEmail(r.Context(), email)
			if err != nil {
				writeUnauthorized(w, "invite lookup failed")
				return
			}

			if invite != nil {
				if err := acceptInvite(r.Context(), repo, claims, invite); err != nil {
					writeUnauthorized(w, "failed to accept invite")
					return
				}
				claims.OrgID = invite.OrgID
				next.ServeHTTP(w, r.WithContext(ContextWithClaims(r.Context(), claims)))
				return
			}

			// No org, no invite — signal frontend to show create-org page
			ctx := context.WithValue(r.Context(), needsOrgKey{}, true)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func acceptInvite(ctx context.Context, repo OrgRepository, claims *Claims, invite *domain.OrgInvite) error {
	member := &domain.OrgMember{
		OrgID:     invite.OrgID,
		UserID:    claims.UserID,
		Email:     strings.ToLower(claims.Email),
		Role:      "member",
		CreatedAt: time.Now(),
	}
	if err := repo.AddMember(ctx, member); err != nil {
		return err
	}
	return repo.DeleteInvite(ctx, invite.ID)
}
