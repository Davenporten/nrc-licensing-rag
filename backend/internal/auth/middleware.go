package auth

import (
	"net/http"
	"strings"
)

// JWTMiddleware reads "Authorization: Bearer <token>" and populates Claims in the context.
//
// Dev mode (devMode=true):
//   - No token → inject devClaims and continue
//   - Any token → validate via provider; if validation fails, still inject devClaims
//
// Prod mode (devMode=false):
//   - No token → 401
//   - Invalid token → 401
//   - Valid token → inject real Claims
func JWTMiddleware(provider AuthProvider, devMode bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r)

			if token == "" {
				if devMode {
					// Inject mock claims and continue — no auth required in dev
					next.ServeHTTP(w, r.WithContext(ContextWithClaims(r.Context(), devClaims)))
					return
				}
				writeUnauthorized(w, "missing Authorization header")
				return
			}

			// TODO: replace DevAuthProvider with a real OIDC/JWT validator:
			//   1. Fetch JWKS from cfg.Auth.JWKSEndpoint
			//   2. Parse and verify the JWT signature
			//   3. Validate standard claims (iss, aud, exp)
			//   4. Map claims to *Claims struct
			claims, err := provider.ValidateToken(r.Context(), token)
			if err != nil {
				if devMode {
					next.ServeHTTP(w, r.WithContext(ContextWithClaims(r.Context(), devClaims)))
					return
				}
				writeUnauthorized(w, "invalid or expired token")
				return
			}

			next.ServeHTTP(w, r.WithContext(ContextWithClaims(r.Context(), claims)))
		})
	}
}

func extractBearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return ""
}

func writeUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}`))
}
