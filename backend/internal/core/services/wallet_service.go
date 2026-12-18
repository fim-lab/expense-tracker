package services

import (
	"sort"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type walletService struct {
	walletRepo      ports.WalletRepository
	transactionRepo ports.TransactionRepository
	incomeRepo      ports.IncomeRepository
	debtRepo        ports.DebtRepository
}

func NewWalletService(walletRepo ports.WalletRepository, transactionRepo ports.TransactionRepository, incomeRepo ports.IncomeRepository, debtRepo ports.DebtRepository) ports.WalletService {
	return &walletService{walletRepo: walletRepo, transactionRepo: transactionRepo, incomeRepo: incomeRepo, debtRepo: debtRepo}
}

func (s *walletService) CreateWallet(userID int, b domain.Wallet) error {
	b.UserID = userID

	if strings.TrimSpace(b.Name) == "" {
		return domain.ErrMissingWallet
	}
	color, err := domain.NormalizeAccountColor(b.Color)
	if err != nil {
		return err
	}
	b.Color = color

	// A new wallet goes last.
	wallets, err := s.walletRepo.FindWalletsByUser(userID)
	if err != nil {
		return err
	}
	b.SortOrder = 0
	for _, w := range wallets {
		if w.SortOrder >= b.SortOrder {
			b.SortOrder = w.SortOrder + 1
		}
	}

	return s.walletRepo.SaveWallet(b)
}

func (s *walletService) GetWallet(userID int, id int) (domain.Wallet, error) {
	wallet, err := s.walletRepo.GetWalletByID(id)
	if err != nil {
		return domain.Wallet{}, err
	}

	if wallet.UserID != userID {
		return domain.Wallet{}, domain.ErrUnauthorized
	}

	if wallet.CanDelete, err = s.canDelete(wallet); err != nil {
		return domain.Wallet{}, err
	}

	return wallet, nil
}

func (s *walletService) GetWallets(userID int) ([]domain.Wallet, error) {
	wallets, err := s.walletRepo.FindWalletsByUser(userID)
	if err != nil {
		return nil, err
	}

	for i := range wallets {
		if wallets[i].CanDelete, err = s.canDelete(wallets[i]); err != nil {
			return nil, err
		}
	}
	sortWallets(wallets)

	return wallets, nil
}

// sortWallets puts wallets in the user's order. The repository returns them
// by id, which the stable sort keeps for equal SortOrders.
func sortWallets(wallets []domain.Wallet) {
	sort.SliceStable(wallets, func(i, j int) bool { return wallets[i].SortOrder < wallets[j].SortOrder })
}

func (s *walletService) ReorderWallets(userID int, walletIDs []int) error {
	ids := domain.UniqueIDs(walletIDs)
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		w, err := s.walletRepo.GetWalletByID(id)
		if err != nil || w.UserID != userID {
			return domain.ErrWalletNotFound
		}
	}
	return s.walletRepo.SetWalletOrder(ids)
}

func (s *walletService) GetTotalOfWallets(userID int) (int, error) {
	wallets, err := s.walletRepo.FindWalletsByUser(userID)
	if err != nil {
		return 0, err
	}

	var totalBalance int
	for _, w := range wallets {
		totalBalance += w.BalanceCents
	}

	return totalBalance, nil
}

func (s *walletService) UpdateWallet(userID int, wallet domain.Wallet) error {
	existingWallet, err := s.walletRepo.GetWalletByID(wallet.ID)
	if err != nil {
		return err
	}

	if existingWallet.UserID != userID {
		return domain.ErrUnauthorized
	}

	if strings.TrimSpace(wallet.Name) == "" {
		return domain.ErrMissingDescription
	}
	if wallet.Color, err = domain.NormalizeAccountColor(wallet.Color); err != nil {
		return err
	}

	return s.walletRepo.UpdateWallet(wallet)
}

func (s *walletService) RecalculateWalletBalances(userID int) ([]domain.Wallet, error) {
	wallets, err := s.walletRepo.RecalculateWalletBalances(userID)
	if err != nil {
		return nil, err
	}

	for i := range wallets {
		if wallets[i].CanDelete, err = s.canDelete(wallets[i]); err != nil {
			return nil, err
		}
	}
	sortWallets(wallets)

	return wallets, nil
}

func (s *walletService) DeleteWallet(userID int, id int) error {
	existing, err := s.walletRepo.GetWalletByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrUnauthorized
	}
	transactionCount, err := s.transactionRepo.CountTransactionsByWalletID(id)
	if err != nil {
		return err
	}
	if transactionCount > 0 {
		return domain.ErrNotEmpty
	}
	incomeCount, err := s.incomeRepo.CountIncomesByWalletID(id)
	if err != nil {
		return err
	}
	if incomeCount > 0 {
		return domain.ErrUsedByIncome
	}
	debtCount, err := s.debtRepo.CountDebtsByWalletID(id)
	if err != nil {
		return err
	}
	if debtCount > 0 {
		return domain.ErrUsedByDebt
	}

	return s.walletRepo.DeleteWallet(id)
}

// canDelete mirrors DeleteWallet: a wallet can only go when it is empty, has no
// transactions and no recurring income or open debt uses it.
func (s *walletService) canDelete(wallet domain.Wallet) (bool, error) {
	if wallet.BalanceCents != 0 {
		return false, nil
	}
	count, err := s.transactionRepo.CountTransactionsByWalletID(wallet.ID)
	if err != nil || count > 0 {
		return false, err
	}
	count, err = s.incomeRepo.CountIncomesByWalletID(wallet.ID)
	if err != nil || count > 0 {
		return false, err
	}
	count, err = s.debtRepo.CountDebtsByWalletID(wallet.ID)
	if err != nil || count > 0 {
		return false, err
	}
	return true, nil
}
