package services

import (
	"strings"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type budgetService struct {
	budgetRepo      ports.BudgetRepository
	transactionRepo ports.TransactionRepository
	incomeRepo      ports.IncomeRepository
}

func NewBudgetService(budgetRepo ports.BudgetRepository, transactionRepo ports.TransactionRepository, incomeRepo ports.IncomeRepository) ports.BudgetService {
	return &budgetService{budgetRepo: budgetRepo, transactionRepo: transactionRepo, incomeRepo: incomeRepo}
}

func (s *budgetService) CreateBudget(userID int, b domain.Budget) error {
	b.UserID = userID
	b.Visible = true

	if strings.TrimSpace(b.Name) == "" {
		return domain.ErrMissingBudget
	}

	if b.LimitCents <= 0 {
		return domain.ErrInvalidAmount
	}

	if err := s.validateAppearanceAndParent(userID, &b); err != nil {
		return err
	}

	order, err := s.nextSortOrder(userID, b.ParentID)
	if err != nil {
		return err
	}
	b.SortOrder = order

	return s.budgetRepo.SaveBudget(b)
}

// validateAppearanceAndParent defaults an empty color or icon, rejects invalid
// ones, and checks that the parent belongs to the user and would not close a
// cycle (b.ID is 0 for a new budget, which no parent chain can contain).
func (s *budgetService) validateAppearanceAndParent(userID int, b *domain.Budget) error {
	b.Color = strings.TrimSpace(b.Color)
	if b.Color == "" {
		b.Color = domain.DefaultBudgetColor
	}
	if !domain.IsValidBudgetColor(b.Color) {
		return domain.ErrInvalidBudgetColor
	}
	b.Icon = strings.TrimSpace(b.Icon)
	if b.Icon == "" {
		b.Icon = domain.DefaultBudgetIcon
	}
	if !domain.IsValidBudgetIcon(b.Icon) {
		return domain.ErrInvalidBudgetIcon
	}

	if b.ParentID == nil {
		return nil
	}
	// Walk up from the new parent: reaching b itself means b would become
	// its own ancestor. The visited set guards against a corrupt existing cycle.
	visited := map[int]bool{}
	for id := b.ParentID; id != nil; {
		if *id == b.ID {
			return domain.ErrInvalidBudgetParent
		}
		if visited[*id] {
			return domain.ErrInvalidBudgetParent
		}
		visited[*id] = true
		parent, err := s.budgetRepo.GetBudgetByID(*id)
		if err != nil || parent.UserID != userID {
			return domain.ErrBudgetNotFound
		}
		id = parent.ParentID
	}
	return nil
}

func (s *budgetService) GetBudget(userID int, id int) (domain.Budget, error) {
	budget, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return domain.Budget{}, err
	}

	if budget.UserID != userID {
		return domain.Budget{}, domain.ErrUnauthorized
	}

	all, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return domain.Budget{}, err
	}
	if budget.CanDelete, err = s.canDelete(budget, parentIDs(all)); err != nil {
		return domain.Budget{}, err
	}

	return budget, nil
}

func (s *budgetService) GetBudgets(userID int) ([]domain.Budget, error) {
	budgets, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return nil, err
	}

	parents := parentIDs(budgets)
	for i := range budgets {
		if budgets[i].CanDelete, err = s.canDelete(budgets[i], parents); err != nil {
			return nil, err
		}
	}

	return budgets, nil
}

func (s *budgetService) GetTotalOfBudgets(userID int) (int, error) {
	budgets, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return 0, err
	}

	var totalBalance int
	for _, b := range budgets {
		totalBalance += b.BalanceCents
	}

	return totalBalance, nil
}

func (s *budgetService) UpdateBudget(userID int, budget domain.Budget) error {
	existingBudget, err := s.budgetRepo.GetBudgetByID(budget.ID)
	if err != nil {
		return err
	}

	if existingBudget.UserID != userID {
		return domain.ErrUnauthorized
	}

	if strings.TrimSpace(budget.Name) == "" {
		return domain.ErrMissingDescription
	}
	if budget.LimitCents <= 0 {
		return domain.ErrInvalidAmount
	}
	if err := s.validateAppearanceAndParent(userID, &budget); err != nil {
		return err
	}

	// The order is changed only by ReorderBudgets; a budget moved under
	// another parent goes to the end of its new siblings.
	budget.SortOrder = existingBudget.SortOrder
	if !sameParent(existingBudget.ParentID, budget.ParentID) {
		if budget.SortOrder, err = s.nextSortOrder(userID, budget.ParentID); err != nil {
			return err
		}
	}

	return s.budgetRepo.UpdateBudget(budget)
}

