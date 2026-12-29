package services

import (
	"errors"
	"testing"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func (f stockFixture) mustSetTax(t *testing.T, rateBasisPoints int, onFullValue bool) {
	t.Helper()
	depot, err := f.depotSvc.GetDepotByID(f.userID, f.depotID)
	if err != nil {
		t.Fatalf("GetDepotByID failed: %v", err)
	}
	depot.TaxRateBasisPoints, depot.TaxOnFullValue = rateBasisPoints, onFullValue
	if err := f.depotSvc.UpdateDepot(f.userID, depot); err != nil {
		t.Fatalf("UpdateDepot failed: %v", err)
	}
}

func TestDepotTax(t *testing.T) {
	t.Run("the depot's rate applies to the gain", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10_000)
		f.setPrice(t, 2_000) // value 20000, gain 10000
		f.mustSetTax(t, 2600, false)

		portfolio := f.mustGetPortfolio(t)
		if portfolio.EstimatedTaxInCents != 2_600 || portfolio.Positions[0].EstimatedTaxInCents != 2_600 {
			t.Errorf("tax = %d / %d, want 2600", portfolio.EstimatedTaxInCents, portfolio.Positions[0].EstimatedTaxInCents)
		}
	})

	t.Run("the rate can apply to the whole value, even on a loss", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10_000)
		stockID := f.setPrice(t, 2_000)
		f.mustSetTax(t, 3000, true)
		if tax := f.mustGetPortfolio(t).EstimatedTaxInCents; tax != 6_000 {
			t.Errorf("tax = %d, want 30 %% of 20000", tax)
		}
		f.setPrice(t, 500) // value 5000, loss 5000
		if tax := f.mustGetPortfolio(t).EstimatedTaxInCents; tax != 1_500 {
			t.Errorf("tax = %d, want 30 %% of 5000", tax)
		}
		f.mustPayTax(t, stockID, 2, 200)
		if tax := f.mustGetPortfolio(t).EstimatedTaxInCents; tax != 1_300 {
			t.Errorf("tax = %d, want the paid tax taken off", tax)
		}
	})

	t.Run("both settings are listed", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustSetTax(t, 3000, true)
		depots, err := f.depotSvc.GetDepots(f.userID)
		if err != nil {
			t.Fatalf("GetDepots failed: %v", err)
		}
		if len(depots) != 1 || depots[0].TaxRateBasisPoints != 3000 || !depots[0].TaxOnFullValue {
			t.Errorf("depots = %+v, want 30 %% on the whole value", depots)
		}
	})

	t.Run("a rate outside 0 to 100 % is refused", func(t *testing.T) {
		f := newStockFixture(t)
		for _, rate := range []int{-1, 10_001} {
			depot := domain.Depot{Name: "Odd", WalletID: f.walletID, BudgetID: f.budgetID, TaxRateBasisPoints: rate}
			if err := f.depotSvc.CreateDepot(f.userID, depot); !errors.Is(err, domain.ErrInvalidTaxRate) {
				t.Errorf("create with %d: err = %v, want ErrInvalidTaxRate", rate, err)
			}
			depot.ID = f.depotID
			if err := f.depotSvc.UpdateDepot(f.userID, depot); !errors.Is(err, domain.ErrInvalidTaxRate) {
				t.Errorf("update with %d: err = %v, want ErrInvalidTaxRate", rate, err)
			}
		}
	})
}
