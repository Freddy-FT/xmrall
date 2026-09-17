-- 000010_add_rate_limit_rpm_to_organisations.up.sql
-- Adds a per-org rate limit ceiling (requests/minute). NULL means "use the
-- global RATE_LIMIT_RPM default". This is the Go-side mirror of the plan's
-- rpm value synced from Django on org create/update.
ALTER TABLE organisations
    ADD COLUMN rate_limit_rpm INT NULL;
