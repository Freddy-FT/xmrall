package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server_v1/db"
	appMiddleware "server_v1/internal/middleware"
)

// buildRateLimitHandler chains RequireAPIKey → RateLimit (mem-backed) → a simple 200 OK handler.
// rpmOverride nil means no plan-level override (global default applies).
func buildRateLimitHandler(orgID string, globalRPM int, rpmOverride *int) http.Handler {
	stub := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_1", OrgID: orgID}, rpmOverride: rpmOverride}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return appMiddleware.RequireAPIKey(stub)(appMiddleware.RateLimitMem(globalRPM)(ok))
}

func doRequest(handler http.Handler) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("Authorization", "Bearer xmr_live_token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestRateLimit_HeadersPresentOnSuccess(t *testing.T) {
	handler := buildRateLimitHandler("org_abc", 60, nil)
	rec := doRequest(handler)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Limit"))
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Remaining"))
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Reset"))
}

func TestRateLimit_LimitHeaderMatchesConfiguredRPM(t *testing.T) {
	handler := buildRateLimitHandler("org_abc", 30, nil)
	rec := doRequest(handler)

	assert.Equal(t, "30", rec.Header().Get("X-RateLimit-Limit"))
}

func TestRateLimit_RemainingDecrements(t *testing.T) {
	handler := buildRateLimitHandler("org_decrement", 10, nil)

	rec1 := doRequest(handler)
	rec2 := doRequest(handler)

	r1, err := strconv.Atoi(rec1.Header().Get("X-RateLimit-Remaining"))
	require.NoError(t, err)
	r2, err := strconv.Atoi(rec2.Header().Get("X-RateLimit-Remaining"))
	require.NoError(t, err)

	assert.Equal(t, r1-1, r2, "remaining should decrement by 1 per request")
}

func TestRateLimit_429AfterLimitExceeded(t *testing.T) {
	const rpm = 3
	handler := buildRateLimitHandler("org_limited", rpm, nil)

	for i := 0; i < rpm; i++ {
		rec := doRequest(handler)
		assert.Equal(t, http.StatusOK, rec.Code, "request %d should succeed", i+1)
	}

	rec := doRequest(handler)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
}

func TestRateLimit_429HasRetryAfterHeader(t *testing.T) {
	const rpm = 2
	handler := buildRateLimitHandler("org_retry", rpm, nil)

	for i := 0; i < rpm; i++ {
		doRequest(handler)
	}

	rec := doRequest(handler)
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	retryAfter := rec.Header().Get("Retry-After")
	require.NotEmpty(t, retryAfter, "Retry-After header must be present on 429")

	val, err := strconv.Atoi(retryAfter)
	require.NoError(t, err)
	assert.Greater(t, val, 0, "Retry-After must be positive")
}

func TestRateLimit_429HasRateLimitHeadersAndErrorEnvelope(t *testing.T) {
	const rpm = 1
	handler := buildRateLimitHandler("org_envelope", rpm, nil)

	doRequest(handler)
	rec := doRequest(handler)

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Limit"))
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Reset"))

	var body map[string]any
	err := json.NewDecoder(rec.Body).Decode(&body)
	require.NoError(t, err)

	errObj, ok := body["error"].(map[string]any)
	require.True(t, ok, "response body must have an 'error' object")
	assert.Equal(t, "rate_limited", errObj["code"])
	assert.NotEmpty(t, errObj["message"])
}

func TestRateLimit_ResetIsInFuture(t *testing.T) {
	handler := buildRateLimitHandler("org_reset", 60, nil)
	rec := doRequest(handler)

	resetStr := rec.Header().Get("X-RateLimit-Reset")
	require.NotEmpty(t, resetStr)

	resetUnix, err := strconv.ParseInt(resetStr, 10, 64)
	require.NoError(t, err)

	resetAt := time.Unix(resetUnix, 0)
	assert.True(t, resetAt.After(time.Now()), "X-RateLimit-Reset must be in the future")
}

