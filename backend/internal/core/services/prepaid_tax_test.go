package services

import (
	"testing"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func (f stockFixture) setPrice(t *testing.T, priceInCents int) int {
	t.Helper()
	stock, err := f.repos.StockRepository().FindStockByWKN(testWKN)
	if err != nil {
		t.Fatalf("could not read the stock: %v", err)
	}
	stock.PriceInCents = priceInCents
	if err := f.repos.StockRepository().UpdateStock(stock); err != nil {
		t.Fatalf("could not set the price: %v", err)
	}
	return stock.ID
}

func (f stockFixture) mustPayTax(t *testing.T, stockID, day, amountInCents int) domain.PrepaidTax {
	t.Helper()
	created, err := f.tradeSvc.CreatePrepaidTax(f.userID, domain.PrepaidTax{DepotID: f.depotID, StockID: stockID, AmountInCents: amountInCents, Date: tradeDay(day)})
	if err != nil {
		t.Fatalf("paying %d tax failed: %v", amountInCents, err)
	}
	return created
}

func TestPrepaidTax(t *testing.T) {
	t.Run("estimate is 18.5 % of the gain minus the tax paid", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 2000) // value 20000, gain 10000, tax 1850

		position := f.mustGetPortfolio(t).Positions[0]
		if position.PaidTaxInCents != 0 || position.EstimatedTaxInCents != 1850 {
			t.Fatalf("expected nothing paid and 1850 estimated, got %d / %d", position.PaidTaxInCents, position.EstimatedTaxInCents)
		}

		f.mustPayTax(t, stockID, 2, 300)
		f.mustPayTax(t, stockID, 3, 200)

		portfolio := f.mustGetPortfolio(t)
		position = portfolio.Positions[0]
		if position.PaidTaxInCents != 500 || position.EstimatedTaxInCents != 1350 {
			t.Errorf("expected 500 paid and 1350 estimated, got %d / %d", position.PaidTaxInCents, position.EstimatedTaxInCents)
		}
		if portfolio.PaidTaxInCents != 500 || portfolio.EstimatedTaxInCents != 1350 {
			t.Errorf("expected the totals to match the position, got %d / %d", portfolio.PaidTaxInCents, portfolio.EstimatedTaxInCents)
		}
		if len(position.PrepaidTaxes) != 2 || position.PrepaidTaxes[0].AmountInCents != 200 {
			t.Errorf("expected both payments, newest first, got %+v", position.PrepaidTaxes)
		}
	})

	t.Run("payment books an expense on the depot's wallet and budget", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 1000)

		tax := f.mustPayTax(t, stockID, 2, 300)
		if tax.WalletTransactionID == nil {
			t.Fatal("expected the payment to be linked to a transaction")
		}
		transaction, err := f.txSvc.GetTransactionByID(f.userID, *tax.WalletTransactionID)
		if err != nil {
			t.Fatalf("could not read the transaction: %v", err)
		}
		if transaction.Type != domain.Expense || transaction.AmountInCents != 300 || transaction.WalletID != f.walletID ||
			transaction.BudgetID == nil || *transaction.BudgetID != f.budgetID || transaction.Description != "Vorabpauschale "+testWKN {
			t.Errorf("unexpected transaction %+v", transaction)
		}
		if balance := f.walletBalance(t); balance != -10300 {
			t.Errorf("expected -10000 - 300 on the wallet, got %d", balance)
		}

		if err := f.tradeSvc.DeletePrepaidTax(f.userID, tax.ID); err != nil {
			t.Fatalf("deleting the payment failed: %v", err)
		}
		if balance := f.walletBalance(t); balance != -10000 {
			t.Errorf("expected the expense to be removed with the payment, got %d", balance)
		}
		if paid := f.mustGetPortfolio(t).Positions[0].PaidTaxInCents; paid != 0 {
			t.Errorf("expected nothing paid after the delete, got %d", paid)
		}
	})

	t.Run("no estimate on a loss or when the paid tax covers it", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 900)
		if est := f.mustGetPortfolio(t).Positions[0].EstimatedTaxInCents; est != 0 {
			t.Errorf("expected no tax on a loss, got %d", est)
		}
		f.setPrice(t, 1100) // gain 1000, tax 185
		f.mustPayTax(t, stockID, 2, 500)
		if est := f.mustGetPortfolio(t).Positions[0].EstimatedTaxInCents; est != 0 {
			t.Errorf("expected no tax left, got %d", est)
		}
	})

	t.Run("a sell uses up its share of the paid tax", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 1000)
		f.mustPayTax(t, stockID, 2, 400)
		f.mustSell(t, 3, 4, 4000)

		if paid := f.mustGetPortfolio(t).Positions[0].PaidTaxInCents; paid != 240 {
			t.Errorf("expected 6/10 of 400 left, got %d", paid)
		}
	})

	t.Run("selling everything clears the paid tax", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 1000)
		f.mustPayTax(t, stockID, 2, 400)
		f.mustSell(t, 3, 10, 10000)
		f.mustBuy(t, 4, 5, 5000)

		if paid := f.mustGetPortfolio(t).Positions[0].PaidTaxInCents; paid != 0 {
			t.Errorf("expected the old payment not to count for the new position, got %d", paid)
		}
	})

	t.Run("payment needs shares held on its date", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 3, 10, 10000)
		stockID := f.setPrice(t, 1000)

		_, err := f.tradeSvc.CreatePrepaidTax(f.userID, domain.PrepaidTax{DepotID: f.depotID, StockID: stockID, AmountInCents: 100, Date: tradeDay(2)})
		if err != domain.ErrNoPosition {
			t.Errorf("expected ErrNoPosition before the buy, got %v", err)
		}
		_, err = f.tradeSvc.CreatePrepaidTax(f.userID, domain.PrepaidTax{DepotID: f.depotID, StockID: stockID, AmountInCents: 0, Date: tradeDay(3)})
		if err != domain.ErrInvalidAmount {
			t.Errorf("expected ErrInvalidAmount, got %v", err)
		}
		if count := f.transactionCount(t); count != 1 {
			t.Errorf("expected no transaction from the rejected payments, got %d", count)
		}
		f.mustPayTax(t, stockID, 3, 100) // same day as the buy is fine
	})

	t.Run("another user cannot pay on or delete from the depot", func(t *testing.T) {
		f := newStockFixture(t)
		f.mustBuy(t, 1, 10, 10000)
		stockID := f.setPrice(t, 1000)
		tax := f.mustPayTax(t, stockID, 2, 100)

		if _, err := f.tradeSvc.CreatePrepaidTax(2, domain.PrepaidTax{DepotID: f.depotID, StockID: stockID, AmountInCents: 100, Date: tradeDay(2)}); err == nil {
			t.Error("expected another user's payment to be refused")
		}
		if err := f.tradeSvc.DeletePrepaidTax(2, tax.ID); err != domain.ErrUnauthorized {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}
	})
}
