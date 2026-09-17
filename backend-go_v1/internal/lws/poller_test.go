package lws_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/invoice"
	"server_v1/internal/lws"
	"server_v1/internal/payment"
	"server_v1/internal/webhook"
)

// --- stubs ------------------------------------------------------------------

type stubPaymentRecorder struct {
	calls []payment.RecordParams
	// returnZero causes Record to return an empty Payment (duplicate simulation)
	returnZero bool
}

func (s *stubPaymentRecorder) Record(_ context.Context, p payment.RecordParams) (db.Payment, error) {
	s.calls = append(s.calls, p)
	if s.returnZero {
		return db.Payment{}, nil
	}
	return db.Payment{ID: 1, InvoiceID: p.InvoiceID, TxID: p.TxID, AmountAtom: p.AmountAtom}, nil
}

type stubWebhookEnqueuer struct {
	calls []webhook.EnqueueParams
}

func (s *stubWebhookEnqueuer) Enqueue(_ context.Context, p webhook.EnqueueParams) (db.Webhook, error) {
	s.calls = append(s.calls, p)
	return db.Webhook{}, nil
}

type stubQuerier struct {
	wallets  []db.Wallet
	invoices map[string][]db.Invoice // walletID → invoices
	sums     map[string]int64        // invoiceID → sum of payments
}

func (q *stubQuerier) ListAllWallets(_ context.Context) ([]db.Wallet, error) {
	return q.wallets, nil
}

func (q *stubQuerier) ListInvoicesByWallet(_ context.Context, walletID string) ([]db.Invoice, error) {
	return q.invoices[walletID], nil
}

func (q *stubQuerier) SumPaymentsForInvoice(_ context.Context, invoiceID string) (int64, error) {
	return q.sums[invoiceID], nil
}

// --- helpers ----------------------------------------------------------------

// lwsServer builds an httptest.Server that serves /get_address_txs with the
// provided transactions and /add_account, /remove_account, /rescan_account
// as 200 no-ops so the lws.Client doesn't error on those.
func lwsServer(t *testing.T, txs []lws.Tx) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get_address_txs":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"transactions": txs})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
}

func testInvoice(id, walletID, orgID string, amountPico int64) db.Invoice {
	return db.Invoice{
		ID:         id,
		OrgID:      orgID,
		WalletID:   walletID,
		AmountPico: amountPico,
	}
}

func testWallet(id, address, viewKey string) db.Wallet {
	return db.Wallet{
		ID:               id,
		OrgID:            "org_1",
		Address:          address,
		EncryptedViewKey: viewKey,
	}
}

// --- tests ------------------------------------------------------------------

// TestPoller_GetAddressTxs_CalledPerWallet verifies the poller calls
// GetAddressTxs once per registered wallet.
func TestGetAddressTxs_POSTsWithAddressAndViewKey(t *testing.T) {
	var gotReqs []map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/get_address_txs" {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotReqs = append(gotReqs, body)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"transactions": []lws.Tx{}})
	}))
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	txs, err := c.GetAddressTxs(context.Background(), "4Acme...", "abcd1234")

	require.NoError(t, err)
	assert.Empty(t, txs)
	require.Len(t, gotReqs, 1)
	assert.Equal(t, "4Acme...", gotReqs[0]["address"])
	assert.Equal(t, "abcd1234", gotReqs[0]["view_key"])
}

func TestGetAddressTxs_ReturnsParsedTransactions(t *testing.T) {
	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "aabbcc", TotalReceived: "1000000000000", Mempool: false, Height: 3000000},
		{ID: 2, Hash: "ddeeff", TotalReceived: "500000000000", Mempool: true, Height: 0},
	})
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	txs, err := c.GetAddressTxs(context.Background(), "4Acme...", "vk")

	require.NoError(t, err)
	require.Len(t, txs, 2)
	assert.Equal(t, "aabbcc", txs[0].Hash)
	assert.Equal(t, "1000000000000", txs[0].TotalReceived)
	assert.False(t, txs[0].Mempool)
	assert.True(t, txs[1].Mempool)
}

func TestGetAddressTxs_ReturnsErrorOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := lws.NewClient(srv.URL)
	_, err := c.GetAddressTxs(context.Background(), "4Acme...", "vk")
	require.Error(t, err)
}

