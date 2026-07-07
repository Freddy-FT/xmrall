package org_test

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
	"server_v1/internal/org"
)

// fakeQuerier is an in-memory implementation of db.Querier for tests.
type fakeQuerier struct {
	orgs          map[string]db.Organisation
	forceCreateErr error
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

func (f *fakeQuerier) CreateWallet(_ context.Context, arg db.CreateWalletParams) (db.Wallet, error) {
	return db.Wallet{}, nil
}
func (f *fakeQuerier) GetWallet(_ context.Context, id string) (db.Wallet, error) {
	return db.Wallet{}, nil
}
func (f *fakeQuerier) ListWalletsByOrg(_ context.Context, orgID string) ([]db.Wallet, error) {
	return nil, nil
}

func TestCreateOrganisation_IDHasOrgPrefix(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	result, err := svc.CreateOrganisation(context.Background(), "Acme Corp")

	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(result.ID, "org_"),
		"expected ID to start with 'org_', got %q", result.ID)
}

func TestCreateOrganisation_ReturnsNameAndTimestamp(t *testing.T) {
	svc := org.NewService(newFakeQuerier())

	result, err := svc.CreateOrganisation(context.Background(), "Globex")

	require.NoError(t, err)
	assert.Equal(t, "Globex", result.Name)
	assert.True(t, result.CreatedAt.Valid, "expected CreatedAt to be valid")
}

func TestCreateOrganisation_WrapsDBError(t *testing.T) {
	fq := newFakeQuerier()
	fq.forceCreateErr = errors.New("unique constraint violation")
	svc := org.NewService(fq)

	_, err := svc.CreateOrganisation(context.Background(), "Dupe Corp")

	require.Error(t, err)
	assert.ErrorContains(t, err, "org.Service.CreateOrganisation")
}
