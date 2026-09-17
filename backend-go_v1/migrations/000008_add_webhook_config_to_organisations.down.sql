-- 000008_add_webhook_config_to_organisations.down.sql
ALTER TABLE organisations
    DROP COLUMN webhook_url,
    DROP COLUMN webhook_secret;
