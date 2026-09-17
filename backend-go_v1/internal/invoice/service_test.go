package invoice_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/invoice"
	"server_v1/internal/testutil"
)

// --- fakeQuerier ---

// fakeQuerier embeds testutil.FakeQuerier and overrides the methods
// invoice.Service calls.
type fakeQuerier struct {
	testutil.FakeQuerier
	invoices        map[string]db.Invoice
	idempotencyKeys map[string]db.IdempotencyKey // keyed by "orgID:key"
	forceCreateErr  error
	createCount     int // used to space created_at timestamps
	partialPayments map[string]int64 // invoice_id -> amount paid
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		invoices:        make(map[string]db.Invoice),
		idempotencyKeys: make(map[string]db.IdempotencyKey),
	}
}

func (f *fakeQuerier) CreateInvoice(_ context.Context, arg db.CreateInvoiceParams) (db.Invoice, error) {
	if f.forceCreateErr != nil {
		return db.Invoice{}, f.forceCreateErr
	}
	f.createCount++
	inv := db.Invoice{
		ID:         arg.ID,
		OrgID:      arg.OrgID,
		WalletID:   arg.WalletID,
		AmountPico: arg.AmountPico,
		Memo:       arg.Memo,
		ExpiresAt:  arg.ExpiresAt,
		CreatedAt:  pgtype.Timestamptz{Time: time.Now().Add(time.Duration(f.createCount) * time.Millisecond), Valid: true},
	}
	f.invoices[arg.ID] = inv
	return inv, nil
}

func (f *fakeQuerier) GetInvoice(_ context.Context, id string) (db.Invoice, error) {
	inv, ok := f.invoices[id]
	if !ok {
		return db.Invoice{}, errors.New("no rows in result set")
	}
	return inv, nil
}

func (f *fakeQuerier) CreateIdempotencyKey(_ context.Context, arg db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error) {
	mapKey := arg.OrgID + ":" + arg.IdempotencyKey
	ik := db.IdempotencyKey{
		ID:             arg.ID,
		OrgID:          arg.OrgID,
		IdempotencyKey: arg.IdempotencyKey,
		RequestHash:    arg.RequestHash,
		InvoiceID:      arg.InvoiceID,
		CreatedAt:      pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.idempotencyKeys[mapKey] = ik
	return ik, nil
}

func (f *fakeQuerier) GetIdempotencyKey(_ context.Context, arg db.GetIdempotencyKeyParams) (db.IdempotencyKey, error) {
	mapKey := arg.OrgID + ":" + arg.IdempotencyKey
	ik, ok := f.idempotencyKeys[mapKey]
	if !ok {
		return db.IdempotencyKey{}, errors.New("no rows in result set")
	}
	return ik, nil
}

// --- tests ---

func TestCreate_IDHasInvoicePrefix(t *testing.T) {
	svc := invoice.NewService(newFakeQuerier())
	p := invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1",
		RawBody: []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`),
	}

	inv, err := svc.Create(context.Background(), p)

	require.NoError(t, err)
	assert.Equal(t, "invoice_", inv.ID[:8])
}

func TestCreate_SameKeyAndBody_ReturnsOriginalInvoice(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	body := []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`)
	p := invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	}

	first, err := svc.Create(context.Background(), p)
	require.NoError(t, err)

	second, err := svc.Create(context.Background(), p)
	require.NoError(t, err)

	assert.Equal(t, first.ID, second.ID)
}

