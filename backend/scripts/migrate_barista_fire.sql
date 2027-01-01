-- Adds the income of the barista FIRE estimate to an existing database. Safe to
-- run more than once.
ALTER TABLE users ADD COLUMN IF NOT EXISTS barista_monthly_income_in_cents BIGINT CHECK (barista_monthly_income_in_cents > 0);
