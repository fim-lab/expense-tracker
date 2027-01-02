package postgres

import (
	"database/sql"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type TradeRepository struct {
	db *sql.DB
}

func NewTradeRepository(db *sql.DB) *TradeRepository {
	return &TradeRepository{db: db}
}

const tradeColumns = `id, depot_id, wallet_transaction_id, stock_id, type, quantity, total_in_cents, fees_in_cents, taxes_in_cents, timestamp`

func scanTrade(row interface{ Scan(...any) error }) (domain.Trade, error) {
	var t domain.Trade
	err := row.Scan(&t.ID, &t.DepotID, &t.WalletTransactionID, &t.StockID, &t.Type, &t.Quantity, &t.TotalInCents, &t.FeesInCents, &t.TaxesInCents, &t.Timestamp)
	return t, err
}

func (r *TradeRepository) SaveTrade(t domain.Trade) (int, error) {
	query := `INSERT INTO trades (depot_id, wallet_transaction_id, stock_id, type, quantity, total_in_cents, fees_in_cents, taxes_in_cents, timestamp)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`
	var id int
	err := r.db.QueryRow(query, t.DepotID, t.WalletTransactionID, t.StockID, t.Type, t.Quantity, t.TotalInCents, t.FeesInCents, t.TaxesInCents, t.Timestamp).Scan(&id)
	return id, err
}

func (r *TradeRepository) GetTradeByID(id int) (domain.Trade, error) {
	t, err := scanTrade(r.db.QueryRow(`SELECT `+tradeColumns+` FROM trades WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.Trade{}, domain.ErrTradeNotFound
	}
	return t, err
}

func (r *TradeRepository) FindTradesByDepot(depotID int) ([]domain.Trade, error) {
	rows, err := r.db.Query(`SELECT `+tradeColumns+` FROM trades WHERE depot_id = $1 ORDER BY timestamp, id`, depotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []domain.Trade
	for rows.Next() {
		t, err := scanTrade(rows)
		if err != nil {
			return nil, err
		}
		trades = append(trades, t)
	}
	return trades, rows.Err()
}

func (r *TradeRepository) CountTradesByDepot(depotID int) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM trades WHERE depot_id = $1`, depotID).Scan(&count)
	return count, err
}

func (r *TradeRepository) CountTradesByStock(stockID int) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT (SELECT COUNT(*) FROM trades WHERE stock_id = $1) + (SELECT COUNT(*) FROM prepaid_taxes WHERE stock_id = $1)
	          + (SELECT COUNT(*) FROM stock_splits WHERE stock_id = $1)`, stockID).Scan(&count)
	return count, err
}

func (r *TradeRepository) UpdateTrade(t domain.Trade) error {
	query := `UPDATE trades SET depot_id = $1, wallet_transaction_id = $2, stock_id = $3, type = $4, quantity = $5, total_in_cents = $6, fees_in_cents = $7, taxes_in_cents = $8, timestamp = $9
	          WHERE id = $10`
	res, err := r.db.Exec(query, t.DepotID, t.WalletTransactionID, t.StockID, t.Type, t.Quantity, t.TotalInCents, t.FeesInCents, t.TaxesInCents, t.Timestamp, t.ID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrTradeNotFound
	}
	return nil
}

func (r *TradeRepository) DeleteTrade(id int) error {
	_, err := r.db.Exec(`DELETE FROM trades WHERE id = $1`, id)
	return err
}

func (r *TradeRepository) DeleteAllTradesOfDepot(depotID int) error {
	_, err := r.db.Exec(`DELETE FROM trades WHERE depot_id = $1`, depotID)
	return err
}

func (r *TradeRepository) DeleteAllByUser(userID int) error {
	if _, err := r.db.Exec(`DELETE FROM prepaid_taxes WHERE depot_id IN (SELECT id FROM depots WHERE user_id = $1)`, userID); err != nil {
		return err
	}
	if _, err := r.db.Exec(`DELETE FROM stock_splits WHERE depot_id IN (SELECT id FROM depots WHERE user_id = $1)`, userID); err != nil {
		return err
	}
	query := `DELETE FROM trades WHERE depot_id IN (SELECT id FROM depots WHERE user_id = $1)`
	_, err := r.db.Exec(query, userID)
	return err
}

const prepaidTaxColumns = `id, depot_id, stock_id, wallet_transaction_id, amount_in_cents, date`

func scanPrepaidTax(row interface{ Scan(...any) error }) (domain.PrepaidTax, error) {
	var p domain.PrepaidTax
	err := row.Scan(&p.ID, &p.DepotID, &p.StockID, &p.WalletTransactionID, &p.AmountInCents, &p.Date)
	if err == nil {
		p.Date = domain.CalendarDate(p.Date.Year(), p.Date.Month(), p.Date.Day())
	}
	return p, err
}

func (r *TradeRepository) SavePrepaidTax(p domain.PrepaidTax) (int, error) {
	var id int
	err := r.db.QueryRow(`INSERT INTO prepaid_taxes (depot_id, stock_id, wallet_transaction_id, amount_in_cents, date)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		p.DepotID, p.StockID, p.WalletTransactionID, p.AmountInCents, assetDateParam(p.Date)).Scan(&id)
	return id, err
}

