package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"server_v1/db"
	"server_v1/internal/apikey"
)

// contextKey is an unexported integer type used as a request-context key.
// Using a private type prevents collisions with keys from other packages.
type contextKey int

const (
	apiKeyContextKey contextKey = iota
	orgRPMContextKey
)

// ValidatorService is the subset of apikey.Service used by RequireAPIKey.
// Declaring a local interface keeps the middleware testable without importing
// the concrete type everywhere. Validate also returns the org's rate-limit
// ceiling (nil = no override, use global default).
type ValidatorService interface {
	Validate(ctx context.Context, token string) (db.ApiKey, *int, error)
}

// RequireAPIKey returns a chi-compatible middleware that authenticates requests
// via "Authorization: Bearer <token>". On success it stores the resolved
// db.ApiKey and any per-org rpm override in the request context (retrieve them
// with APIKeyFromContext and OrgRPMFromContext). Returns 401 for
// missing/invalid tokens, 500 for unexpected DB errors.
func RequireAPIKey(svc ValidatorService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				http.Error(w, `{"error":{"code":"unauthorized","message":"missing or malformed Authorization header"}}`, http.StatusUnauthorized)
				return
			}

			key, rpmOverride, err := svc.Validate(r.Context(), token)
			if err != nil {
				if errors.Is(err, apikey.ErrInvalidKey) {
					http.Error(w, `{"error":{"code":"unauthorized","message":"invalid or revoked API key"}}`, http.StatusUnauthorized)
					return
				}
				http.Error(w, `{"error":{"code":"internal","message":"authentication error"}}`, http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), apiKeyContextKey, key)
			if rpmOverride != nil {
				ctx = context.WithValue(ctx, orgRPMContextKey, *rpmOverride)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// APIKeyFromContext retrieves the db.ApiKey stored by RequireAPIKey.
// Returns false if the middleware was not applied or the key is absent.
func APIKeyFromContext(ctx context.Context) (db.ApiKey, bool) {
	key, ok := ctx.Value(apiKeyContextKey).(db.ApiKey)
	return key, ok
}

// OrgRPMFromContext returns the per-org rpm ceiling stored by RequireAPIKey,
// or defaultRPM if no override was set. RateLimit uses this to pick the
// correct limit without a second DB query.
func OrgRPMFromContext(ctx context.Context, defaultRPM int) int {
	if v, ok := ctx.Value(orgRPMContextKey).(int); ok {
		return v
	}
	return defaultRPM
}

// APIKeyContextKeyForTest returns the context key used by RequireAPIKey.
// Use this only in tests that need to inject a db.ApiKey without a full middleware stack.
func APIKeyContextKeyForTest() any {
	return apiKeyContextKey
}

// bearerToken extracts the token from "Authorization: Bearer <token>".
// Returns "" if the header is absent or malformed.
func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
