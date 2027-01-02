CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    retirement_year INT,
    -- all income together per month once retired, as an amount of that time
    target_monthly_income_in_cents BIGINT CHECK (target_monthly_income_in_cents > 0),
    -- what an easier job would pay per month until retirement (barista FIRE)
    barista_monthly_income_in_cents BIGINT CHECK (barista_monthly_income_in_cents > 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY UNIQUE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expiry TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS budget_groups (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS budgets (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    limit_cents BIGINT NOT NULL,
    balance_cents BIGINT NOT NULL DEFAULT 0,
    group_id INT REFERENCES budget_groups(id) ON DELETE SET NULL,
    -- Budgets form a tree; the service refuses deleting a parent, SET NULL only
    -- keeps a bulk delete (DeleteAllByUser) from tripping over the order.
    parent_id INT REFERENCES budgets(id) ON DELETE SET NULL,
    color TEXT NOT NULL DEFAULT '#64748b',
    icon TEXT NOT NULL DEFAULT 'tag',
    visible BOOLEAN NOT NULL DEFAULT TRUE,
    -- position among the budgets with the same parent; ties sort by name
    sort_order INT NOT NULL DEFAULT 0,
    UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS wallets (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    balance_cents BIGINT NOT NULL DEFAULT 0,
    -- "#rrggbb", or '' for none
    color TEXT NOT NULL DEFAULT '',
    -- position among the user's wallets, lowest first
    sort_order INT NOT NULL DEFAULT 0,
    UNIQUE(user_id, name)
);

-- A savings goal: an envelope like a budget, saved up towards a target.
-- balance_cents is moved by the transactions booked on it and by transfers
-- between budgets and goals, exactly like budgets.balance_cents.
CREATE TABLE IF NOT EXISTS goals (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    target_cents BIGINT NOT NULL CHECK (target_cents > 0),
    balance_cents BIGINT NOT NULL DEFAULT 0,
    target_date DATE,
    color TEXT NOT NULL DEFAULT '#0ea5e9',
    -- list of tag ids, e.g. [3, 7]
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Money lent (OWED_TO_ME) or borrowed (OWED_BY_ME) through a wallet. A debt
-- is not a transaction, but it is part of the wallet's balance: the
-- repository adjusts wallets.balance_cents on every insert, update and delete.
-- A wallet with open debts cannot be deleted.
CREATE TABLE IF NOT EXISTS debts (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    wallet_id INT NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    amount_in_cents BIGINT NOT NULL CHECK (amount_in_cents >= 0),
    direction TEXT NOT NULL CHECK (direction IN ('OWED_TO_ME', 'OWED_BY_ME')),
    due_date DATE,
    -- The running balance shared expenses are booked on (transactions.debt_id).
    -- amount_in_cents and direction are then only the debt's own part: the
    -- balance shown adds the debt_share_cents of the linked transactions.
    is_shared BOOLEAN NOT NULL DEFAULT FALSE,
    -- Loan terms, empty for a simple debt: the yearly interest (350 = 3.5%)
    -- and a fixed monthly payment (0 for none, interest included), due on
    -- payment_day, next on next_payment_date, with its interest booked on
    -- budget_id and the rest on repayment_budget_id.
    interest_rate_basis_points INT NOT NULL DEFAULT 0 CHECK (interest_rate_basis_points BETWEEN 0 AND 10000),
    installment_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (installment_in_cents >= 0),
    payment_day INT NOT NULL DEFAULT 0 CHECK (payment_day BETWEEN 0 AND 31),
    next_payment_date DATE,
    budget_id INT REFERENCES budgets(id) ON DELETE SET NULL,
    repayment_budget_id INT REFERENCES budgets(id) ON DELETE SET NULL,
    -- the borrowed money never came into the wallet, so the debt itself does
    -- not count towards the wallet's balance
    outside_wallet BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    date DATE NOT NULL,
    budget_id INT REFERENCES budgets(id) ON DELETE CASCADE,
    -- booked on a savings goal instead of a budget; a deleted goal (which
    -- must be empty) leaves its transactions on their wallet
    goal_id INT REFERENCES goals(id) ON DELETE SET NULL,
    wallet_id INT NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    amount_in_cents BIGINT NOT NULL,
    type TEXT NOT NULL,
    is_pending BOOLEAN NOT NULL DEFAULT FALSE,
    -- list of tag ids, e.g. [3, 7]
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    -- a part of a payment on a loan: full_price_cents is amount_in_cents, and
    -- debt_share_cents too for the repayment, but 0 for the interest;
    -- a shared expense: amount_in_cents is the user's own part,
    -- debt_share_cents what it adds to the debt (positive: owed to the user)
    -- and full_price_cents what it cost both together
    debt_id INT REFERENCES debts(id),
    debt_share_cents BIGINT NOT NULL DEFAULT 0,
    full_price_cents BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CHECK (budget_id IS NULL OR goal_id IS NULL),
    CONSTRAINT transactions_debt_share CHECK ((debt_id IS NOT NULL OR debt_share_cents = 0) AND (debt_id IS NULL) = (full_price_cents = 0))
);

-- A coloured label for transactions; transactions.tags lists tag ids.
CREATE TABLE IF NOT EXISTS tags (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '#64748b',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS depots (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    wallet_id INT NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    budget_id INT NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    -- planned monthly savings rate and expected annual growth (500 = 5%);
    -- they only feed the retirement estimate
    monthly_contribution_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (monthly_contribution_in_cents >= 0),
    expected_growth_basis_points INT NOT NULL DEFAULT 0 CHECK (expected_growth_basis_points BETWEEN -5000 AND 5000),
    -- shown on the pensions page and counted in its totals
    counts_towards_retirement BOOLEAN NOT NULL DEFAULT FALSE,
    -- expected tax on selling (1850 = 18.5%), on the gain or on the whole
    -- value; only feeds the tax estimate
    tax_rate_basis_points INT NOT NULL DEFAULT 1850 CHECK (tax_rate_basis_points BETWEEN 0 AND 10000),
    tax_on_full_value BOOLEAN NOT NULL DEFAULT FALSE,
    -- "#rrggbb", or '' for none
    color TEXT NOT NULL DEFAULT '',
    -- position among the user's depots, lowest first
    sort_order INT NOT NULL DEFAULT 0,
    UNIQUE(user_id, name)
);

CREATE TABLE IF NOT EXISTS stocks (
    id SERIAL PRIMARY KEY,
    wkn TEXT NOT NULL UNIQUE,
    ticker TEXT NOT NULL DEFAULT '',
    price_in_cents BIGINT NOT NULL DEFAULT 0,
    last_fetched TIMESTAMP WITH TIME ZONE
);

CREATE TABLE IF NOT EXISTS trades (
    id SERIAL PRIMARY KEY,
    depot_id INT NOT NULL REFERENCES depots(id) ON DELETE CASCADE,
    wallet_transaction_id INT REFERENCES transactions(id) ON DELETE SET NULL,
    stock_id INT NOT NULL REFERENCES stocks(id),
    type TEXT NOT NULL,
    quantity DOUBLE PRECISION NOT NULL,
    total_in_cents BIGINT NOT NULL,
    fees_in_cents BIGINT NOT NULL DEFAULT 0,
    taxes_in_cents BIGINT NOT NULL DEFAULT 0,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tax paid on a position before any gain is realized (German
-- Vorabpauschale), per depot and stock. Each payment booked an expense on the
-- depot's wallet; the payments are offset against the estimated tax of
-- selling the position.
CREATE TABLE IF NOT EXISTS prepaid_taxes (
    id SERIAL PRIMARY KEY,
    depot_id INT NOT NULL REFERENCES depots(id) ON DELETE CASCADE,
    stock_id INT NOT NULL REFERENCES stocks(id),
    wallet_transaction_id INT REFERENCES transactions(id) ON DELETE SET NULL,
    amount_in_cents BIGINT NOT NULL CHECK (amount_in_cents > 0),
    date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_prepaid_taxes_depot_id ON prepaid_taxes(depot_id);

-- A stock split in a depot: every shares_before shares held before the day
-- became shares_after shares. It is replayed with the trades, moves no money
-- and leaves the trades as they were made.
CREATE TABLE IF NOT EXISTS stock_splits (
    id SERIAL PRIMARY KEY,
    depot_id INT NOT NULL REFERENCES depots(id) ON DELETE CASCADE,
    stock_id INT NOT NULL REFERENCES stocks(id),
    shares_before DOUBLE PRECISION NOT NULL CHECK (shares_before > 0),
    shares_after DOUBLE PRECISION NOT NULL CHECK (shares_after > 0),
    date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_stock_splits_depot_id ON stock_splits(depot_id);

CREATE TABLE IF NOT EXISTS bills (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    amount_in_cents BIGINT NOT NULL,
    frequency TEXT NOT NULL DEFAULT 'MONTHLY',
    due_day INT NOT NULL CHECK (due_day BETWEEN 1 AND 31),
    -- 0 for monthly bills; the month (cycle start 1-3 for quarterly) otherwise
    due_month INT NOT NULL DEFAULT 0 CHECK (due_month BETWEEN 0 AND 12),
    next_due_date DATE NOT NULL,
    budget_id INT NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    wallet_id INT NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- A recurring income, split across budgets by income_shares. Budgets and
-- wallets in use by an income cannot be deleted (the service refuses first;
-- RESTRICT is the safety net), because a lost share would leave money
-- unassigned.
CREATE TABLE IF NOT EXISTS incomes (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    amount_in_cents BIGINT NOT NULL CHECK (amount_in_cents > 0),
    frequency TEXT NOT NULL DEFAULT 'MONTHLY',
    due_day INT NOT NULL CHECK (due_day BETWEEN 1 AND 31),
    -- 0 for monthly incomes; the month (cycle start 1-3 for quarterly) otherwise
    due_month INT NOT NULL DEFAULT 0 CHECK (due_month BETWEEN 0 AND 12),
    next_due_date DATE NOT NULL,
    wallet_id INT NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS income_shares (
    income_id INT NOT NULL REFERENCES incomes(id) ON DELETE CASCADE,
    -- order the shares were entered in
    position INT NOT NULL,
    -- exactly one of budget_id and goal_id
    budget_id INT REFERENCES budgets(id) ON DELETE RESTRICT,
    goal_id INT REFERENCES goals(id) ON DELETE RESTRICT,
    amount_in_cents BIGINT NOT NULL CHECK (amount_in_cents > 0),
    PRIMARY KEY (income_id, position),
    UNIQUE (income_id, budget_id),
    UNIQUE (income_id, goal_id),
    CHECK ((budget_id IS NULL) <> (goal_id IS NULL))
);

-- A retirement account whose value the user only learns from time to time:
-- balance_in_cents is the last known balance, as of balance_date. It moves no
-- money and is not tied to a wallet. A state pension (type STATE) has no
-- balance, only the monthly payments of its statement of balance_date.
CREATE TABLE IF NOT EXISTS pensions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    balance_in_cents BIGINT NOT NULL CHECK (balance_in_cents >= 0),
    balance_date DATE NOT NULL,
    monthly_contribution_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (monthly_contribution_in_cents >= 0),
    -- expected annual growth, 500 = 5%
    expected_growth_basis_points INT NOT NULL DEFAULT 0 CHECK (expected_growth_basis_points BETWEEN -5000 AND 5000),
    type TEXT NOT NULL DEFAULT 'SAVINGS' CHECK (type IN ('SAVINGS', 'STATE')),
    guaranteed_monthly_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (guaranteed_monthly_in_cents >= 0),
    projected_monthly_in_cents BIGINT NOT NULL DEFAULT 0 CHECK (projected_monthly_in_cents >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Something the user owns outside wallets, depots and pensions (a flat, a
-- car): value_in_cents is the value the user puts on it, as of
-- valuation_date. It moves no money and is not tied to a wallet.
CREATE TABLE IF NOT EXISTS assets (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'OTHER' CHECK (type IN ('REAL_ESTATE', 'VEHICLE', 'OTHER')),
    value_in_cents BIGINT NOT NULL CHECK (value_in_cents >= 0),
    valuation_date DATE NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_transactions_wallet_id ON transactions(wallet_id);
CREATE INDEX IF NOT EXISTS idx_transactions_budget_id ON transactions(budget_id);
CREATE INDEX IF NOT EXISTS idx_transactions_tags ON transactions USING GIN (tags);
CREATE INDEX IF NOT EXISTS idx_tags_user_id ON tags(user_id);
CREATE INDEX IF NOT EXISTS idx_budgets_user_id ON budgets(user_id);
CREATE INDEX IF NOT EXISTS idx_budget_groups_user_id ON budget_groups(user_id);
CREATE INDEX IF NOT EXISTS idx_budgets_group_id ON budgets(group_id);
CREATE INDEX IF NOT EXISTS idx_budgets_parent_id ON budgets(parent_id);
CREATE INDEX IF NOT EXISTS idx_wallets_user_id ON wallets(user_id);
CREATE INDEX IF NOT EXISTS idx_depots_user_id ON depots(user_id);
CREATE INDEX IF NOT EXISTS idx_trades_depot_id ON trades(depot_id);
CREATE INDEX IF NOT EXISTS idx_trades_stock_id ON trades(stock_id);
CREATE INDEX IF NOT EXISTS idx_bills_user_id ON bills(user_id);
CREATE INDEX IF NOT EXISTS idx_incomes_user_id ON incomes(user_id);
CREATE INDEX IF NOT EXISTS idx_income_shares_budget_id ON income_shares(budget_id);
CREATE INDEX IF NOT EXISTS idx_debts_user_id ON debts(user_id);
CREATE INDEX IF NOT EXISTS idx_debts_wallet_id ON debts(wallet_id);
-- at most one debt per user is the running balance of shared expenses
CREATE UNIQUE INDEX IF NOT EXISTS idx_debts_one_shared ON debts(user_id) WHERE is_shared;
CREATE INDEX IF NOT EXISTS idx_transactions_debt_id ON transactions(debt_id);
CREATE INDEX IF NOT EXISTS idx_pensions_user_id ON pensions(user_id);
CREATE INDEX IF NOT EXISTS idx_assets_user_id ON assets(user_id);
CREATE INDEX IF NOT EXISTS idx_goals_user_id ON goals(user_id);
CREATE INDEX IF NOT EXISTS idx_transactions_goal_id ON transactions(goal_id);
CREATE INDEX IF NOT EXISTS idx_income_shares_goal_id ON income_shares(goal_id);
