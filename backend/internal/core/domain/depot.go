package domain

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
	// Color is a "#rrggbb" hex value, or "" for none.
	Color string `json:"color"`
	// SortOrder places the depot among the user's depots, lowest first;
	// ties are sorted by name.
	SortOrder int `json:"sortOrder"`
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
	Color                      string `json:"color"`
	SortOrder                  int    `json:"sortOrder"`
}
