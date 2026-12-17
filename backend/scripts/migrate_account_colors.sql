-- Adds the color of wallets and depots to an existing database. Safe to run
-- more than once.
ALTER TABLE wallets ADD COLUMN IF NOT EXISTS color TEXT NOT NULL DEFAULT '';
ALTER TABLE depots ADD COLUMN IF NOT EXISTS color TEXT NOT NULL DEFAULT '';
