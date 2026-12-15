package memory

import (
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type BillRepository struct {
	repo *inMemoryRepositories
}

func (r *BillRepository) SaveBill(b domain.Bill) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	b.ID = r.repo.nextID()
	r.repo.bills[b.ID] = b
	return b.ID, nil
}

func (r *BillRepository) GetBillByID(id int) (domain.Bill, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	b, ok := r.repo.bills[id]
	if !ok {
		return domain.Bill{}, domain.ErrBillNotFound
	}
	return b, nil
}

func (r *BillRepository) FindBillsByUser(userID int) ([]domain.Bill, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Bill
	for _, b := range r.repo.bills {
		if b.UserID == userID {
			res = append(res, b)
		}
	}
	return res, nil
}

func (r *BillRepository) UpdateBill(b domain.Bill) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.bills[b.ID]; !ok {
		return domain.ErrBillNotFound
	}
	r.repo.bills[b.ID] = b
	return nil
}

func (r *BillRepository) DeleteBill(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.bills[id]; !ok {
		return domain.ErrBillNotFound
	}
	delete(r.repo.bills, id)
	return nil
}

func (r *BillRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, b := range r.repo.bills {
		if b.UserID == userID {
			delete(r.repo.bills, id)
		}
	}
	return nil
}
