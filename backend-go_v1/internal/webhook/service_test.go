package webhook_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	"server_v1/internal/testutil"
	"server_v1/internal/webhook"
)

// ---------------------------------------------------------------------------
// Fakes — DB
// ---------------------------------------------------------------------------

type fakeQuerier struct {
	testutil.FakeQuerier
	webhooks      map[int64]db.Webhook
	orgs          map[string]db.Organisation
	nextWebhookID int64
}

func newFakeQuerier() *fakeQuerier {
	return &fakeQuerier{
		webhooks:      make(map[int64]db.Webhook),
		orgs:          make(map[string]db.Organisation),
		nextWebhookID: 1,
	}
}

func (f *fakeQuerier) addOrg(id, url, secret string) {
	f.orgs[id] = db.Organisation{
		ID:            id,
		Name:          "Test Org",
		WebhookUrl:    url,
		WebhookSecret: secret,
		CreatedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}

func (f *fakeQuerier) GetOrganisation(_ context.Context, id string) (db.Organisation, error) {
	if o, ok := f.orgs[id]; ok {
		return o, nil
	}
	return db.Organisation{}, pgx.ErrNoRows
}

func (f *fakeQuerier) CreateWebhook(_ context.Context, arg db.CreateWebhookParams) (db.Webhook, error) {
	id := f.nextWebhookID
	f.nextWebhookID++
	wh := db.Webhook{
		ID:        id,
		OrgID:     arg.OrgID,
		InvoiceID: arg.InvoiceID,
		Event:     arg.Event,
		Status:    "pending",
		Payload:   arg.Payload,
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	f.webhooks[id] = wh
	return wh, nil
}

func (f *fakeQuerier) GetWebhook(_ context.Context, id int64) (db.Webhook, error) {
	if wh, ok := f.webhooks[id]; ok {
		return wh, nil
	}
	return db.Webhook{}, pgx.ErrNoRows
}

func (f *fakeQuerier) UpdateWebhookAttempt(_ context.Context, arg db.UpdateWebhookAttemptParams) (db.Webhook, error) {
	wh, ok := f.webhooks[arg.ID]
	if !ok {
		return db.Webhook{}, pgx.ErrNoRows
	}
	wh.AttemptCount = arg.AttemptCount
	wh.Status = arg.Status
	wh.NextRetryAt = arg.NextRetryAt
	f.webhooks[arg.ID] = wh
	return wh, nil
}

// ---------------------------------------------------------------------------
// Fakes — TxBeginner
// ---------------------------------------------------------------------------

type fakeTxBeginner struct{}

func (f *fakeTxBeginner) Begin(_ context.Context) (pgx.Tx, error) {
	return &fakeTx{}, nil
}

// fakeTx satisfies pgx.Tx with no-op implementations.
type fakeTx struct{}

func (f *fakeTx) Begin(_ context.Context) (pgx.Tx, error)                { return f, nil }
func (f *fakeTx) Commit(_ context.Context) error                          { return nil }
func (f *fakeTx) Rollback(_ context.Context) error                        { return nil }
func (f *fakeTx) Conn() *pgx.Conn                                         { return nil }
func (f *fakeTx) LargeObjects() pgx.LargeObjects                          { return pgx.LargeObjects{} }
func (f *fakeTx) SendBatch(_ context.Context, _ *pgx.Batch) pgx.BatchResults { return nil }
func (f *fakeTx) Exec(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (f *fakeTx) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error)    { return nil, nil }
func (f *fakeTx) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row           { return nil }
func (f *fakeTx) CopyFrom(_ context.Context, _ pgx.Identifier, _ []string, _ pgx.CopyFromSource) (int64, error) {
	return 0, nil
}
func (f *fakeTx) Prepare(_ context.Context, _, _ string) (*pgconn.StatementDescription, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Fakes — River inserter
// ---------------------------------------------------------------------------

type fakeRiverInserter struct {
	insertedArgs []river.JobArgs
	forceErr     error
}

func (f *fakeRiverInserter) InsertTx(_ context.Context, _ pgx.Tx, args river.JobArgs, _ *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	if f.forceErr != nil {
		return nil, f.forceErr
	}
	f.insertedArgs = append(f.insertedArgs, args)
	return &rivertype.JobInsertResult{}, nil
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

func makeJob(webhookID int64, attempt int) *river.Job[webhook.DeliveryArgs] {
	return &river.Job[webhook.DeliveryArgs]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: 7},
		Args:   webhook.DeliveryArgs{WebhookID: webhookID},
	}
}

func expectedSig(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// ---------------------------------------------------------------------------
// Service tests
// ---------------------------------------------------------------------------

func TestEnqueue_CreatesWebhookAndEnqueuesJob(t *testing.T) {
	fq := newFakeQuerier()
	fq.addOrg("org_1", "https://example.com/wh", "secret")
	ri := &fakeRiverInserter{}
	svc := webhook.NewService(&fakeTxBeginner{}, fq, ri)

	payload, _ := webhook.MarshalPayload("invoice_1", webhook.EventPaid, 1000, "paid")
	wh, err := svc.Enqueue(context.Background(), webhook.EnqueueParams{
		OrgID:     "org_1",
		InvoiceID: "invoice_1",
		Event:     webhook.EventPaid,
		Payload:   payload,
	})

	require.NoError(t, err)
	assert.Equal(t, "invoice_1", wh.InvoiceID)
	assert.Equal(t, "paid", wh.Event)
	require.Len(t, ri.insertedArgs, 1, "expected exactly one River job enqueued")
}

func TestEnqueue_ReturnsErrNoEndpoint_WhenOrgHasNoURL(t *testing.T) {
	fq := newFakeQuerier()
	fq.addOrg("org_1", "", "")
	ri := &fakeRiverInserter{}
	svc := webhook.NewService(&fakeTxBeginner{}, fq, ri)

	_, err := svc.Enqueue(context.Background(), webhook.EnqueueParams{
		OrgID: "org_1", InvoiceID: "invoice_1", Event: webhook.EventPaid, Payload: []byte(`{}`),
	})

	require.ErrorIs(t, err, webhook.ErrNoEndpoint)
	assert.Empty(t, ri.insertedArgs, "no River job should be enqueued when org has no URL")
}

// ---------------------------------------------------------------------------
// Worker tests
// ---------------------------------------------------------------------------

func TestDeliveryWorker_SuccessfulDelivery(t *testing.T) {
	secret := "mysecret"
	payload := []byte(`{"invoice_id":"invoice_1"}`)

	var receivedSig, receivedEvent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSig = r.Header.Get("X-XMRAll-Signature")
		receivedEvent = r.Header.Get("X-XMRAll-Event")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	fq := newFakeQuerier()
	fq.addOrg("org_1", srv.URL, secret)
	fq.CreateWebhook(context.Background(), db.CreateWebhookParams{
		OrgID: "org_1", InvoiceID: "invoice_1", Event: "paid", Payload: payload,
	})

	w := webhook.NewDeliveryWorker(fq, srv.Client())
	err := w.Work(context.Background(), makeJob(1, 1))

	require.NoError(t, err)
	assert.Equal(t, expectedSig(secret, payload), receivedSig)
	assert.Equal(t, "paid", receivedEvent)
	assert.Equal(t, "delivered", fq.webhooks[1].Status)
}

func TestDeliveryWorker_Non2xxTriggersRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	fq := newFakeQuerier()
	fq.addOrg("org_1", srv.URL, "secret")
	payload := []byte(`{"invoice_id":"invoice_2"}`)
	fq.CreateWebhook(context.Background(), db.CreateWebhookParams{
		OrgID: "org_1", InvoiceID: "invoice_2", Event: "paid", Payload: payload,
	})

	w := webhook.NewDeliveryWorker(fq, srv.Client())
	err := w.Work(context.Background(), makeJob(1, 1))

	require.Error(t, err, "non-2xx should return an error so River retries")
	assert.Equal(t, "pending", fq.webhooks[1].Status, "status stays pending before max attempts")
	assert.EqualValues(t, 1, fq.webhooks[1].AttemptCount)
}

func TestDeliveryWorker_7thFailureMarksFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	fq := newFakeQuerier()
	fq.addOrg("org_1", srv.URL, "secret")
	payload := []byte(`{"invoice_id":"invoice_3"}`)
	fq.CreateWebhook(context.Background(), db.CreateWebhookParams{
		OrgID: "org_1", InvoiceID: "invoice_3", Event: "expired", Payload: payload,
	})

	w := webhook.NewDeliveryWorker(fq, srv.Client())
	// Simulate the 7th attempt (maxAttempts = 7)
	err := w.Work(context.Background(), makeJob(1, 7))

	require.Error(t, err)
	assert.Equal(t, "failed", fq.webhooks[1].Status, "status must be 'failed' after max attempts")
	assert.False(t, fq.webhooks[1].NextRetryAt.Valid, "next_retry_at must be null after max attempts")
}

func TestDeliveryWorker_NetworkErrorTriggersRetry(t *testing.T) {
	// Point at a port nothing is listening on.
	fq := newFakeQuerier()
	fq.addOrg("org_1", "http://127.0.0.1:1", "secret")
	payload := []byte(`{"invoice_id":"invoice_4"}`)
	fq.CreateWebhook(context.Background(), db.CreateWebhookParams{
		OrgID: "org_1", InvoiceID: "invoice_4", Event: "paid", Payload: payload,
	})

	w := webhook.NewDeliveryWorker(fq, &http.Client{Timeout: 500 * time.Millisecond})
	err := w.Work(context.Background(), makeJob(1, 1))

	require.Error(t, err, "network error should return an error so River retries")
}
