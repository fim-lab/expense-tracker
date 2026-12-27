-- Adds shared expenses to an existing database: a debt can be marked as the
-- running balance of shared expenses, and transactions can refer to it. Run it
-- before deploying the code that knows these columns; the old code keeps
-- working with them. Safe to run more than once.
--
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/scripts/migrate_shared_expenses.sql

BEGIN;

-- A running balance can be 0.
ALTER TABLE debts DROP CONSTRAINT IF EXISTS debts_amount_in_cents_check;
ALTER TABLE debts ADD CONSTRAINT debts_amount_in_cents_check CHECK (amount_in_cents >= 0);
ALTER TABLE debts ADD COLUMN IF NOT EXISTS is_shared BOOLEAN NOT NULL DEFAULT FALSE;
CREATE UNIQUE INDEX IF NOT EXISTS idx_debts_one_shared ON debts(user_id) WHERE is_shared;

ALTER TABLE transactions ADD COLUMN IF NOT EXISTS debt_id INT REFERENCES debts(id);
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS debt_share_cents BIGINT NOT NULL DEFAULT 0;
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS full_price_cents BIGINT NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_transactions_debt_id ON transactions(debt_id);
ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_debt_share;
ALTER TABLE transactions ADD CONSTRAINT transactions_debt_share CHECK ((debt_id IS NULL) = (debt_share_cents = 0) AND (debt_id IS NULL) = (full_price_cents = 0));

COMMIT;
