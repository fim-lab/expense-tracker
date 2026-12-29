package services

import (
	"fmt"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type transactionService struct {
	transactionRepo ports.TransactionRepository
	budgetRepo      ports.BudgetRepository
	walletRepo      ports.WalletRepository
	tagRepo         ports.TagRepository
	goalRepo        ports.GoalRepository
	debtRepo        ports.DebtRepository
}

func NewTransactionService(transactionRepo ports.TransactionRepository, budgetRepo ports.BudgetRepository, walletRepo ports.WalletRepository, tagRepo ports.TagRepository, goalRepo ports.GoalRepository, debtRepo ports.DebtRepository) ports.TransactionService {
	return &transactionService{transactionRepo: transactionRepo, budgetRepo: budgetRepo, walletRepo: walletRepo, tagRepo: tagRepo, goalRepo: goalRepo, debtRepo: debtRepo}
}

func (s *transactionService) CreateTransaction(userID int, t domain.Transaction) (int, error) {
	t, err := s.prepareNew(userID, t)
	if err != nil {
		return 0, err
	}
	return s.transactionRepo.SaveTransaction(t)
}

func (s *transactionService) CreateTransactions(userID int, ts []domain.Transaction) ([]int, error) {
	prepared := make([]domain.Transaction, 0, len(ts))
	for _, t := range ts {
		t, err := s.prepareNew(userID, t)
		if err != nil {
			return nil, err
		}
		prepared = append(prepared, t)
	}
	return s.transactionRepo.SaveTransactions(prepared)
}

// prepareNew applies the rules every new transaction goes through: it belongs
// to the user, the wallet and budget are the user's and the amount is positive,
// or 0 for a shared expense that is entirely the other person's.
func (s *transactionService) prepareNew(userID int, t domain.Transaction) (domain.Transaction, error) {
	t.UserID = userID

	if err := s.checkWalletAndBudgetOwnership(userID, t); err != nil {
		return domain.Transaction{}, err
	}

	if t.AmountInCents < 0 || (t.AmountInCents == 0 && t.DebtID == nil) {
		return domain.Transaction{}, domain.ErrInvalidAmount
	}

	if err := s.checkDebtShare(userID, t, nil); err != nil {
		return domain.Transaction{}, err
	}

	t.TagIDs = domain.UniqueIDs(t.TagIDs)
	if err := s.checkTagOwnership(userID, t.TagIDs); err != nil {
		return domain.Transaction{}, err
	}
	return t, nil
}

func (s *transactionService) CreateTransfer(userID, fromWalletID, toWalletID, amount int) error {
	if fromWalletID == toWalletID {
		return domain.ErrSameWalletTransfer
	}

	fromWallet, err := s.walletRepo.GetWalletByID(fromWalletID)
	if err != nil || fromWallet.UserID != userID {
		return domain.ErrWalletNotFound
	}

	toWallet, err := s.walletRepo.GetWalletByID(toWalletID)
	if err != nil || toWallet.UserID != userID {
		return domain.ErrWalletNotFound
	}

	if amount <= 0 {
		return domain.ErrInvalidAmount
	}

	fromTransaction := domain.Transaction{
		UserID:        userID,
		Date:          time.Now(),
		WalletID:      fromWalletID,
		Description:   fmt.Sprintf("Transfer to %s", toWallet.Name),
		AmountInCents: amount,
		Type:          domain.Expense,
	}

	toTransaction := domain.Transaction{
		UserID:        userID,
		Date:          time.Now(),
		WalletID:      toWalletID,
		Description:   fmt.Sprintf("Transfer from %s", fromWallet.Name),
		AmountInCents: amount,
		Type:          domain.Income,
	}

	return s.transactionRepo.CreateTransfer(fromTransaction, toTransaction)
}

func (s *transactionService) GetTransactions(userID int, limit int, offset int) ([]domain.TransactionDTO, error) {
	return s.transactionRepo.FindTransactionsByUser(userID, limit, offset)
}

func (s *transactionService) Search(userID int, criteria domain.TransactionSearchCriteria) (*domain.PaginatedTransactions, error) {
	if criteria.Page <= 0 {
		criteria.Page = 1
	}
	if criteria.PageSize <= 0 {
		criteria.PageSize = 8
	} else if criteria.PageSize > 100 {
		criteria.PageSize = 100
	}

	// Filtering on a budget includes its sub-budgets, as its figures on the
	// budgets page do.
	if criteria.BudgetID != nil && len(criteria.BudgetIDs) == 0 {
		budgets, err := s.budgetRepo.FindBudgetsByUser(userID)
		if err != nil {
			return nil, err
		}
		criteria.BudgetIDs = budgetSubtreeIDs(budgets, *criteria.BudgetID)
	}

	transactions, err := s.transactionRepo.SearchTransactions(userID, criteria)
	if err != nil {
		return nil, err
	}

	total, err := s.transactionRepo.CountSearchedTransactions(userID, criteria)
	if err != nil {
		return nil, err
	}

	lines := total
	if criteria.Grouped {
		if lines, err = s.transactionRepo.CountSearchedLines(userID, criteria); err != nil {
			return nil, err
		}
	}

	sum, err := s.transactionRepo.SumSearchedTransactionAmounts(userID, criteria)
	if err != nil {
		return nil, err
	}

	return &domain.PaginatedTransactions{
		Transactions: transactions,
		Total:        total,
		Lines:        lines,
		SumInCents:   sum,
		Page:         criteria.Page,
		PageSize:     criteria.PageSize,
	}, nil
}

func (s *transactionService) GetTransactionCount(userID int) (int, error) {
	return s.transactionRepo.GetTransactionCount(userID)
}

func (s *transactionService) UpdateTransaction(userID int, t domain.Transaction) error {
	existing, err := s.transactionRepo.GetTransactionByID(t.ID)
	if err != nil || existing.UserID != userID {
		return domain.ErrUnauthorized
	}
	t.UserID = userID
	if t.IsPending == nil {
		t.IsPending = existing.IsPending
	}
	if t.TagIDs == nil {
		t.TagIDs = existing.TagIDs
	}
	t.TagIDs = domain.UniqueIDs(t.TagIDs)
	if err := s.checkWalletAndBudgetOwnership(userID, t); err != nil {
		return err
	}
	if err := s.checkTagOwnership(userID, t.TagIDs); err != nil {
		return err
	}
	if err := s.checkDebtShare(userID, t, existing.DebtID); err != nil {
		return err
	}
	return s.transactionRepo.UpdateTransaction(t)
}

// checkDebtShare checks the link of a shared expense to its debt: the debt is
// the user's and either used for shared expenses or a loan being paid back. A transaction already linked to
// linkedDebtID may stay there after the debt stopped being used for them.
func (s *transactionService) checkDebtShare(userID int, t domain.Transaction, linkedDebtID *int) error {
	if err := t.ValidateDebtShare(); err != nil {
		return err
	}
	if t.DebtID == nil {
		return nil
	}
	debt, err := s.debtRepo.GetDebtByID(*t.DebtID)
	if err != nil || debt.UserID != userID {
		return domain.ErrDebtNotFound
	}
	if debt.IsLoan() != t.IsLoanPart() {
		return domain.ErrInvalidDebtShare
	}
	if debt.IsLoan() {
		return nil
	}
	if !debt.IsShared && (linkedDebtID == nil || *linkedDebtID != debt.ID) {
		return domain.ErrDebtNotShared
	}
	return nil
}

// checkWalletAndBudgetOwnership rejects a transaction whose wallet, or whose
// budget or goal if it has one, is missing or belongs to another user, and
// one booked on both a budget and a goal.
func (s *transactionService) checkWalletAndBudgetOwnership(userID int, t domain.Transaction) error {
	if err := s.checkBudgetOrGoalOwnership(userID, t.BudgetID, t.GoalID); err != nil {
		return err
	}
	return s.checkWalletOwnership(userID, t.WalletID)
}

func (s *transactionService) checkBudgetOrGoalOwnership(userID int, budgetID, goalID *int) error {
	if budgetID != nil && goalID != nil {
		return domain.ErrBudgetAndGoal
	}
	if goalID != nil {
		goal, err := s.goalRepo.GetGoalByID(*goalID)
		if err != nil || goal.UserID != userID {
			return domain.ErrGoalNotFound
		}
	}
	if budgetID != nil {
		budget, err := s.budgetRepo.GetBudgetByID(*budgetID)
		if err != nil || budget.UserID != userID {
			return domain.ErrBudgetNotFound
		}
	}
	return nil
}

func (s *transactionService) checkWalletOwnership(userID int, walletID int) error {
	wallet, err := s.walletRepo.GetWalletByID(walletID)
	if err != nil || wallet.UserID != userID {
		return domain.ErrWalletNotFound
	}
	return nil
}

// checkTagOwnership rejects tag ids that are missing or another user's.
func (s *transactionService) checkTagOwnership(userID int, tagIDs []int) error {
	for _, id := range tagIDs {
		tag, err := s.tagRepo.GetTagByID(id)
		if err != nil || tag.UserID != userID {
			return domain.ErrTagNotFound
		}
	}
	return nil
}

func (s *transactionService) BulkUpdateTransactions(userID int, change domain.TransactionBulkChange) error {
	if err := s.checkBudgetOrGoalOwnership(userID, change.BudgetID, change.GoalID); err != nil {
		return err
	}
	if change.WalletID != nil {
		if err := s.checkWalletOwnership(userID, *change.WalletID); err != nil {
			return err
		}
	}
	if err := s.checkTagOwnership(userID, domain.UniqueIDs(change.AddTagIDs)); err != nil {
		return err
	}

	ids := domain.UniqueIDs(change.TransactionIDs)
	updated := make([]domain.Transaction, 0, len(ids))
	for _, id := range ids {
		existing, err := s.transactionRepo.GetTransactionByID(id)
		if err != nil || existing.UserID != userID {
			return domain.ErrTransactionNotFound
		}
		updated = append(updated, change.ApplyTo(existing))
	}
	return s.transactionRepo.UpdateTransactions(updated)
}

func (s *transactionService) DeleteTransaction(userID int, id int) error {
	existing, err := s.transactionRepo.GetTransactionByID(id)
	if err != nil || existing.UserID != userID {
		return domain.ErrUnauthorized
	}
	return s.transactionRepo.DeleteTransaction(id)
}

func (s *transactionService) GetTransactionByID(userID int, id int) (domain.Transaction, error) {
	transaction, err := s.transactionRepo.GetTransactionByID(id)
	if err != nil {
		return domain.Transaction{}, err
	}
	if transaction.UserID != userID {
		return domain.Transaction{}, domain.ErrUnauthorized
	}
	return transaction, nil
}
