package services

import (
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func (f stockFixture) split(stockID, day int, before, after float64) domain.StockSplit {
	return domain.StockSplit{DepotID: f.depotID, StockID: stockID, SharesBefore: before, SharesAfter: after, Date: tradeDay(day)}
}

func (f stockFixture) mustSplit(t *testing.T, stockID, day int, before, after float64) domain.StockSplit {
	t.Helper()
	created, err := f.tradeSvc.CreateStockSplit(f.userID, f.split(stockID, day, before, after))
	if err != nil {
		t.Fatalf("splitting %v to %v failed: %v", before, after, err)
	}
	return created
}

func TestStockSplit(t *testing.T) {
	t.Run("converts the shares and keeps what was invested", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 100000)
		stockID := f.setPrice(t, 1500)
		balance, transactions := f.walletBalance(t), f.transactionCount(t)
		f.mustSplit(t, stockID, 5, 1, 10)

		position := f.mustGetPortfolio(t).Positions[0]
		if position.Quantity != 100 || position.InvestedInCents != 100000 || position.AvgPriceInCents != 1000 {
			t.Errorf("expected 100 shares for 100000 at 1000, got %v / %d / %d", position.Quantity, position.InvestedInCents, position.AvgPriceInCents)
		}
		if position.CurrentValueInCents != 150000 {
			t.Errorf("expected a value of 150000, got %d", position.CurrentValueInCents)
		}
		if f.walletBalance(t) != balance || f.transactionCount(t) != transactions {
			t.Error("a split must not move money")
		}
		depots, err := f.depotSvc.GetDepots(f.userID)
		if err != nil || depots[0].CurrentValueInCents != 150000 || depots[0].InvestedInCents != 100000 {
			t.Errorf("expected the depot list to agree, got %+v (%v)", depots, err)
		}
	})

	t.Run("only affects shares bought before its day", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 100000)
		f.mustBuy(t, 5, 7, 7000)
		f.mustBuy(t, 6, 3, 3000)
		f.mustSplit(t, f.setPrice(t, 1000), 5, 2, 3)
		if got := f.mustGetPortfolio(t).Positions[0].Quantity; got != 25 {
			t.Errorf("expected 15 + 7 + 3 shares, got %v", got)
		}
	})

	t.Run("sells after the split take their cost from the split lots", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 100000)
		f.mustSell(t, 2, 5, 60000) // cost 50000
		stockID := f.setPrice(t, 1000)
		split := f.mustSplit(t, stockID, 5, 1, 10)
		f.mustSell(t, 5, 20, 30000) // cost 20000

		portfolio := f.mustGetPortfolio(t)
		if portfolio.RealizedGainInCents != 20000 {
			t.Errorf("expected a gain of 20000, got %d", portfolio.RealizedGainInCents)
		}
		position := portfolio.Positions[0]
		if position.Quantity != 30 || position.InvestedInCents != 30000 {
			t.Errorf("expected 30 shares for 30000, got %v / %d", position.Quantity, position.InvestedInCents)
		}
		if len(position.Splits) != 1 || position.Splits[0].CanDelete {
			t.Errorf("expected one split that cannot be deleted, got %+v", position.Splits)
		}
		if err := f.tradeSvc.DeleteStockSplit(f.userID, split.ID); err != domain.ErrInsufficientShares {
			t.Errorf("expected ErrInsufficientShares, got %v", err)
		}
		// Held only thanks to the first split.
		f.mustSplit(t, stockID, 8, 1, 2)
	})

	t.Run("an uneven ratio leaves a holding that can be sold completely", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 1, 10000)
		f.mustBuy(t, 2, 1, 10000)
		f.mustBuy(t, 3, 5, 50000)
		f.mustSplit(t, f.setPrice(t, 30000), 5, 3, 1)
		f.mustSell(t, 6, 2.333333, 80000)
		portfolio := f.mustGetPortfolio(t)
		if len(portfolio.Positions) != 0 || portfolio.RealizedGainInCents != 10000 {
			t.Errorf("expected nothing left and a gain of 10000, got %+v", portfolio)
		}
	})

	t.Run("a backdated reverse split cannot take shares already sold", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		f.mustSell(t, 6, 5, 6000)
		_, err := f.tradeSvc.CreateStockSplit(f.userID, f.split(f.setPrice(t, 1000), 5, 10, 1))
		if err != domain.ErrInsufficientShares {
			t.Errorf("expected ErrInsufficientShares, got %v", err)
		}
	})

	t.Run("keeps the paid tax and its share per sell", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 2000)
		f.mustPayTax(t, stockID, 2, 400)
		f.mustSplit(t, stockID, 3, 1, 4)
		f.mustSell(t, 4, 10, 5000)
		if got := f.mustGetPortfolio(t).Positions[0].PaidTaxInCents; got != 300 {
			t.Errorf("expected 300 of the paid tax left, got %d", got)
		}
	})

	t.Run("deleting it restores the shares", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		split := f.mustSplit(t, f.setPrice(t, 1000), 5, 1, 10)
		if err := f.tradeSvc.DeleteStockSplit(f.userID, split.ID); err != nil {
			t.Fatal(err)
		}
		if got := f.mustGetPortfolio(t).Positions[0].Quantity; got != 10 {
			t.Errorf("expected 10 shares again, got %v", got)
		}
	})

	t.Run("refuses invalid splits and other users", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 5, 10, 10000)
		stockID := f.setPrice(t, 1000)
		for _, ratio := range [][2]float64{{0, 2}, {1, -2}, {1, 1}} {
			if _, err := f.tradeSvc.CreateStockSplit(f.userID, f.split(stockID, 6, ratio[0], ratio[1])); err != domain.ErrInvalidSplitRatio {
				t.Errorf("ratio %v: expected ErrInvalidSplitRatio, got %v", ratio, err)
			}
		}
		if _, err := f.tradeSvc.CreateStockSplit(f.userID, f.split(stockID, 5, 1, 2)); err != domain.ErrNoPosition {
			t.Errorf("expected ErrNoPosition, got %v", err)
		}
		future := f.split(stockID, 6, 1, 2)
		future.Date = time.Now().AddDate(0, 0, 3)
		if _, err := f.tradeSvc.CreateStockSplit(f.userID, future); err != domain.ErrFutureSplit {
			t.Errorf("expected ErrFutureSplit, got %v", err)
		}
		if _, err := f.tradeSvc.CreateStockSplit(2, f.split(stockID, 6, 1, 2)); err != domain.ErrUnauthorized {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}
		split := f.mustSplit(t, stockID, 6, 1, 2)
		if err := f.tradeSvc.DeleteStockSplit(2, split.ID); err != domain.ErrUnauthorized {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}
	})
}