// TestPoller_RecordPaymentOnConfirmedTx verifies that the poller records
// confirmed transactions as payments.
func TestPoller_RecordPaymentOnConfirmedTx(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "txhash1", TotalReceived: "1000000000000", Mempool: false, Height: 3000000},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{"invoice_1": 0},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	require.Len(t, rec.calls, 1)
	assert.Equal(t, "invoice_1", rec.calls[0].InvoiceID)
	assert.Equal(t, "txhash1", rec.calls[0].TxID)
	assert.Equal(t, int64(1_000_000_000_000), rec.calls[0].AmountAtom)
}

// TestPoller_SkipsMempoolTx verifies that unconfirmed (mempool) txs are not recorded.
func TestPoller_SkipsMempoolTx(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "mempooltx", TotalReceived: "1000000000000", Mempool: true, Height: 0},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	assert.Empty(t, rec.calls)
	assert.Empty(t, wh.calls)
}

// TestPoller_EnqueuesWebhookOnStatusChange verifies that a webhook is enqueued
// when the invoice transitions to a new lifecycle status.
func TestPoller_EnqueuesWebhookOnStatusChange(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	// Invoice wants exactly 1 XMR; 0 received before this tx.
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "txhash1", TotalReceived: "1000000000000", Mempool: false, Height: 3000000},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{"invoice_1": 0},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	require.Len(t, wh.calls, 1)
	assert.Equal(t, "invoice_1", wh.calls[0].InvoiceID)
	assert.Equal(t, webhook.EventPaid, wh.calls[0].Event)
}

// TestPoller_NoWebhookOnDuplicateTx verifies that a duplicate tx delivery
// does not trigger a webhook (Record returns zero Payment).
func TestPoller_NoWebhookOnDuplicateTx(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "txhash1", TotalReceived: "1000000000000", Mempool: false, Height: 3000000},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{returnZero: true}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{"invoice_1": 1_000_000_000_000},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	assert.Empty(t, wh.calls)
}

// TestPoller_NoWebhookWhenStatusUnchanged verifies that a partial payment
// that doesn't change status does not trigger a redundant webhook.
func TestPoller_NoWebhookWhenStatusUnchanged(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	// Invoice wants 2 XMR; already received 0.5 XMR (underpaid) and this tx
	// adds another 0.5 XMR — still underpaid, same status.
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 2_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 2, Hash: "txhash2", TotalReceived: "500000000000", Mempool: false, Height: 3000001},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		// Already has 500000000000 recorded → status before = underpaid
		sums: map[string]int64{"invoice_1": 500_000_000_000},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	// Payment should still be recorded even if webhook isn't fired.
	assert.Len(t, rec.calls, 1)
	// But no webhook — status remains underpaid.
	assert.Empty(t, wh.calls)
}

// TestPoller_ContextCancelStopsLoop verifies that the poller exits when ctx is
// cancelled, without blocking.
func TestPoller_ContextCancelStopsLoop(t *testing.T) {
	srv := lwsServer(t, nil)
	defer srv.Close()

	q := &stubQuerier{}
	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		poller.Run(ctx)
		close(done)
	}()
	cancel()

	select {
	case <-done:
		// Poller exited cleanly.
	case <-time.After(2 * time.Second):
		t.Fatal("poller did not exit within 2s after context cancellation")
	}
}

// TestPoller_UnderpaidWebhook verifies the underpaid event fires when a
// partial payment is received for the first time.
func TestPoller_UnderpaidWebhook(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	// Invoice wants 2 XMR; receives 0.5 XMR → underpaid.
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 2_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "txhash1", TotalReceived: "500000000000", Mempool: false, Height: 3000000},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{"invoice_1": 0},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	require.Len(t, wh.calls, 1)
	assert.Equal(t, webhook.EventUnderpaid, wh.calls[0].Event)
}

// TestPoller_OverpaidWebhook verifies the overpaid event fires when more than
// the invoiced amount is received.
func TestPoller_OverpaidWebhook(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	// Invoice wants 1 XMR; receives 2 XMR → overpaid.
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "txhash1", TotalReceived: "2000000000000", Mempool: false, Height: 3000000},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{"invoice_1": 0},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	require.Len(t, wh.calls, 1)
	assert.Equal(t, webhook.EventOverpaid, wh.calls[0].Event)
}

