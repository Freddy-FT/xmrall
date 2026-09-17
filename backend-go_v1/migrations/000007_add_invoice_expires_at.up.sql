-- 000007_add_invoice_expires_at.up.sql
ALTER TABLE invoices ADD COLUMN expires_at TIMESTAMPTZ NULL;
