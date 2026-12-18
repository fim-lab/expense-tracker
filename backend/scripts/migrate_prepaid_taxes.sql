-- Adds the prepaid_taxes table to an existing database. Safe to run more than once.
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