func TestCreate_SameKeyDifferentBody_ReturnsConflict(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	_, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1",
		RawBody: []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`),
	})
	require.NoError(t, err)

	_, err = svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 2000,
		Memo: "different", IdempotencyKey: "key-1",
		RawBody: []byte(`{"wallet_id":"wallet_xyz","amount_pico":"2000","memo":"different"}`),
	})
	assert.ErrorIs(t, err, invoice.ErrIdempotencyConflict)
}

func TestCreate_SameKeyDifferentOrg_CreatesNewInvoice(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	body := []byte(`{"wallet_id":"wallet_xyz","amount_pico":"1000","memo":"test"}`)

	inv1, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	})
	require.NoError(t, err)

	inv2, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_other", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1", RawBody: body,
	})
	require.NoError(t, err)

	assert.NotEqual(t, inv1.ID, inv2.ID)
}

func TestGet_ReturnsInvoiceForCorrectOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1",
		RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	got, err := svc.Get(context.Background(), "org_abc", inv.ID)

	require.NoError(t, err)
	assert.Equal(t, inv.ID, got.ID)
}

func TestGet_WrongOrg_ReturnsNotFound(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)
	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1",
		RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	_, err = svc.Get(context.Background(), "org_other", inv.ID)

	assert.ErrorIs(t, err, invoice.ErrNotFound)
}

func TestGet_MissingInvoice_ReturnsNotFound(t *testing.T) {
	svc := invoice.NewService(newFakeQuerier())

	_, err := svc.Get(context.Background(), "org_abc", "invoice_nonexistent")

	assert.ErrorIs(t, err, invoice.ErrNotFound)
}

func TestDeriveStatus_Pending(t *testing.T) {
	status := invoice.DeriveStatus(1000, 0, time.Time{})
	assert.Equal(t, invoice.StatusPending, status)
}

func TestDeriveStatus_Underpaid(t *testing.T) {
	status := invoice.DeriveStatus(1000, 500, time.Time{})
	assert.Equal(t, invoice.StatusUnderpaid, status)
}

func TestDeriveStatus_Paid(t *testing.T) {
	status := invoice.DeriveStatus(1000, 1000, time.Time{})
	assert.Equal(t, invoice.StatusPaid, status)
}

func TestDeriveStatus_Overpaid(t *testing.T) {
	status := invoice.DeriveStatus(1000, 1500, time.Time{})
	assert.Equal(t, invoice.StatusOverpaid, status)
}

func TestDeriveStatus_Expired(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	status := invoice.DeriveStatus(1000, 500, past)
	assert.Equal(t, invoice.StatusExpired, status)
}

func TestDeriveStatus_OverpaidBeatsExpired(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	status := invoice.DeriveStatus(1000, 1500, past)
	assert.Equal(t, invoice.StatusOverpaid, status)
}

func (f *fakeQuerier) ListInvoicesByOrg(_ context.Context, arg db.ListInvoicesByOrgParams) ([]db.Invoice, error) {
	var results []db.Invoice
	for _, inv := range f.invoices {
		if inv.OrgID != arg.OrgID {
			continue
		}
		if arg.CreatedAt.Valid && !inv.CreatedAt.Time.Before(arg.CreatedAt.Time) {
			continue
		}
		results = append(results, inv)
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.Time.After(results[j].CreatedAt.Time)
	})
	if int(arg.Limit) < len(results) {
		results = results[:arg.Limit]
	}
	return results, nil
}

func (f *fakeQuerier) SumPaymentsForInvoice(_ context.Context, id string) (int64, error) {
	if f.partialPayments != nil {
		if v, ok := f.partialPayments[id]; ok {
			return v, nil
		}
	}
	return 0, nil
}

func TestListWithStatus_ReturnsInvoicesForOrg(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	for i, key := range []string{"key-1", "key-2"} {
		_, err := svc.Create(context.Background(), invoice.CreateParams{
			OrgID: "org_abc", WalletID: "wallet_xyz",
			AmountPico: int64(1000 * (i + 1)), Memo: "m",
			IdempotencyKey: key,
			RawBody:        []byte(`{}`),
		})
		require.NoError(t, err)
	}

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_abc", Limit: 10,
	})

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, "", result.NextCursor)
}

func TestListWithStatus_PaginationNextCursorSet(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	for i := 0; i < 3; i++ {
		_, err := svc.Create(context.Background(), invoice.CreateParams{
			OrgID: "org_abc", WalletID: "wallet_xyz",
			AmountPico: 1000, Memo: "m",
			IdempotencyKey: fmt.Sprintf("key-%d", i),
			RawBody:        []byte(`{}`),
		})
		require.NoError(t, err)
	}

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_abc", Limit: 2,
	})

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.NotEmpty(t, result.NextCursor)
}

func TestDeriveStatus_ExpiredWithPastExpiresAt(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	status := invoice.DeriveStatus(1000, 500, past)
	assert.Equal(t, invoice.StatusExpired, status)
}

func TestDeriveStatus_UnderpaidWithFutureExpiresAt(t *testing.T) {
	future := time.Now().Add(1 * time.Hour)
	status := invoice.DeriveStatus(1000, 500, future)
	assert.Equal(t, invoice.StatusUnderpaid, status)
}

func TestGetWithStatus_PassesExpiresAtToDeriveStatus(t *testing.T) {
	fq := newFakeQuerier()
	past := time.Now().Add(-1 * time.Hour)
	svc := invoice.NewService(fq)
	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "test", IdempotencyKey: "key-1",
		RawBody:   []byte(`{}`),
		ExpiresAt: &past,
	})
	require.NoError(t, err)

	iws, err := svc.GetWithStatus(context.Background(), "org_abc", inv.ID)

	require.NoError(t, err)
	assert.Equal(t, invoice.StatusPending, iws.Status) // 0 paid, pending beats expired
}

func TestListWithStatus_ExpiredInvoiceHasExpiredStatus(t *testing.T) {
	fq := newFakeQuerier()
	past := time.Now().Add(-1 * time.Hour)
	svc := invoice.NewService(fq)

	// Create invoice with past expiry and record a partial payment in fake
	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "expired", IdempotencyKey: "key-exp",
		RawBody:   []byte(`{}`),
		ExpiresAt: &past,
	})
	require.NoError(t, err)

	// Override SumPaymentsForInvoice to return a partial payment for this invoice
	fq.partialPayments = map[string]int64{inv.ID: 500}

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_abc", Limit: 10,
	})

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	assert.Equal(t, invoice.StatusExpired, result.Items[0].Status)
}

func TestListWithStatus_UnderpaidWithFutureExpiryStaysUnderpaid(t *testing.T) {
	fq := newFakeQuerier()
	future := time.Now().Add(1 * time.Hour)
	svc := invoice.NewService(fq)

	inv, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "underpaid", IdempotencyKey: "key-up",
		RawBody:   []byte(`{}`),
		ExpiresAt: &future,
	})
	require.NoError(t, err)

	fq.partialPayments = map[string]int64{inv.ID: 500}

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_abc", Limit: 10,
	})

	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	assert.Equal(t, invoice.StatusUnderpaid, result.Items[0].Status)
}

func TestListWithStatus_WrongOrgSeesNothing(t *testing.T) {
	fq := newFakeQuerier()
	svc := invoice.NewService(fq)

	_, err := svc.Create(context.Background(), invoice.CreateParams{
		OrgID: "org_abc", WalletID: "wallet_xyz", AmountPico: 1000,
		Memo: "m", IdempotencyKey: "key-1", RawBody: []byte(`{}`),
	})
	require.NoError(t, err)

	result, err := svc.ListWithStatus(context.Background(), invoice.ListParams{
		OrgID: "org_other", Limit: 10,
	})

	require.NoError(t, err)
	assert.Len(t, result.Items, 0)
	assert.Equal(t, "", result.NextCursor)
}
