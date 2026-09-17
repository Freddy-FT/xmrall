-- 000010_add_rate_limit_rpm_to_organisations.down.sql
ALTER TABLE organisations
    DROP COLUMN IF EXISTS rate_limit_rpm;
