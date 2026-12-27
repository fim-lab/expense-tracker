package memory

import (
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

// DebtRepository mirrors the Postgres version: every write adjusts the
// wallet balance by the debt's wallet effect under the same lock.
type DebtRepository struct {
	repo *inMemoryRepositories
}

// adjustWalletLocked adds delta to a wallet's balance. The caller holds the
// write lock.
func (r *DebtRepository) adjustWalletLocked(walletID int, delta int) {
	if wallet, ok := r.repo.wallets[walletID]; ok {
		wallet.BalanceCents += delta
		r.repo.wallets[walletID] = wallet
	}
}

// readLocked completes a stored debt, which holds only its own part, with the
// shares of the transactions linked to it. The caller holds the lock.
func (r *DebtRepository) readLocked(d domain.Debt) domain.Debt {
	sum, count := 0, 0
	for _, t := range r.repo.transactions {
		if t.DebtID != nil && *t.DebtID == d.ID {
			sum += t.DebtShareInCents
			count++
		}
	}
	return d.WithLinked(sum, count)
}

func (r *DebtRepository) SaveDebt(d domain.Debt) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	d.ID = r.repo.nextID()
	d.LinkedInCents = 0 // a new debt has no transactions yet
	r.repo.debts[d.ID] = d.OwnPart()
	r.adjustWalletLocked(d.WalletID, d.WalletEffectInCents())
	return d.ID, nil
}

func (r *DebtRepository) GetDebtByID(id int) (domain.Debt, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	d, ok := r.repo.debts[id]
	if !ok {
		return domain.Debt{}, domain.ErrDebtNotFound
	}
	return r.readLocked(d), nil
}

func (r *DebtRepository) FindDebtsByUser(userID int) ([]domain.Debt, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Debt
	for _, d := range r.repo.debts {
		if d.UserID == userID {
			res = append(res, r.readLocked(d))
		}
	}
	return res, nil
}

func (r *DebtRepository) UpdateDebt(d domain.Debt) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existing, ok := r.repo.debts[d.ID]
	if !ok {
		return domain.ErrDebtNotFound
	}
	existing = r.readLocked(existing)
	d.LinkedInCents = existing.LinkedInCents
	r.adjustWalletLocked(existing.WalletID, -existing.WalletEffectInCents())
	r.adjustWalletLocked(d.WalletID, d.WalletEffectInCents())
	r.repo.debts[d.ID] = d.OwnPart()
	return nil
}

func (r *DebtRepository) DeleteDebt(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existing, ok := r.repo.debts[id]
	if !ok {
		return domain.ErrDebtNotFound
	}
	r.adjustWalletLocked(existing.WalletID, -existing.WalletEffectInCents())
	delete(r.repo.debts, id)
	return nil
}

// DeleteAllByUser removes the debts without touching wallet balances: it is
// only used to wipe all of a user's data, wallets included.
func (r *DebtRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, d := range r.repo.debts {
		if d.UserID == userID {
			delete(r.repo.debts, id)
		}
	}
	return nil
}

func (r *DebtRepository) CountDebtsByWalletID(walletID int) (int, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	count := 0
	for _, d := range r.repo.debts {
		if d.WalletID == walletID {
			count++
		}
	}
	return count, nil
}
