package auth

import "context"

// contextKey is a private type to avoid key collisions across packages
type contextKey string

const claimsKey contextKey = "auth_claims"

// Claims carries the authenticated user's identity and permissions
type Claims struct {
	UserID string
	OrgID  string
	Email  string
	Roles  []string
}

// TokenPair holds an access/refresh token pair
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // seconds
}

// ContextWithClaims stores Claims in the context
func ContextWithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, c)
}

// GetClaims retrieves Claims from the context; returns nil if absent
func GetClaims(ctx context.Context) *Claims {
	c, _ := ctx.Value(claimsKey).(*Claims)
	return c
}

// GetUserID is a convenience helper (returns "" when unauthenticated)
func GetUserID(ctx context.Context) string {
	if c := GetClaims(ctx); c != nil {
		return c.UserID
	}
	return ""
}

// GetOrgID is a convenience helper (returns "" when unauthenticated)
func GetOrgID(ctx context.Context) string {
	if c := GetClaims(ctx); c != nil {
		return c.OrgID
	}
	return ""
}

// devClaims are injected in dev mode when no real token is present
var devClaims = &Claims{
	UserID: "dev-user-001",
	OrgID:  "dev-org-001",
	Email:  "dev@example.com",
	Roles:  []string{"analyst"},
}
