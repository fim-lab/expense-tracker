package domain

import (
	"math"
	"slices"
	"time"
)

// A scenario answers "what if": it takes the user's real figures as a starting
// point (ScenarioBase), applies some changes to them and follows both versions
// month by month until retirement. Nothing of it is stored and no real data is
// touched.
//
// All wallets are followed as one pot. Incomes, bills, loan payments, everyday
// spending and the savings plans of the depots move it; pensions are paid from
// elsewhere (or are a bill already), so only a changed contribution does. The
// growth of savings, the course of a loan and the goals are those of
// ProjectValueInCents, Debt.Projection and EstimateCoast, so an unchanged
// scenario agrees with the pages that show them.

type ScenarioChangeType string

const (
	// ScenarioMonthly adds AmountInCents (signed) to the wallets every month
	// from Date until Until.
	ScenarioMonthly ScenarioChangeType = "MONTHLY"
	// ScenarioOneOff adds AmountInCents (signed) to the wallets on Date. With
	// KeepsValue, money spent becomes an asset of that value.
	ScenarioOneOff ScenarioChangeType = "ONE_OFF"
	// ScenarioSavingsRate sets the monthly contribution of a depot or pension
	// to AmountInCents from Date until Until.
	ScenarioSavingsRate ScenarioChangeType = "SAVINGS_RATE"
	// ScenarioTransfer moves AmountInCents from the wallets into a depot or
	// pension on Date, or out of it when negative.
	ScenarioTransfer ScenarioChangeType = "TRANSFER"
	// ScenarioGrowth sets the yearly growth of a depot or pension, or of all
	// of them without one, to RateBasisPoints from Date on.
	ScenarioGrowth ScenarioChangeType = "GROWTH"
	// ScenarioCrash takes RateBasisPoints off a depot, or off all of them
	// without one, on Date.
	ScenarioCrash ScenarioChangeType = "CRASH"
	// ScenarioLoanExtra repays AmountInCents of a loan early on Date.
	ScenarioLoanExtra ScenarioChangeType = "LOAN_EXTRA"
	// ScenarioLoanMonthly repays AmountInCents of a loan on top of each
	// monthly payment from Date until Until.
	ScenarioLoanMonthly ScenarioChangeType = "LOAN_MONTHLY"
	// ScenarioNewLoan pays AmountInCents out to the wallets on Date, at
	// RateBasisPoints interest and InstallmentInCents a month.
	ScenarioNewLoan ScenarioChangeType = "NEW_LOAN"
)

const (
	// maxScenarioChanges and maxScenarioAmount keep a request within bounds.
	maxScenarioChanges = 100
	maxScenarioAmount  = 1_000_000_000_00
	// maxScenarioYears is how far ahead a scenario can look, and
	// defaultScenarioYears how far it does without a retirement ahead.
	maxScenarioYears     = 80
	defaultScenarioYears = 30
)

// ScenarioChange is one "what if". Which fields count depends on Type.
type ScenarioChange struct {
	Type ScenarioChangeType `json:"type"`
	Date time.Time          `json:"date"`
	// Until is the last day of a monthly change, nil for no end.
	Until              *time.Time `json:"until"`
	AmountInCents      int        `json:"amountInCents"`
	RateBasisPoints    int        `json:"rateBasisPoints"`
	InstallmentInCents int        `json:"installmentInCents"`
	KeepsValue         bool       `json:"keepsValue"`
	DepotID            *int       `json:"depotId"`
	PensionID          *int       `json:"pensionId"`
	DebtID             *int       `json:"debtId"`
}

// appliesOn reports whether a change over a period is in effect on the day.
func (c ScenarioChange) appliesOn(day time.Time) bool {
	return !day.Before(c.Date) && (c.Until == nil || !day.After(*c.Until))
}

// ScenarioRequest is what the user plays with. Nil fields keep the real value.
type ScenarioRequest struct {
	Changes []ScenarioChange `json:"changes"`
	// EverydaySpendingInCents replaces the estimated everyday spending. It is
	// an assumption, not a change: it applies with and without the changes.
	EverydaySpendingInCents    *int `json:"everydaySpendingInCents"`
	RetirementYear             *int `json:"retirementYear"`
	TargetMonthlyIncomeInCents *int `json:"targetMonthlyIncomeInCents"`
	// BaristaMonthlyIncomeInCents is what an easier job would pay.
	BaristaMonthlyIncomeInCents *int `json:"baristaMonthlyIncomeInCents"`
}

