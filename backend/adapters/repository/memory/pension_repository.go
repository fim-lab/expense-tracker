package memory

import (
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type PensionRepository struct {
	repo *inMemoryRepositories
}

func (r *PensionRepository) SavePension(p domain.Pension) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	p.ID = r.repo.nextID()
	r.repo.pensions[p.ID] = p
	return p.ID, nil
}

func (r *PensionRepository) GetPensionByID(id int) (domain.Pension, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	p, ok := r.repo.pensions[id]
	if !ok {
		return domain.Pension{}, domain.ErrPensionNotFound
	}
	return p, nil
}

func (r *PensionRepository) FindPensionsByUser(userID int) ([]domain.Pension, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Pension
	for _, p := range r.repo.pensions {
		if p.UserID == userID {
			res = append(res, p)
		}
	}
	return res, nil
}

func (r *PensionRepository) UpdatePension(p domain.Pension) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.pensions[p.ID]; !ok {
		return domain.ErrPensionNotFound
	}
	r.repo.pensions[p.ID] = p
	return nil
}

func (r *PensionRepository) DeletePension(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.pensions[id]; !ok {
		return domain.ErrPensionNotFound
	}
	delete(r.repo.pensions, id)
	return nil
}

func (r *PensionRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, p := range r.repo.pensions {
		if p.UserID == userID {
			delete(r.repo.pensions, id)
		}
	}
	return nil
}
