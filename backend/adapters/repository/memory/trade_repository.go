package memory

import (
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type TradeRepository struct {
	repo *inMemoryRepositories
}

func (r *TradeRepository) SaveTrade(t domain.Trade) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if t.ID == 0 {
		t.ID = r.repo.nextID()
	}
	t.WKN = ""
	r.repo.trades[t.ID] = t
	return t.ID, nil
}

func (r *TradeRepository) GetTradeByID(id int) (domain.Trade, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	t, ok := r.repo.trades[id]
	if !ok {
		return domain.Trade{}, domain.ErrTradeNotFound
	}
	return t, nil
}

func (r *TradeRepository) FindTradesByDepot(depotID int) ([]domain.Trade, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var results []domain.Trade
	for _, t := range r.repo.trades {
		if t.DepotID == depotID {
			results = append(results, t)
		}
	}
	return results, nil
}

func (r *TradeRepository) CountTradesByDepot(depotID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, t := range r.repo.trades {
		if t.DepotID == depotID {
			count++
		}
	}
	return count, nil
}

func (r *TradeRepository) CountTradesByStock(stockID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, t := range r.repo.trades {
		if t.StockID == stockID {
			count++
		}
	}
	for _, p := range r.repo.prepaidTaxes {
		if p.StockID == stockID {
			count++
		}
	}
	for _, split := range r.repo.stockSplits {
		if split.StockID == stockID {
			count++
		}
	}
	return count, nil
}

func (r *TradeRepository) UpdateTrade(t domain.Trade) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.trades[t.ID]; !ok {
		return domain.ErrTradeNotFound
	}
	t.WKN = ""
	r.repo.trades[t.ID] = t
	return nil
}

func (r *TradeRepository) DeleteTrade(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	delete(r.repo.trades, id)
	return nil
}

func (r *TradeRepository) DeleteAllTradesOfDepot(depotID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, t := range r.repo.trades {
		if t.DepotID == depotID {
			delete(r.repo.trades, id)
		}
	}
	return nil
}

func (r *TradeRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	// Find all depots of the user
	userDepots := make(map[int]bool)
	for id, d := range r.repo.depots {
		if d.UserID == userID {
			userDepots[id] = true
		}
	}

	// Delete all trades belonging to those depots
	for id, t := range r.repo.trades {
		if userDepots[t.DepotID] {
			delete(r.repo.trades, id)
		}
	}
	for id, p := range r.repo.prepaidTaxes {
		if userDepots[p.DepotID] {
			delete(r.repo.prepaidTaxes, id)
		}
	}
	for id, split := range r.repo.stockSplits {
		if userDepots[split.DepotID] {
			delete(r.repo.stockSplits, id)
		}
	}
	return nil
}

func (r *TradeRepository) SavePrepaidTax(p domain.PrepaidTax) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if p.ID == 0 {
		p.ID = r.repo.nextID()
	}
	r.repo.prepaidTaxes[p.ID] = p
	return p.ID, nil
}

func (r *TradeRepository) GetPrepaidTaxByID(id int) (domain.PrepaidTax, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	p, ok := r.repo.prepaidTaxes[id]
	if !ok {
		return domain.PrepaidTax{}, domain.ErrPrepaidTaxNotFound
	}
	return p, nil
}

func (r *TradeRepository) FindPrepaidTaxesByDepot(depotID int) ([]domain.PrepaidTax, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var results []domain.PrepaidTax
	for _, p := range r.repo.prepaidTaxes {
		if p.DepotID == depotID {
			results = append(results, p)
		}
	}
	return results, nil
}

func (r *TradeRepository) UpdatePrepaidTax(p domain.PrepaidTax) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.prepaidTaxes[p.ID]; !ok {
		return domain.ErrPrepaidTaxNotFound
	}
	r.repo.prepaidTaxes[p.ID] = p
	return nil
}

func (r *TradeRepository) DeletePrepaidTax(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	delete(r.repo.prepaidTaxes, id)
	return nil
}

func (r *TradeRepository) SaveStockSplit(split domain.StockSplit) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if split.ID == 0 {
		split.ID = r.repo.nextID()
	}
	r.repo.stockSplits[split.ID] = split
	return split.ID, nil
}

func (r *TradeRepository) GetStockSplitByID(id int) (domain.StockSplit, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	split, ok := r.repo.stockSplits[id]
	if !ok {
		return domain.StockSplit{}, domain.ErrStockSplitNotFound
	}
	return split, nil
}

func (r *TradeRepository) FindStockSplitsByDepot(depotID int) ([]domain.StockSplit, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var results []domain.StockSplit
	for _, split := range r.repo.stockSplits {
		if split.DepotID == depotID {
			results = append(results, split)
		}
	}
	return results, nil
}

func (r *TradeRepository) DeleteStockSplit(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	delete(r.repo.stockSplits, id)
	return nil
}