// ScenarioSavings is a depot or a pension with a balance.
type ScenarioSavings struct {
	GrowthPlan
	// Exactly one of the two is set.
	DepotID, PensionID int
	// CountsTowardsRetirement is true for every pension.
	CountsTowardsRetirement bool
}

// ScenarioBase is the real situation a scenario starts from.
type ScenarioBase struct {
	Today          time.Time
	WalletsInCents int
	AssetsInCents  int
	Savings        []ScenarioSavings
	StatePensions  []Pension
	Incomes        []RecurringIncome
	Bills          []Bill
	Debts          []Debt
	// EverydaySpendingInCents is what is spent per month besides bills, loan
	// payments and savings.
	EverydaySpendingInCents     int
	RetirementYear              *int
	TargetMonthlyIncomeInCents  *int
	BaristaMonthlyIncomeInCents *int
}

// EverydaySpending is how the everyday spending was estimated: the average
// monthly expenses, minus what the projection books on its own.
type EverydaySpending struct {
	// Months is how many past months the average covers, 0 without any.
	Months          int `json:"months"`
	ExpensesInCents int `json:"expensesInCents"`
	BillsInCents    int `json:"billsInCents"`
	LoansInCents    int `json:"loansInCents"`
	// EstimateInCents is the difference, never negative.
	EstimateInCents int `json:"estimateInCents"`
}

// ScenarioPoint is the wealth on a day, by the same parts as the dashboard's.
type ScenarioPoint struct {
	Date            time.Time `json:"date"`
	WalletsInCents  int       `json:"walletsInCents"`
	DepotsInCents   int       `json:"depotsInCents"`
	PensionsInCents int       `json:"pensionsInCents"`
	DebtsInCents    int       `json:"debtsInCents"`
	AssetsInCents   int       `json:"assetsInCents"`
}

// ScenarioLoan is how a loan ends in a scenario.
type ScenarioLoan struct {
	// DebtID is nil for a loan that only exists in the scenario.
	DebtID      *int   `json:"debtId"`
	Description string `json:"description"`
	// PayoffDate is nil when there is no end in sight.
	PayoffDate      *time.Time `json:"payoffDate"`
	InterestInCents int        `json:"interestInCents"`
}

// ScenarioOutcome is where one version leads.
type ScenarioOutcome struct {
	// Points are a year apart, with the comparison and the end added.
	Points []ScenarioPoint `json:"points"`
	// LeftOverInCents is what the regular items leave on the wallets per
	// month, on average over the year from ScenarioComparison.LeftOverFrom.
	LeftOverInCents int `json:"leftOverInCents"`
	// LowestInCents is the lowest balance of all wallets together, and
	// LowestDate the first day it is reached.
	LowestInCents int       `json:"lowestInCents"`
	LowestDate    time.Time `json:"lowestDate"`
	// RetirementYear and what follows are nil without a retirement ahead.
	RetirementYear       *int          `json:"retirementYear"`
	MonthlyIncomeInCents *int          `json:"monthlyIncomeInCents"`
	Coast                *GoalEstimate `json:"coast"`
	// Barista is also nil without an income from the easier job.
	Barista *GoalEstimate  `json:"barista"`
	Lean    *GoalEstimate  `json:"lean"`
	Fire    *GoalEstimate  `json:"fire"`
	Loans   []ScenarioLoan `json:"loans"`
}

// ScenarioComparison is the real course beside the one with the changes.
type ScenarioComparison struct {
	EverydaySpending EverydaySpending `json:"everydaySpending"`
	// CompareDate is the last day both versions cover.
	CompareDate time.Time `json:"compareDate"`
	// LeftOverFrom is the day the last change to the monthly money starts, or
	// today.
	LeftOverFrom time.Time       `json:"leftOverFrom"`
	Current      ScenarioOutcome `json:"current"`
	Changed      ScenarioOutcome `json:"changed"`
}

