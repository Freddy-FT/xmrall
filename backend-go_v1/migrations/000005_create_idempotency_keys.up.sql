-- 000005_create_idempotency_keys.up.sql
CREATE TABLE idempotency_keys (
    id              TEXT        PRIMARY KEY,
    org_id          TEXT        NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    idempotency_key TEXT        NOT NULL,
    request_hash    TEXT        NOT NULL,
    invoice_id      TEXT        NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (org_id, idempotency_key)
);
