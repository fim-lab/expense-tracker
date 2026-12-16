-- Adds the pensions table and the depots' retirement plan columns to an
-- existing database. Safe to run more than once.
-- A retirement account whose value the user only learns from time to time:
-- balance_in_cents is the last known balance, as of balance_date. It moves no
-- money and is not tied to a wallet.
CREATE TABLE IF NOT EXISTS pensions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    balance_in_cents BIGINT NOT NULL CHECK (balance_in_cents >= 0),
    balance_date DATE NOT NULL,
    monthly_contribution_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (monthly_contribution_in_cents >= 0),
    -- expected annual growth, 500 = 5%
    expected_growth_basis_points INT NOT NULL DEFAULT 0 CHECK (expected_growth_basis_points BETWEEN -5000 AND 5000),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pensions_user_id ON pensions(user_id);

ALTER TABLE depots ADD COLUMN IF NOT EXISTS monthly_contribution_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (monthly_contribution_in_cents >= 0);
ALTER TABLE depots ADD COLUMN IF NOT EXISTS expected_growth_basis_points INT NOT NULL DEFAULT 0 CHECK (expected_growth_basis_points BETWEEN -5000 AND 5000);
ALTER TABLE depots ADD COLUMN IF NOT EXISTS counts_towards_retirement BOOLEAN NOT NULL DEFAULT FALSE;
