-- 000002_create_wallets.up.sql
CREATE TABLE wallets (
    id                 TEXT PRIMARY KEY,
    org_id             TEXT NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    address            TEXT NOT NULL,
    encrypted_view_key TEXT NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_wallets_org_id ON wallets(org_id);