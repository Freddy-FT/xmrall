-- 000006_create_payments.up.sql
CREATE TABLE payments (
    id            BIGSERIAL   PRIMARY KEY,
    invoice_id    TEXT        NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    tx_id         TEXT        NOT NULL,
    amount_atom   BIGINT      NOT NULL,
    detected_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (invoice_id, tx_id)
);
CREATE INDEX idx_payments_invoice_id ON payments(invoice_id);
