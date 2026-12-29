-- Adds loan terms to debts of an existing database: interest, a fixed monthly
-- payment, and loans that were never paid out into the wallet. Existing debts
-- stay simple ones. Safe to run more than once. Run it before deploying the
-- code that reads the columns:
--
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/scripts/migrate_loans.sql
ALTER TABLE debts ADD COLUMN IF NOT EXISTS interest_rate_basis_points INT NOT NULL DEFAULT 0 CHECK (interest_rate_basis_points BETWEEN 0 AND 10000);
ALTER TABLE debts ADD COLUMN IF NOT EXISTS installment_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (installment_in_cents >= 0);
ALTER TABLE debts ADD COLUMN IF NOT EXISTS payment_day INT NOT NULL DEFAULT 0 CHECK (payment_day BETWEEN 0 AND 31);
ALTER TABLE debts ADD COLUMN IF NOT EXISTS next_payment_date DATE;
ALTER TABLE debts ADD COLUMN IF NOT EXISTS budget_id INT REFERENCES budgets(id) ON DELETE SET NULL;
ALTER TABLE debts ADD COLUMN IF NOT EXISTS outside_wallet BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE debts ADD COLUMN IF NOT EXISTS repayment_budget_id INT REFERENCES budgets(id) ON DELETE SET NULL;

-- The interest of a loan payment is linked to the loan without lowering it.
ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_debt_share;
ALTER TABLE transactions ADD CONSTRAINT transactions_debt_share CHECK ((debt_id IS NOT NULL OR debt_share_cents = 0) AND (debt_id IS NULL) = (full_price_cents = 0));