// CompareScenario follows the base with and without the changes.
func CompareScenario(base ScenarioBase, request ScenarioRequest) (ScenarioComparison, error) {
	base.Today = CalendarDate(base.Today.Year(), base.Today.Month(), base.Today.Day())
	if request.EverydaySpendingInCents != nil {
		base.EverydaySpendingInCents = *request.EverydaySpendingInCents
	}
	if err := request.validate(base); err != nil {
		return ScenarioComparison{}, err
	}

	current := scenario{ScenarioBase: base, end: base.end(base.RetirementYear), plannedRetirementYear: base.RetirementYear}
	changed := current
	if request.RetirementYear != nil {
		changed.RetirementYear = request.RetirementYear
		changed.end = base.end(request.RetirementYear)
	}
	if request.TargetMonthlyIncomeInCents != nil {
		changed.TargetMonthlyIncomeInCents = request.TargetMonthlyIncomeInCents
	}
	if request.BaristaMonthlyIncomeInCents != nil {
		changed.BaristaMonthlyIncomeInCents = request.BaristaMonthlyIncomeInCents
	}
	changed.changes = make([]ScenarioChange, 0, len(request.Changes))
	leftOverFrom := base.Today
	for _, c := range request.Changes {
		c.Date = base.upcoming(CalendarDate(c.Date.UTC().Date()))
		if c.Until != nil {
			until := CalendarDate(c.Until.UTC().Date())
			c.Until = &until
		}
		// A change taking effect today or tomorrow is there from the start.
		if c.movesMoneyMonthly() && c.Date.After(base.upcoming(base.Today)) && c.Date.After(leftOverFrom) {
			leftOverFrom = c.Date
		}
		changed.changes = append(changed.changes, c)
	}

	compareDate := current.end
	if changed.end.Before(compareDate) {
		compareDate = changed.end
	}
	if latest := monthsLater(compareDate, -12); leftOverFrom.After(latest) {
		leftOverFrom = latest
	}
	if leftOverFrom.Before(base.Today) {
		leftOverFrom = base.Today
	}
	return ScenarioComparison{
		CompareDate:  compareDate,
		LeftOverFrom: leftOverFrom,
		Current:      current.outcome(compareDate, leftOverFrom),
		Changed:      changed.outcome(compareDate, leftOverFrom),
	}, nil
}

// end is the day the projection stops: the retirement when it is ahead.
func (b ScenarioBase) end(retirementYear *int) time.Time {
	if retirementYear != nil {
		if retirement := RetirementDate(*retirementYear); retirement.After(b.Today) {
			return retirement
		}
	}
	return monthsLater(b.Today, 12*defaultScenarioYears)
}

// upcoming moves a day that is not ahead to tomorrow: whatever is overdue or
// due today did not happen yet, or today's balances would contain it.
func (b ScenarioBase) upcoming(day time.Time) time.Time {
	if day.After(b.Today) {
		return day
	}
	return b.Today.AddDate(0, 0, 1)
}

func (r ScenarioRequest) validate(base ScenarioBase) error {
	if base.EverydaySpendingInCents < 0 || base.EverydaySpendingInCents > maxScenarioAmount {
		return ErrInvalidAmount
	}
	if r.TargetMonthlyIncomeInCents != nil && *r.TargetMonthlyIncomeInCents <= 0 {
		return ErrInvalidTargetIncome
	}
	if r.BaristaMonthlyIncomeInCents != nil && *r.BaristaMonthlyIncomeInCents <= 0 {
		return ErrInvalidBaristaIncome
	}
	if y := r.RetirementYear; y != nil && (*y <= base.Today.Year() || *y > base.Today.Year()+maxScenarioYears) {
		return ErrInvalidScenarioRetirement
	}
	if len(r.Changes) > maxScenarioChanges {
		return ErrTooManyScenarioChanges
	}
	for _, c := range r.Changes {
		if err := c.validate(base); err != nil {
			return err
		}
	}
	return nil
}

