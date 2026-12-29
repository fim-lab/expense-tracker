package services

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type debtService struct {
	debtRepo   ports.DebtRepository
	walletRepo ports.WalletRepository
	budgetRepo ports.BudgetRepository
	// transactionService books the payments on loans.
	transactionService ports.TransactionService
	now                func() time.Time
}

func NewDebtService(debtRepo ports.DebtRepository, walletRepo ports.WalletRepository, budgetRepo ports.BudgetRepository, transactionService ports.TransactionService) ports.DebtService {
	return &debtService{
		debtRepo:           debtRepo,
		walletRepo:         walletRepo,
		budgetRepo:         budgetRepo,
		transactionService: transactionService,
		now:                time.Now,
	}
}

func (s *debtService) CreateDebt(userID int, d domain.Debt) (domain.Debt, error) {
	d.ID = 0
	d.LinkedInCents, d.LinkedCount = 0, 0
	d.UserID = userID
	d.Normalize()
	if err := s.validate(userID, d); err != nil {
		return domain.Debt{}, err
	}
	id, err := s.debtRepo.SaveDebt(d)
	if err != nil {
		return domain.Debt{}, err
	}
	d.ID = id
	return d, nil
}

func (s *debtService) GetDebt(userID int, id int) (domain.Debt, error) {
	return s.findOwned(userID, id)
}

func (s *debtService) GetDebts(userID int) ([]domain.DebtDTO, error) {
	debts, err := s.debtRepo.FindDebtsByUser(userID)
	if err != nil {
		return nil, err
	}
	sortDebts(debts)
	dtos := make([]domain.DebtDTO, 0, len(debts))
	for _, d := range debts {
		dto := domain.DebtDTO{Debt: d, IsLoan: d.IsLoan(), NextPayment: d.NextPayment()}
		if dto.IsLoan {
			outcome := d.Projection(s.now()).LoanOutcome
			dto.Outcome = &outcome
		}
		dtos = append(dtos, dto)
	}
	return dtos, nil
}

func (s *debtService) GetProjection(userID int, id int) (domain.LoanProjection, error) {
	d, err := s.findOwned(userID, id)
	if err != nil {
		return domain.LoanProjection{}, err
	}
	return d.Projection(s.now()), nil
}

func (s *debtService) UpdateDebt(userID int, d domain.Debt) (domain.Debt, error) {
	existing, err := s.findOwned(userID, d.ID)
	if err != nil {
		return domain.Debt{}, err
	}
	d.LinkedInCents, d.LinkedCount = existing.LinkedInCents, existing.LinkedCount
	d.UserID = userID
	d.Normalize()
	if err := s.validate(userID, d); err != nil {
		return domain.Debt{}, err
	}
	// As a simple debt, its payments would read as shared expenses.
	if existing.IsLoan() && !d.IsLoan() && existing.LinkedCount > 0 {
		return domain.Debt{}, domain.ErrLoanHasPayments
	}
	if err := s.debtRepo.UpdateDebt(d); err != nil {
		return domain.Debt{}, err
	}
	return d, nil
}

func (s *debtService) DeleteDebt(userID int, id int) error {
	existing, err := s.findOwned(userID, id)
	if err != nil {
		return err
	}
	// Its transactions would lose the other half of what they moved.
	if existing.LinkedCount > 0 {
		return domain.ErrDebtHasExpenses
	}
	return s.debtRepo.DeleteDebt(id)
}

func (s *debtService) SettleDebt(userID int, id int, amountInCents int, paidByMe bool) (domain.Debt, error) {
	d, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Debt{}, err
	}
	if d.IsLoan() || (!d.IsShared && d.LinkedCount == 0) {
		return domain.Debt{}, domain.ErrDebtNotShared
	}
	if amountInCents <= 0 {
		return domain.Debt{}, domain.ErrInvalidAmount
	}
	d = d.WithPayment(amountInCents, paidByMe)
	if err := s.debtRepo.UpdateDebt(d); err != nil {
		return domain.Debt{}, err
	}
	return d, nil
}

func (s *debtService) RepayLoan(userID int, id int, amountInCents int, budgetID *int, description string) (domain.Debt, error) {
	d, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Debt{}, err
	}
	if !d.IsLoan() {
		return domain.Debt{}, domain.ErrInvalidLoan
	}
	if amountInCents <= 0 {
		return domain.Debt{}, domain.ErrInvalidAmount
	}
	if amountInCents > -d.NetInCents() {
		return domain.Debt{}, domain.ErrRepaymentTooHigh
	}
	repayment := s.loanPart(d, amountInCents, budgetID, description)
	repayment.DebtShareInCents = amountInCents
	if _, err := s.transactionService.CreateTransaction(userID, repayment); err != nil {
		return domain.Debt{}, err
	}
	return s.debtRepo.GetDebtByID(d.ID)
}

