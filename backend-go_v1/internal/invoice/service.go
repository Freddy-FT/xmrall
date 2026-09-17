package invoice

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"server_v1/db"
)

// ErrNotFound is returned by Get when the invoice does not exist or belongs to
// a different org. See docs/DECISIONS.md D8: wrong-org access is always 404,
// never 403.
var ErrNotFound = errors.New("invoice not found")

// ErrIdempotencyConflict is returned by Create when an Idempotency-Key is
// reused with a different request body for the same org (D8 — returns 409).
var ErrIdempotencyConflict = errors.New("invoice: idempotency key reused with different body")

// CreateParams carries all inputs needed to create one invoice.
type CreateParams struct {
	OrgID          string
	WalletID       string
	AmountPico     int64
	Memo           string
	IdempotencyKey string
	RawBody        []byte // raw request body, hashed for idempotency comparison only
	ExpiresAt      *time.Time // nil means no expiry
}

// Service handles Invoice business logic. Callers must go through Service; no
// handler or other package should call the DB query layer directly.
type Service struct {
	q db.Querier
}

func NewService(q db.Querier) *Service {
	return &Service{q: q}
}

// Create mints an invoice_<uuid> ID and persists the record, enforcing
// idempotency per (org_id, idempotency_key). Same key + same body returns the
// original invoice. Same key + different body returns ErrIdempotencyConflict.
func (s *Service) Create(ctx context.Context, p CreateParams) (db.Invoice, error) {
	requestHash := hashBody(p.RawBody)

	existing, err := s.q.GetIdempotencyKey(ctx, db.GetIdempotencyKeyParams{
		OrgID:          p.OrgID,
		IdempotencyKey: p.IdempotencyKey,
	})
	if err == nil {
		if existing.RequestHash != requestHash {
			return db.Invoice{}, ErrIdempotencyConflict
		}
		inv, err := s.q.GetInvoice(ctx, existing.InvoiceID)
		if err != nil {
			return db.Invoice{}, fmt.Errorf("invoice.Service.Create: fetch idempotent invoice: %w", err)
		}
		return inv, nil
	}

	invoiceID := "invoice_" + uuid.New().String()
	var expiresAt pgtype.Timestamptz
	if p.ExpiresAt != nil {
		expiresAt = pgtype.Timestamptz{Time: *p.ExpiresAt, Valid: true}
	}
	inv, err := s.q.CreateInvoice(ctx, db.CreateInvoiceParams{
		ID:         invoiceID,
		OrgID:      p.OrgID,
		WalletID:   p.WalletID,
		AmountPico: p.AmountPico,
		Memo:       p.Memo,
		ExpiresAt:  expiresAt,
	})
	if err != nil {
		return db.Invoice{}, fmt.Errorf("invoice.Service.Create: db: %w", err)
	}

	_, err = s.q.CreateIdempotencyKey(ctx, db.CreateIdempotencyKeyParams{
		ID:             "idemkey_" + uuid.New().String(),
		OrgID:          p.OrgID,
		IdempotencyKey: p.IdempotencyKey,
		RequestHash:    requestHash,
		InvoiceID:      invoiceID,
	})
	if err != nil {
		return db.Invoice{}, fmt.Errorf("invoice.Service.Create: idempotency key: %w", err)
	}

	return inv, nil
}

// Get returns the invoice if it exists and belongs to orgID. Returns ErrNotFound
// for both missing invoices and wrong-org access (D8 — never returns 403).
func (s *Service) Get(ctx context.Context, orgID, invoiceID string) (db.Invoice, error) {
	inv, err := s.q.GetInvoice(ctx, invoiceID)
	if err != nil {
		return db.Invoice{}, ErrNotFound
	}
	if inv.OrgID != orgID {
		return db.Invoice{}, ErrNotFound
	}
	return inv, nil
}