func (c ScenarioChange) validate(base ScenarioBase) error {
	if c.Date.IsZero() || (c.Until != nil && c.Until.Before(c.Date)) {
		return ErrInvalidScenarioDate
	}
	if c.AmountInCents < -maxScenarioAmount || c.AmountInCents > maxScenarioAmount {
		return ErrInvalidAmount
	}
	ofSavings := func(required bool) error {
		if c.DepotID == nil && c.PensionID == nil {
			if required {
				return ErrInvalidScenarioTarget
			}
			return nil
		}
		if (c.DepotID != nil && c.PensionID != nil) || !slices.ContainsFunc(base.Savings, c.isAbout) {
			return ErrInvalidScenarioTarget
		}
		return nil
	}

	switch c.Type {
	case ScenarioMonthly, ScenarioOneOff:
		if c.AmountInCents == 0 {
			return ErrInvalidAmount
		}
	case ScenarioSavingsRate:
		if c.AmountInCents < 0 {
			return ErrInvalidMonthlyContribution
		}
		return ofSavings(true)
	case ScenarioTransfer:
		if c.AmountInCents == 0 {
			return ErrInvalidAmount
		}
		return ofSavings(true)
	case ScenarioGrowth:
		if err := ValidateGrowthPlan(0, c.RateBasisPoints); err != nil {
			return err
		}
		return ofSavings(false)
	case ScenarioCrash:
		if c.RateBasisPoints <= 0 || c.RateBasisPoints > 10000 {
			return ErrInvalidScenarioCrash
		}
		if c.PensionID != nil {
			return ErrInvalidScenarioTarget
		}
		return ofSavings(false)
	case ScenarioLoanExtra, ScenarioLoanMonthly:
		if c.AmountInCents <= 0 {
			return ErrInvalidAmount
		}
		if c.DebtID == nil || !slices.ContainsFunc(base.Debts, func(d Debt) bool { return d.ID == *c.DebtID && d.paysMonthly() }) {
			return ErrInvalidScenarioTarget
		}
	case ScenarioNewLoan:
		if c.AmountInCents <= 0 || c.InstallmentInCents <= 0 || c.InstallmentInCents > maxScenarioAmount {
			return ErrInvalidAmount
		}
		if c.RateBasisPoints < 0 || c.RateBasisPoints > 10000 {
			return ErrInvalidInterestRate
		}
		if loan := c.newLoan(); loan.InstallmentInCents <= loan.monthlyInterest(loan.AmountInCents) {
			return ErrInstallmentTooLow
		}
	default:
		return ErrInvalidScenarioChange
	}
	return nil
}

// movesMoneyMonthly reports whether the change affects what is left per month.
func (c ScenarioChange) movesMoneyMonthly() bool {
	switch c.Type {
	case ScenarioMonthly, ScenarioSavingsRate, ScenarioLoanMonthly, ScenarioNewLoan:
		return true
	}
	return false
}

// isAbout reports whether the change names these savings, or none at all.
func (c ScenarioChange) isAbout(s ScenarioSavings) bool {
	switch {
	case c.DepotID != nil:
		return s.DepotID == *c.DepotID
	case c.PensionID != nil:
		return s.PensionID == *c.PensionID
	}
	return true
}

// newLoan is the loan of a ScenarioNewLoan, first paid a month after it.
func (c ScenarioChange) newLoan() Debt {
	first := monthsLater(c.Date, 1)
	return Debt{
		AmountInCents:           c.AmountInCents,
		Direction:               DebtOwedByMe,
		InterestRateBasisPoints: c.RateBasisPoints,
		InstallmentInCents:      c.InstallmentInCents,
		PaymentDay:              c.Date.Day(),
		NextPaymentDate:         &first,
	}
}

// paysMonthly reports whether a loan is being paid off.
func (d Debt) paysMonthly() bool {
	return d.InstallmentInCents > 0 && d.NextPaymentDate != nil && d.owedInCents() > 0
}

// monthsLater is the same day some months later, or the last of a shorter month.
func monthsLater(day time.Time, months int) time.Time {
	return dueDateInMonth(day.Year(), day.Month()+time.Month(months), day.Day())
}

// scenario is one version: the base with some changes, until the end.
type scenario struct {
	ScenarioBase
	changes []ScenarioChange
	end     time.Time
	// plannedRetirementYear is the real one, which the projected amount of a
	// state pension is based on.
	plannedRetirementYear *int
}

// A movement changes the wallets on a day. Regular ones come every month,
// quarter or year; the others happen once.
type movement struct {
	day     time.Time
	cents   int
	regular bool
}

// bookFunc records a movement on the wallets.
type bookFunc func(day time.Time, cents int, regular bool)

// balanceStep is a balance from a day on.
type balanceStep struct {
	day   time.Time
	cents int
}

// balanceOn is the balance of the last step up to the day, 0 before the first.
func balanceOn(steps []balanceStep, day time.Time) int {
	balance := 0
	for _, s := range steps {
		if s.day.After(day) {
			break
		}
		balance = s.cents
	}
	return balance
}

