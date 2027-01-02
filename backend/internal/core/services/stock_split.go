package services

import (
	"math"
	"sort"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func sortSplitsChronologically(splits []domain.StockSplit) []domain.StockSplit {
	sorted := append([]domain.StockSplit(nil), splits...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].Date.Equal(sorted[j].Date) {
			return sorted[i].Date.Before(sorted[j].Date)
		}
		return sorted[i].ID < sorted[j].ID
	})
	return sorted
}

// applySplit converts the open lots of the split's stock. Their cost stays.
// The holding as a whole is rounded, not each lot: the difference goes to the
// largest lot, so the lots still add up to what can be sold.
func applySplit(split domain.StockSplit, lots []*domain.Lot) {
	var before, after float64
	var largest *domain.Lot
	for _, lot := range lots {
		if lot.Remaining <= 0 {
			continue
		}
		before += lot.Remaining
		lot.Quantity = split.Apply(lot.Quantity)
		lot.Remaining = split.Apply(lot.Remaining)
		after += lot.Remaining
		if largest == nil || lot.Remaining > largest.Remaining {
			largest = lot
		}
	}
	if largest == nil {
		return
	}
	if rest := split.ApplyToHolding(before) - after; math.Abs(rest) > epsilonFor(after) {
		largest.Quantity += rest
		largest.Remaining += rest
	}
}

func sharesHeld(trades []domain.Trade, splits []domain.StockSplit, stockID int) float64 {
	var held float64
	for _, lot := range buildPortfolio(trades, splits).openLots {
		if lot.StockID == stockID {
			held += lot.Remaining
		}
	}
	return clampQuantity(held)
}

func withoutSplit(splits []domain.StockSplit, id int) []domain.StockSplit {
	remaining := make([]domain.StockSplit, 0, len(splits))
	for _, split := range splits {
		if split.ID != id {
			remaining = append(remaining, split)
		}
	}
	return remaining
}

// splitsOfStock lists the splits of a stock, newest first.
func splitsOfStock(trades []domain.Trade, splits []domain.StockSplit, stockID int) []domain.StockSplitDTO {
	dtos := []domain.StockSplitDTO{}
	sorted := sortSplitsChronologically(splits)
	for i := len(sorted) - 1; i >= 0; i-- {
		if sorted[i].StockID != stockID {
			continue
		}
		dtos = append(dtos, domain.StockSplitDTO{
			StockSplit: sorted[i],
			CanDelete:  validateTradeHistory(trades, withoutSplit(splits, sorted[i].ID)) == nil,
		})
	}
	return dtos
}

// historyOfDepot reads what the portfolio is replayed from.
func (s *tradeService) historyOfDepot(depotID int) ([]domain.Trade, []domain.StockSplit, error) {
	trades, err := s.tradeRepo.FindTradesByDepot(depotID)
	if err != nil {
		return nil, nil, err
	}
	splits, err := s.tradeRepo.FindStockSplitsByDepot(depotID)
	if err != nil {
		return nil, nil, err
	}
	return trades, splits, nil
}

func (s *tradeService) CreateStockSplit(userID int, split domain.StockSplit) (domain.StockSplit, error) {
	if _, err := s.depotService.GetDepotByID(userID, split.DepotID); err != nil {
		return domain.StockSplit{}, err
	}
	if err := split.Validate(); err != nil {
		return domain.StockSplit{}, err
	}
	if split.Date.IsZero() {
		split.Date = s.now()
	}
	split.Date = normalizeTradeTimestamp(split.Date)
	split.ID = 0
	// The replay does not know today, so a later split would count at once.
	// A day of tolerance, because the user's today may be ahead of UTC.
	if split.Date.Sub(s.now()) > 24*time.Hour {
		return domain.StockSplit{}, domain.ErrFutureSplit
	}

	trades, splits, err := s.historyOfDepot(split.DepotID)
	if err != nil {
		return domain.StockSplit{}, err
	}
	var earlier []domain.Trade
	for _, t := range trades {
		if t.Timestamp.Before(split.Date) {
			earlier = append(earlier, t)
		}
	}
	// Splits after that day only scale what is left, so they do no harm here.
	if sharesHeld(earlier, splits, split.StockID) <= 0 {
		return domain.StockSplit{}, domain.ErrNoPosition
	}
	// A reverse split may leave too few shares for sells that came after it.
	if err := validateTradeHistory(trades, append(splits, split)); err != nil {
		return domain.StockSplit{}, err
	}

	id, err := s.tradeRepo.SaveStockSplit(split)
	if err != nil {
		return domain.StockSplit{}, err
	}
	split.ID = id
	return split, nil
}

func (s *tradeService) DeleteStockSplit(userID int, id int) error {
	split, err := s.tradeRepo.GetStockSplitByID(id)
	if err != nil {
		return err
	}
	if _, err := s.depotService.GetDepotByID(userID, split.DepotID); err != nil {
		return domain.ErrUnauthorized
	}
	trades, splits, err := s.historyOfDepot(split.DepotID)
	if err != nil {
		return err
	}
	if err := validateTradeHistory(trades, withoutSplit(splits, id)); err != nil {
		return err
	}
	return s.tradeRepo.DeleteStockSplit(id)
}
