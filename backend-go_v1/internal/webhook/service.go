// Package webhook handles lifecycle event delivery to merchant endpoints.
//
// Service.Enqueue inserts a Webhook row and enqueues the River delivery job
// in the same Postgres transaction — the transactional guarantee is the whole
// reason River is used (D3). If either step fails, neither commits.
//
// DeliveryWorker (in worker.go) is the River worker that POSTs the signed
// payload. It updates the Webhook row in place on each attempt.
package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"server_v1/db"
)

// ErrNoEndpoint is returned when an org has no webhook_url configured.
var ErrNoEndpoint = errors.New("webhook: organisation has no webhook endpoint configured")

// Event represents a lifecycle transition for an Invoice.
type Event string

const (
	EventPaid      Event = "paid"
	EventUnderpaid Event = "underpaid"
	EventOverpaid  Event = "overpaid"
	EventExpired   Event = "expired"
)

// EnqueueParams carries the data required to enqueue one webhook delivery.
type EnqueueParams struct {
	OrgID     string
	InvoiceID string
	Event     Event
	// Payload is the JSON body that will be POSTed to the merchant endpoint.
	// The caller (typically invoice.Service or payment.Service) assembles this.
	Payload []byte
}

// TxBeginner abstracts pgxpool.Pool so tests can inject a controlled
// transaction. *pgxpool.Pool satisfies this interface.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// RiverInserter abstracts river.Client for the single InsertTx call this
// service needs. The concrete *river.Client[pgx.Tx] satisfies this.
type RiverInserter interface {
	InsertTx(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// Service handles Webhook enqueueing. It owns the transactional boundary
// between the webhooks table insert and the River job insert.
type Service struct {
	pool   TxBeginner
	q      db.Querier
	river  RiverInserter
}

func NewService(pool TxBeginner, q db.Querier, riverClient RiverInserter) *Service {
	return &Service{pool: pool, q: q, river: riverClient}
}

// Enqueue persists a Webhook row and enqueues a River delivery job in the
// same Postgres transaction. Returns ErrNoEndpoint if the org has no webhook
// URL configured.
func (s *Service) Enqueue(ctx context.Context, p EnqueueParams) (db.Webhook, error) {
	org, err := s.q.GetOrganisation(ctx, p.OrgID)
	if err != nil {
		return db.Webhook{}, fmt.Errorf("webhook.Service.Enqueue: get org: %w", err)
	}
	if org.WebhookUrl == "" {
		return db.Webhook{}, ErrNoEndpoint
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return db.Webhook{}, fmt.Errorf("webhook.Service.Enqueue: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	wh, err := withTx(s.q, tx).CreateWebhook(ctx, db.CreateWebhookParams{
		OrgID:     p.OrgID,
		InvoiceID: p.InvoiceID,
		Event:     string(p.Event),
		Payload:   p.Payload,
	})
	if err != nil {
		return db.Webhook{}, fmt.Errorf("webhook.Service.Enqueue: db: %w", err)
	}

	if _, err := s.river.InsertTx(ctx, tx, DeliveryArgs{WebhookID: wh.ID}, &river.InsertOpts{
		MaxAttempts: maxAttempts,
	}); err != nil {
		return db.Webhook{}, fmt.Errorf("webhook.Service.Enqueue: river enqueue: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return db.Webhook{}, fmt.Errorf("webhook.Service.Enqueue: commit: %w", err)
	}

	return wh, nil
}

// WithTx returns a db.Querier scoped to tx, for use within a transaction.
// This is a thin shim on *db.Queries so we can call it from within Enqueue
// without coupling to the concrete type outside this package.
func withTx(q db.Querier, tx pgx.Tx) db.Querier {
	// db.Queries implements WithTx; we need the concrete type here.
	// This cast is safe because the only production implementation of
	// db.Querier that ever reaches this code path is *db.Queries.
	type txer interface {
		WithTx(pgx.Tx) *db.Queries
	}
	if t, ok := q.(txer); ok {
		return t.WithTx(tx)
	}
	// In tests, q is a fake — WithTx is a no-op since fakes ignore tx.
	return q
}

// MarshalPayload marshals an invoice lifecycle event payload for delivery.
// Keeping serialisation in this package ensures callers don't assemble the
// wire format themselves.
func MarshalPayload(invoiceID string, event Event, amountPico int64, status string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"invoice_id": invoiceID,
		"event":      string(event),
		"amount":     amountPico,
		"status":     status,
	})
}
