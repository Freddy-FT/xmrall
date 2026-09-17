package apikey_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/apikey"
	"server_v1/internal/testutil"
)

// fakeQuerier embeds testutil.FakeQuerier and overrides the methods
// apikey.Service calls (CreateAPIKey, GetAPIKeyWithOrgRPM, RevokeAPIKey, ListAPIKeysByOrg).
type fakeQuerier struct {
	testutil.FakeQuerier
	keys map[string]db.ApiKey // keyed by token_hash
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{keys: make(map[string]db.ApiKey)}
}

func (f *fakeQuerier) CreateAPIKey(_ context.Context, arg db.CreateAPIKeyParams) (db.ApiKey, error) {
	key := db.ApiKey{
		ID:            arg.ID,
		OrgID:         arg.OrgID,
		TokenHash:     arg.TokenHash,
		DisplayPrefix: arg.DisplayPrefix,
		CreatedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.keys[arg.TokenHash] = key
	return key, nil
}

func (f *fakeQuerier) GetAPIKeyWithOrgRPM(_ context.Context, hash string) (db.GetAPIKeyWithOrgRPMRow, error) {
	key, ok := f.keys[hash]
	if !ok {
		return db.GetAPIKeyWithOrgRPMRow{}, errors.New("no rows")
	}
	return db.GetAPIKeyWithOrgRPMRow{ApiKey: key}, nil
}

func (f *fakeQuerier) RevokeAPIKey(_ context.Context, id string) (db.ApiKey, error) {
	for hash, key := range f.keys {
		if key.ID == id {
			key.RevokedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
			f.keys[hash] = key
			return key, nil
		}
	}
	return db.ApiKey{}, errors.New("no rows")
}

func (f *fakeQuerier) ListAPIKeysByOrg(_ context.Context, orgID string) ([]db.ApiKey, error) {
	var result []db.ApiKey
	for _, key := range f.keys {
		if key.OrgID == orgID {
			result = append(result, key)
		}
	}
	return result, nil
}

func TestService_Create_TokenFormat(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, key, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(token, "xmr_live_"), "token must start with xmr_live_")
	assert.Equal(t, "org_abc", key.OrgID)
	assert.NotEmpty(t, key.ID)
	assert.NotEmpty(t, key.TokenHash)
	assert.NotEqual(t, token, key.TokenHash, "plaintext must not equal stored hash")
	assert.True(t, strings.HasPrefix(token, key.DisplayPrefix), "display prefix must be a prefix of the token")
}

func TestService_Validate_ValidToken(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, _, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	key, _, err := svc.Validate(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, "org_abc", key.OrgID)
}

func TestService_Validate_NoOrgOverride_ReturnsNilRPM(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, _, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	_, rpm, err := svc.Validate(context.Background(), token)
	require.NoError(t, err)
	assert.Nil(t, rpm, "no plan override should return nil rpm")
}

func TestService_Validate_UnknownToken(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	_, _, err := svc.Validate(context.Background(), "xmr_live_doesnotexist")
	assert.ErrorIs(t, err, apikey.ErrInvalidKey)
}

func TestService_Validate_RevokedToken(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	token, created, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)

	_, err = svc.Revoke(context.Background(), created.ID)
	require.NoError(t, err)

	_, _, err = svc.Validate(context.Background(), token)
	assert.ErrorIs(t, err, apikey.ErrInvalidKey)
}

func TestService_List(t *testing.T) {
	svc := apikey.NewService(newFakeQuerier())
	_, _, err := svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)
	_, _, err = svc.Create(context.Background(), "org_abc")
	require.NoError(t, err)
	_, _, err = svc.Create(context.Background(), "org_xyz")
	require.NoError(t, err)

	keys, err := svc.List(context.Background(), "org_abc")
	require.NoError(t, err)
	assert.Len(t, keys, 2)
}
