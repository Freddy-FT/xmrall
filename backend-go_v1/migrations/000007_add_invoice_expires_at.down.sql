-- 000007_add_invoice_expires_at.down.sql
ALTER TABLE invoices DROP COLUMN IF EXISTS expires_at;