func TestRateLimit_PerOrgIsolation(t *testing.T) {
	const rpm = 2
	stubA := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_a", OrgID: "org_a"}}
	stubB := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_b", OrgID: "org_b"}}
	rateLimitMW := appMiddleware.RateLimitMem(rpm)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	handlerA := appMiddleware.RequireAPIKey(stubA)(rateLimitMW(ok))
	handlerB := appMiddleware.RequireAPIKey(stubB)(rateLimitMW(ok))

	// Exhaust org_a
	for i := 0; i < rpm; i++ {
		doRequest(handlerA)
	}
	recA := doRequest(handlerA)
	assert.Equal(t, http.StatusTooManyRequests, recA.Code, "org_a should be rate limited")

	// org_b should be unaffected
	recB := doRequest(handlerB)
	assert.Equal(t, http.StatusOK, recB.Code, "org_b should not be affected by org_a's limit")
}

func TestRateLimit_SharedCounterEnforcesAcrossInstances(t *testing.T) {
	const rpm = 4
	stub := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_1", OrgID: "org_shared"}}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	// Two middleware instances sharing one counter — analogous to two instances
	// pointing at the same Redis.
	shared := appMiddleware.NewMemCounter()
	mw1 := appMiddleware.RateLimitWithCounter(rpm, shared)
	mw2 := appMiddleware.RateLimitWithCounter(rpm, shared)

	handler1 := appMiddleware.RequireAPIKey(stub)(mw1(ok))
	handler2 := appMiddleware.RequireAPIKey(stub)(mw2(ok))

	// Send rpm/2 requests through each instance — total = rpm, all should pass.
	half := rpm / 2
	for i := 0; i < half; i++ {
		rec := doRequest(handler1)
		assert.Equal(t, http.StatusOK, rec.Code, "instance 1 request %d should succeed", i+1)
	}
	for i := 0; i < half; i++ {
		rec := doRequest(handler2)
		assert.Equal(t, http.StatusOK, rec.Code, "instance 2 request %d should succeed", i+1)
	}

	// One more request through either instance must be rejected — the shared
	// counter has reached the limit even though neither instance alone hit it.
	rec1 := doRequest(handler1)
	rec2 := doRequest(handler2)
	assert.Equal(t, http.StatusTooManyRequests, rec1.Code, "instance 1 should be rate limited after shared limit reached")
	assert.Equal(t, http.StatusTooManyRequests, rec2.Code, "instance 2 should be rate limited after shared limit reached")
}

// TestRateLimit_PerOrgLimitOverride verifies that two orgs with different plan
// limits are throttled at their own thresholds and not each other's.
func TestRateLimit_PerOrgLimitOverride(t *testing.T) {
	const globalRPM = 100 // high global default — should not be the effective limit

	lowRPM := 2
	highRPM := 5

	stubLow := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_low", OrgID: "org_low"}, rpmOverride: &lowRPM}
	stubHigh := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_high", OrgID: "org_high"}, rpmOverride: &highRPM}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	shared := appMiddleware.NewMemCounter()
	mwLow := appMiddleware.RequireAPIKey(stubLow)(appMiddleware.RateLimitWithCounter(globalRPM, shared)(ok))
	mwHigh := appMiddleware.RequireAPIKey(stubHigh)(appMiddleware.RateLimitWithCounter(globalRPM, shared)(ok))

	// Exhaust org_low at its lower ceiling
	for i := 0; i < lowRPM; i++ {
		rec := doRequest(mwLow)
		assert.Equal(t, http.StatusOK, rec.Code, "low-tier org request %d should succeed", i+1)
	}
	recLow := doRequest(mwLow)
	assert.Equal(t, http.StatusTooManyRequests, recLow.Code, "low-tier org should be rate limited at its own ceiling")

	// org_high still has capacity (its own counter is separate)
	for i := 0; i < highRPM; i++ {
		rec := doRequest(mwHigh)
		assert.Equal(t, http.StatusOK, rec.Code, "high-tier org request %d should succeed", i+1)
	}
	recHigh := doRequest(mwHigh)
	assert.Equal(t, http.StatusTooManyRequests, recHigh.Code, "high-tier org should be limited at its higher ceiling")

	// Verify X-RateLimit-Limit headers reflect each org's own ceiling
	stubLow2 := &stubAPIKeyService{key: db.ApiKey{ID: "apikey_low2", OrgID: "org_low2"}, rpmOverride: &lowRPM}
	mwLow2 := appMiddleware.RequireAPIKey(stubLow2)(appMiddleware.RateLimitWithCounter(globalRPM, appMiddleware.NewMemCounter())(ok))
	rec := doRequest(mwLow2)
	assert.Equal(t, strconv.Itoa(lowRPM), rec.Header().Get("X-RateLimit-Limit"), "X-RateLimit-Limit must reflect org override, not global")
}
