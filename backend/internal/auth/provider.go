package auth

import "context"

// AuthProvider validates tokens and issues new ones
// Swap DevAuthProvider for a real OIDC/JWT implementation in production.
type AuthProvider interface {
	ValidateToken(ctx context.Context, token string) (*Claims, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
}

// DevAuthProvider always succeeds — used when AUTH_MODE=dev
type DevAuthProvider struct{}

func (DevAuthProvider) ValidateToken(_ context.Context, _ string) (*Claims, error) {
	return devClaims, nil
}

func (DevAuthProvider) RefreshToken(_ context.Context, _ string) (*TokenPair, error) {
	return &TokenPair{
		AccessToken:  "dev-access-token",
		RefreshToken: "dev-refresh-token",
		ExpiresIn:    3600,
	}, nil
}
