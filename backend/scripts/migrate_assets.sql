-- Adds the assets table to an existing database. Safe to run more than once.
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

CREATE INDEX IF NOT EXISTS idx_assets_user_id ON assets(user_id);