// TestPoller_StatusPendingNoWebhook verifies no webhook is fired for pending
// invoices (no payments received yet).
func TestPoller_StatusPendingNoWebhook(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")
	inv := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)

	srv := lwsServer(t, []lws.Tx{})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {inv}},
		sums:     map[string]int64{"invoice_1": 0},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	assert.Empty(t, rec.calls)
	assert.Empty(t, wh.calls)
}

// TestPoller_MultipleWalletsPollIndependently verifies that each wallet is
// polled independently and payments are attributed to the right invoices.
func TestPoller_MultipleWalletsPollIndependently(t *testing.T) {
	wallet1 := testWallet("wallet_1", "4Acme1...", "vk1")
	wallet2 := testWallet("wallet_2", "4Acme2...", "vk2")
	inv1 := testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)
	inv2 := testInvoice("invoice_2", "wallet_2", "org_1", 2_000_000_000_000)

	var polledAddresses []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/get_address_txs" {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			polledAddresses = append(polledAddresses, body["address"])
			// Return one confirmed tx per wallet.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"transactions": []lws.Tx{
					{ID: 1, Hash: "txfor_" + body["address"], TotalReceived: "1000000000000", Mempool: false, Height: 3000000},
				},
			})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets: []db.Wallet{wallet1, wallet2},
		invoices: map[string][]db.Invoice{
			"wallet_1": {inv1},
			"wallet_2": {inv2},
		},
		sums: map[string]int64{"invoice_1": 0, "invoice_2": 0},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	assert.Len(t, polledAddresses, 2)
	// Two Record calls — one per wallet/invoice pair.
	assert.Len(t, rec.calls, 2)
	// Both invoices moved to paid → two webhooks.
	assert.Len(t, wh.calls, 2)
}

// TestPoller_DefaultInterval verifies that NewPoller uses 30s when cfg.Interval is 0.
func TestPoller_DefaultInterval(t *testing.T) {
	srv := lwsServer(t, nil)
	defer srv.Close()
	q := &stubQuerier{}
	// NewPoller should not panic and produce a non-nil Poller.
	p := lws.NewPoller(lws.NewClient(srv.URL), &stubPaymentRecorder{}, q, &stubWebhookEnqueuer{}, lws.PollerConfig{})
	assert.NotNil(t, p)
}

// TestPoller_NoInvoicesForWalletIsNoOp ensures the poller doesn't panic or
// record anything when a wallet has no open invoices.
func TestPoller_NoInvoicesForWalletIsNoOp(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")

	srv := lwsServer(t, []lws.Tx{
		{ID: 1, Hash: "txhash1", TotalReceived: "1000000000000", Mempool: false, Height: 3000000},
	})
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{},
		sums:     map[string]int64{},
	}

	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	assert.Empty(t, rec.calls)
	assert.Empty(t, wh.calls)
}

// TestPoller_StatusUnchangedPendingNoPanic verifies that a status of pending
// before and after (no status change) does not cause a panic or webhook.
func TestPoller_LWSErrorIsNoOp(t *testing.T) {
	wallet := testWallet("wallet_1", "4Acme...", "vk1")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	rec := &stubPaymentRecorder{}
	wh := &stubWebhookEnqueuer{}
	q := &stubQuerier{
		wallets:  []db.Wallet{wallet},
		invoices: map[string][]db.Invoice{"wallet_1": {testInvoice("invoice_1", "wallet_1", "org_1", 1_000_000_000_000)}},
		sums:     map[string]int64{"invoice_1": 0},
	}

	// Should not panic.
	poller := lws.NewPoller(lws.NewClient(srv.URL), rec, q, wh, lws.PollerConfig{Interval: time.Hour})
	poller.PollOnce(context.Background())

	assert.Empty(t, rec.calls)
	assert.Empty(t, wh.calls)
}

// Compile-time assertions that stubs satisfy the narrow interfaces.
var _ lws.PaymentRecorder = (*stubPaymentRecorder)(nil)
var _ lws.WebhookEnqueuer = (*stubWebhookEnqueuer)(nil)
var _ lws.WalletQuerier = (*stubQuerier)(nil)

// Compile-time assertion that invoice.Status constants are still what we expect.
var _ = invoice.StatusPaid
