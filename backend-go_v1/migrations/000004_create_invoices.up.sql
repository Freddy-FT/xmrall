-- 000004_create_invoices.up.sql
CREATE TABLE invoices (
    id          TEXT        PRIMARY KEY,
    org_id      TEXT        NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    wallet_id   TEXT        NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    amount_pico BIGINT      NOT NULL,
    memo        TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_invoices_org_id ON invoices(org_id);
