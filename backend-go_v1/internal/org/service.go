package org

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"server_v1/db"
)

// ErrNotFound is returned by GetWebhookConfig and SetWebhookConfig when the
// organisation row does not exist in the Go mirror.
var ErrNotFound = errors.New("organisation not found")

// Service handles Organisation business logic. It is the only caller of the
// organisation DB queries; handlers must go through Service, never the query
// layer directly.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// CreateOrganisation persists the record using the caller-supplied ID when
// provided, or mints a new org_<uuid> ID otherwise. The id is supplied by
// Django on the Django→Go sync endpoint so the two databases stay in sync.
func (s *Service) CreateOrganisation(ctx context.Context, id, name string) (db.Organisation, error) {
	if id == "" {
		id = "org_" + uuid.New().String()
	}
	org, err := s.q.CreateOrganisation(ctx, db.CreateOrganisationParams{
		ID:   id,
		Name: name,
	})
	if err != nil {
		return db.Organisation{}, fmt.Errorf("org.Service.CreateOrganisation: %w", err)
	}
	return org, nil
}

// Delete removes the organisation row. If the org does not exist the delete is
// a no-op and nil is returned — the mirror may legitimately be absent if the
// initial create-sync failed. Dependent wallets and invoices are removed by
// ON DELETE CASCADE in the DB schema; no extra queries are needed.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.q.DeleteOrganisation(ctx, id); err != nil {
		return fmt.Errorf("org.Service.Delete: %w", err)
	}
	return nil
}

// SetWebhookConfig writes webhook_url and webhook_secret to the organisation
// mirror row. The secret is stored as received — plaintext for now (see
// ARCHITECTURE.md Known Gaps; encryption defers until D6/KMS resolves).
// Returns ErrNotFound if the organisation does not exist.
func (s *Service) SetWebhookConfig(ctx context.Context, id, url, secret string) error {
	_, err := s.q.SetWebhookConfig(ctx, db.SetWebhookConfigParams{
		ID:            id,
		WebhookUrl:    url,
		WebhookSecret: secret,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("org.Service.SetWebhookConfig: %w", err)
	}
	return nil
}

// SetRateLimit writes the per-org rpm ceiling to the organisation mirror
// row. A nil rpm clears the override (stores NULL), restoring the global
// RATE_LIMIT_RPM default. Returns ErrNotFound if the organisation does not
// exist. Callers must validate rpm > 0 before calling — the handler owns
// that check, the service assumes valid input.
func (s *Service) SetRateLimit(ctx context.Context, id string, rpm *int) error {
	var v pgtype.Int4
	if rpm != nil {
		v = pgtype.Int4{Int32: int32(*rpm), Valid: true}
	}
	_, err := s.q.SetRateLimitRPM(ctx, db.SetRateLimitRPMParams{
		ID:           id,
		RateLimitRpm: v,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("org.Service.SetRateLimit: %w", err)
	}
	return nil
}

// WebhookConfig holds the webhook configuration returned by GetWebhookConfig.
// SecretPrefix is the first 8 characters of the stored secret; the full
// secret is never returned.
type WebhookConfig struct {
	Configured   bool
	URL          string
	SecretPrefix string
}

// GetWebhookConfig retrieves the webhook configuration for an organisation.
// If webhook_url is empty, Configured is false and URL/SecretPrefix are empty.
// Returns ErrNotFound if the organisation does not exist.
func (s *Service) GetWebhookConfig(ctx context.Context, id string) (WebhookConfig, error) {
	org, err := s.q.GetOrganisation(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WebhookConfig{}, ErrNotFound
		}
		return WebhookConfig{}, fmt.Errorf("org.Service.GetWebhookConfig: %w", err)
	}
	if org.WebhookUrl == "" {
		return WebhookConfig{Configured: false}, nil
	}
	prefix := org.WebhookSecret
	if len(prefix) > 8 {
		prefix = prefix[:8]
	}
	return WebhookConfig{
		Configured:   true,
		URL:          org.WebhookUrl,
		SecretPrefix: prefix,
	}, nil
}
