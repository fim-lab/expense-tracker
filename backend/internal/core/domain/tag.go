package domain

// A Tag is a coloured label the user can put on any number of transactions,
// across budgets and wallets. Transactions refer to tags by id (see
// Transaction.TagIDs); deleting a tag removes it from every transaction.
type Tag struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Name   string `json:"name"`
	// Color is a "#rrggbb" hex value.
	Color string `json:"color"`
}

const DefaultTagColor = "#64748b"

func (t Tag) Validate() error {
	if t.Name == "" {
		return ErrMissingTagName
	}
	if !IsValidBudgetColor(t.Color) {
		return ErrInvalidTagColor
	}
	return nil
}

// TagDTO is a tag as the tags page shows it: with the number of transactions
// that carry it.
type TagDTO struct {
	Tag
	TransactionCount int `json:"transactionCount"`
}

// UniqueIDs drops duplicate ids, keeping the first occurrence, and
// never returns nil.
func UniqueIDs(ids []int) []int {
	seen := make(map[int]bool, len(ids))
	res := make([]int, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		res = append(res, id)
	}
	return res
}
