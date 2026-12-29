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
