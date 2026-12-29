package memory

import (
	"slices"
	"sort"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type TransactionRepository struct {
	repo *inMemoryRepositories
}

func (r *TransactionRepository) SaveTransaction(t domain.Transaction) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	return r.saveLocked(t), nil
}

// SaveTransactions saves all transactions under one lock; nothing in it can
// fail halfway, so it is all-or-nothing like the Postgres version.
func (r *TransactionRepository) SaveTransactions(ts []domain.Transaction) ([]int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	ids := make([]int, 0, len(ts))
	for _, t := range ts {
		ids = append(ids, r.saveLocked(t))
	}
	return ids, nil
}

// saveLocked stores a transaction and adjusts the wallet and budget (or goal)
// balances. The caller holds the write lock.
func (r *TransactionRepository) saveLocked(t domain.Transaction) int {
	if t.ID == 0 {
		t.ID = r.repo.nextID()
	}
	t.TagIDs = tagIDsOrEmpty(t.TagIDs)
	r.adjustGoalLocked(t.GoalID, signedAmount(t))

	if t.BudgetID != nil {
		budget, ok := r.repo.budgets[*t.BudgetID]
		if ok {
			adjustment := t.AmountInCents
			if t.Type == domain.Expense {
				adjustment = -t.AmountInCents
			}
			budget.BalanceCents += adjustment
			budget.Visible = true
			r.repo.budgets[*t.BudgetID] = budget
		}
	}

	wallet, ok := r.repo.wallets[t.WalletID]
	if ok {
		wallet.BalanceCents += t.WalletEffectInCents()
		r.repo.wallets[t.WalletID] = wallet
	}

	r.repo.transactions[t.ID] = t
	return t.ID
}

func (r *TransactionRepository) GetTransactionByID(id int) (domain.Transaction, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	t, ok := r.repo.transactions[id]
	if !ok {
		return domain.Transaction{}, domain.ErrTransactionNotFound
	}
	t.TagIDs = tagIDsOrEmpty(t.TagIDs)
	return t, nil
}

func (r *TransactionRepository) GetTransactionCount(userID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Transaction
	for _, t := range r.repo.transactions {
		if t.UserID == userID {
			res = append(res, t)
		}
	}
	return len(res), nil
}

func (r *TransactionRepository) FindTransactionsByUser(userID int, limit int, offset int) ([]domain.TransactionDTO, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Transaction
	for _, t := range r.repo.transactions {
		if t.UserID == userID {
			res = append(res, t)
		}
	}

	sort.Slice(res, func(i, j int) bool {
		if res[i].Date.Equal(res[j].Date) {
			return res[i].ID > res[j].ID
		}
		return res[i].Date.After(res[j].Date)
	})

	start := offset
	if start >= len(res) {
		return []domain.TransactionDTO{}, nil
	}

	end := offset + limit
	if end > len(res) || limit <= 0 {
		end = len(res)
	}

	paginatedTxs := res[start:end]

	dtos := make([]domain.TransactionDTO, 0, len(paginatedTxs))
	for _, t := range paginatedTxs {
		dtos = append(dtos, r.toDTOLocked(t))
	}

	return dtos, nil
}

