package services

import (
	"errors"
	"testing"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestAccountColors(t *testing.T) {
	repos := memory.NewCleanRepositories()
	walletSvc := NewWalletService(repos.WalletRepository(), repos.TransactionRepository(), repos.IncomeRepository(), repos.DebtRepository())
	stockSvc := NewStockService(repos.StockRepository(), repos.TradeRepository(), nil)
	depotSvc := NewDepotService(repos.DepotRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.TradeRepository(), stockSvc)
	userID := 1

	t.Run("a wallet keeps its color, lowercased, and can change it", func(t *testing.T) {
		if err := walletSvc.CreateWallet(userID, domain.Wallet{Name: "Giro", Color: "#0EA5E9"}); err != nil {
			t.Fatalf("create failed: %v", err)
		}
		wallets, _ := walletSvc.GetWallets(userID)
		if len(wallets) != 1 || wallets[0].Color != "#0ea5e9" {
			t.Fatalf("unexpected wallets %+v", wallets)
		}
		w := wallets[0]
		w.Color = ""
		if err := walletSvc.UpdateWallet(userID, w); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got, _ := walletSvc.GetWallet(userID, w.ID); got.Color != "" {
			t.Errorf("expected the color to be cleared, got %q", got.Color)
		}
	})

	t.Run("an invalid color is refused", func(t *testing.T) {
		if err := walletSvc.CreateWallet(userID, domain.Wallet{Name: "Cash", Color: "blue"}); !errors.Is(err, domain.ErrInvalidAccountColor) {
			t.Errorf("expected ErrInvalidAccountColor, got %v", err)
		}
	})

	t.Run("a depot carries its color into the DTO", func(t *testing.T) {
		wallets, _ := walletSvc.GetWallets(userID)
		if err := repos.BudgetRepository().SaveBudget(domain.Budget{ID: 500, UserID: userID, Name: "Invest"}); err != nil {
			t.Fatalf("could not seed the budget: %v", err)
		}
		if err := depotSvc.CreateDepot(userID, domain.Depot{Name: "ETF", WalletID: wallets[0].ID, BudgetID: 500, Color: "#22C55E"}); err != nil {
			t.Fatalf("create depot failed: %v", err)
		}
		depots, err := depotSvc.GetDepots(userID)
		if err != nil || len(depots) != 1 || depots[0].Color != "#22c55e" {
			t.Errorf("unexpected depots %+v, %v", depots, err)
		}
		if err := depotSvc.CreateDepot(userID, domain.Depot{Name: "Bad", WalletID: wallets[0].ID, BudgetID: 500, Color: "#123"}); !errors.Is(err, domain.ErrInvalidAccountColor) {
			t.Errorf("expected ErrInvalidAccountColor, got %v", err)
		}
	})
}
