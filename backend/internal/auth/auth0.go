package auth

import (
	"context"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Auth0Provider validates JWTs issued by Auth0 using JWKS key rotation.
// It implements AuthProvider and is activated when AUTH_DEV_MODE=false.
type Auth0Provider struct {
	audience string
	issuer   string // "https://<tenant>.us.auth0.com/"
	jwks     keyfunc.Keyfunc
}

// NewAuth0Provider fetches the JWKS from Auth0 and starts background key refresh.
// Call this once at startup; the returned provider is safe for concurrent use.
func NewAuth0Provider(ctx context.Context, domain, audience string) (*Auth0Provider, error) {
	jwksURL := "https://" + domain + "/.well-known/jwks.json"
	k, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("fetch Auth0 JWKS from %s: %w", jwksURL, err)
	}
	return &Auth0Provider{
		audience: audience,
		issuer:   "https://" + domain + "/",
		jwks:     k,
	}, nil
}

// auth0JWTClaims maps the fields we care about from an Auth0 access token.
// org_id is set by Auth0 Organizations; email and roles come from custom Actions.
type auth0JWTClaims struct {
	OrgID string   `json:"org_id"`
	Email string   `json:"email"`
	Roles []string `json:"https://smc.rayclinton.com/roles"`
	jwt.RegisteredClaims
}

func (p *Auth0Provider) ValidateToken(_ context.Context, tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&auth0JWTClaims{},
		p.jwks.Keyfunc,
		jwt.WithAudience(p.audience),
		jwt.WithIssuer(p.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithValidMethods([]string{"RS256"}),
	)
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	c, ok := token.Claims.(*auth0JWTClaims)
	if !ok {
		return nil, fmt.Errorf("unexpected claims type")
	}

	return &Claims{
		UserID: c.Subject,
		OrgID:  c.OrgID,
		Email:  c.Email,
		Roles:  c.Roles,
	}, nil
}

// RefreshToken is a no-op for Auth0 — the React SDK handles token refresh silently.
func (p *Auth0Provider) RefreshToken(_ context.Context, _ string) (*TokenPair, error) {
	return nil, fmt.Errorf("token refresh is handled by the Auth0 client SDK")
}
