package payment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/payment"
	"server_v1/internal/testutil"
)

// --- fakeQuerier ---

// fakeQuerier embeds testutil.FakeQuerier and overrides the two methods
// payment.Service calls: CreatePayment and ListPaymentsForInvoice.
type fakeQuerier struct {
	testutil.FakeQuerier
	payments        []db.Payment
	forceCreateErr  error
	forceUniqueViol bool // simulates unique constraint violation
}

func (f *fakeQuerier) CreatePayment(_ context.Context, arg db.CreatePaymentParams) (db.Payment, error) {
	if f.forceCreateErr != nil {
		return db.Payment{}, f.forceCreateErr
	}
	if f.forceUniqueViol {
		return db.Payment{}, &pgconn.PgError{Code: "23505"}
	}
	// Simulate the UNIQUE(invoice_id, tx_id) constraint.
	for _, p := range f.payments {
		if p.InvoiceID == arg.InvoiceID && p.TxID == arg.TxID {
			return db.Payment{}, &pgconn.PgError{Code: "23505"}
		}
	}
	p := db.Payment{
		ID:         int64(len(f.payments) + 1),
		InvoiceID:  arg.InvoiceID,
		TxID:       arg.TxID,
		AmountAtom: arg.AmountAtom,
		DetectedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.payments = append(f.payments, p)
	return p, nil
}

func (f *fakeQuerier) ListPaymentsForInvoice(_ context.Context, invoiceID string) ([]db.Payment, error) {
	var out []db.Payment
	for _, p := range f.payments {
		if p.InvoiceID == invoiceID {
			out = append(out, p)
		}
	}
	if out == nil {
		return []db.Payment{}, nil
	}
	return out, nil
}

// --- tests ---

func TestRecord_PersistsPaymentRow(t *testing.T) {
	fq := &fakeQuerier{}
	svc := payment.NewService(fq)

	p, err := svc.Record(context.Background(), payment.RecordParams{
		InvoiceID:  "invoice_abc",
		TxID:       "tx_001",
		AmountAtom: 5000,
	})

	require.NoError(t, err)
	assert.Equal(t, "invoice_abc", p.InvoiceID)
	assert.Equal(t, "tx_001", p.TxID)
	assert.Equal(t, int64(5000), p.AmountAtom)
}

func TestRecord_DuplicatePair_ReturnsNilNotError(t *testing.T) {
	fq := &fakeQuerier{}
	svc := payment.NewService(fq)

	_, err := svc.Record(context.Background(), payment.RecordParams{
		InvoiceID:  "invoice_abc",
		TxID:       "tx_001",
		AmountAtom: 5000,
	})
	require.NoError(t, err)

	// Second call with same (invoice_id, tx_id): must return nil, nil — not an error.
	_, err = svc.Record(context.Background(), payment.RecordParams{
		InvoiceID:  "invoice_abc",
		TxID:       "tx_001",
		AmountAtom: 5000,
	})
	assert.NoError(t, err, "duplicate delivery must be a safe no-op")
}

func TestRecord_DifferentTxSameInvoice_BothPersisted(t *testing.T) {
	fq := &fakeQuerier{}
	svc := payment.NewService(fq)

	_, err := svc.Record(context.Background(), payment.RecordParams{
		InvoiceID:  "invoice_abc",
		TxID:       "tx_001",
		AmountAtom: 3000,
	})
	require.NoError(t, err)

	_, err = svc.Record(context.Background(), payment.RecordParams{
		InvoiceID:  "invoice_abc",
		TxID:       "tx_002",
		AmountAtom: 2000,
	})
	require.NoError(t, err)

	payments, err := svc.ListForInvoice(context.Background(), "invoice_abc")
	require.NoError(t, err)
	assert.Len(t, payments, 2)
}

func TestListForInvoice_OrderedByDetectionTimeAscending(t *testing.T) {
	fq := &fakeQuerier{}
	svc := payment.NewService(fq)

	now := time.Now()
	// Insert in ascending time order — fake querier preserves insertion order,
	// and the SQL query guarantees ORDER BY detected_at ASC.
	fq.payments = []db.Payment{
		{ID: 1, InvoiceID: "invoice_abc", TxID: "tx_001", AmountAtom: 1000,
			DetectedAt: pgtype.Timestamptz{Time: now.Add(-2 * time.Second), Valid: true}},
		{ID: 2, InvoiceID: "invoice_abc", TxID: "tx_002", AmountAtom: 2000,
			DetectedAt: pgtype.Timestamptz{Time: now.Add(-1 * time.Second), Valid: true}},
		{ID: 3, InvoiceID: "invoice_abc", TxID: "tx_003", AmountAtom: 3000,
			DetectedAt: pgtype.Timestamptz{Time: now, Valid: true}},
	}

	payments, err := svc.ListForInvoice(context.Background(), "invoice_abc")

	require.NoError(t, err)
	require.Len(t, payments, 3)
	assert.True(t, payments[0].DetectedAt.Time.Before(payments[1].DetectedAt.Time))
	assert.True(t, payments[1].DetectedAt.Time.Before(payments[2].DetectedAt.Time))
}

func TestListForInvoice_EmptyResult_ReturnsEmptySlice(t *testing.T) {
	fq := &fakeQuerier{}
	svc := payment.NewService(fq)

	payments, err := svc.ListForInvoice(context.Background(), "invoice_none")

	require.NoError(t, err)
	assert.Empty(t, payments)
}

func TestRecord_DBError_Propagated(t *testing.T) {
	fq := &fakeQuerier{forceCreateErr: errors.New("db connection lost")}
	svc := payment.NewService(fq)

	_, err := svc.Record(context.Background(), payment.RecordParams{
		InvoiceID:  "invoice_abc",
		TxID:       "tx_001",
		AmountAtom: 1000,
	})

	assert.Error(t, err)
}