// searchLocked returns the transactions a search matches, in no particular
// order. The caller holds the lock.
func (r *TransactionRepository) searchLocked(userID int, criteria domain.TransactionSearchCriteria) []domain.Transaction {
	var searchQuery *domain.SearchQueryNode
	if criteria.SearchTerm != nil && *criteria.SearchTerm != "" {
		searchQuery = domain.ParseSearchQuery(*criteria.SearchTerm)
	}

	var filtered []domain.Transaction
	for _, t := range r.repo.transactions {
		if t.UserID != userID {
			continue
		}

		if searchQuery != nil && !searchQuery.Matches(t.Description) {
			continue
		}

		if criteria.FromDate != nil && t.Date.Before(*criteria.FromDate) {
			continue
		}
		if criteria.UntilDate != nil && t.Date.After(*criteria.UntilDate) {
			continue
		}

		if ids := criteria.BudgetFilter(); ids != nil {
			if t.BudgetID == nil || !slices.Contains(ids, *t.BudgetID) {
				continue
			}
		}

		if criteria.WalletID != nil && (t.WalletID != *criteria.WalletID || t.DebtShareInCents < 0) {
			continue
		}

		if criteria.GoalID != nil && (t.GoalID == nil || *t.GoalID != *criteria.GoalID) {
			continue
		}

		if criteria.TagID != nil && !slices.Contains(t.TagIDs, *criteria.TagID) {
			continue
		}

		if criteria.Type != nil && t.Type != *criteria.Type {
			continue
		}

		filtered = append(filtered, t)
	}
	return filtered
}

// A lineKey is what the transactions on one line of a grouped search have in
// common. Everything but an income is a line of its own, by its id.
type lineKey struct {
	id          int
	day         string
	description string
	walletID    int
}

func lineKeyOf(t domain.Transaction) lineKey {
	key := lineKey{day: t.Date.Format(time.DateOnly), description: t.Description, walletID: t.WalletID}
	if t.Type != domain.Income {
		key.id = t.ID
	}
	return key
}

// groupLines collects transactions into the lines of a grouped search, newest
// first. As in Postgres, a line takes the place of its newest transaction.
func groupLines(transactions []domain.Transaction) [][]domain.Transaction {
	byKey := make(map[lineKey][]domain.Transaction)
	for _, t := range transactions {
		byKey[lineKeyOf(t)] = append(byKey[lineKeyOf(t)], t)
	}
	lines := make([][]domain.Transaction, 0, len(byKey))
	for _, line := range byKey {
		sort.Slice(line, func(i, j int) bool { return line[i].ID > line[j].ID })
		lines = append(lines, line)
	}
	sort.Slice(lines, func(i, j int) bool {
		a, b := lines[i][0], lines[j][0]
		if dayA, dayB := lineKeyOf(a).day, lineKeyOf(b).day; dayA != dayB {
			return dayA > dayB
		}
		return a.ID > b.ID
	})
	return lines
}

// pageOf cuts one page out of items.
func pageOf[T any](items []T, criteria domain.TransactionSearchCriteria) []T {
	start := min((criteria.Page-1)*criteria.PageSize, len(items))
	return items[start:min(start+criteria.PageSize, len(items))]
}

func (r *TransactionRepository) SearchTransactions(userID int, criteria domain.TransactionSearchCriteria) ([]domain.TransactionDTO, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()

	filtered := r.searchLocked(userID, criteria)
	dtos := []domain.TransactionDTO{}

	if criteria.Grouped {
		for _, line := range pageOf(groupLines(filtered), criteria) {
			for _, t := range line {
				dto := r.toDTOLocked(t)
				if len(line) > 1 {
					groupID := line[0].ID
					dto.GroupID = &groupID
				}
				dtos = append(dtos, dto)
			}
		}
		return dtos, nil
	}

	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Date.Equal(filtered[j].Date) {
			return filtered[i].ID > filtered[j].ID
		}
		return filtered[i].Date.After(filtered[j].Date)
	})

	for _, t := range pageOf(filtered, criteria) {
		dtos = append(dtos, r.toDTOLocked(t))
	}
	return dtos, nil
}

func (r *TransactionRepository) CountSearchedTransactions(userID int, criteria domain.TransactionSearchCriteria) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()

	return len(r.searchLocked(userID, criteria)), nil
}

func (r *TransactionRepository) CountSearchedLines(userID int, criteria domain.TransactionSearchCriteria) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()

	return len(groupLines(r.searchLocked(userID, criteria))), nil
}

func (r *TransactionRepository) SumSearchedTransactionAmounts(userID int, criteria domain.TransactionSearchCriteria) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()

	var sum int
	for _, t := range r.searchLocked(userID, criteria) {
		if criteria.WalletID != nil {
			sum += t.WalletEffectInCents()
		} else {
			sum += signedAmount(t)
		}
	}

	return sum, nil
}

