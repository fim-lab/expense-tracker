package domain

// DefaultTaxRateBasisPoints is the tax rate of a depot nobody chose one for:
// 18.5 % is roughly the German capital gains tax with solidarity surcharge
// (26.375 %) on an equity fund with 30 % partial exemption (Teilfreistellung).
// Single stocks would be about 26 %.
const DefaultTaxRateBasisPoints = 1850

type Depot struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	UserID   int    `json:"userId"`
	WalletID int    `json:"walletId"`
	BudgetID int    `json:"budgetId"`
	// MonthlyContributionInCents is the planned monthly savings rate, 0 for
	// none. Like the growth it only feeds the retirement estimate.
	MonthlyContributionInCents int `json:"monthlyContributionInCents"`
	// ExpectedGrowthBasisPoints is the expected annual growth, 500 = 5%.
	ExpectedGrowthBasisPoints int `json:"expectedGrowthBasisPoints"`
	// CountsTowardsRetirement puts the depot on the pensions page and into
	// its totals. Total wealth counts the depot either way.
	CountsTowardsRetirement bool `json:"countsTowardsRetirement"`
	// TaxRateBasisPoints is the expected tax on selling, 1850 = 18.5%. It only
	// feeds the tax estimate, see EstimatedTaxInCents.
	TaxRateBasisPoints int `json:"taxRateBasisPoints"`
	// TaxOnFullValue applies the rate to the whole value instead of the gain,
	// as for an Altersvorsorgedepot, whose payouts are taxed in full.
	TaxOnFullValue bool `json:"taxOnFullValue"`
	// Color is a "#rrggbb" hex value, or "" for none.
	Color string `json:"color"`
	// SortOrder places the depot among the user's depots, lowest first;
	// ties are sorted by name.
	SortOrder int `json:"sortOrder"`
}

// Validate checks the retirement plan and the tax rate; the name, wallet and
// budget are the service's job.
func (d Depot) Validate() error {
	if d.TaxRateBasisPoints < 0 || d.TaxRateBasisPoints > 10000 {
		return ErrInvalidTaxRate
	}
	return ValidateGrowthPlan(d.MonthlyContributionInCents, d.ExpectedGrowthBasisPoints)
}

// EstimatedTaxInCents is the tax that selling a position of the depot would
// still cost, after the tax already paid on it. It is never negative: a loss
// (unless the whole value is taxed) or a prepaid amount above the tax costs
// nothing.
func (d Depot) EstimatedTaxInCents(valueInCents, unrealizedGainInCents, paidTaxInCents int) int {
	taxable := unrealizedGainInCents
	if d.TaxOnFullValue {
		taxable = valueInCents
	}
	if taxable <= 0 {
		return 0
	}
	tax := (taxable*d.TaxRateBasisPoints + 5000) / 10000
	return max(tax-paidTaxInCents, 0)
}

type DepotDTO struct {
	ID                         int    `json:"id"`
	Name                       string `json:"name"`
	WalletID                   int    `json:"walletId"`
	BudgetID                   int    `json:"budgetId"`
	InvestedInCents            int    `json:"investedInCents"`
	CurrentValueInCents        int    `json:"currentValueInCents"`
	MonthlyContributionInCents int    `json:"monthlyContributionInCents"`
	ExpectedGrowthBasisPoints  int    `json:"expectedGrowthBasisPoints"`
	CountsTowardsRetirement    bool   `json:"countsTowardsRetirement"`
	TaxRateBasisPoints         int    `json:"taxRateBasisPoints"`
	TaxOnFullValue             bool   `json:"taxOnFullValue"`
	Color                      string `json:"color"`
	SortOrder                  int    `json:"sortOrder"`
}
