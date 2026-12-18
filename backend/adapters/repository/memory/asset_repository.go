package memory

import (
	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type AssetRepository struct {
	repo *inMemoryRepositories
}

func (r *AssetRepository) SaveAsset(a domain.Asset) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	a.ID = r.repo.nextID()
	r.repo.assets[a.ID] = a
	return a.ID, nil
}

func (r *AssetRepository) GetAssetByID(id int) (domain.Asset, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	a, ok := r.repo.assets[id]
	if !ok {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	return a, nil
}

func (r *AssetRepository) FindAssetsByUser(userID int) ([]domain.Asset, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Asset
	for _, a := range r.repo.assets {
		if a.UserID == userID {
			res = append(res, a)
		}
	}
	return res, nil
}

func (r *AssetRepository) UpdateAsset(a domain.Asset) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.assets[a.ID]; !ok {
		return domain.ErrAssetNotFound
	}
	r.repo.assets[a.ID] = a
	return nil
}

func (r *AssetRepository) DeleteAsset(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.assets[id]; !ok {
		return domain.ErrAssetNotFound
	}
	delete(r.repo.assets, id)
	return nil
}

func (r *AssetRepository) SetAssetOrder(ids []int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for i, id := range ids {
		if a, ok := r.repo.assets[id]; ok {
			a.SortOrder = i
			r.repo.assets[id] = a
		}
	}
	return nil
}

func (r *AssetRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, a := range r.repo.assets {
		if a.UserID == userID {
			delete(r.repo.assets, id)
		}
	}
	return nil
}
