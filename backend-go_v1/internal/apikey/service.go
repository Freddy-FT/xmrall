package apikey

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"server_v1/db"
)

// ErrInvalidKey is returned by Validate when the token is unknown or has been
// revoked. Middleware imports this sentinel to distinguish auth failures from
// unexpected DB errors.
var ErrInvalidKey = errors.New("apikey: invalid or revoked key")

// Service handles API key business logic. It is the only caller of the
// api_keys DB queries; handlers and middleware must go through Service.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// Create mints a new API key for orgID. It returns the full plaintext token
// (xmr_live_<hex>) exactly once — the token is not stored and cannot be
// recovered after this call returns.
func (s *Service) Create(ctx context.Context, orgID string) (token string, key db.ApiKey, err error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", db.ApiKey{}, fmt.Errorf("apikey.Service.Create: generate random: %w", err)
	}
	hexRandom := hex.EncodeToString(raw)
	token = "xmr_live_" + hexRandom
	displayPrefix := token[:17] // "xmr_live_" (9) + first 8 hex chars

	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])

	id := "apikey_" + uuid.New().String()

	key, err = s.q.CreateAPIKey(ctx, db.CreateAPIKeyParams{
		ID:            id,
		OrgID:         orgID,
		TokenHash:     tokenHash,
		DisplayPrefix: displayPrefix,
	})
	if err != nil {
		return "", db.ApiKey{}, fmt.Errorf("apikey.Service.Create: %w", err)
	}
	return token, key, nil
}

// Validate returns the stored ApiKey for the given token along with the org's
// rate-limit ceiling, or ErrInvalidKey if the token is unknown or has been
// revoked. rpmOverride is nil when the org has no plan-level override — callers
// should fall back to the global RATE_LIMIT_RPM default in that case.
// Unexpected DB errors are wrapped and returned as ErrInvalidKey to avoid
// leaking internals to callers.
func (s *Service) Validate(ctx context.Context, token string) (db.ApiKey, *int, error) {
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])

	row, err := s.q.GetAPIKeyWithOrgRPM(ctx, hash)
	if err != nil {
		return db.ApiKey{}, nil, ErrInvalidKey
	}
	if row.ApiKey.RevokedAt.Valid {
		return db.ApiKey{}, nil, ErrInvalidKey
	}

	var rpmOverride *int
	if row.RateLimitRpm.Valid {
		v := int(row.RateLimitRpm.Int32)
		rpmOverride = &v
	}
	return row.ApiKey, rpmOverride, nil
}

// Revoke marks the key with the given ID as revoked and returns the updated row.
func (s *Service) Revoke(ctx context.Context, keyID string) (db.ApiKey, error) {
	key, err := s.q.RevokeAPIKey(ctx, keyID)
	if err != nil {
		return db.ApiKey{}, fmt.Errorf("apikey.Service.Revoke: %w", err)
	}
	return key, nil
}

// List returns all API keys for the given organisation (including revoked ones).
func (s *Service) List(ctx context.Context, orgID string) ([]db.ApiKey, error) {
	keys, err := s.q.ListAPIKeysByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("apikey.Service.List: %w", err)
	}
	return keys, nil
}
