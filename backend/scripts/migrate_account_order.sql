-- Adds the user-defined order of wallets and depots to an existing database.
-- Every account starts at 0, so wallets stay in the order they were created
-- and depots alphabetical until the user drags one. Safe to run more than
-- once.
ALTER TABLE wallets ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;
ALTER TABLE depots ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;
