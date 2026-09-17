-- 000009_create_webhooks.up.sql
-- One row per invoice lifecycle event. Updated in place across retries —
-- not append-only. River manages delivery; this table tracks state.
CREATE TABLE webhooks (
    id             BIGSERIAL PRIMARY KEY,
    org_id         TEXT        NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    invoice_id     TEXT        NOT NULL,
    event          TEXT        NOT NULL,    -- paid | underpaid | overpaid | expired
    status         TEXT        NOT NULL DEFAULT 'pending',  -- pending | delivered | failed
    attempt_count  INT         NOT NULL DEFAULT 0,
    next_retry_at  TIMESTAMPTZ,
    payload        JSONB       NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
