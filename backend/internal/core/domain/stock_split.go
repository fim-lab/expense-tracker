package domain

import (
	"math"
	"time"
)

// StockSplit turns every SharesBefore shares of a stock a depot holds into
// SharesAfter shares on Date: 1 to 10 for a 10:1 split, 10 to 1 for a reverse
// split. It moves no money, so what was invested stays the same. It is stored
// per depot and stock and takes effect before the trades of its day, which
// are already made in new shares.
type StockSplit struct {
	ID           int       `json:"id"`
	DepotID      int       `json:"depotId"`
	StockID      int       `json:"stockId"`
	SharesBefore float64   `json:"sharesBefore"`
	SharesAfter  float64   `json:"sharesAfter"`
	Date         time.Time `json:"date"`
}

// StockSplitDTO tells whether the split can be deleted: not when shares it
// created were sold.
type StockSplitDTO struct {
	StockSplit
	CanDelete bool `json:"canDelete"`
}

func (s StockSplit) Validate() error {
	for _, shares := range []float64{s.SharesBefore, s.SharesAfter} {
		if math.IsNaN(shares) || math.IsInf(shares, 0) || shares <= 0 {
			return ErrInvalidSplitRatio
		}
	}
	if s.SharesBefore == s.SharesAfter {
		return ErrInvalidSplitRatio
	}
	return nil
}

// Apply converts a number of shares from before the split.
func (s StockSplit) Apply(shares float64) float64 {
	return shares * s.SharesAfter / s.SharesBefore
}

// ApplyToHolding converts all shares held, rounded to the six decimals a
// trade can be entered with, so that the whole holding can still be sold.
func (s StockSplit) ApplyToHolding(shares float64) float64 {
	return math.Round(s.Apply(shares)*1e6) / 1e6
}
