package services

import (
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

// prepaidTaxEvent is a trade, a stock split or a prepaid tax payment, replayed
// in time order to find out how much of the paid tax is still credited to the shares held.
type prepaidTaxEvent struct {
	trade *domain.Trade
	split *domain.StockSplit
	tax   *domain.PrepaidTax
}

func (e prepaidTaxEvent) date() int64 {
	if e.trade != nil {
		return e.trade.Timestamp.Unix()
	}
	if e.split != nil {
		return e.split.Date.Unix()
	}
	return e.tax.Date.Unix()
}

// rank orders events on the same day: splits, buys, tax payments, then
// sells, so a payment counts the shares bought that day and a sell uses it up.
func (e prepaidTaxEvent) rank() int {
	switch {
	case e.split != nil:
		return -1
	case e.tax != nil:
		return 1
	case e.trade.Type == domain.TradeTypeSell:
		return 2
	default:
		return 0
	}
}

// paidTaxByStock is the prepaid tax still credited to the shares of each
// stock the depot holds. A payment adds to its stock; a sell uses up the
// share of it that belongs to the shares sold, since that is when the tax
// office credits it. Selling everything clears it, so the old payments of a
// position that was sold and bought again do not count. Like the FIFO engine
// it is tolerant: a payment while no shares are held counts for nothing.
func paidTaxByStock(trades []domain.Trade, splits []domain.StockSplit, taxes []domain.PrepaidTax) map[int]int {
	events := make([]prepaidTaxEvent, 0, len(trades)+len(splits)+len(taxes))
	for i := range trades {
		events = append(events, prepaidTaxEvent{trade: &trades[i]})
	}
	for i := range splits {
		events = append(events, prepaidTaxEvent{split: &splits[i]})
	}
	for i := range taxes {
		events = append(events, prepaidTaxEvent{tax: &taxes[i]})
	}
	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if a.date() != b.date() {
			return a.date() < b.date()
		}
		return a.rank() < b.rank()
	})

	held := map[int]float64{}
	paid := map[int]int{}
	for _, e := range events {
		if e.tax != nil {
			if held[e.tax.StockID] > epsilonFor(held[e.tax.StockID]) {
				paid[e.tax.StockID] += e.tax.AmountInCents
			}
			continue
		}
		if e.split != nil {
			held[e.split.StockID] = e.split.ApplyToHolding(held[e.split.StockID])
			continue
		}
		t := e.trade
		if t.Type == domain.TradeTypeBuy {
			held[t.StockID] += t.Quantity
			continue
		}
		before := held[t.StockID]
		after := clampQuantity(before - t.Quantity)
		if after <= 0 {
			held[t.StockID] = 0
			paid[t.StockID] = 0
			continue
		}
		held[t.StockID] = after
		paid[t.StockID] -= int(math.Round(float64(paid[t.StockID]) * t.Quantity / before))
	}
	return paid
}

// sharesHeldOn is the quantity of a stock the depot holds on the given day
// for a tax payment on it: every buy up to that day, minus the sells before.
func sharesHeldOn(trades []domain.Trade, splits []domain.StockSplit, stockID int, day time.Time) float64 {
	var tradesUntil []domain.Trade
	for _, t := range trades {
		if t.Timestamp.Before(day) || (t.Type == domain.TradeTypeBuy && t.Timestamp.Equal(day)) {
			tradesUntil = append(tradesUntil, t)
		}
	}
	var splitsUntil []domain.StockSplit
	for _, split := range splits {
		if !split.Date.After(day) {
			splitsUntil = append(splitsUntil, split)
		}
	}
	return sharesHeld(tradesUntil, splitsUntil, stockID)
}

func (s *tradeService) CreatePrepaidTax(userID int, p domain.PrepaidTax) (domain.PrepaidTax, error) {
	depot, err := s.depotService.GetDepotByID(userID, p.DepotID)
	if err != nil {
		return domain.PrepaidTax{}, err
	}
	if p.AmountInCents <= 0 {
		return domain.PrepaidTax{}, domain.ErrInvalidAmount
	}
	if p.Date.IsZero() {
		p.Date = s.now()
	}
	p.Date = normalizeTradeTimestamp(p.Date)
	p.ID = 0
	p.WalletTransactionID = nil

	trades, splits, err := s.historyOfDepot(p.DepotID)
	if err != nil {
		return domain.PrepaidTax{}, err
	}
	if sharesHeldOn(trades, splits, p.StockID, p.Date) <= 0 {
		return domain.PrepaidTax{}, domain.ErrNoPosition
	}

	wkn, err := s.wknOf(p.StockID)
	if err != nil {
		return domain.PrepaidTax{}, err
	}

	id, err := s.tradeRepo.SavePrepaidTax(p)
	if err != nil {
		return domain.PrepaidTax{}, err
	}
	p.ID = id

	transactionID, err := s.transactionService.CreateTransaction(userID, domain.Transaction{
		UserID:        userID,
		Date:          p.Date,
		WalletID:      depot.WalletID,
		BudgetID:      &depot.BudgetID,
		Description:   "Vorabpauschale " + wkn,
		AmountInCents: p.AmountInCents,
		Type:          domain.Expense,
	})
	if err != nil {
		if deleteErr := s.tradeRepo.DeletePrepaidTax(id); deleteErr != nil {
			log.Printf("prepaid tax %d has no wallet transaction and could not be removed: %v", id, deleteErr)
		}
		return domain.PrepaidTax{}, fmt.Errorf("failed to create wallet transaction: %w", err)
	}
	p.WalletTransactionID = &transactionID

	if err := s.tradeRepo.UpdatePrepaidTax(p); err != nil {
		log.Printf("prepaid tax %d could not be linked to wallet transaction %d: %v", id, transactionID, err)
		return domain.PrepaidTax{}, err
	}
	return p, nil
}

func (s *tradeService) DeletePrepaidTax(userID int, id int) error {
	p, err := s.tradeRepo.GetPrepaidTaxByID(id)
	if err != nil {
		return err
	}
	if _, err := s.depotService.GetDepotByID(userID, p.DepotID); err != nil {
		return domain.ErrUnauthorized
	}
	if err := s.tradeRepo.DeletePrepaidTax(id); err != nil {
		return err
	}
	if p.WalletTransactionID != nil {
		if err := s.transactionService.DeleteTransaction(userID, *p.WalletTransactionID); err != nil {
			log.Printf("prepaid tax %d deleted, wallet transaction %d could not be removed: %v", id, *p.WalletTransactionID, err)
		}
	}
	return nil
}

func (s *tradeService) wknOf(stockID int) (string, error) {
	stocks, err := s.stockService.GetStocks()
	if err != nil {
		return "", err
	}
	for _, stock := range stocks {
		if stock.ID == stockID {
			return stock.WKN, nil
		}
	}
	return "", domain.ErrStockNotFound
}
