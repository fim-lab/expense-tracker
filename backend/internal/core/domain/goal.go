package domain

import (
	"strings"
	"time"
)

// A Goal is a savings goal: an envelope like a budget, but one that money is
// put aside in towards a target rather than spent from every month. Money is
// either in a budget or in a goal, never in both; it still sits on a wallet,
// so it counts towards total wealth like any other money.
//
// BalanceCents is kept by the repositories exactly like a budget's: income
// and expense transactions booked on the goal, and transfers between budgets
// and goals, move it. It cannot be set directly.
type Goal struct {
	ID           int    `json:"id"`
	UserID       int    `json:"userId"`
	Name         string `json:"name"`
	TargetCents  int    `json:"targetCents"`
	BalanceCents int    `json:"balanceCents"`
	// TargetDate is optional: when the money should be together.
	TargetDate *time.Time `json:"targetDate"`
	// Color is a "#rrggbb" hex value.
	Color string `json:"color"`
	// TagIDs are the ids of the user's tags on this goal.
	TagIDs []int `json:"tagIds"`
	// CanDelete is computed on read: a goal that still holds money, or that
	// a recurring income pays into, cannot be deleted.
	CanDelete bool `json:"canDelete"`
}

const DefaultGoalColor = "#0ea5e9"

// Normalize trims the name, fills in the default color and pins TargetDate to
// 12:00 UTC (it is a DATE column). Call it before Validate.
func (g *Goal) Normalize() {
	g.Name = strings.TrimSpace(g.Name)
	if g.Color == "" {
		g.Color = DefaultGoalColor
	}
	if g.TargetDate != nil {
		if g.TargetDate.IsZero() {
			g.TargetDate = nil
		} else {
			d := g.TargetDate.UTC()
			pinned := CalendarDate(d.Year(), d.Month(), d.Day())
			g.TargetDate = &pinned
		}
	}
	g.TagIDs = UniqueIDs(g.TagIDs)
	if g.TagIDs == nil {
		g.TagIDs = []int{}
	}
}

// Validate checks the goal on its own; whether its tags are the user's is the
// service's job.
func (g Goal) Validate() error {
	if g.Name == "" {
		return ErrMissingGoalName
	}
	if g.TargetCents <= 0 {
		return ErrInvalidAmount
	}
	if !IsValidBudgetColor(g.Color) {
		return ErrInvalidGoalColor
	}
	return nil
}

// EnvelopeKind says whether an Envelope is a budget or a goal.
type EnvelopeKind string

const (
	EnvelopeBudget EnvelopeKind = "BUDGET"
	EnvelopeGoal   EnvelopeKind = "GOAL"
)

// An Envelope is one side of a transfer of assigned money: a budget or a
// savings goal.
type Envelope struct {
	Kind EnvelopeKind `json:"kind"`
	ID   int          `json:"id"`
}

func (e Envelope) IsValid() bool {
	return (e.Kind == EnvelopeBudget || e.Kind == EnvelopeGoal) && e.ID > 0
}
