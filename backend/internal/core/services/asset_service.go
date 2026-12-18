package services

import (
	"sort"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type assetService struct {
	assetRepo ports.AssetRepository
}

func NewAssetService(assetRepo ports.AssetRepository) ports.AssetService {
	return &assetService{assetRepo: assetRepo}
}

func (s *assetService) CreateAsset(userID int, a domain.Asset) (domain.Asset, error) {
	a.ID = 0
	a.UserID = userID
	a.Description = strings.TrimSpace(a.Description)
	a.Normalize()
	if err := a.Validate(); err != nil {
		return domain.Asset{}, err
	}

	// A new asset goes last.
	assets, err := s.assetRepo.FindAssetsByUser(userID)
	if err != nil {
		return domain.Asset{}, err
	}
	a.SortOrder = 0
	for _, existing := range assets {
		if existing.SortOrder >= a.SortOrder {
			a.SortOrder = existing.SortOrder + 1
		}
	}

	id, err := s.assetRepo.SaveAsset(a)
	if err != nil {
		return domain.Asset{}, err
	}
	a.ID = id
	return a, nil
}

func (s *assetService) GetAsset(userID int, id int) (domain.Asset, error) {
	return s.findOwned(userID, id)
}

func (s *assetService) GetAssets(userID int) ([]domain.Asset, error) {
	assets, err := s.assetRepo.FindAssetsByUser(userID)
	if err != nil {
		return nil, err
	}
	if assets == nil {
		assets = []domain.Asset{}
	}
	sortAssets(assets)
	return assets, nil
}

// sortAssets puts assets in the user's order, ties in the order of creation.
func sortAssets(assets []domain.Asset) {
	sort.SliceStable(assets, func(i, j int) bool {
		if assets[i].SortOrder != assets[j].SortOrder {
			return assets[i].SortOrder < assets[j].SortOrder
		}
		return assets[i].ID < assets[j].ID
	})
}

func (s *assetService) UpdateAsset(userID int, a domain.Asset) (domain.Asset, error) {
	existing, err := s.findOwned(userID, a.ID)
	if err != nil {
		return domain.Asset{}, err
	}
	a.UserID = userID
	a.Description = strings.TrimSpace(a.Description)
	// The position only changes through ReorderAssets.
	a.SortOrder = existing.SortOrder
	a.Normalize()
	if err := a.Validate(); err != nil {
		return domain.Asset{}, err
	}
	if err := s.assetRepo.UpdateAsset(a); err != nil {
		return domain.Asset{}, err
	}
	return a, nil
}

func (s *assetService) DeleteAsset(userID int, id int) error {
	if _, err := s.findOwned(userID, id); err != nil {
		return err
	}
	return s.assetRepo.DeleteAsset(id)
}

func (s *assetService) ReorderAssets(userID int, assetIDs []int) error {
	ids := domain.UniqueIDs(assetIDs)
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		if _, err := s.findOwned(userID, id); err != nil {
			return domain.ErrAssetNotFound
		}
	}
	return s.assetRepo.SetAssetOrder(ids)
}

func (s *assetService) findOwned(userID int, id int) (domain.Asset, error) {
	a, err := s.assetRepo.GetAssetByID(id)
	if err != nil {
		return domain.Asset{}, err
	}
	if a.UserID != userID {
		return domain.Asset{}, domain.ErrAssetNotFound
	}
	return a, nil
}
