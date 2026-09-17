-- 000008_add_webhook_config_to_organisations.up.sql
-- Adds per-org webhook delivery config: endpoint URL and HMAC signing secret.
ALTER TABLE organisations
    ADD COLUMN webhook_url    TEXT NOT NULL DEFAULT '',
    ADD COLUMN webhook_secret TEXT NOT NULL DEFAULT '';
