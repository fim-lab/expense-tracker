package domain

import "regexp"

// Budget is a spending envelope. Budgets form a tree through ParentID: a
// parent's figures in the UI include its children, but each budget stores only
// its own limit and balance.
type Budget struct {
	ID           int    `json:"id"`
	UserID       int    `json:"userId"`
	Name         string `json:"name"`
	LimitCents   int    `json:"limitCents"`
	BalanceCents int    `json:"balanceCents"`
	CanDelete    bool   `json:"canDelete"`
	GroupID      *int   `json:"groupId"`
	ParentID     *int   `json:"parentId"`
	// Color is a "#rrggbb" hex value.
	Color string `json:"color"`
	// Icon is the key of an icon in the frontend's icon set.
	Icon    string `json:"icon"`
	Visible bool   `json:"visible"`
	// SortOrder places the budget among its siblings (same ParentID), lowest
	// first; equal values fall back to the name.
	SortOrder int `json:"sortOrder"`
}

const (
	DefaultBudgetColor = "#64748b"
	DefaultBudgetIcon  = "tag"
)

var (
	budgetColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	budgetIconPattern  = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)
)

func IsValidBudgetColor(c string) bool { return budgetColorPattern.MatchString(c) }

func IsValidBudgetIcon(i string) bool { return budgetIconPattern.MatchString(i) }