func (s scenario) outcome(compareDate, leftOverFrom time.Time) ScenarioOutcome {
	var movements []movement
	book := func(day time.Time, cents int, regular bool) {
		if day = s.upcoming(day); cents != 0 && !day.After(s.end) {
			movements = append(movements, movement{day, cents, regular})
		}
	}

	s.bookRegularItems(book)
	assets := s.bookOneOffs(book)
	for _, savings := range s.Savings {
		s.savingsValue(savings, s.end, s.end, book)
	}
	debts, loans := s.followDebts(book)
	slices.SortStableFunc(movements, func(a, b movement) int { return a.day.Compare(b.day) })

	o := ScenarioOutcome{Loans: loans, LowestInCents: s.WalletsInCents, LowestDate: s.Today}
	balance := s.WalletsInCents
	wallets := []balanceStep{{s.Today, balance}}
	leftOverUntil := monthsLater(leftOverFrom, 12)
	for i, m := range movements {
		balance += m.cents
		if m.regular && m.day.After(leftOverFrom) && !m.day.After(leftOverUntil) {
			o.LeftOverInCents += m.cents
		}
		// What moves on the same day is netted.
		if i+1 < len(movements) && movements[i+1].day.Equal(m.day) {
			continue
		}
		wallets = append(wallets, balanceStep{m.day, balance})
		if balance < o.LowestInCents {
			o.LowestInCents, o.LowestDate = balance, m.day
		}
	}
	o.LeftOverInCents = int(math.Round(float64(o.LeftOverInCents) / float64(min(12, max(1, wholeMonthsBetween(leftOverFrom, s.end))))))

	for _, day := range s.pointDays(compareDate) {
		p := ScenarioPoint{Date: day, WalletsInCents: balanceOn(wallets, day), AssetsInCents: balanceOn(assets, day)}
		for _, savings := range s.Savings {
			value := s.savingsValue(savings, day, day, nil)
			if savings.DepotID != 0 {
				p.DepotsInCents += value
			} else {
				p.PensionsInCents += value
			}
		}
		for _, d := range debts {
			p.DebtsInCents += balanceOn(d, day)
		}
		o.Points = append(o.Points, p)
	}
	s.estimateRetirement(&o)
	return o
}

// pointDays are today and each year after it, plus the day of the comparison
// and the end.
func (s scenario) pointDays(compareDate time.Time) []time.Time {
	days := []time.Time{compareDate, s.end}
	for months := 0; ; months += 12 {
		day := monthsLater(s.Today, months)
		if day.After(s.end) {
			break
		}
		days = append(days, day)
	}
	slices.SortFunc(days, time.Time.Compare)
	return slices.CompactFunc(days, time.Time.Equal)
}

// bookRegularItems books incomes, bills, everyday spending and the monthly
// changes until the end.
func (s scenario) bookRegularItems(book bookFunc) {
	schedule := func(next time.Time, item Scheduled, cents int) {
		if item.Schedule().Frequency.Months() == 0 {
			return
		}
		for day := next; !day.After(s.end); day = AdvanceDueDate(day, item) {
			book(day, cents, true)
		}
	}
	for _, i := range s.Incomes {
		schedule(i.NextDueDate, i, i.AmountInCents)
	}
	for _, b := range s.Bills {
		schedule(b.NextDueDate, b, -b.AmountInCents)
	}
	for month := 1; !monthsLater(s.Today, month).After(s.end); month++ {
		book(monthsLater(s.Today, month), -s.EverydaySpendingInCents, true)
	}
	for _, c := range s.changes {
		if c.Type != ScenarioMonthly {
			continue
		}
		for month := 0; ; month++ {
			day := monthsLater(c.Date, month)
			if day.After(s.end) || !c.appliesOn(day) {
				break
			}
			book(day, c.AmountInCents, true)
		}
	}
}

// bookOneOffs books the single amounts and returns the value of the assets,
// with those bought on the way.
func (s scenario) bookOneOffs(book bookFunc) []balanceStep {
	var bought []ScenarioChange
	for _, c := range s.changes {
		if c.Type != ScenarioOneOff {
			continue
		}
		book(c.Date, c.AmountInCents, false)
		if c.KeepsValue && c.AmountInCents < 0 {
			bought = append(bought, c)
		}
	}
	slices.SortStableFunc(bought, func(a, b ScenarioChange) int { return a.Date.Compare(b.Date) })
	assets := []balanceStep{{s.Today, s.AssetsInCents}}
	for _, c := range bought {
		assets = append(assets, balanceStep{c.Date, assets[len(assets)-1].cents - c.AmountInCents})
	}
	return assets
}

