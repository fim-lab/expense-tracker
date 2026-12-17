-- Adds the user-defined order of budgets to an existing database. Every
-- budget starts at 0, so the order stays alphabetical until the user drags
-- one. Safe to run more than once.
ALTER TABLE budgets ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;
