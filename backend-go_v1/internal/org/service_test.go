package org_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/org"
	"server_v1/internal/testutil"
)

// fakeQuerier embeds testutil.FakeQuerier for all no-op Querier methods and
// overrides only CreateOrganisation and DeleteOrganisation, which org.Service actually calls.
type fakeQuerier struct {
	testutil.FakeQuerier
	orgs           map[string]db.Organisation
	forceCreateErr error
	forceDeleteErr error
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{orgs: make(map[string]db.Organisation)}
}

func (f *fakeQuerier) CreateOrganisation(_ context.Context, arg db.CreateOrganisationParams) (db.Organisation, error) {
	if f.forceCreateErr != nil {
		return db.Organisation{}, f.forceCreateErr
	}
	if _, exists := f.orgs[arg.ID]; exists {
		return db.Organisation{}, errors.New("ERROR: duplicate key value violates unique constraint")
	}
	o := db.Organisation{
		ID:   arg.ID,
		Name: arg.Name,
		CreatedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
	}
	f.orgs[arg.ID] = o
	return o, nil
}

func (f *fakeQuerier) DeleteOrganisation(_ context.Context, id string) error {
	if f.forceDeleteErr != nil {
		return f.forceDeleteErr
	}
	delete(f.orgs, id)
	return nil
}

func (f *fakeQuerier) SetWebhookConfig(_ context.Context, arg db.SetWebhookConfigParams) (db.Organisation, error) {
	o, ok := f.orgs[arg.ID]
	if !ok {
		return db.Organisation{}, pgx.ErrNoRows
	}
	o.WebhookUrl = arg.WebhookUrl
	o.WebhookSecret = arg.WebhookSecret
	f.orgs[arg.ID] = o
	return o, nil
}

func (f *fakeQuerier) GetOrganisation(_ context.Context, id string) (db.Organisation, error) {
	o, ok := f.orgs[id]
	if !ok {
		return db.Organisation{}, pgx.ErrNoRows
	}
	return o, nil
}

func (f *fakeQuerier) SetRateLimitRPM(_ context.Context, arg db.SetRateLimitRPMParams) (db.Organisation, error) {
	o, ok := f.orgs[arg.ID]
	if !ok {
		return db.Organisation{}, pgx.ErrNoRows
	}
	o.RateLimitRpm = arg.RateLimitRpm
	f.orgs[arg.ID] = o
	return o, nil
}

func TestCreateOrganisation_IDHasOrgPrefix(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	result, err := svc.CreateOrganisation(context.Background(), "", "Acme Corp")

	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(result.ID, "org_"),
		"expected ID to start with 'org_', got %q", result.ID)
}

func TestCreateOrganisation_ReturnsNameAndTimestamp(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	result, err := svc.CreateOrganisation(context.Background(), "", "Globex")

	require.NoError(t, err)
	assert.Equal(t, "Globex", result.Name)
	assert.True(t, result.CreatedAt.Valid, "expected CreatedAt to be valid")
}

func TestCreateOrganisation_WrapsDBError(t *testing.T) {
	fq := newFakeQuerier()
	fq.forceCreateErr = errors.New("unique constraint violation")
	svc := org.NewService(fq)

	_, err := svc.CreateOrganisation(context.Background(), "", "Dupe Corp")

	require.Error(t, err)
	assert.ErrorContains(t, err, "org.Service.CreateOrganisation")
}

func TestDelete_ExistingOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")

	err := svc.Delete(context.Background(), created.ID)

	require.NoError(t, err)
	_, stillExists := fq.orgs[created.ID]
	assert.False(t, stillExists)
}

func TestDelete_NonExistentOrg_IsIdempotent(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	err := svc.Delete(context.Background(), "org_does-not-exist")

	require.NoError(t, err)
}

func TestDelete_WrapsDBError(t *testing.T) {
	fq := newFakeQuerier()
	fq.forceDeleteErr = errors.New("connection refused")
	svc := org.NewService(fq)

	err := svc.Delete(context.Background(), "org_any")

	require.Error(t, err)
	assert.ErrorContains(t, err, "org.Service.Delete")
}

func TestSetWebhookConfig_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")

	err := svc.SetWebhookConfig(context.Background(), created.ID, "https://example.com/hook", "xmrs_supersecret")

	require.NoError(t, err)
	o := fq.orgs[created.ID]
	assert.Equal(t, "https://example.com/hook", o.WebhookUrl)
	assert.Equal(t, "xmrs_supersecret", o.WebhookSecret)
}

func TestSetWebhookConfig_UnknownOrg_ReturnsNotFound(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	err := svc.SetWebhookConfig(context.Background(), "org_ghost", "https://example.com/hook", "secret")

	require.ErrorIs(t, err, org.ErrNotFound)
}

func TestGetWebhookConfig_Configured(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	_ = svc.SetWebhookConfig(context.Background(), created.ID, "https://example.com/hook", "xmrs_1234567890")

	cfg, err := svc.GetWebhookConfig(context.Background(), created.ID)

	require.NoError(t, err)
	assert.True(t, cfg.Configured)
	assert.Equal(t, "https://example.com/hook", cfg.URL)
	assert.Equal(t, "xmrs_123", cfg.SecretPrefix)
}

func TestGetWebhookConfig_Unconfigured(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")

	cfg, err := svc.GetWebhookConfig(context.Background(), created.ID)

	require.NoError(t, err)
	assert.False(t, cfg.Configured)
	assert.Empty(t, cfg.URL)
	assert.Empty(t, cfg.SecretPrefix)
}

func TestGetWebhookConfig_UnknownOrg_ReturnsNotFound(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	_, err := svc.GetWebhookConfig(context.Background(), "org_ghost")

	require.ErrorIs(t, err, org.ErrNotFound)
}

func TestSetRateLimit_HappyPath(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")

	rpm := 120
	err := svc.SetRateLimit(context.Background(), created.ID, &rpm)

	require.NoError(t, err)
	o := fq.orgs[created.ID]
	require.True(t, o.RateLimitRpm.Valid)
	assert.Equal(t, int32(120), o.RateLimitRpm.Int32)
}

func TestSetRateLimit_NilClearsOverride(t *testing.T) {
	fq := newFakeQuerier()
	svc := org.NewService(fq)
	created, _ := svc.CreateOrganisation(context.Background(), "", "Acme")
	rpm := 120
	require.NoError(t, svc.SetRateLimit(context.Background(), created.ID, &rpm))

	err := svc.SetRateLimit(context.Background(), created.ID, nil)

	require.NoError(t, err)
	o := fq.orgs[created.ID]
	assert.False(t, o.RateLimitRpm.Valid, "nil rpm must clear override to NULL")
}

func TestSetRateLimit_UnknownOrg_ReturnsNotFound(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	rpm := 60
	err := svc.SetRateLimit(context.Background(), "org_ghost", &rpm)

	require.ErrorIs(t, err, org.ErrNotFound)
}
