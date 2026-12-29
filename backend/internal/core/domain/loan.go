package domain

import "time"

// A loan is a debt of the user's with terms: interest, a fixed monthly
// payment, or money that never came into a wallet (IsLoan). A payment is booked
// as up to two expenses linked to the debt (Transaction.IsLoanPart), each on
// its own budget: the interest, and the repayment that lowers the debt.
// Deleting the repayment therefore raises the debt again.

// maxLoanMonths ends the projection of a loan that is (nearly) never paid off.
const maxLoanMonths = 1200

// LoanPayment is the next monthly payment of a loan.
type LoanPayment struct {
	Date time.Time `json:"date"`
	// AmountInCents is interest plus repayment: the fixed installment, or less
	// for the last payment.
	AmountInCents    int `json:"amountInCents"`
	InterestInCents  int `json:"interestInCents"`
	RepaymentInCents int `json:"repaymentInCents"`
	// LastDate is the date of the last expected payment, nil when there is no
	// end in sight.
	LastDate *time.Time `json:"lastDate"`
}

// DebtDTO is a debt with what is derived from its terms.
type DebtDTO struct {
	Debt
	IsLoan bool `json:"isLoan"`
	// NextPayment is nil when nothing is paid monthly (any more).
	NextPayment *LoanPayment `json:"nextPayment"`
	// Outcome is how a loan is expected to end, nil for a simple debt.
	Outcome *LoanOutcome `json:"outcome"`
}

// LoanPoint is the balance of a loan after the payment of that day.
type LoanPoint struct {
	Date           time.Time `json:"date"`
	BalanceInCents int       `json:"balanceInCents"`
}

// LoanOutcome is how a loan is expected to end: paid off, or at its due date,
// whichever comes first.
type LoanOutcome struct {
	// EndDate is the day of the last point, nil when there is no end in sight.
	EndDate *time.Time `json:"endDate"`
	// PayoffDate is the date of the payment that brings the balance to 0, nil
	// when that does not happen by the due date.
	PayoffDate *time.Time `json:"payoffDate"`
	// RemainingInCents is what is left at the last point.
	RemainingInCents int `json:"remainingInCents"`
	// InterestInCents is all interest from today until the last point.
	InterestInCents int `json:"interestInCents"`
}

// LoanProjection is how a loan is expected to continue until its outcome.
type LoanProjection struct {
	LoanOutcome
	// Points starts with the balance today. It has no other point when the
	// loan has no end in sight.
	Points []LoanPoint `json:"points"`
}

// IsLoan reports whether payments on the debt are booked as transactions.
func (d Debt) IsLoan() bool {
	return d.InterestRateBasisPoints > 0 || d.InstallmentInCents > 0 || d.OutsideWallet
}

// owedInCents is what the user still owes, 0 when overpaid.
func (d Debt) owedInCents() int {
	return max(0, -d.NetInCents())
}

// monthlyInterest is a twelfth of the yearly rate on the balance, rounded to
// the cent.
func (d Debt) monthlyInterest(balance int) int {
	const divisor = 12 * 10000
	return (balance*d.InterestRateBasisPoints + divisor/2) / divisor
}

// splitInstallment divides the payment on a balance into interest and
// repayment. The last payment is only as high as needed.
func (d Debt) splitInstallment(balance int) (interest, repayment int) {
	interest = d.monthlyInterest(balance)
	return interest, min(d.InstallmentInCents-interest, balance)
}

func (d Debt) paymentSchedule() Schedule {
	return Schedule{Frequency: FrequencyMonthly, DueDay: d.PaymentDay}
}

// AdvancedPaymentDate is the payment date one month after the next one.
func (d Debt) AdvancedPaymentDate() *time.Time {
	if d.NextPaymentDate == nil {
		return nil
	}
	next := AdvanceDueDate(*d.NextPaymentDate, d.paymentSchedule())
	return &next
}

// NextPayment is the payment due on NextPaymentDate, or nil when there is
// none: nothing is paid monthly, nothing is owed, or the due date passed.
func (d Debt) NextPayment() *LoanPayment {
	balance := d.owedInCents()
	if d.InstallmentInCents <= 0 || d.NextPaymentDate == nil || balance == 0 {
		return nil
	}
	if d.DueDate != nil && d.NextPaymentDate.After(*d.DueDate) {
		return nil
	}
	interest, repayment := d.splitInstallment(balance)
	p := &LoanPayment{
		Date:             *d.NextPaymentDate,
		AmountInCents:    interest + repayment,
		InterestInCents:  interest,
		RepaymentInCents: repayment,
	}
	if payoff := d.Projection(*d.NextPaymentDate).PayoffDate; payoff != nil {
		p.LastDate = payoff
	} else {
		p.LastDate = d.DueDate
	}
	return p
}

