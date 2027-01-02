-- Adds the stock_splits table to an existing database. Safe to run more than once.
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
