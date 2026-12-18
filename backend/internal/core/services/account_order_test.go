package services

import (
	"errors"
	"testing"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

func TestAccountOrder(t *testing.T) {
	repos := memory.NewCleanRepositories()
	walletSvc := NewWalletService(repos.WalletRepository(), repos.TransactionRepository(), repos.IncomeRepository(), repos.DebtRepository())
	stockSvc := NewStockService(repos.StockRepository(), repos.TradeRepository(), nil)
	depotSvc := NewDepotService(repos.DepotRepository(), repos.WalletRepository(), repos.BudgetRepository(), repos.TradeRepository(), stockSvc)
	budgetSvc := NewBudgetService(repos.BudgetRepository(), repos.TransactionRepository(), repos.IncomeRepository())
	userID := 1

	walletNames := func() []string {
		t.Helper()
		wallets, err := walletSvc.GetWallets(userID)
		if err != nil {
			t.Fatalf("could not load wallets: %v", err)
		}
		names := make([]string, len(wallets))
		for i, w := range wallets {
			names[i] = w.Name
		}
		return names
	}
	depotNames := func() []string {
		t.Helper()
		depots, err := depotSvc.GetDepots(userID)
		if err != nil {
			t.Fatalf("could not load depots: %v", err)
		}
		names := make([]string, len(depots))
		for i, d := range depots {
			names[i] = d.Name
		}
		return names
	}
	equal := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}

	for _, name := range []string{"Giro", "Cash", "Savings"} {
		if err := walletSvc.CreateWallet(userID, domain.Wallet{Name: name}); err != nil {
			t.Fatalf("could not create wallet %q: %v", name, err)
		}
	}
	wallets, _ := walletSvc.GetWallets(userID)
	giro, cash, savings := wallets[0], wallets[1], wallets[2]

	if err := budgetSvc.CreateBudget(userID, domain.Budget{Name: "Invest", LimitCents: 100}); err != nil {
		t.Fatalf("could not create budget: %v", err)
	}
	budgets, _ := budgetSvc.GetBudgets(userID)
	for _, name := range []string{"Zeta", "Alpha"} {
		if err := depotSvc.CreateDepot(userID, domain.Depot{Name: name, WalletID: giro.ID, BudgetID: budgets[0].ID}); err != nil {
			t.Fatalf("could not create depot %q: %v", name, err)
		}
	}

	t.Run("new accounts go last", func(t *testing.T) {
		if got := walletNames(); !equal(got, []string{"Giro", "Cash", "Savings"}) {
			t.Errorf("unexpected wallet order %v", got)
		}
		if got := depotNames(); !equal(got, []string{"Zeta", "Alpha"}) {
			t.Errorf("unexpected depot order %v", got)
		}
	})

	t.Run("reorder sets the order of the list", func(t *testing.T) {
		if err := walletSvc.ReorderWallets(userID, []int{savings.ID, giro.ID, cash.ID}); err != nil {
			t.Fatalf("reorder failed: %v", err)
		}
		if got := walletNames(); !equal(got, []string{"Savings", "Giro", "Cash"}) {
			t.Errorf("unexpected wallet order %v", got)
		}
		depots, _ := depotSvc.GetDepots(userID)
		if err := depotSvc.ReorderDepots(userID, []int{depots[1].ID, depots[0].ID}); err != nil {
			t.Fatalf("reorder failed: %v", err)
		}
		if got := depotNames(); !equal(got, []string{"Alpha", "Zeta"}) {
			t.Errorf("unexpected depot order %v", got)
		}
	})

	t.Run("an edit keeps the position", func(t *testing.T) {
		w, _ := walletSvc.GetWallet(userID, savings.ID)
		w.Name = "Savings account"
		if err := walletSvc.UpdateWallet(userID, w); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got := walletNames(); !equal(got, []string{"Savings account", "Giro", "Cash"}) {
			t.Errorf("unexpected wallet order %v", got)
		}
		depots, _ := depotSvc.GetDepots(userID)
		d, _ := depotSvc.GetDepotByID(userID, depots[1].ID)
		d.Name = "Zulu"
		if err := depotSvc.UpdateDepot(userID, d); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got := depotNames(); !equal(got, []string{"Alpha", "Zulu"}) {
			t.Errorf("unexpected depot order %v", got)
		}
	})

	t.Run("accounts of another user are refused", func(t *testing.T) {
		if err := walletSvc.ReorderWallets(2, []int{giro.ID}); !errors.Is(err, domain.ErrWalletNotFound) {
			t.Errorf("expected ErrWalletNotFound, got %v", err)
		}
		depots, _ := depotSvc.GetDepots(userID)
		if err := depotSvc.ReorderDepots(2, []int{depots[0].ID}); !errors.Is(err, domain.ErrDepotNotFound) {
			t.Errorf("expected ErrDepotNotFound, got %v", err)
		}
	})
}
