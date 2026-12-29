-- Adds the tax rate of a depot's tax estimate, and whether it applies to the
-- whole value instead of the gain, to an existing database. Existing depots
-- keep the 18.5 % on the gain used so far. Safe to run more than once.
ALTER TABLE depots ADD COLUMN IF NOT EXISTS tax_rate_basis_points INT NOT NULL DEFAULT 1850 CHECK (tax_rate_basis_points BETWEEN 0 AND 10000);
ALTER TABLE depots ADD COLUMN IF NOT EXISTS tax_on_full_value BOOLEAN NOT NULL DEFAULT FALSE;