func (s *debtService) PayInstallment(userID int, id int, description string) (domain.Debt, error) {
	d, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Debt{}, err
	}
	payment := d.NextPayment()
	if payment == nil {
		return domain.Debt{}, domain.ErrNoPaymentDue
	}
	if payment.RepaymentInCents < 0 {
		return domain.Debt{}, domain.ErrInstallmentTooLow
	}

	// The newest is listed first: the interest above the repayment.
	var parts []domain.Transaction
	if payment.RepaymentInCents > 0 {
		repayment := s.loanPart(d, payment.RepaymentInCents, d.RepaymentBudgetID, description)
		repayment.DebtShareInCents = payment.RepaymentInCents
		parts = append(parts, repayment)
	}
	if payment.InterestInCents > 0 {
		parts = append(parts, s.loanPart(d, payment.InterestInCents, d.BudgetID, description))
	}
	transactionIDs, err := s.transactionService.CreateTransactions(userID, parts)
	if err != nil {
		return domain.Debt{}, fmt.Errorf("could not book loan payment: %w", err)
	}

	advanced, err := s.advancePayment(id)
	if err != nil {
		// The payment would still be due and a second click would book it
		// twice: take the transactions back.
		for _, transactionID := range transactionIDs {
			if delErr := s.transactionService.DeleteTransaction(userID, transactionID); delErr != nil {
				return domain.Debt{}, fmt.Errorf("could not advance loan (%v) and could not roll back transaction %d: %w", err, transactionID, delErr)
			}
		}
		return domain.Debt{}, err
	}
	return advanced, nil
}

// advancePayment reads the debt again: an update takes the whole balance, which
// the payment just changed.
func (s *debtService) advancePayment(id int) (domain.Debt, error) {
	d, err := s.debtRepo.GetDebtByID(id)
	if err != nil {
		return domain.Debt{}, err
	}
	d.NextPaymentDate = d.AdvancedPaymentDate()
	if err := s.debtRepo.UpdateDebt(d); err != nil {
		return domain.Debt{}, err
	}
	return d, nil
}

// loanPart is an expense dated today that is linked to the loan without
// lowering it: an interest. A repayment also sets DebtShareInCents.
func (s *debtService) loanPart(d domain.Debt, amountInCents int, budgetID *int, description string) domain.Transaction {
	if description = strings.TrimSpace(description); description == "" {
		description = d.Description
	}
	isPending := false
	today := s.now()
	return domain.Transaction{
		Date:             domain.CalendarDate(today.Year(), today.Month(), today.Day()),
		WalletID:         d.WalletID,
		BudgetID:         budgetID,
		Description:      description,
		AmountInCents:    amountInCents,
		Type:             domain.Expense,
		IsPending:        &isPending,
		DebtID:           &d.ID,
		FullPriceInCents: amountInCents,
	}
}

func (s *debtService) validate(userID int, d domain.Debt) error {
	if err := d.Validate(); err != nil {
		return err
	}
	wallet, err := s.walletRepo.GetWalletByID(d.WalletID)
	if err != nil || wallet.UserID != userID {
		return domain.ErrWalletNotFound
	}
	for _, budgetID := range []*int{d.BudgetID, d.RepaymentBudgetID} {
		if budgetID == nil {
			continue
		}
		budget, err := s.budgetRepo.GetBudgetByID(*budgetID)
		if err != nil || budget.UserID != userID {
			return domain.ErrBudgetNotFound
		}
	}
	if d.IsShared {
		debts, err := s.debtRepo.FindDebtsByUser(userID)
		if err != nil {
			return err
		}
		for _, other := range debts {
			if other.IsShared && other.ID != d.ID {
				return domain.ErrSharedDebtExists
			}
		}
	}
	return nil
}

func (s *debtService) findOwned(userID int, id int) (domain.Debt, error) {
	debt, err := s.debtRepo.GetDebtByID(id)
	if err != nil {
		return domain.Debt{}, err
	}
	if debt.UserID != userID {
		return domain.Debt{}, domain.ErrDebtNotFound
	}
	return debt, nil
}

// sortDebts puts debts with a due date first, soonest first, then the rest by
// description. Loans that are paid off come last.
func sortDebts(debts []domain.Debt) {
	sort.SliceStable(debts, func(i, j int) bool {
		a, b := debts[i], debts[j]
		aDone, bDone := a.IsLoan() && a.AmountInCents == 0, b.IsLoan() && b.AmountInCents == 0
		if aDone != bDone {
			return bDone
		}
		if (a.DueDate == nil) != (b.DueDate == nil) {
			return a.DueDate != nil
		}
		if a.DueDate != nil && !a.DueDate.Equal(*b.DueDate) {
			return a.DueDate.Before(*b.DueDate)
		}
		if a.Description != b.Description {
			return a.Description < b.Description
		}
		return a.ID < b.ID
	})
}
