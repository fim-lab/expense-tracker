-- One-off migration: debts become their own table instead of transactions
-- flagged with is_debt. Run it once against an existing database together
-- with the deploy of the code that knows the debts table (that code fails on
-- wallets and debts without the table, the old code fails without is_debt):
--
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f backend/scripts/migrate_debts.sql
--
-- Wallet balances stay as they are: the money a debt moved is now accounted
-- to the debt instead of to its transaction. A debt transaction that was an
-- expense (money lent) becomes OWED_TO_ME, an income (money borrowed)
-- becomes OWED_BY_ME. The transaction date is not kept; debts have only an
-- optional due date, which stays empty.

BEGIN;

CREATE TABLE IF NOT EXISTS debts (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    wallet_id INT NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    amount_in_cents BIGINT NOT NULL CHECK (amount_in_cents > 0),
    direction TEXT NOT NULL CHECK (direction IN ('OWED_TO_ME', 'OWED_BY_ME')),
    due_date DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_debts_user_id ON debts(user_id);
CREATE INDEX IF NOT EXISTS idx_debts_wallet_id ON debts(wallet_id);

-- Deleting a transaction row by hand does not touch budget balances, so a
-- debt with a budget would leave its budget off. The old code never stored
-- one, but refuse rather than guess.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM transactions WHERE is_debt AND budget_id IS NOT NULL) THEN
        RAISE EXCEPTION 'some debt transactions have a budget; clear budget_id on them (and recalculate budgets) first';
    END IF;
    IF EXISTS (SELECT 1 FROM transactions t JOIN trades tr ON tr.wallet_transaction_id = t.id WHERE t.is_debt) THEN
        RAISE EXCEPTION 'some debt transactions belong to a trade';
    END IF;
END $$;

-- A zero-amount debt (for example a settled "Shared" running balance) has
-- nothing left to track and is dropped.
INSERT INTO debts (user_id, description, wallet_id, amount_in_cents, direction, created_at)
SELECT user_id,
       description,
       wallet_id,
       amount_in_cents,
       CASE WHEN type = 'EXPENSE' THEN 'OWED_TO_ME' ELSE 'OWED_BY_ME' END,
       created_at
FROM transactions
WHERE is_debt AND amount_in_cents > 0
ORDER BY id;

DELETE FROM transactions WHERE is_debt;

ALTER TABLE transactions DROP COLUMN is_debt;

COMMIT;