func (r *TransactionRepository) DeleteTransaction(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	tx, exists := r.repo.transactions[id]
	if !exists {
		return domain.ErrTransactionNotFound
	}

	adjustment := -tx.AmountInCents
	if tx.Type == domain.Expense {
		adjustment = tx.AmountInCents
	}

	if tx.BudgetID != nil {
		budget, ok := r.repo.budgets[*tx.BudgetID]
		if ok {
			budget.BalanceCents += adjustment
			r.repo.budgets[*tx.BudgetID] = budget
		}
	}
	r.adjustGoalLocked(tx.GoalID, adjustment)

	wallet, ok := r.repo.wallets[tx.WalletID]
	if ok {
		wallet.BalanceCents -= tx.WalletEffectInCents()
		r.repo.wallets[tx.WalletID] = wallet
	}

	delete(r.repo.transactions, id)
	return nil
}

func (r *TransactionRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, t := range r.repo.transactions {
		if t.UserID == userID {
			delete(r.repo.transactions, id)
		}
	}
	return nil
}

func (r *TransactionRepository) UpdateTransaction(t domain.Transaction) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	if _, ok := r.repo.transactions[t.ID]; !ok {
		return domain.ErrTransactionNotFound
	}
	r.updateLocked(t, true)
	return nil
}

// UpdateTransactions checks that all transactions exist before it changes any,
// so it is all-or-nothing like the Postgres version.
func (r *TransactionRepository) UpdateTransactions(ts []domain.Transaction) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	for _, t := range ts {
		if _, ok := r.repo.transactions[t.ID]; !ok {
			return domain.ErrTransactionNotFound
		}
	}
	for _, t := range ts {
		r.updateLocked(t, isNewBudget(r.repo.transactions[t.ID].BudgetID, t.BudgetID))
	}
	return nil
}

// isNewBudget reports whether an update books the transaction on a budget it
// was not on before.
func isNewBudget(oldID, newID *int) bool {
	return newID != nil && (oldID == nil || *oldID != *newID)
}

// updateLocked replaces an existing transaction and moves its amounts from the
// old balances to the new ones; showBudget makes its budget visible. The
// caller holds the write lock.
func (r *TransactionRepository) updateLocked(t domain.Transaction, showBudget bool) {
	oldT := r.repo.transactions[t.ID]

	oldAdjustment := oldT.AmountInCents
	if oldT.Type == domain.Income {
		oldAdjustment = -oldT.AmountInCents
	}
	if oldT.BudgetID != nil {
		if budget, ok := r.repo.budgets[*oldT.BudgetID]; ok {
			budget.BalanceCents += oldAdjustment
			r.repo.budgets[*oldT.BudgetID] = budget
		}
	}
	if wallet, ok := r.repo.wallets[oldT.WalletID]; ok {
		wallet.BalanceCents -= oldT.WalletEffectInCents()
		r.repo.wallets[oldT.WalletID] = wallet
	}
	r.adjustGoalLocked(oldT.GoalID, oldAdjustment)

	t.TagIDs = tagIDsOrEmpty(t.TagIDs)
	r.repo.transactions[t.ID] = t

	newAdjustment := t.AmountInCents
	if t.Type == domain.Expense {
		newAdjustment = -t.AmountInCents
	}
	if t.BudgetID != nil {
		if budget, ok := r.repo.budgets[*t.BudgetID]; ok {
			budget.BalanceCents += newAdjustment
			budget.Visible = budget.Visible || showBudget
			r.repo.budgets[*t.BudgetID] = budget
		}
	}
	if wallet, ok := r.repo.wallets[t.WalletID]; ok {
		wallet.BalanceCents += t.WalletEffectInCents()
		r.repo.wallets[t.WalletID] = wallet
	}
	r.adjustGoalLocked(t.GoalID, newAdjustment)
}

