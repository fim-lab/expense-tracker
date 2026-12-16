-- Adds the budget hierarchy (parent_id) and the user-picked color and icon to
-- an existing database. Safe to run more than once.
ALTER TABLE budgets ADD COLUMN IF NOT EXISTS parent_id INT REFERENCES budgets(id) ON DELETE SET NULL;
ALTER TABLE budgets ADD COLUMN IF NOT EXISTS color TEXT NOT NULL DEFAULT '#64748b';
ALTER TABLE budgets ADD COLUMN IF NOT EXISTS icon TEXT NOT NULL DEFAULT 'tag';
CREATE INDEX IF NOT EXISTS idx_budgets_parent_id ON budgets(parent_id);