func (s *budgetService) ReorderBudgets(userID int, budgetIDs []int) error {
	ids := domain.UniqueIDs(budgetIDs)
	if len(ids) == 0 {
		return nil
	}
	var parentID *int
	for i, id := range ids {
		b, err := s.budgetRepo.GetBudgetByID(id)
		if err != nil || b.UserID != userID {
			return domain.ErrBudgetNotFound
		}
		if i == 0 {
			parentID = b.ParentID
		} else if !sameParent(parentID, b.ParentID) {
			return domain.ErrInvalidBudgetOrder
		}
	}
	return s.budgetRepo.SetBudgetOrder(ids)
}

// nextSortOrder is one past the highest SortOrder among the budgets under
// parentID, so a new child goes last.
func (s *budgetService) nextSortOrder(userID int, parentID *int) (int, error) {
	budgets, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return 0, err
	}
	next := 0
	for _, b := range budgets {
		if sameParent(b.ParentID, parentID) && b.SortOrder >= next {
			next = b.SortOrder + 1
		}
	}
	return next, nil
}

func sameParent(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (s *budgetService) SetBudgetVisibility(userID, id int, visible bool) error {
	existing, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return err
	}

	if existing.UserID != userID {
		return domain.ErrUnauthorized
	}

	return s.budgetRepo.SetBudgetVisibility(id, visible)
}

func (s *budgetService) CreateBudgetTransfer(userID, fromBudgetID, toBudgetID, amount int) error {
	if fromBudgetID == toBudgetID {
		return domain.ErrSameBudgetTransfer
	}

	if amount <= 0 {
		return domain.ErrInvalidAmount
	}

	fromBudget, err := s.budgetRepo.GetBudgetByID(fromBudgetID)
	if err != nil || fromBudget.UserID != userID {
		return domain.ErrBudgetNotFound
	}

	toBudget, err := s.budgetRepo.GetBudgetByID(toBudgetID)
	if err != nil || toBudget.UserID != userID {
		return domain.ErrBudgetNotFound
	}

	return s.budgetRepo.CreateBudgetTransfer(fromBudgetID, toBudgetID, amount)
}

func (s *budgetService) RecalculateBudgetBalances(userID int) ([]domain.Budget, error) {
	budgets, err := s.budgetRepo.RecalculateBudgetBalances(userID)
	if err != nil {
		return nil, err
	}

	parents := parentIDs(budgets)
	for i := range budgets {
		if budgets[i].CanDelete, err = s.canDelete(budgets[i], parents); err != nil {
			return nil, err
		}
	}

	return budgets, nil
}

func (s *budgetService) DeleteBudget(userID int, id int) error {
	existing, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrUnauthorized
	}
	all, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return err
	}
	if parentIDs(all)[id] {
		return domain.ErrHasChildBudgets
	}
	transactionCount, err := s.transactionRepo.CountTransactionsByBudgetID(id)
	if err != nil {
		return err
	}
	if transactionCount > 0 {
		return domain.ErrNotEmpty
	}
	incomeCount, err := s.incomeRepo.CountIncomesByBudgetID(id)
	if err != nil {
		return err
	}
	if incomeCount > 0 {
		return domain.ErrUsedByIncome
	}

	return s.budgetRepo.DeleteBudget(id)
}

// canDelete mirrors DeleteBudget: a budget can only go when it is empty, has no
// child budgets, no transactions and no recurring income uses it.
func (s *budgetService) canDelete(budget domain.Budget, parents map[int]bool) (bool, error) {
	if budget.BalanceCents != 0 {
		return false, nil
	}
	if parents[budget.ID] {
		return false, nil
	}
	count, err := s.transactionRepo.CountTransactionsByBudgetID(budget.ID)
	if err != nil || count > 0 {
		return false, err
	}
	count, err = s.incomeRepo.CountIncomesByBudgetID(budget.ID)
	if err != nil || count > 0 {
		return false, err
	}
	return true, nil
}

// parentIDs is the set of budget ids that at least one budget points to.
func parentIDs(budgets []domain.Budget) map[int]bool {
	parents := make(map[int]bool)
	for _, b := range budgets {
		if b.ParentID != nil {
			parents[*b.ParentID] = true
		}
	}
	return parents
}