func (r *TradeRepository) GetPrepaidTaxByID(id int) (domain.PrepaidTax, error) {
	p, err := scanPrepaidTax(r.db.QueryRow(`SELECT `+prepaidTaxColumns+` FROM prepaid_taxes WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.PrepaidTax{}, domain.ErrPrepaidTaxNotFound
	}
	return p, err
}

func (r *TradeRepository) FindPrepaidTaxesByDepot(depotID int) ([]domain.PrepaidTax, error) {
	rows, err := r.db.Query(`SELECT `+prepaidTaxColumns+` FROM prepaid_taxes WHERE depot_id = $1 ORDER BY date, id`, depotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var taxes []domain.PrepaidTax
	for rows.Next() {
		p, err := scanPrepaidTax(rows)
		if err != nil {
			return nil, err
		}
		taxes = append(taxes, p)
	}
	return taxes, rows.Err()
}

func (r *TradeRepository) UpdatePrepaidTax(p domain.PrepaidTax) error {
	res, err := r.db.Exec(`UPDATE prepaid_taxes SET depot_id = $1, stock_id = $2, wallet_transaction_id = $3, amount_in_cents = $4, date = $5 WHERE id = $6`,
		p.DepotID, p.StockID, p.WalletTransactionID, p.AmountInCents, assetDateParam(p.Date), p.ID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrPrepaidTaxNotFound
	}
	return nil
}

func (r *TradeRepository) DeletePrepaidTax(id int) error {
	_, err := r.db.Exec(`DELETE FROM prepaid_taxes WHERE id = $1`, id)
	return err
}

const stockSplitColumns = `id, depot_id, stock_id, shares_before, shares_after, date`

func scanStockSplit(row interface{ Scan(...any) error }) (domain.StockSplit, error) {
	var split domain.StockSplit
	err := row.Scan(&split.ID, &split.DepotID, &split.StockID, &split.SharesBefore, &split.SharesAfter, &split.Date)
	if err == nil {
		split.Date = domain.CalendarDate(split.Date.Year(), split.Date.Month(), split.Date.Day())
	}
	return split, err
}

func (r *TradeRepository) SaveStockSplit(split domain.StockSplit) (int, error) {
	var id int
	err := r.db.QueryRow(`INSERT INTO stock_splits (depot_id, stock_id, shares_before, shares_after, date)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		split.DepotID, split.StockID, split.SharesBefore, split.SharesAfter, assetDateParam(split.Date)).Scan(&id)
	return id, err
}

func (r *TradeRepository) GetStockSplitByID(id int) (domain.StockSplit, error) {
	split, err := scanStockSplit(r.db.QueryRow(`SELECT `+stockSplitColumns+` FROM stock_splits WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return domain.StockSplit{}, domain.ErrStockSplitNotFound
	}
	return split, err
}

func (r *TradeRepository) FindStockSplitsByDepot(depotID int) ([]domain.StockSplit, error) {
	rows, err := r.db.Query(`SELECT `+stockSplitColumns+` FROM stock_splits WHERE depot_id = $1 ORDER BY date, id`, depotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var splits []domain.StockSplit
	for rows.Next() {
		split, err := scanStockSplit(rows)
		if err != nil {
			return nil, err
		}
		splits = append(splits, split)
	}
	return splits, rows.Err()
}

func (r *TradeRepository) DeleteStockSplit(id int) error {
	_, err := r.db.Exec(`DELETE FROM stock_splits WHERE id = $1`, id)
	return err
}