// savingsValue is projectUntilStopInCents with the changes: what the savings
// are worth on 'to' when nothing is paid in after 'stop'. What is paid in and
// out is booked on the wallets when 'book' is set.
func (s scenario) savingsValue(savings ScenarioSavings, stop, to time.Time, book bookFunc) int {
	var rates, growths, events []ScenarioChange
	for _, c := range s.changes {
		if !c.isAbout(savings) {
			continue
		}
		switch c.Type {
		case ScenarioSavingsRate:
			rates = append(rates, c)
		case ScenarioGrowth:
			growths = append(growths, c)
		case ScenarioTransfer:
			events = append(events, c)
		case ScenarioCrash:
			if savings.DepotID != 0 {
				events = append(events, c)
			}
		}
	}
	slices.SortStableFunc(events, func(a, b ScenarioChange) int { return a.Date.Compare(b.Date) })

	value := float64(savings.ValueInCents)
	applyEventsUntil := func(day time.Time) {
		for len(events) > 0 && !events[0].Date.After(day) {
			c := events[0]
			events = events[1:]
			if c.Type == ScenarioCrash {
				value *= 1 - float64(c.RateBasisPoints)/10000
				continue
			}
			amount := float64(c.AmountInCents)
			if amount > 0 && c.Date.After(stop) {
				continue
			}
			// No more can be taken out than there is.
			amount = max(amount, -value)
			value += amount
			if book != nil {
				book(c.Date, -int(math.Round(amount)), false)
			}
		}
	}

	paidMonths := wholeMonthsBetween(savings.From, stop)
	for month := range wholeMonthsBetween(savings.From, to) {
		month++
		day := monthsLater(savings.From, month)
		applyEventsUntil(day)
		if month <= paidMonths {
			contribution := savings.MonthlyContributionInCents
			for _, c := range rates {
				if c.appliesOn(day) {
					contribution = c.AmountInCents
				}
			}
			value += float64(contribution)
			if savings.PensionID != 0 {
				contribution -= savings.MonthlyContributionInCents
			}
			if book != nil && day.After(s.Today) {
				book(day, -contribution, true)
			}
		}
		if month%12 == 0 {
			growth := savings.GrowthBasisPoints
			for _, c := range growths {
				if c.appliesOn(day) {
					growth = c.RateBasisPoints
				}
			}
			value *= 1 + float64(growth)/10000
		}
	}
	applyEventsUntil(to)
	return int(math.Round(value))
}

// followDebts returns what each debt adds to the wealth over time, and how the
// loans end.
func (s scenario) followDebts(book bookFunc) (debts [][]balanceStep, loans []ScenarioLoan) {
	loans = []ScenarioLoan{}
	for _, d := range s.Debts {
		if !d.paysMonthly() {
			debts = append(debts, s.followUntilDue(d, book))
			continue
		}
		steps, loan := s.payOff(d, s.Today, book)
		id := d.ID
		loan.DebtID, loan.Description = &id, d.Description
		debts, loans = append(debts, steps), append(loans, loan)
	}
	for _, c := range s.changes {
		if c.Type != ScenarioNewLoan || c.Date.After(s.end) {
			continue
		}
		book(c.Date, c.AmountInCents, false)
		steps, loan := s.payOff(c.newLoan(), c.Date, book)
		debts, loans = append(debts, steps), append(loans, loan)
	}
	return debts, loans
}

// followUntilDue is for debts without monthly payments: they stay as they are,
// plus the interest of a loan, until they are settled on their due date.
func (s scenario) followUntilDue(d Debt, book bookFunc) []balanceStep {
	steps := []balanceStep{{s.Today, d.NetInCents()}}
	if d.DueDate == nil || !d.DueDate.After(s.Today) {
		return steps
	}
	net := d.NetInCents()
	if d.IsLoan() {
		for _, p := range d.Projection(s.Today).Points[1:] {
			net = -p.BalanceInCents
			steps = append(steps, balanceStep{p.Date, net})
		}
	}
	book(*d.DueDate, net, false)
	return append(steps, balanceStep{*d.DueDate, 0})
}

