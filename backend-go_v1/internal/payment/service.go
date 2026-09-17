package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"server_v1/db"
)

// Service handles Payment business logic. Called by the LWS polling path —
// no HTTP handler exposes this directly.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// RecordParams carries the inputs needed to record one detected on-chain
// transaction against an invoice.
type RecordParams struct {
	InvoiceID  string
	TxID       string
	AmountAtom int64
}

// Record persists one payment row for the given (InvoiceID, TxID) pair.
// If the DB unique constraint fires — meaning this tx was already recorded
// for this invoice — Record returns nil, nil. This makes duplicate LWS
// delivery a safe no-op without application-level deduplication on top.
func (s *Service) Record(ctx context.Context, p RecordParams) (db.Payment, error) {
	pay, err := s.q.CreatePayment(ctx, db.CreatePaymentParams{
		InvoiceID:  p.InvoiceID,
		TxID:       p.TxID,
		AmountAtom: p.AmountAtom,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return db.Payment{}, nil
		}
		return db.Payment{}, fmt.Errorf("payment.Service.Record: db: %w", err)
	}
	return pay, nil
}

// ListForInvoice returns all payments for the given invoice ordered by
// detection time ascending. The order matters for invoice status derivation.
func (s *Service) ListForInvoice(ctx context.Context, invoiceID string) ([]db.Payment, error) {
	payments, err := s.q.ListPaymentsForInvoice(ctx, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("payment.Service.ListForInvoice: db: %w", err)
	}
	return payments, nil
}
