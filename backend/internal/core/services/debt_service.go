package services

import (
	"sort"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type debtService struct {
	debtRepo   ports.DebtRepository
	walletRepo ports.WalletRepository
}

func NewDebtService(debtRepo ports.DebtRepository, walletRepo ports.WalletRepository) ports.DebtService {
	return &debtService{debtRepo: debtRepo, walletRepo: walletRepo}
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

func (s *debtService) GetDebts(userID int) ([]domain.Debt, error) {
	debts, err := s.debtRepo.FindDebtsByUser(userID)
	if err != nil {
		return nil, err
	}
	sortDebts(debts)
	return debts, nil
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

func (s *debtService) SettleDebt(userID int, id int, amountInCents int) (domain.Debt, error) {
	d, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Debt{}, err
	}
	if !d.IsShared && d.LinkedCount == 0 {
		return domain.Debt{}, domain.ErrDebtNotShared
	}
	// An even balance has no direction in which something could be paid.
	if amountInCents <= 0 || d.AmountInCents == 0 {
		return domain.Debt{}, domain.ErrInvalidAmount
	}
	d = d.Settled(amountInCents)
	if err := s.debtRepo.UpdateDebt(d); err != nil {
		return domain.Debt{}, err
	}
	return d, nil
}

func (s *debtService) validate(userID int, d domain.Debt) error {
	if err := d.Validate(); err != nil {
		return err
	}
	wallet, err := s.walletRepo.GetWalletByID(d.WalletID)
	if err != nil || wallet.UserID != userID {
		return domain.ErrWalletNotFound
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
// description.
func sortDebts(debts []domain.Debt) {
	sort.SliceStable(debts, func(i, j int) bool {
		a, b := debts[i], debts[j]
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
