package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

// this is hardcoded for now, definitely only viable in a single-user-setup. But good enough for now
const shareTransactionDescription = "Shared"

type transactionService struct {
	transactionRepo ports.TransactionRepository
	budgetRepo      ports.BudgetRepository
	walletRepo      ports.WalletRepository
}

func NewTransactionService(transactionRepo ports.TransactionRepository, budgetRepo ports.BudgetRepository, walletRepo ports.WalletRepository) ports.TransactionService {
	return &transactionService{transactionRepo: transactionRepo, budgetRepo: budgetRepo, walletRepo: walletRepo}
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
// to the user, a debt has no budget, the wallet and budget are the user's and
// the amount is positive.
func (s *transactionService) prepareNew(userID int, t domain.Transaction) (domain.Transaction, error) {
	t.UserID = userID

	if t.IsDebt != nil && *t.IsDebt {
		t.BudgetID = nil
	}

	if err := s.checkWalletAndBudgetOwnership(userID, t); err != nil {
		return domain.Transaction{}, err
	}

	if t.AmountInCents <= 0 {
		return domain.Transaction{}, domain.ErrInvalidAmount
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

	transactions, err := s.transactionRepo.SearchTransactions(userID, criteria)
	if err != nil {
		return nil, err
	}

	total, err := s.transactionRepo.CountSearchedTransactions(userID, criteria)
	if err != nil {
		return nil, err
	}

	sum, err := s.transactionRepo.SumSearchedTransactionAmounts(userID, criteria)
	if err != nil {
		return nil, err
	}

	return &domain.PaginatedTransactions{
		Transactions: transactions,
		Total:        total,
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
	if t.IsDebt == nil {
		t.IsDebt = existing.IsDebt
	}
	if t.IsPending == nil {
		t.IsPending = existing.IsPending
	}
	if t.Tags == nil {
		t.Tags = existing.Tags
	}
	if t.IsDebt != nil && *t.IsDebt {
		t.BudgetID = nil
	}
	if err := s.checkWalletAndBudgetOwnership(userID, t); err != nil {
		return err
	}
	return s.transactionRepo.UpdateTransaction(t)
}

// checkWalletAndBudgetOwnership rejects a transaction whose wallet, or whose
// budget if it has one, is missing or belongs to another user.
func (s *transactionService) checkWalletAndBudgetOwnership(userID int, t domain.Transaction) error {
	wallet, err := s.walletRepo.GetWalletByID(t.WalletID)
	if err != nil || wallet.UserID != userID {
		return domain.ErrWalletNotFound
	}

	if t.BudgetID != nil {
		budget, err := s.budgetRepo.GetBudgetByID(*t.BudgetID)
		if err != nil || budget.UserID != userID {
			return domain.ErrBudgetNotFound
		}
	}
	return nil
}

func (s *transactionService) DeleteTransaction(userID int, id int) error {
	existing, err := s.transactionRepo.GetTransactionByID(id)
	if err != nil || existing.UserID != userID {
		return domain.ErrUnauthorized
	}
	return s.transactionRepo.DeleteTransaction(id)
}

func (s *transactionService) AddToShareDebt(userID int, deltaInCents int) error {
	if deltaInCents == 0 {
		return domain.ErrInvalidAmount
	}

	term := shareTransactionDescription
	results, err := s.transactionRepo.SearchTransactions(userID, domain.TransactionSearchCriteria{
		SearchTerm: &term,
		Page:       1,
		PageSize:   50,
	})
	if err != nil {
		return err
	}

	matchID := 0
	for _, r := range results {
		if strings.EqualFold(r.Description, shareTransactionDescription) {
			if matchID != 0 {
				return domain.ErrTransactionNotFound
			}
			matchID = r.ID
		}
	}
	if matchID == 0 {
		return domain.ErrTransactionNotFound
	}

	existing, err := s.transactionRepo.GetTransactionByID(matchID)
	if err != nil || existing.UserID != userID {
		return domain.ErrUnauthorized
	}

	net := existing.AmountInCents
	if existing.Type == domain.Expense {
		net = -net
	}
	net += deltaInCents

	if net <= 0 {
		existing.Type = domain.Expense
		existing.AmountInCents = -net
	} else {
		existing.Type = domain.Income
		existing.AmountInCents = net
	}
	existing.Date = time.Now()

	return s.UpdateTransaction(userID, existing)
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
