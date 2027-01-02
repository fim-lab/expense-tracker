package services

import (
	"errors"
	"time"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

const (
	// everydayMonths is how many past months the everyday spending averages.
	everydayMonths = 12
	// scenarioPageSize is how many transactions are read at once.
	scenarioPageSize = 1000
)

type scenarioService struct {
	userRepo        ports.UserRepository
	walletRepo      ports.WalletRepository
	incomeRepo      ports.IncomeRepository
	billRepo        ports.BillRepository
	debtRepo        ports.DebtRepository
	pensionRepo     ports.PensionRepository
	assetRepo       ports.AssetRepository
	transactionRepo ports.TransactionRepository
	tradeRepo       ports.TradeRepository
	depotService    ports.DepotService
	now             func() time.Time
}

func NewScenarioService(userRepo ports.UserRepository, walletRepo ports.WalletRepository, incomeRepo ports.IncomeRepository, billRepo ports.BillRepository, debtRepo ports.DebtRepository, pensionRepo ports.PensionRepository, assetRepo ports.AssetRepository, transactionRepo ports.TransactionRepository, tradeRepo ports.TradeRepository, depotService ports.DepotService) ports.ScenarioService {
	return &scenarioService{
		userRepo:        userRepo,
		walletRepo:      walletRepo,
		incomeRepo:      incomeRepo,
		billRepo:        billRepo,
		debtRepo:        debtRepo,
		pensionRepo:     pensionRepo,
		assetRepo:       assetRepo,
		transactionRepo: transactionRepo,
		tradeRepo:       tradeRepo,
		depotService:    depotService,
		now:             time.Now,
	}
}

func (s *scenarioService) Compare(userID int, request domain.ScenarioRequest) (domain.ScenarioComparison, error) {
	base, depots, err := s.loadBase(userID)
	if err != nil {
		return domain.ScenarioComparison{}, err
	}
	spending, err := s.estimateEverydaySpending(userID, base, depots)
	if err != nil {
		return domain.ScenarioComparison{}, err
	}
	base.EverydaySpendingInCents = spending.EstimateInCents
	comparison, err := domain.CompareScenario(base, request)
	if err != nil {
		return domain.ScenarioComparison{}, err
	}
	comparison.EverydaySpending = spending
	return comparison, nil
}

// loadBase reads everything of the user's but the everyday spending.
func (s *scenarioService) loadBase(userID int) (domain.ScenarioBase, []domain.DepotDTO, error) {
	fail := func(err error) (domain.ScenarioBase, []domain.DepotDTO, error) {
		return domain.ScenarioBase{}, nil, err
	}
	now := s.now()
	base := domain.ScenarioBase{Today: domain.CalendarDate(now.Year(), now.Month(), now.Day())}

	// Demo mode has no user row: it simply has no retirement year.
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		return fail(err)
	}
	base.RetirementYear, base.TargetMonthlyIncomeInCents = user.RetirementYear, user.TargetMonthlyIncomeInCents
	base.BaristaMonthlyIncomeInCents = user.BaristaMonthlyIncomeInCents

	wallets, err := s.walletRepo.FindWalletsByUser(userID)
	if err != nil {
		return fail(err)
	}
	for _, w := range wallets {
		base.WalletsInCents += w.BalanceCents
	}
	assets, err := s.assetRepo.FindAssetsByUser(userID)
	if err != nil {
		return fail(err)
	}
	for _, a := range assets {
		base.AssetsInCents += a.ValueInCents
	}
	if base.Incomes, err = s.incomeRepo.FindIncomesByUser(userID); err != nil {
		return fail(err)
	}
	if base.Bills, err = s.billRepo.FindBillsByUser(userID); err != nil {
		return fail(err)
	}
	if base.Debts, err = s.debtRepo.FindDebtsByUser(userID); err != nil {
		return fail(err)
	}
	sortDebts(base.Debts)

	pensions, err := s.pensionRepo.FindPensionsByUser(userID)
	if err != nil {
		return fail(err)
	}
	for _, p := range pensions {
		if p.Type == domain.PensionState {
			base.StatePensions = append(base.StatePensions, p)
			continue
		}
		base.Savings = append(base.Savings, domain.ScenarioSavings{
			PensionID:               p.ID,
			CountsTowardsRetirement: true,
			GrowthPlan:              domain.GrowthPlan{ValueInCents: p.BalanceInCents, From: p.BalanceDate, MonthlyContributionInCents: p.MonthlyContributionInCents, GrowthBasisPoints: p.ExpectedGrowthBasisPoints},
		})
	}
	depots, err := s.depotService.GetDepots(userID)
	if err != nil {
		return fail(err)
	}
	for _, d := range depots {
		base.Savings = append(base.Savings, domain.ScenarioSavings{
			DepotID:                 d.ID,
			CountsTowardsRetirement: d.CountsTowardsRetirement,
			GrowthPlan:              domain.GrowthPlan{ValueInCents: d.CurrentValueInCents, From: base.Today, MonthlyContributionInCents: d.MonthlyContributionInCents, GrowthBasisPoints: d.ExpectedGrowthBasisPoints},
		})
	}
	return base, depots, nil
}

