-- Adds the target income of the coast FIRE estimate and the state pension to
-- an existing database. Existing pensions stay savings. Safe to run more than
-- once.
ALTER TABLE users ADD COLUMN IF NOT EXISTS target_monthly_income_in_cents BIGINT CHECK (target_monthly_income_in_cents > 0);

ALTER TABLE pensions ADD COLUMN IF NOT EXISTS type TEXT NOT NULL DEFAULT 'SAVINGS' CHECK (type IN ('SAVINGS', 'STATE'));
ALTER TABLE pensions ADD COLUMN IF NOT EXISTS guaranteed_monthly_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (guaranteed_monthly_in_cents >= 0);
ALTER TABLE pensions ADD COLUMN IF NOT EXISTS projected_monthly_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (projected_monthly_in_cents >= 0);