// budgetSubtreeIDs is rootID followed by the ids of all its descendants. The
// visited set keeps a corrupt cycle from looping forever.
func budgetSubtreeIDs(budgets []domain.Budget, rootID int) []int {
	children := make(map[int][]int)
	for _, b := range budgets {
		if b.ParentID != nil {
			children[*b.ParentID] = append(children[*b.ParentID], b.ID)
		}
	}
	ids := []int{rootID}
	visited := map[int]bool{rootID: true}
	for i := 0; i < len(ids); i++ {
		for _, child := range children[ids[i]] {
			if !visited[child] {
				visited[child] = true
				ids = append(ids, child)
			}
		}
	}
	return ids
}

const recentTransactionCount = 5

func (s *budgetService) GetBudgetInsights(userID, id int, now time.Time, months int) (domain.BudgetInsights, error) {
	budget, err := s.budgetRepo.GetBudgetByID(id)
	if err != nil {
		return domain.BudgetInsights{}, err
	}
	if budget.UserID != userID {
		return domain.BudgetInsights{}, domain.ErrUnauthorized
	}
	if months < 1 {
		months = 1
	}

	all, err := s.budgetRepo.FindBudgetsByUser(userID)
	if err != nil {
		return domain.BudgetInsights{}, err
	}
	ids := budgetSubtreeIDs(all, id)
	inSubtree := make(map[int]bool, len(ids))
	for _, i := range ids {
		inSubtree[i] = true
	}

	insights := domain.BudgetInsights{BudgetID: id, Months: []domain.BudgetMonth{}, Recent: []domain.TransactionDTO{}}
	for _, b := range all {
		if inSubtree[b.ID] {
			insights.LimitCents += b.LimitCents
		}
	}

	base := domain.TransactionSearchCriteria{BudgetIDs: ids}
	expenses := base
	expense := domain.Expense
	expenses.Type = &expense

	if insights.TransactionCount, err = s.transactionRepo.CountSearchedTransactions(userID, base); err != nil {
		return domain.BudgetInsights{}, err
	}
	spent, err := s.transactionRepo.SumSearchedTransactionAmounts(userID, expenses)
	if err != nil {
		return domain.BudgetInsights{}, err
	}
	insights.TotalSpentInCents = -spent

	recent := base
	recent.Page, recent.PageSize = 1, recentTransactionCount
	if insights.Recent, err = s.transactionRepo.SearchTransactions(userID, recent); err != nil {
		return domain.BudgetInsights{}, err
	}
	if insights.Recent == nil {
		insights.Recent = []domain.TransactionDTO{}
	}

	currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	averagedMonths := 0

	// The search sorts newest first, so the last page of size one is the oldest.
	if insights.TransactionCount > 0 {
		oldest := base
		oldest.Page, oldest.PageSize = insights.TransactionCount, 1
		first, err := s.transactionRepo.SearchTransactions(userID, oldest)
		if err != nil {
			return domain.BudgetInsights{}, err
		}
		if len(first) == 1 {
			firstMonth := time.Date(first[0].Date.Year(), first[0].Date.Month(), 1, 0, 0, 0, 0, time.UTC)
			label := firstMonth.Format("2006-01")
			insights.FirstMonth = &label
			// Not positive when there are only future-dated transactions.
			span := (currentMonth.Year()-firstMonth.Year())*12 + int(currentMonth.Month()-firstMonth.Month()) + 1
			averagedMonths = min(span, months)
		}
	}

	spentInMonths := 0
	for i := months - 1; i >= 0; i-- {
		from := currentMonth.AddDate(0, -i, 0)
		// Transaction dates are pinned to 12:00 UTC, so end the month on its
		// last second rather than at midnight of its last day.
		until := from.AddDate(0, 1, 0).Add(-time.Second)
		month := expenses
		month.FromDate, month.UntilDate = &from, &until
		sum, err := s.transactionRepo.SumSearchedTransactionAmounts(userID, month)
		if err != nil {
			return domain.BudgetInsights{}, err
		}
		insights.Months = append(insights.Months, domain.BudgetMonth{Month: from.Format("2006-01"), SpentInCents: -sum})
		spentInMonths -= sum
	}
	if averagedMonths > 0 {
		insights.AveragePerMonthInCents = spentInMonths / averagedMonths
	}

	return insights, nil
}
