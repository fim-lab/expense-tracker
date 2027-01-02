package memory

import (
	"log"
	"sync"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

type inMemoryRepositories struct {
	mu           sync.RWMutex
	transactions map[int]domain.Transaction
	budgets      map[int]domain.Budget
	budgetGroups map[int]domain.BudgetGroup
	wallets      map[int]domain.Wallet
	users        map[string]domain.User
	sessions     map[string]domain.Session
	depots       map[int]domain.Depot
	trades       map[int]domain.Trade
	prepaidTaxes map[int]domain.PrepaidTax
	stockSplits  map[int]domain.StockSplit
	bills        map[int]domain.Bill
	incomes      map[int]domain.RecurringIncome
	debts        map[int]domain.Debt
	pensions     map[int]domain.Pension
	assets       map[int]domain.Asset
	goals        map[int]domain.Goal
	tags         map[int]domain.Tag
	stocks       map[int]domain.Stock
	lastID       int
}

func NewSeededRepositories() ports.Repositories {
	repo := NewInMemoryRepositories()
	repo.seed()
	return repo
}

func NewCleanRepositories() ports.Repositories {
	return NewInMemoryRepositories()
}

func NewInMemoryRepositories() *inMemoryRepositories {
	return &inMemoryRepositories{
		transactions: make(map[int]domain.Transaction),
		budgets:      make(map[int]domain.Budget),
		budgetGroups: make(map[int]domain.BudgetGroup),
		wallets:      make(map[int]domain.Wallet),
		users:        make(map[string]domain.User),
		sessions:     make(map[string]domain.Session),
		depots:       make(map[int]domain.Depot),
		trades:       make(map[int]domain.Trade),
		prepaidTaxes: make(map[int]domain.PrepaidTax),
		stockSplits:  make(map[int]domain.StockSplit),
		bills:        make(map[int]domain.Bill),
		incomes:      make(map[int]domain.RecurringIncome),
		debts:        make(map[int]domain.Debt),
		pensions:     make(map[int]domain.Pension),
		assets:       make(map[int]domain.Asset),
		goals:        make(map[int]domain.Goal),
		tags:         make(map[int]domain.Tag),
		stocks:       make(map[int]domain.Stock),
		lastID:       0,
	}
}

func (r *inMemoryRepositories) nextID() int {
	r.lastID++
	return r.lastID
}

func (r *inMemoryRepositories) seed() {
	// Username: demo | Password: demo
	demoUsername := "demo"
	hash, _ := bcrypt.GenerateFromPassword([]byte(demoUsername), bcrypt.DefaultCost)

	userRepo := r.UserRepository()

	userRepo.SaveUser(domain.User{
		Username:     demoUsername,
		PasswordHash: string(hash),
	})
	_, err := userRepo.GetUserByUsername(demoUsername)
	if err != nil {
		log.Fatal("Could not initiate demo User", err)
	}
}

func (r *inMemoryRepositories) UserRepository() ports.UserRepository {
	return &UserRepository{repo: r}
}

func (r *inMemoryRepositories) SessionRepository() ports.SessionRepository {
	return &SessionRepository{repo: r}
}

func (r *inMemoryRepositories) BudgetRepository() ports.BudgetRepository {
	return &BudgetRepository{repo: r}
}

func (r *inMemoryRepositories) BudgetGroupRepository() ports.BudgetGroupRepository {
	return &BudgetGroupRepository{repo: r}
}

func (r *inMemoryRepositories) WalletRepository() ports.WalletRepository {
	return &WalletRepository{repo: r}
}

func (r *inMemoryRepositories) DepotRepository() ports.DepotRepository {
	return &DepotRepository{repo: r}
}

func (r *inMemoryRepositories) TradeRepository() ports.TradeRepository {
	return &TradeRepository{repo: r}
}

func (r *inMemoryRepositories) TransactionRepository() ports.TransactionRepository {
	return &TransactionRepository{repo: r}
}

func (r *inMemoryRepositories) BillRepository() ports.BillRepository {
	return &BillRepository{repo: r}
}

func (r *inMemoryRepositories) IncomeRepository() ports.IncomeRepository {
	return &IncomeRepository{repo: r}
}

func (r *inMemoryRepositories) DebtRepository() ports.DebtRepository {
	return &DebtRepository{repo: r}
}

func (r *inMemoryRepositories) PensionRepository() ports.PensionRepository {
	return &PensionRepository{repo: r}
}

func (r *inMemoryRepositories) AssetRepository() ports.AssetRepository {
	return &AssetRepository{repo: r}
}

func (r *inMemoryRepositories) GoalRepository() ports.GoalRepository {
	return &GoalRepository{repo: r}
}

func (r *inMemoryRepositories) TagRepository() ports.TagRepository {
	return &TagRepository{repo: r}
}

func (r *inMemoryRepositories) StockRepository() ports.StockRepository {
	return &StockRepository{repo: r}
}