// Projection continues the loan from today on. With monthly payments, each
// month's interest is a twelfth of the yearly rate, which is how loans are
// paid off. Without them, simple interest is added until the due date.
func (d Debt) Projection(today time.Time) LoanProjection {
	start := CalendarDate(today.Year(), today.Month(), today.Day())
	balance := d.owedInCents()
	p := LoanProjection{LoanOutcome: LoanOutcome{RemainingInCents: balance}}
	// An overdue payment is still to be made, before today.
	if d.InstallmentInCents > 0 && d.NextPaymentDate != nil && d.NextPaymentDate.Before(start) {
		start = *d.NextPaymentDate
	}
	p.Points = []LoanPoint{{Date: start, BalanceInCents: balance}}
	if balance == 0 {
		return p
	}

	add := func(date time.Time, balance, interest int) {
		p.Points = append(p.Points, LoanPoint{Date: date, BalanceInCents: balance})
		p.EndDate = &date
		p.RemainingInCents = balance
		p.InterestInCents += interest
	}

	if d.InstallmentInCents <= 0 || d.NextPaymentDate == nil {
		d.accrue(start, balance, add)
		return p
	}

	schedule := d.paymentSchedule()
	date := *d.NextPaymentDate
	for i := 0; i < maxLoanMonths && (d.DueDate == nil || !date.After(*d.DueDate)); i++ {
		interest, repayment := d.splitInstallment(balance)
		if repayment < 0 || (repayment == 0 && d.DueDate == nil) {
			return p
		}
		balance -= repayment
		add(date, balance, interest)
		if balance == 0 {
			payoff := date
			p.PayoffDate = &payoff
			return p
		}
		date = AdvanceDueDate(date, schedule)
	}
	if last := p.Points[len(p.Points)-1].Date; d.DueDate != nil && d.DueDate.After(last) {
		add(*d.DueDate, balance, 0)
	}
	return p
}

// accrue adds simple interest month by month until the due date. Without one,
// or without interest, there is nothing to tell.
func (d Debt) accrue(start time.Time, balance int, add func(date time.Time, balance, interest int)) {
	if d.DueDate == nil || d.InterestRateBasisPoints == 0 {
		return
	}
	accrued := 0
	schedule := Schedule{Frequency: FrequencyMonthly, DueDay: start.Day()}
	date := start
	for i := 0; i < maxLoanMonths && date.Before(*d.DueDate); i++ {
		if date = AdvanceDueDate(date, schedule); date.After(*d.DueDate) {
			date = *d.DueDate
		}
		days := int(date.Sub(start).Hours()+0.5) / 24
		total := balance * d.InterestRateBasisPoints / 10000 * days / 365
		add(date, balance+total, total-accrued)
		accrued = total
	}
}

// normalizeLoan clears the payment fields a debt without monthly payments does
// not use, and puts the next payment on the payment day of its month.
func (d *Debt) normalizeLoan() {
	if d.InstallmentInCents == 0 || d.NextPaymentDate == nil || d.NextPaymentDate.IsZero() {
		d.NextPaymentDate = nil
		if d.InstallmentInCents == 0 {
			d.PaymentDay, d.BudgetID, d.RepaymentBudgetID = 0, nil, nil
		}
		return
	}
	next := d.NextPaymentDate.UTC()
	if d.PaymentDay == 0 {
		d.PaymentDay = next.Day()
	}
	next = dueDateInMonth(next.Year(), next.Month(), d.PaymentDay)
	d.NextPaymentDate = &next
}

func (d Debt) validateLoan() error {
	if d.InterestRateBasisPoints < 0 || d.InterestRateBasisPoints > 10000 {
		return ErrInvalidInterestRate
	}
	if d.InstallmentInCents < 0 {
		return ErrInvalidAmount
	}
	if !d.IsLoan() {
		return nil
	}
	if d.IsShared || (d.Direction != DebtOwedByMe && d.AmountInCents > 0) {
		return ErrInvalidLoan
	}
	if d.InstallmentInCents == 0 {
		return nil
	}
	if d.NextPaymentDate == nil {
		return ErrMissingPaymentDate
	}
	if err := d.paymentSchedule().Validate(); err != nil {
		return err
	}
	if d.InterestRateBasisPoints > 0 && d.BudgetID == nil {
		return ErrBudgetNotFound
	}
	interest := d.monthlyInterest(d.owedInCents())
	if d.InstallmentInCents < interest {
		return ErrInstallmentTooLow
	}
	if d.InstallmentInCents > interest && d.RepaymentBudgetID == nil {
		return ErrBudgetNotFound
	}
	return nil
}