// payOff follows a loan with monthly payments like Debt.Projection, with the
// extra repayments of the scenario. A due date does not end it: the rest is
// taken to go on at the same terms.
func (s scenario) payOff(d Debt, from time.Time, book bookFunc) ([]balanceStep, ScenarioLoan) {
	var extras, monthly []ScenarioChange
	for _, c := range s.changes {
		if c.DebtID == nil || d.ID == 0 || *c.DebtID != d.ID {
			continue
		}
		switch c.Type {
		case ScenarioLoanExtra:
			extras = append(extras, c)
		case ScenarioLoanMonthly:
			monthly = append(monthly, c)
		}
	}
	slices.SortStableFunc(extras, func(a, b ScenarioChange) int { return a.Date.Compare(b.Date) })

	balance := d.owedInCents()
	steps := []balanceStep{{from, -balance}}
	loan := ScenarioLoan{}
	repay := func(day time.Time, amount int) {
		balance -= amount
		steps = append(steps, balanceStep{day, -balance})
		if balance == 0 {
			loan.PayoffDate = &day
		}
	}

	next := *d.NextPaymentDate
	for range maxLoanMonths {
		day := s.upcoming(next)
		for len(extras) > 0 && !extras[0].Date.After(day) && balance > 0 {
			amount := min(extras[0].AmountInCents, balance)
			book(extras[0].Date, -amount, false)
			repay(extras[0].Date, amount)
			extras = extras[1:]
		}
		if balance == 0 {
			break
		}
		interest, repayment := d.splitInstallment(balance)
		for _, c := range monthly {
			if c.appliesOn(day) {
				repayment = min(repayment+c.AmountInCents, balance)
			}
		}
		if repayment < 0 {
			break
		}
		loan.InterestInCents += interest
		book(day, -interest-repayment, true)
		repay(day, repayment)
		if balance == 0 {
			break
		}
		next = AdvanceDueDate(next, d.paymentSchedule())
	}
	return steps, loan
}

// estimateRetirement fills in what the pensions page tells about retirement.
func (s scenario) estimateRetirement(o *ScenarioOutcome) {
	if s.RetirementYear == nil || !RetirementDate(*s.RetirementYear).After(s.Today) {
		return
	}
	retirement := RetirementDate(*s.RetirementYear)
	// What the savings (all, or the pensions alone) and the state pension pay
	// at retirement when contributions end on 'stop'.
	incomeAtRetirement := func(stop time.Time, withDepots bool) int {
		value, income := 0, 0
		for _, savings := range s.Savings {
			if savings.CountsTowardsRetirement && (withDepots || savings.DepotID == 0) {
				value += s.savingsValue(savings, stop, retirement, nil)
			}
		}
		for _, p := range s.StatePensions {
			income += p.StateIncomeInCents(stop, s.statementRetirement(retirement))
		}
		return income + MonthlyWithdrawalInCents(value)
	}
	incomeWhenStopped := func(stop time.Time) int { return incomeAtRetirement(stop, true) }
	// What the depots alone pay right away.
	depotIncome := func(on time.Time) int {
		value := 0
		for _, savings := range s.Savings {
			if savings.DepotID != 0 && savings.CountsTowardsRetirement {
				value += s.savingsValue(savings, on, on, nil)
			}
		}
		return MonthlyWithdrawalInCents(value)
	}
	income := incomeWhenStopped(retirement)
	o.RetirementYear, o.MonthlyIncomeInCents = s.RetirementYear, &income

	if s.TargetMonthlyIncomeInCents == nil || len(s.Savings)+len(s.StatePensions) == 0 {
		return
	}
	target := *s.TargetMonthlyIncomeInCents
	o.Coast = estimateGoal(target, s.Today, retirement, incomeWhenStopped)
	if s.BaristaMonthlyIncomeInCents != nil {
		o.Barista = estimateBarista(target, *s.BaristaMonthlyIncomeInCents, s.Today, retirement, depotIncome)
	}
	o.Lean = estimateGoal(target, s.Today, retirement, func(stop time.Time) int {
		return depotIncome(stop) + incomeAtRetirement(stop, false)
	})
	o.Fire = estimateGoal(target, s.Today, retirement, depotIncome)
}

// statementRetirement is the retirement the projected state pension assumes:
// the real one, so retiring earlier in the scenario earns less of it.
func (s scenario) statementRetirement(retirement time.Time) time.Time {
	if s.plannedRetirementYear == nil {
		return retirement
	}
	return RetirementDate(*s.plannedRetirementYear)
}
