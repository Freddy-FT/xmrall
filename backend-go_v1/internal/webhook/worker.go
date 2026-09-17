package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"server_v1/db"
)

// maxAttempts is the total number of delivery attempts before River gives up.
// Attempts: 1 (immediate) + 6 retries = 7 total.
const maxAttempts = 7

// retryDelays defines the gap before each retry attempt.
// Index i is the delay before attempt i+2 (the second attempt onward).
// Schedule: 5s → 30s → 2min → 10min → 30min → 2h → 8h
var retryDelays = []time.Duration{
	5 * time.Second,
	30 * time.Second,
	2 * time.Minute,
	10 * time.Minute,
	30 * time.Minute,
	2 * time.Hour,
	8 * time.Hour,
}

// DeliveryArgs is the River job payload for one webhook delivery attempt.
type DeliveryArgs struct {
	WebhookID int64 `json:"webhook_id"`
}

func (DeliveryArgs) Kind() string { return "webhook_delivery" }

// DeliveryWorker is the River worker that POSTs a webhook to the merchant
// endpoint and updates the Webhook row in place.
type DeliveryWorker struct {
	river.WorkerDefaults[DeliveryArgs]
	q      db.Querier
	client *http.Client
}

// NewDeliveryWorker creates a DeliveryWorker. httpClient may be nil, in
// which case http.DefaultClient is used.
func NewDeliveryWorker(q db.Querier, httpClient *http.Client) *DeliveryWorker {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &DeliveryWorker{q: q, client: httpClient}
}

// NextRetry returns the scheduled time for the next attempt following a
// failure, implementing the custom retry schedule. River calls this after a
// failed Work; job.Attempt is already incremented by then.
func (w *DeliveryWorker) NextRetry(job *river.Job[DeliveryArgs]) time.Time {
	// job.Attempt is 1-indexed after the first run.
	// Attempt 1 failed → retryDelays[0] (5s).
	// Attempt 7 failed → no further retries (MaxAttempts limit reached).
	idx := job.Attempt - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(retryDelays) {
		return time.Now().Add(8 * time.Hour)
	}
	return time.Now().Add(retryDelays[idx])
}

// Work executes one delivery attempt. On non-2xx it returns an error so
// River schedules a retry. On success it marks the Webhook row as delivered.
func (w *DeliveryWorker) Work(ctx context.Context, job *river.Job[DeliveryArgs]) error {
	wh, err := w.q.GetWebhook(ctx, job.Args.WebhookID)
	if err != nil {
		return fmt.Errorf("webhook.DeliveryWorker: get webhook %d: %w", job.Args.WebhookID, err)
	}

	org, err := w.q.GetOrganisation(ctx, wh.OrgID)
	if err != nil {
		return fmt.Errorf("webhook.DeliveryWorker: get org %s: %w", wh.OrgID, err)
	}

	sig := signPayload(org.WebhookSecret, wh.Payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, org.WebhookUrl, bytes.NewReader(wh.Payload))
	if err != nil {
		return fmt.Errorf("webhook.DeliveryWorker: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-XMRAll-Signature", "sha256="+sig)
	req.Header.Set("X-XMRAll-Event", wh.Event)

	resp, err := w.client.Do(req)
	if err != nil {
		return w.recordAttempt(ctx, wh, job.Attempt, "pending", job)
	}
	resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if _, dbErr := w.q.UpdateWebhookAttempt(ctx, db.UpdateWebhookAttemptParams{
			ID:           wh.ID,
			AttemptCount: int32(job.Attempt),
			Status:       "delivered",
			NextRetryAt:  pgtype.Timestamptz{Valid: false},
		}); dbErr != nil {
			slog.Error("webhook: failed to mark webhook delivered", "id", wh.ID, "err", dbErr)
		}
		return nil
	}

	// Non-2xx: update state and return an error so River retries.
	return w.recordAttempt(ctx, wh, job.Attempt, "pending", job)
}

// recordAttempt persists the attempt state before returning the error that
// triggers River's retry logic.
func (w *DeliveryWorker) recordAttempt(
	ctx context.Context,
	wh db.Webhook,
	attempt int,
	status string,
	job *river.Job[DeliveryArgs],
) error {
	nextAt := w.NextRetry(job)
	finalStatus := status
	if attempt >= maxAttempts {
		finalStatus = "failed"
		nextAt = time.Time{}
	}

	var nextRetryAt pgtype.Timestamptz
	if !nextAt.IsZero() {
		nextRetryAt = pgtype.Timestamptz{Time: nextAt, Valid: true}
	}

	if _, dbErr := w.q.UpdateWebhookAttempt(ctx, db.UpdateWebhookAttemptParams{
		ID:           wh.ID,
		AttemptCount: int32(attempt),
		Status:       finalStatus,
		NextRetryAt:  nextRetryAt,
	}); dbErr != nil {
		slog.Error("webhook: failed to update attempt", "id", wh.ID, "err", dbErr)
	}

	return fmt.Errorf("webhook delivery attempt %d failed", attempt)
}

// signPayload returns hex(HMAC-SHA256(secret, body)).
func signPayload(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
