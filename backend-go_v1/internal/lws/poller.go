package lws

import (
	"context"
	"strconv"
	"time"

	"server_v1/db"
	"server_v1/internal/invoice"
	"server_v1/internal/payment"
	"server_v1/internal/webhook"
)

// TxFetcher is the narrow interface Poller needs from lws.Client.
// Keeping it narrow makes the Poller testable without a real HTTP server.
type TxFetcher interface {
	GetAddressTxs(ctx context.Context, address, viewKeyHex string) ([]Tx, error)
}

// PaymentRecorder is the narrow interface Poller needs from payment.Service.
type PaymentRecorder interface {
	Record(ctx context.Context, p payment.RecordParams) (db.Payment, error)
}

// WalletQuerier is the narrow interface Poller needs from db.Querier.
// Deliberately narrow — Poller only lists wallets and invoices.
type WalletQuerier interface {
	ListAllWallets(ctx context.Context) ([]db.Wallet, error)
	ListInvoicesByWallet(ctx context.Context, walletID string) ([]db.Invoice, error)
	SumPaymentsForInvoice(ctx context.Context, invoiceID string) (int64, error)
}

// WebhookEnqueuer is the narrow interface Poller needs from webhook.Service.
// One method — Enqueue — is all the Poller ever calls.
type WebhookEnqueuer interface {
	Enqueue(ctx context.Context, p webhook.EnqueueParams) (db.Webhook, error)
}

// PollerConfig holds runtime-configurable Poller settings.
type PollerConfig struct {
	// Interval is how often the poller wakes and polls all wallets.
	// Defaults to 30 seconds if zero.
	Interval time.Duration
}

// Poller is the LWS polling goroutine. It wakes on a timer, fetches all
// registered wallet addresses from the DB, asks LWS for newly detected
// transactions, records each payment, derives the updated invoice status,
// and enqueues a webhook if the status has changed.
//
// Duplicate tx delivery is safe: payment.Service.Record returns nil, nil on
// unique-constraint violation so the status re-derivation below is skipped.
type Poller struct {
	lws     TxFetcher
	pay     PaymentRecorder
	q       WalletQuerier
	wh      WebhookEnqueuer
	cfg     PollerConfig
}

// NewPoller creates a Poller. Interval defaults to 30s when cfg.Interval is zero.
func NewPoller(
	lws TxFetcher,
	pay PaymentRecorder,
	q WalletQuerier,
	wh WebhookEnqueuer,
	cfg PollerConfig,
) *Poller {
	if cfg.Interval <= 0 {
		cfg.Interval = 30 * time.Second
	}
	return &Poller{lws: lws, pay: pay, q: q, wh: wh, cfg: cfg}
}

// Run starts the polling loop. It blocks until ctx is cancelled, then returns.
// Designed to be launched as a goroutine in main.go alongside the HTTP server.
func (p *Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(p.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.PollOnce(ctx)
		}
	}
}

// PollOnce performs one full scan across all registered wallets.
// It is exported so tests can drive the polling cycle directly without waiting
// for the ticker. Errors are swallowed per-wallet so a single bad wallet
// doesn't block others.
func (p *Poller) PollOnce(ctx context.Context) {
	wallets, err := p.q.ListAllWallets(ctx)
	if err != nil {
		return
	}
	for _, w := range wallets {
		p.pollWallet(ctx, w)
	}
}

// pollWallet fetches transactions from LWS for one wallet, records each new
// payment, and fires a webhook if the invoice status has changed.
func (p *Poller) pollWallet(ctx context.Context, w db.Wallet) {
	txs, err := p.lws.GetAddressTxs(ctx, w.Address, w.EncryptedViewKey)
	if err != nil {
		return
	}
	if len(txs) == 0 {
		return
	}

	invoices, err := p.q.ListInvoicesByWallet(ctx, w.ID)
	if err != nil {
		return
	}
	if len(invoices) == 0 {
		return
	}

	// Build a map of invoice_id → invoice for O(1) lookup.
	// The poller matches each transaction against the most-suitable open invoice
	// for this wallet. Since xmrall invoices are one-per-payment-request and
	// are keyed by wallet (not subaddress), every tx on this wallet address
	// applies to all open invoices. In practice the typical case is one open
	// invoice per wallet at a time.
	for _, tx := range txs {
		if tx.Mempool {
			// Skip unconfirmed txs — only record confirmed ones.
			continue
		}
		amountAtom, err := strconv.ParseInt(tx.TotalReceived, 10, 64)
		if err != nil || amountAtom <= 0 {
			continue
		}
		for _, inv := range invoices {
			p.applyTx(ctx, inv, tx.Hash, amountAtom)
		}
	}
}

// applyTx records one tx against one invoice and fires a webhook on status
// change. It is safe to call multiple times for the same (invoice, tx) pair —
// Record returns nil, nil on duplicate and the webhook step is skipped.
func (p *Poller) applyTx(ctx context.Context, inv db.Invoice, txHash string, amountAtom int64) {
	// Derive the status before recording this payment.
	paidBefore, err := p.q.SumPaymentsForInvoice(ctx, inv.ID)
	if err != nil {
		return
	}
	statusBefore := invoice.DeriveStatus(inv.AmountPico, paidBefore, inv.ExpiresAt.Time)

	rec, err := p.pay.Record(ctx, payment.RecordParams{
		InvoiceID:  inv.ID,
		TxID:       txHash,
		AmountAtom: amountAtom,
	})
	if err != nil {
		return
	}
	// Record returns a zero Payment on duplicate — skip webhook.
	if rec.ID == 0 {
		return
	}

	// Derive the status after recording.
	paidAfter := paidBefore + amountAtom
	statusAfter := invoice.DeriveStatus(inv.AmountPico, paidAfter, inv.ExpiresAt.Time)

	if statusAfter == statusBefore {
		return
	}

	event := statusToEvent(statusAfter)
	if event == "" {
		return
	}

	payload, err := webhook.MarshalPayload(inv.ID, event, inv.AmountPico, string(statusAfter))
	if err != nil {
		return
	}

	// ErrNoEndpoint is a non-fatal condition — the org has no webhook URL.
	_, _ = p.wh.Enqueue(ctx, webhook.EnqueueParams{
		OrgID:     inv.OrgID,
		InvoiceID: inv.ID,
		Event:     event,
		Payload:   payload,
	})
}

// statusToEvent maps an invoice status to the corresponding webhook event.
// Returns an empty string for statuses that don't trigger a webhook (pending).
func statusToEvent(s invoice.Status) webhook.Event {
	switch s {
	case invoice.StatusPaid:
		return webhook.EventPaid
	case invoice.StatusUnderpaid:
		return webhook.EventUnderpaid
	case invoice.StatusOverpaid:
		return webhook.EventOverpaid
	case invoice.StatusExpired:
		return webhook.EventExpired
	default:
		return ""
	}
}
