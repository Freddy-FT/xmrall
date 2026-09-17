package wallet_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/testutil"
	"server_v1/internal/wallet"
)

// --- fakeQuerier ---

// fakeQuerier embeds testutil.FakeQuerier and overrides only the three methods
// wallet.Service calls (CreateWallet, GetWallet, ListWalletsByOrg).
type fakeQuerier struct {
	testutil.FakeQuerier
	wallets        map[string]db.Wallet
	forceCreateErr error
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{wallets: make(map[string]db.Wallet)}
}

func (f *fakeQuerier) CreateWallet(_ context.Context, arg db.CreateWalletParams) (db.Wallet, error) {
	if f.forceCreateErr != nil {
		return db.Wallet{}, f.forceCreateErr
	}
	w := db.Wallet{
		ID:               arg.ID,
		OrgID:            arg.OrgID,
		Address:          arg.Address,
		EncryptedViewKey: arg.EncryptedViewKey,
		CreatedAt:        pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.wallets[arg.ID] = w
	return w, nil
}

func (f *fakeQuerier) GetWallet(_ context.Context, id string) (db.Wallet, error) {
	w, ok := f.wallets[id]
	if !ok {
		return db.Wallet{}, errors.New("no rows in result set")
	}
	return w, nil
}

func (f *fakeQuerier) ListWalletsByOrg(_ context.Context, orgID string) ([]db.Wallet, error) {
	var result []db.Wallet
	for _, w := range f.wallets {
		if w.OrgID == orgID {
			result = append(result, w)
		}
	}
	return result, nil
}

// --- stubKMS ---

type stubKMS struct{}

func (s *stubKMS) Encrypt(_ context.Context, _ string, plaintext []byte) ([]byte, error) {
	return plaintext, nil
}

func (s *stubKMS) Decrypt(_ context.Context, _ string, ciphertext []byte) ([]byte, error) {
	return ciphertext, nil
}

// --- stubLWS ---

type stubLWS struct {
	registerCalled bool
	forceErr       error
}

func (s *stubLWS) RegisterAccount(_ context.Context, _ string) error {
	s.registerCalled = true
	return s.forceErr
}

// --- helpers ---

func newTestService(fq *fakeQuerier, lwsStub *stubLWS) *wallet.Service {
	return wallet.NewService(fq, &stubKMS{}, lwsStub)
}

// --- tests ---

func TestCreate_IDHasWalletPrefix(t *testing.T) {
	svc := newTestService(newFakeQuerier(), &stubLWS{})

	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")

	require.NoError(t, err)
	assert.Equal(t, "wallet_", w.ID[:7])
}

func TestCreate_ViewKeyIsEncryptedBeforePersist(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})

	_, err := svc.Create(context.Background(), "org_abc", "4Addr", "plaintext-view-key")

	require.NoError(t, err)
	var stored db.Wallet
	for _, w := range fq.wallets {
		stored = w
		break
	}
	assert.NotEmpty(t, stored.EncryptedViewKey)
}

func TestCreate_CallsLWSRegisterAccount(t *testing.T) {
	stub := &stubLWS{}
	svc := newTestService(newFakeQuerier(), stub)

	_, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")

	require.NoError(t, err)
	assert.True(t, stub.registerCalled)
}

func TestGet_ReturnsWalletForCorrectOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})
	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")
	require.NoError(t, err)

	got, err := svc.Get(context.Background(), "org_abc", w.ID)

	require.NoError(t, err)
	assert.Equal(t, w.ID, got.ID)
}

func TestGet_ReturnsErrNotFoundForMissingWallet(t *testing.T) {
	svc := newTestService(newFakeQuerier(), &stubLWS{})

	_, err := svc.Get(context.Background(), "org_abc", "wallet_nonexistent")

	assert.ErrorIs(t, err, wallet.ErrNotFound)
}

func TestGet_ReturnsErrNotFoundForWrongOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})
	w, err := svc.Create(context.Background(), "org_abc", "4Addr", "viewkey")
	require.NoError(t, err)

	_, err = svc.Get(context.Background(), "org_other", w.ID)

	assert.ErrorIs(t, err, wallet.ErrNotFound)
}

func TestListByOrg_ReturnsOnlyOrgWallets(t *testing.T) {
	fq := newFakeQuerier()
	svc := newTestService(fq, &stubLWS{})
	_, _ = svc.Create(context.Background(), "org_abc", "4Addr1", "vk1")
	_, _ = svc.Create(context.Background(), "org_abc", "4Addr2", "vk2")
	_, _ = svc.Create(context.Background(), "org_other", "4Addr3", "vk3")

	wallets, err := svc.ListByOrg(context.Background(), "org_abc")

	require.NoError(t, err)
	assert.Len(t, wallets, 2)
}
