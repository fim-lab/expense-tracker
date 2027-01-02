package services

import (
	"errors"
	"log"
	"math"
	"sort"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

// stalePriceAge is how old a stock price may get before opening the dashboard
// fetches it again.
const stalePriceAge = time.Hour

type portfolioService struct {
	tradeRepo    ports.TradeRepository
	depotService ports.DepotService
	stockService ports.StockService
	userRepo     ports.UserRepository
	now          func() time.Time
}

func NewPortfolioService(tradeRepo ports.TradeRepository, depotService ports.DepotService, stockService ports.StockService, userRepo ports.UserRepository) ports.PortfolioService {
	return &portfolioService{tradeRepo: tradeRepo, depotService: depotService, stockService: stockService, userRepo: userRepo, now: time.Now}
}

func (s *portfolioService) stocksByID() (map[int]domain.Stock, error) {
	stocks, err := s.stockService.GetStocks()
	if err != nil {
		return nil, err
	}
	byID := make(map[int]domain.Stock, len(stocks))
	for _, stock := range stocks {
		byID[stock.ID] = stock
	}
	return byID, nil
}

func (s *portfolioService) GetPortfolio(userID int, depotID int) (domain.Portfolio, error) {
	depot, err := s.depotService.GetDepotByID(userID, depotID)
	if err != nil {
		return domain.Portfolio{}, err
	}
	trades, err := s.tradeRepo.FindTradesByDepot(depotID)
	if err != nil {
		return domain.Portfolio{}, err
	}

	splits, err := s.tradeRepo.FindStockSplitsByDepot(depotID)
	if err != nil {
		return domain.Portfolio{}, err
	}

	stocksByID, err := s.stocksByID()
	if err != nil {
		return domain.Portfolio{}, err
	}

	taxes, err := s.tradeRepo.FindPrepaidTaxesByDepot(depotID)
	if err != nil {
		return domain.Portfolio{}, err
	}
	paidTax := paidTaxByStock(trades, splits, taxes)
	sort.Slice(taxes, func(i, j int) bool {
		if !taxes[i].Date.Equal(taxes[j].Date) {
			return taxes[i].Date.After(taxes[j].Date)
		}
		return taxes[i].ID > taxes[j].ID
	})

	snapshot := buildPortfolio(trades, splits)
	positions := snapshot.positions(depotID)
	for i := range positions {
		position := &positions[i]
		position.PrepaidTaxes = []domain.PrepaidTax{}
		for _, tax := range taxes {
			if tax.StockID == position.StockID {
				position.PrepaidTaxes = append(position.PrepaidTaxes, tax)
			}
		}
		position.Splits = splitsOfStock(trades, splits, position.StockID)
		stock := stocksByID[position.StockID]
		position.WKN = stock.WKN
		position.Ticker = stock.Ticker
		position.CurrentPriceInCents = stock.PriceInCents
		position.CurrentValueInCents = int(math.Round(position.Quantity * float64(stock.PriceInCents)))
		position.UnrealizedGainInCents = position.CurrentValueInCents - position.InvestedInCents
		position.PaidTaxInCents = paidTax[position.StockID]
		position.EstimatedTaxInCents = depot.EstimatedTaxInCents(position.CurrentValueInCents, position.UnrealizedGainInCents, position.PaidTaxInCents)
	}
	sort.Slice(positions, func(i, j int) bool { return positions[i].WKN < positions[j].WKN })

	portfolio := domain.Portfolio{
		DepotID:             depotID,
		Positions:           positions,
		RealizedGainInCents: snapshot.realizedGain(),
	}
	for _, position := range portfolio.Positions {
		portfolio.InvestedInCents += position.InvestedInCents
		portfolio.CurrentValueInCents += position.CurrentValueInCents
		portfolio.PaidTaxInCents += position.PaidTaxInCents
		portfolio.EstimatedTaxInCents += position.EstimatedTaxInCents
	}
	portfolio.UnrealizedGainInCents = portfolio.CurrentValueInCents - portfolio.InvestedInCents

	retirement, err := s.retirementEstimate(userID, depot, portfolio.CurrentValueInCents)
	if err != nil {
		return domain.Portfolio{}, err
	}
	portfolio.Retirement = retirement
	return portfolio, nil
}

// retirementEstimate projects the depot's current value from today with its
// monthly contribution and expected growth. It is nil without a retirement
// year; demo mode has no user row and so no retirement year either.
func (s *portfolioService) retirementEstimate(userID int, depot domain.Depot, currentValueInCents int) (*domain.RetirementEstimate, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if user.RetirementYear == nil {
		return nil, nil
	}
	today := s.now()
	estimate := domain.EstimateAtRetirement(
		*user.RetirementYear,
		currentValueInCents,
		domain.CalendarDate(today.Year(), today.Month(), today.Day()),
		depot.MonthlyContributionInCents,
		depot.ExpectedGrowthBasisPoints,
	)
	return &estimate, nil
}

func (s *portfolioService) GetTrades(userID int, depotID int) ([]domain.TradeDTO, error) {
	if _, err := s.depotService.GetDepotByID(userID, depotID); err != nil {
		return nil, err
	}
	trades, err := s.tradeRepo.FindTradesByDepot(depotID)
	if err != nil {
		return nil, err
	}
	splits, err := s.tradeRepo.FindStockSplitsByDepot(depotID)
	if err != nil {
		return nil, err
	}

	stocksByID, err := s.stocksByID()
	if err != nil {
		return nil, err
	}

	dtos := buildPortfolio(trades, splits).tradeDTOs(trades, splits)
	for i := range dtos {
		dtos[i].WKN = stocksByID[dtos[i].StockID].WKN
	}
	return dtos, nil
}

func (s *portfolioService) GetOwnedStocks(userID int) ([]domain.Stock, error) {
	stockIDs, err := s.ownedStockIDs(userID)
	if err != nil {
		return nil, err
	}

	stocksByID, err := s.stocksByID()
	if err != nil {
		return nil, err
	}

	owned := make([]domain.Stock, 0, len(stockIDs))
	for id := range stockIDs {
		if stock, ok := stocksByID[id]; ok {
			owned = append(owned, stock)
		}
	}
	sort.Slice(owned, func(i, j int) bool { return owned[i].WKN < owned[j].WKN })
	return owned, nil
}

func (s *portfolioService) ownedStockIDs(userID int) (map[int]struct{}, error) {
	depots, err := s.depotService.GetDepots(userID)
	if err != nil {
		return nil, err
	}

	stockIDs := make(map[int]struct{})
	for _, depot := range depots {
		trades, err := s.tradeRepo.FindTradesByDepot(depot.ID)
		if err != nil {
			return nil, err
		}
		splits, err := s.tradeRepo.FindStockSplitsByDepot(depot.ID)
		if err != nil {
			return nil, err
		}
		for _, position := range buildPortfolio(trades, splits).positions(depot.ID) {
			stockIDs[position.StockID] = struct{}{}
		}
	}
	return stockIDs, nil
}

func (s *portfolioService) RefreshStaleStockPrices(userID int) error {
	stocks, err := s.GetOwnedStocks(userID)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, stock := range stocks {
		if now.Sub(stock.LastFetched) <= stalePriceAge {
			continue
		}
		if _, err := s.stockService.RefreshStockPrice(stock.ID, nil); err != nil {
			log.Printf("background refresh of stock %d skipped: %v", stock.ID, err)
		}
	}
	return nil
}
