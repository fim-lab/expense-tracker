package domain

import "strings"

type Wallet struct {
	ID           int    `json:"id"`
	UserID       int    `json:"userId"`
	Name         string `json:"name"`
	BalanceCents int    `json:"balanceCents"`
	CanDelete    bool   `json:"canDelete"`
	// Color is a "#rrggbb" hex value, or "" for none.
	Color string `json:"color"`
	// SortOrder places the wallet among the user's wallets, lowest first;
	// ties keep the order of creation.
	SortOrder int `json:"sortOrder"`
}

// NormalizeAccountColor lowercases an account's color: "" (no color) or a
// "#rrggbb" hex value.
func NormalizeAccountColor(c string) (string, error) {
	c = strings.ToLower(strings.TrimSpace(c))
	if c != "" && !IsValidBudgetColor(c) {
		return "", ErrInvalidAccountColor
	}
	return c, nil
}
