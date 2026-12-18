-- Adds savings goals to an existing database: the goals table, goal_id on
-- transactions, and income shares that pay into a goal instead of a budget.
-- Safe to run more than once.
CREATE TABLE IF NOT EXISTS goals (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    target_cents BIGINT NOT NULL CHECK (target_cents > 0),
    balance_cents BIGINT NOT NULL DEFAULT 0,
    target_date DATE,
    color TEXT NOT NULL DEFAULT '#0ea5e9',
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_goals_user_id ON goals(user_id);

ALTER TABLE transactions ADD COLUMN IF NOT EXISTS goal_id INT REFERENCES goals(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_goal_id ON transactions(goal_id);
ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_budget_or_goal;
ALTER TABLE transactions ADD CONSTRAINT transactions_budget_or_goal CHECK (budget_id IS NULL OR goal_id IS NULL);

ALTER TABLE income_shares ALTER COLUMN budget_id DROP NOT NULL;
ALTER TABLE income_shares ADD COLUMN IF NOT EXISTS goal_id INT REFERENCES goals(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_income_shares_goal_id ON income_shares(goal_id);
ALTER TABLE income_shares DROP CONSTRAINT IF EXISTS income_shares_income_goal_unique;
ALTER TABLE income_shares ADD CONSTRAINT income_shares_income_goal_unique UNIQUE (income_id, goal_id);
ALTER TABLE income_shares DROP CONSTRAINT IF EXISTS income_shares_budget_or_goal;
ALTER TABLE income_shares ADD CONSTRAINT income_shares_budget_or_goal CHECK ((budget_id IS NULL) <> (goal_id IS NULL));