// adjustGoalLocked adds amount to the goal's balance, if there is a goal. The
// caller holds the write lock.
func (r *TransactionRepository) adjustGoalLocked(goalID *int, amount int) {
	if goalID == nil {
		return
	}
	if goal, ok := r.repo.goals[*goalID]; ok {
		goal.BalanceCents += amount
		r.repo.goals[*goalID] = goal
	}
}

// signedAmount is what the transaction adds to its balances: negative for an
// expense.
func signedAmount(t domain.Transaction) int {
	if t.Type == domain.Expense {
		return -t.AmountInCents
	}
	return t.AmountInCents
}

// toDTO builds the list entry of a transaction. The caller holds the lock.
func (r *TransactionRepository) toDTOLocked(t domain.Transaction) domain.TransactionDTO {
	var budgetName, goalName string
	if t.BudgetID != nil {
		if budget, ok := r.repo.budgets[*t.BudgetID]; ok {
			budgetName = budget.Name
		}
	}
	if t.GoalID != nil {
		if goal, ok := r.repo.goals[*t.GoalID]; ok {
			goalName = goal.Name
		}
	}
	var debtName string
	isLoanPayment := false
	if t.DebtID != nil {
		debt := r.repo.debts[*t.DebtID]
		debtName, isLoanPayment = debt.Description, debt.IsLoan()
	}
	wallet := r.repo.wallets[t.WalletID]
	return domain.TransactionDTO{
		ID:            t.ID,
		Date:          t.Date,
		Description:   t.Description,
		AmountInCents: t.AmountInCents,
		Type:          t.Type,
		BudgetName:    budgetName,
		GoalName:      goalName,
		WalletName:    wallet.Name,
		IsPending:     t.IsPending != nil && *t.IsPending,
		TagIDs:        tagIDsOrEmpty(t.TagIDs),

		DebtShareInCents: t.DebtShareInCents,
		FullPriceInCents: t.FullPriceInCents,
		DebtName:         debtName,
		IsLoanPayment:    isLoanPayment,
	}
}

func (r *TransactionRepository) CreateTransfer(from, to domain.Transaction) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	if from.ID == 0 {
		from.ID = r.repo.nextID()
	}
	r.repo.transactions[from.ID] = from
	fromWallet, ok := r.repo.wallets[from.WalletID]
	if !ok {
		return domain.ErrWalletNotFound
	}
	fromWallet.BalanceCents -= from.AmountInCents
	r.repo.wallets[from.WalletID] = fromWallet

	if to.ID == 0 {
		to.ID = r.repo.nextID()
	}
	r.repo.transactions[to.ID] = to
	toWallet, ok := r.repo.wallets[to.WalletID]
	if !ok {
		return domain.ErrWalletNotFound
	}
	toWallet.BalanceCents += to.AmountInCents
	r.repo.wallets[to.WalletID] = toWallet

	return nil
}

func (r *TransactionRepository) CountTransactionsByBudgetID(budgetID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, t := range r.repo.transactions {
		if t.BudgetID != nil && *t.BudgetID == budgetID {
			count++
		}
	}
	return count, nil
}

func (r *TransactionRepository) CountTransactionsByWalletID(walletID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, t := range r.repo.transactions {
		if t.WalletID == walletID {
			count++
		}
	}
	return count, nil
}

func (r *TransactionRepository) CountTransactionsPerTag(userID int) (map[int]int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	counts := make(map[int]int)
	for _, t := range r.repo.transactions {
		if t.UserID != userID {
			continue
		}
		for _, tagID := range t.TagIDs {
			counts[tagID]++
		}
	}
	return counts, nil
}

// tagIDsOrEmpty returns a copy of ids that is never nil, so a stored
// transaction shares no slice with its caller and its JSON is always a list.
func tagIDsOrEmpty(ids []int) []int {
	if ids == nil {
		return []int{}
	}
	return slices.Clone(ids)
}