// estimateEverydaySpending averages the expenses of the last whole months and
// takes off the bills and loan payments, which the projection books itself. A
// bill's expenses are not marked as such, so its planned amount is taken off.
// The same goes for a loan, whose payments may have been booked by hand before
// it was entered; its extra repayments are left out.
func (s *scenarioService) estimateEverydaySpending(userID int, base domain.ScenarioBase, depots []domain.DepotDTO) (domain.EverydaySpending, error) {
	spending := domain.EverydaySpending{BillsInCents: averagePerMonthInCents(base.Bills)}
	for _, d := range base.Debts {
		if d.NextPayment() != nil {
			spending.LoansInCents += d.InstallmentInCents
		}
	}

	invested, err := s.investmentTransactions(depots)
	if err != nil {
		return domain.EverydaySpending{}, err
	}
	thisMonth := time.Date(base.Today.Year(), base.Today.Month(), 1, 0, 0, 0, 0, time.UTC)
	from, until := thisMonth.AddDate(0, -everydayMonths, 0), thisMonth.Add(-time.Second)
	expense := domain.Expense
	criteria := domain.TransactionSearchCriteria{FromDate: &from, UntilDate: &until, Type: &expense, PageSize: scenarioPageSize}

	expenses, loanParts := 0, 0
	for criteria.Page = 1; ; criteria.Page++ {
		transactions, err := s.transactionRepo.SearchTransactions(userID, criteria)
		if err != nil {
			return domain.EverydaySpending{}, err
		}
		for _, t := range transactions {
			// Transfers between wallets have neither a budget nor a goal.
			if invested[t.ID] || (t.BudgetName == "" && t.GoalName == "") {
				continue
			}
			spending.Months = max(spending.Months, (thisMonth.Year()-t.Date.Year())*12+int(thisMonth.Month()-t.Date.Month()))
			if t.FullPriceInCents == t.AmountInCents && t.DebtShareInCents >= 0 {
				loanParts += t.AmountInCents
			} else {
				expenses += t.AmountInCents
			}
		}
		if len(transactions) < scenarioPageSize {
			break
		}
	}
	if spending.Months == 0 {
		return spending, nil
	}
	expenses += min(loanParts, spending.LoansInCents*spending.Months)
	spending.ExpensesInCents = expenses / spending.Months
	spending.EstimateInCents = max(0, spending.ExpensesInCents-spending.BillsInCents-spending.LoansInCents)
	return spending, nil
}

// investmentTransactions are the ids of the transactions that belong to trades
// and prepaid taxes: savings, not spending.
func (s *scenarioService) investmentTransactions(depots []domain.DepotDTO) (map[int]bool, error) {
	ids := make(map[int]bool)
	for _, d := range depots {
		trades, err := s.tradeRepo.FindTradesByDepot(d.ID)
		if err != nil {
			return nil, err
		}
		for _, t := range trades {
			if t.WalletTransactionID != nil {
				ids[*t.WalletTransactionID] = true
			}
		}
		taxes, err := s.tradeRepo.FindPrepaidTaxesByDepot(d.ID)
		if err != nil {
			return nil, err
		}
		for _, t := range taxes {
			if t.WalletTransactionID != nil {
				ids[*t.WalletTransactionID] = true
			}
		}
	}
	return ids, nil
}

// averagePerMonthInCents spreads quarterly and yearly bills over their months.
func averagePerMonthInCents(bills []domain.Bill) int {
	// A twelfth of the yearly sum, so nothing is rounded per bill.
	yearly := 0
	for _, b := range bills {
		if months := b.Frequency.Months(); months > 0 {
			yearly += b.AmountInCents * 12 / months
		}
	}
	return yearly / 12
}
