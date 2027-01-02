package services

import (
	"errors"
	"sort"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type depotService struct {
	depotRepo    ports.DepotRepository
	walletRepo   ports.WalletRepository
	budgetRepo   ports.BudgetRepository
	tradeRepo    ports.TradeRepository
	stockService ports.StockService
}

func NewDepotService(depotRepo ports.DepotRepository, walletRepo ports.WalletRepository, budgetRepo ports.BudgetRepository, tradeRepo ports.TradeRepository, stockService ports.StockService) ports.DepotService {
	return &depotService{depotRepo: depotRepo, walletRepo: walletRepo, budgetRepo: budgetRepo, tradeRepo: tradeRepo, stockService: stockService}
}

func (s *depotService) CreateDepot(userID int, d domain.Depot) error {
	d.UserID = userID

	if strings.TrimSpace(d.Name) == "" {
		return errors.New("depot name is required")
	}

	wallet, err := s.walletRepo.GetWalletByID(d.WalletID)
	if err != nil || wallet.UserID != userID {
		return errors.New("invalid wallet for depot")
	}

	budget, err := s.budgetRepo.GetBudgetByID(d.BudgetID)
	if err != nil || budget.UserID != userID {
		return domain.ErrBudgetNotFound
	}

	if err := d.Validate(); err != nil {
		return err
	}
	color, err := domain.NormalizeAccountColor(d.Color)
	if err != nil {
		return err
	}
	d.Color = color

	// A new depot goes last.
	depots, err := s.depotRepo.FindDepotsByUser(userID)
	if err != nil {
		return err
	}
	d.SortOrder = 0
	for _, other := range depots {
		if other.SortOrder >= d.SortOrder {
			d.SortOrder = other.SortOrder + 1
		}
	}

	return s.depotRepo.SaveDepot(d)
}

func (s *depotService) GetDepots(userID int) ([]domain.DepotDTO, error) {
	depots, err := s.depotRepo.FindDepotsByUser(userID)
	if err != nil {
		return nil, err
	}

	stocks, err := s.stockService.GetStocks()
	if err != nil {
		return nil, err
	}
	priceByStockID := make(map[int]int, len(stocks))
	for _, stock := range stocks {
		priceByStockID[stock.ID] = stock.PriceInCents
	}

	dtos := make([]domain.DepotDTO, 0, len(depots))
	for _, depot := range depots {
		trades, err := s.tradeRepo.FindTradesByDepot(depot.ID)
		if err != nil {
			return nil, err
		}
		splits, err := s.tradeRepo.FindStockSplitsByDepot(depot.ID)
		if err != nil {
			return nil, err
		}
		snapshot := buildPortfolio(trades, splits)
		dtos = append(dtos, domain.DepotDTO{
			ID:                         depot.ID,
			Name:                       depot.Name,
			WalletID:                   depot.WalletID,
			BudgetID:                   depot.BudgetID,
			InvestedInCents:            snapshot.investedInCents(),
			CurrentValueInCents:        currentValueInCents(snapshot.positions(depot.ID), priceByStockID),
			MonthlyContributionInCents: depot.MonthlyContributionInCents,
			ExpectedGrowthBasisPoints:  depot.ExpectedGrowthBasisPoints,
			CountsTowardsRetirement:    depot.CountsTowardsRetirement,
			TaxRateBasisPoints:         depot.TaxRateBasisPoints,
			TaxOnFullValue:             depot.TaxOnFullValue,
			Color:                      depot.Color,
			SortOrder:                  depot.SortOrder,
		})
	}

	sort.Slice(dtos, func(i, j int) bool {
		if dtos[i].SortOrder != dtos[j].SortOrder {
			return dtos[i].SortOrder < dtos[j].SortOrder
		}
		if dtos[i].Name != dtos[j].Name {
			return dtos[i].Name < dtos[j].Name
		}
		return dtos[i].ID < dtos[j].ID
	})

	return dtos, nil
}

func (s *depotService) GetDepotByID(userID int, id int) (domain.Depot, error) {
	depot, err := s.depotRepo.GetDepotByID(id)
	if err != nil {
		return domain.Depot{}, domain.ErrDepotNotFound
	}
	if depot.UserID != userID {
		return domain.Depot{}, domain.ErrUnauthorized
	}
	return depot, nil
}

func (s *depotService) UpdateDepot(userID int, d domain.Depot) error {
	existing, err := s.depotRepo.GetDepotByID(d.ID)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrUnauthorized
	}

	if strings.TrimSpace(d.Name) == "" {
		return errors.New("depot name is required")
	}

	wallet, err := s.walletRepo.GetWalletByID(d.WalletID)
	if err != nil || wallet.UserID != userID {
		return errors.New("invalid wallet for depot")
	}

	budget, err := s.budgetRepo.GetBudgetByID(d.BudgetID)
	if err != nil || budget.UserID != userID {
		return domain.ErrBudgetNotFound
	}

	if err := d.Validate(); err != nil {
		return err
	}
	color, err := domain.NormalizeAccountColor(d.Color)
	if err != nil {
		return err
	}
	d.Color = color

	d.UserID = userID
	// The order is changed only by ReorderDepots.
	d.SortOrder = existing.SortOrder
	return s.depotRepo.UpdateDepot(d)
}

func (s *depotService) ReorderDepots(userID int, depotIDs []int) error {
	ids := domain.UniqueIDs(depotIDs)
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		d, err := s.depotRepo.GetDepotByID(id)
		if err != nil || d.UserID != userID {
			return domain.ErrDepotNotFound
		}
	}
	return s.depotRepo.SetDepotOrder(ids)
}

func (s *depotService) DeleteDepot(userID int, id int) error {
	if _, err := s.GetDepotByID(userID, id); err != nil {
		return err
	}

	tradeCount, err := s.tradeRepo.CountTradesByDepot(id)
	if err != nil {
		return err
	}
	if tradeCount > 0 {
		return domain.ErrNotEmpty
	}

	return s.depotRepo.DeleteDepot(id)
}
