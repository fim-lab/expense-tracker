package domain

import "time"

// PrepaidTax is tax paid on a position before any gain is realized, such as
// the German Vorabpauschale. It is stored per depot and stock, each payment
// with the expense it booked on the depot's wallet. The payments of a
// position are offset against the tax that selling it would cost.
type PrepaidTax struct {
	ID                  int       `json:"id"`
	DepotID             int       `json:"depotId"`
	StockID             int       `json:"stockId"`
	WalletTransactionID *int      `json:"walletTransactionId"`
	AmountInCents       int       `json:"amountInCents"`
	Date                time.Time `json:"date"`
}

// EstimatedCapitalGainsTaxBasisPoints is the flat rate the tax estimate of a
// position uses: 18.5 % is roughly the German capital gains tax with
// solidarity surcharge (26.375 %) on an equity fund with 30 % partial
// exemption (Teilfreistellung). Single stocks would be about 26 %.
const EstimatedCapitalGainsTaxBasisPoints = 1850

// EstimatedTaxInCents is the tax that selling a position with the given
// unrealized gain would still cost, after the tax already paid on it. It is
// never negative: a loss or a prepaid amount above the tax costs nothing.
func EstimatedTaxInCents(unrealizedGainInCents, paidTaxInCents int) int {
	if unrealizedGainInCents <= 0 {
		return 0
	}
	tax := (unrealizedGainInCents*EstimatedCapitalGainsTaxBasisPoints + 5000) / 10000
	if tax <= paidTaxInCents {
		return 0
	}
	return tax - paidTaxInCents
}
