package services

import (
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type pensionService struct {
	pensionRepo  ports.PensionRepository
	userRepo     ports.UserRepository
	depotService ports.DepotService
	now          func() time.Time
}

func NewPensionService(pensionRepo ports.PensionRepository, userRepo ports.UserRepository, depotService ports.DepotService) ports.PensionService {
	return &pensionService{pensionRepo: pensionRepo, userRepo: userRepo, depotService: depotService, now: time.Now}
}

func (s *pensionService) CreatePension(userID int, p domain.Pension) (domain.Pension, error) {
	p.ID = 0
	p.UserID = userID
	p.Name = strings.TrimSpace(p.Name)
	p.Normalize()
	if err := p.Validate(); err != nil {
		return domain.Pension{}, err
	}
	id, err := s.pensionRepo.SavePension(p)
	if err != nil {
		return domain.Pension{}, err
	}
	p.ID = id
	return p, nil
}

func (s *pensionService) GetPension(userID int, id int) (domain.Pension, error) {
	return s.findOwned(userID, id)
}

func (s *pensionService) GetPensionOverview(userID int) (domain.PensionOverview, error) {
	pensions, err := s.pensionRepo.FindPensionsByUser(userID)
	if err != nil {
		return domain.PensionOverview{}, err
	}
	// Demo mode has no user row: it simply has no retirement year.
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		return domain.PensionOverview{}, err
	}
	sortPensionsByName(pensions)

	overview := domain.PensionOverview{
		Pensions:                    make([]domain.PensionDTO, 0, len(pensions)),
		RetirementYear:              user.RetirementYear,
		TargetMonthlyIncomeInCents:  user.TargetMonthlyIncomeInCents,
		BaristaMonthlyIncomeInCents: user.BaristaMonthlyIncomeInCents,
		WithdrawalRateBasisPoints:   domain.WithdrawalRateBasisPoints,
	}
	totalProjected, stateIncome, stateEarned := 0, 0, 0
	var savings, depotPlans []domain.GrowthPlan
	var statePensions []domain.Pension
	for _, p := range pensions {
		dto := domain.PensionDTO{Pension: p}
		if p.Type == domain.PensionState {
			statePensions = append(statePensions, p)
			stateEarned += p.GuaranteedMonthlyInCents
			if user.RetirementYear != nil {
				retirement := domain.RetirementDate(*user.RetirementYear)
				income := p.StateIncomeInCents(retirement, retirement)
				dto.MonthlyIncomeInCents = &income
				stateIncome += income
			}
			overview.Pensions = append(overview.Pensions, dto)
			continue
		}
		savings = append(savings, domain.GrowthPlan{ValueInCents: p.BalanceInCents, From: p.BalanceDate, MonthlyContributionInCents: p.MonthlyContributionInCents, GrowthBasisPoints: p.ExpectedGrowthBasisPoints})
		overview.TotalBalanceInCents += p.BalanceInCents
		if user.RetirementYear != nil {
			projected := p.ProjectedValueInCents(domain.RetirementDate(*user.RetirementYear))
			income := domain.MonthlyWithdrawalInCents(projected)
			dto.ProjectedValueInCents = &projected
			dto.MonthlyIncomeInCents = &income
			totalProjected += projected
		}
		overview.Pensions = append(overview.Pensions, dto)
	}

	// Depots are valued today, at market prices, like on the depot page.
	depots, err := s.depotService.GetDepots(userID)
	if err != nil {
		return domain.PensionOverview{}, err
	}
	now := s.now()
	today := domain.CalendarDate(now.Year(), now.Month(), now.Day())
	overview.Depots = []domain.RetirementDepotDTO{}
	for _, d := range depots {
		if !d.CountsTowardsRetirement {
			continue
		}
		dto := domain.RetirementDepotDTO{
			ID:                         d.ID,
			Name:                       d.Name,
			CurrentValueInCents:        d.CurrentValueInCents,
			MonthlyContributionInCents: d.MonthlyContributionInCents,
			ExpectedGrowthBasisPoints:  d.ExpectedGrowthBasisPoints,
		}
		depotPlans = append(depotPlans, domain.GrowthPlan{ValueInCents: d.CurrentValueInCents, From: today, MonthlyContributionInCents: d.MonthlyContributionInCents, GrowthBasisPoints: d.ExpectedGrowthBasisPoints})
		overview.TotalDepotValueInCents += d.CurrentValueInCents
		if user.RetirementYear != nil {
			estimate := domain.EstimateAtRetirement(*user.RetirementYear, d.CurrentValueInCents, today, d.MonthlyContributionInCents, d.ExpectedGrowthBasisPoints)
			dto.ProjectedValueInCents = &estimate.ProjectedValueInCents
			dto.MonthlyIncomeInCents = &estimate.MonthlyIncomeInCents
			totalProjected += estimate.ProjectedValueInCents
		}
		overview.Depots = append(overview.Depots, dto)
	}

	overview.CurrentMonthlyIncomeInCents = domain.MonthlyWithdrawalInCents(overview.TotalBalanceInCents+overview.TotalDepotValueInCents) + stateEarned

	if user.RetirementYear != nil {
		totalIncome := domain.MonthlyWithdrawalInCents(totalProjected) + stateIncome
		overview.TotalProjectedValueInCents = &totalProjected
		overview.TotalMonthlyIncomeInCents = &totalIncome
		if user.TargetMonthlyIncomeInCents != nil && len(savings)+len(depotPlans)+len(statePensions) > 0 {
			target, retirement := *user.TargetMonthlyIncomeInCents, domain.RetirementDate(*user.RetirementYear)
			overview.Coast = domain.EstimateCoast(slices.Concat(savings, depotPlans), statePensions, target, today, retirement)
			overview.Fire = domain.EstimateFire(depotPlans, target, today, retirement).
				WithIncomeWhenReached(depotPlans, savings, statePensions, retirement)
			overview.Lean = domain.EstimateLean(depotPlans, savings, statePensions, target, today, retirement).
				WithIncomeWhenReached(depotPlans, savings, statePensions, retirement)
			if user.BaristaMonthlyIncomeInCents != nil {
				overview.Barista = domain.EstimateBarista(depotPlans, target, *user.BaristaMonthlyIncomeInCents, today, retirement)
			}
		}
	}
	return overview, nil
}

func (s *pensionService) UpdatePension(userID int, p domain.Pension) (domain.Pension, error) {
	if _, err := s.findOwned(userID, p.ID); err != nil {
		return domain.Pension{}, err
	}
	p.UserID = userID
	p.Name = strings.TrimSpace(p.Name)
	p.Normalize()
	if err := p.Validate(); err != nil {
		return domain.Pension{}, err
	}
	if err := s.pensionRepo.UpdatePension(p); err != nil {
		return domain.Pension{}, err
	}
	return p, nil
}

func (s *pensionService) DeletePension(userID int, id int) error {
	if _, err := s.findOwned(userID, id); err != nil {
		return err
	}
	return s.pensionRepo.DeletePension(id)
}

func (s *pensionService) findOwned(userID int, id int) (domain.Pension, error) {
	p, err := s.pensionRepo.GetPensionByID(id)
	if err != nil {
		return domain.Pension{}, err
	}
	if p.UserID != userID {
		return domain.Pension{}, domain.ErrPensionNotFound
	}
	return p, nil
}

func sortPensionsByName(pensions []domain.Pension) {
	sort.SliceStable(pensions, func(i, j int) bool {
		a, b := strings.ToLower(pensions[i].Name), strings.ToLower(pensions[j].Name)
		if a != b {
			return a < b
		}
		return pensions[i].ID < pensions[j].ID
	})
}
