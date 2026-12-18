package memory

import (
	"sort"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type WalletRepository struct {
	repo *inMemoryRepositories
}

func (r *WalletRepository) SaveWallet(w domain.Wallet) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if w.ID == 0 {
		w.ID = r.repo.nextID()
	}
	r.repo.wallets[w.ID] = w
	return nil
}

func (r *WalletRepository) GetWalletByID(id int) (domain.Wallet, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	w, ok := r.repo.wallets[id]
	if !ok {
		return domain.Wallet{}, domain.ErrWalletNotFound
	}
	return w, nil
}

func (r *WalletRepository) FindWalletsByUser(userID int) ([]domain.Wallet, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()

	var userWallets []domain.Wallet
	for _, w := range r.repo.wallets {
		if w.UserID == userID {
			userWallets = append(userWallets, w)
		}
	}
	sort.Slice(userWallets, func(i, j int) bool {
		return userWallets[i].ID < userWallets[j].ID
	})
	return userWallets, nil
}

func (r *WalletRepository) SetWalletOrder(ids []int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for i, id := range ids {
		if w, ok := r.repo.wallets[id]; ok {
			w.SortOrder = i
			r.repo.wallets[id] = w
		}
	}
	return nil
}

func (r *WalletRepository) DeleteWallet(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	delete(r.repo.wallets, id)
	return nil
}

func (r *WalletRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, w := range r.repo.wallets {
		if w.UserID == userID {
			delete(r.repo.wallets, id)
		}
	}
	return nil
}

func (r *WalletRepository) UpdateWallet(w domain.Wallet) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existingWallet, ok := r.repo.wallets[w.ID]
	if !ok {
		return domain.ErrWalletNotFound
	}
	existingWallet.Name = w.Name
	existingWallet.Color = w.Color
	r.repo.wallets[w.ID] = existingWallet
	return nil
}

func (r *WalletRepository) RecalculateWalletBalances(userID int) ([]domain.Wallet, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()

	sums := make(map[int]int)
	for _, t := range r.repo.transactions {
		amount := t.AmountInCents
		if t.Type == domain.Expense {
			amount = -amount
		}
		sums[t.WalletID] += amount
	}
	for _, d := range r.repo.debts {
		sums[d.WalletID] += d.WalletEffectInCents()
	}

	var res []domain.Wallet
	for id, w := range r.repo.wallets {
		if w.UserID != userID {
			continue
		}
		w.BalanceCents = sums[id]
		r.repo.wallets[id] = w
		res = append(res, w)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	return res, nil
}