// hashBody returns the hex-encoded SHA-256 of body.
func hashBody(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// Status is the derived state of an Invoice based on its summed Payments.
// It is never stored — computed fresh on every read.
type Status string

const (
	StatusPending   Status = "pending"
	StatusUnderpaid Status = "underpaid"
	StatusPaid      Status = "paid"
	StatusOverpaid  Status = "overpaid"
	StatusExpired   Status = "expired"
)

// InvoiceWithStatus pairs an Invoice with its derived status.
type InvoiceWithStatus struct {
	db.Invoice
	Status Status
}

// DeriveStatus computes an invoice's status from the amount due, the total
// amount received so far, and the expiry time. A zero expiresAt means the
// invoice never expires. Overpaid always wins over expired.
func DeriveStatus(amountDue, amountPaid int64, expiresAt time.Time) Status {
	if amountPaid > amountDue {
		return StatusOverpaid
	}
	if amountPaid == amountDue {
		return StatusPaid
	}
	// amountPaid < amountDue from here
	if amountPaid == 0 {
		return StatusPending
	}
	if !expiresAt.IsZero() && time.Now().After(expiresAt) {
		return StatusExpired
	}
	return StatusUnderpaid
}

// GetWithStatus returns the invoice with its derived status. Returns ErrNotFound
// for both missing invoices and wrong-org access (D8 — never returns 403).
func (s *Service) GetWithStatus(ctx context.Context, orgID, invoiceID string) (InvoiceWithStatus, error) {
	inv, err := s.Get(ctx, orgID, invoiceID)
	if err != nil {
		return InvoiceWithStatus{}, err
	}
	paid, err := s.q.SumPaymentsForInvoice(ctx, invoiceID)
	if err != nil {
		return InvoiceWithStatus{}, fmt.Errorf("invoice.Service.GetWithStatus: sum payments: %w", err)
	}
	return InvoiceWithStatus{
		Invoice: inv,
		Status:  DeriveStatus(inv.AmountPico, paid, inv.ExpiresAt.Time),
	}, nil
}

// ListParams configures a cursor-based invoice list query.
// Cursor is an opaque base64-encoded RFC3339Nano timestamp. Empty means "from now"
// (all invoices). Limit is the page size; defaults to 20 if zero.
type ListParams struct {
	OrgID  string
	Cursor string
	Limit  int
}

// ListResult is the response from ListWithStatus.
// NextCursor is empty when no further pages exist.
type ListResult struct {
	Items      []InvoiceWithStatus
	NextCursor string
}

// ListWithStatus returns a page of invoices for orgID with derived statuses,
// ordered newest-first. Cursor pagination: pass NextCursor from the previous
// result to get the next page.
func (s *Service) ListWithStatus(ctx context.Context, p ListParams) (ListResult, error) {
	limit := p.Limit
	if limit <= 0 {
		limit = 20
	}

	cursor, err := decodeCursor(p.Cursor)
	if err != nil {
		return ListResult{}, fmt.Errorf("invoice.Service.ListWithStatus: bad cursor: %w", err)
	}

	rows, err := s.q.ListInvoicesByOrg(ctx, db.ListInvoicesByOrgParams{
		OrgID:     p.OrgID,
		CreatedAt: pgtype.Timestamptz{Time: cursor, Valid: true},
		Limit:     int32(limit + 1),
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("invoice.Service.ListWithStatus: db: %w", err)
	}

	var nextCursor string
	if len(rows) > limit {
		rows = rows[:limit]
		nextCursor = encodeCursor(rows[len(rows)-1].CreatedAt.Time)
	}

	items := make([]InvoiceWithStatus, 0, len(rows))
	for _, inv := range rows {
		paid, err := s.q.SumPaymentsForInvoice(ctx, inv.ID)
		if err != nil {
			return ListResult{}, fmt.Errorf("invoice.Service.ListWithStatus: sum payments: %w", err)
		}
		items = append(items, InvoiceWithStatus{
			Invoice: inv,
			Status:  DeriveStatus(inv.AmountPico, paid, inv.ExpiresAt.Time),
		})
	}

	return ListResult{Items: items, NextCursor: nextCursor}, nil
}

// encodeCursor base64-encodes a timestamp as an opaque pagination cursor.
func encodeCursor(t time.Time) string {
	return base64.StdEncoding.EncodeToString([]byte(t.UTC().Format(time.RFC3339Nano)))
}

// decodeCursor decodes an opaque cursor back to a time. An empty cursor
// returns a far-future time so the first page fetches the newest invoices.
func decodeCursor(cursor string) (time.Time, error) {
	if cursor == "" {
		return time.Now().UTC().Add(time.Second), nil
	}
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid cursor encoding: %w", err)
	}
	t, err := time.Parse(time.RFC3339Nano, string(b))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid cursor timestamp: %w", err)
	}
	return t, nil
}
