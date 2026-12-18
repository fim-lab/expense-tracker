package services

import (
	"sort"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type goalService struct {
	goalRepo   ports.GoalRepository
	budgetRepo ports.BudgetRepository
	incomeRepo ports.IncomeRepository
	tagRepo    ports.TagRepository
}

func NewGoalService(goalRepo ports.GoalRepository, budgetRepo ports.BudgetRepository, incomeRepo ports.IncomeRepository, tagRepo ports.TagRepository) ports.GoalService {
	return &goalService{goalRepo: goalRepo, budgetRepo: budgetRepo, incomeRepo: incomeRepo, tagRepo: tagRepo}
}

func (s *goalService) CreateGoal(userID int, g domain.Goal) (domain.Goal, error) {
	g.ID = 0
	g.UserID = userID
	// A new goal starts empty: money only gets in through transfers and
	// transactions, so budgets and wallets stay in step.
	g.BalanceCents = 0
	if err := s.prepare(userID, &g); err != nil {
		return domain.Goal{}, err
	}
	id, err := s.goalRepo.SaveGoal(g)
	if err != nil {
		return domain.Goal{}, err
	}
	g.ID = id
	return s.withCanDelete(g)
}

func (s *goalService) GetGoal(userID int, id int) (domain.Goal, error) {
	g, err := s.findOwned(userID, id)
	if err != nil {
		return domain.Goal{}, err
	}
	return s.withCanDelete(g)
}

func (s *goalService) GetGoals(userID int) ([]domain.Goal, error) {
	goals, err := s.goalRepo.FindGoalsByUser(userID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(goals, func(i, j int) bool {
		a, b := goals[i], goals[j]
		switch {
		case a.TargetDate != nil && b.TargetDate == nil:
			return true
		case a.TargetDate == nil && b.TargetDate != nil:
			return false
		case a.TargetDate != nil && !a.TargetDate.Equal(*b.TargetDate):
			return a.TargetDate.Before(*b.TargetDate)
		}
		if an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name); an != bn {
			return an < bn
		}
		return a.ID < b.ID
	})
	res := make([]domain.Goal, 0, len(goals))
	for _, g := range goals {
		g, err := s.withCanDelete(g)
		if err != nil {
			return nil, err
		}
		res = append(res, g)
	}
	return res, nil
}

func (s *goalService) UpdateGoal(userID int, g domain.Goal) (domain.Goal, error) {
	existing, err := s.findOwned(userID, g.ID)
	if err != nil {
		return domain.Goal{}, err
	}
	g.UserID = userID
	g.BalanceCents = existing.BalanceCents
	if g.TagIDs == nil {
		g.TagIDs = existing.TagIDs
	}
	if err := s.prepare(userID, &g); err != nil {
		return domain.Goal{}, err
	}
	if err := s.goalRepo.UpdateGoal(g); err != nil {
		return domain.Goal{}, err
	}
	return s.withCanDelete(g)
}

func (s *goalService) DeleteGoal(userID int, id int) error {
	g, err := s.findOwned(userID, id)
	if err != nil {
		return err
	}
	// The money of a deleted goal would be on a wallet but in no envelope.
	if g.BalanceCents != 0 {
		return domain.ErrGoalNotEmpty
	}
	n, err := s.incomeRepo.CountIncomesByGoalID(id)
	if err != nil {
		return err
	}
	if n > 0 {
		return domain.ErrUsedByIncome
	}
	return s.goalRepo.DeleteGoal(id)
}

func (s *goalService) Transfer(userID int, from, to domain.Envelope, amount int) error {
	if !from.IsValid() || !to.IsValid() {
		return domain.ErrInvalidEnvelope
	}
	if from == to {
		return domain.ErrSameEnvelopeTransfer
	}
	if amount <= 0 {
		return domain.ErrInvalidAmount
	}
	for _, e := range []domain.Envelope{from, to} {
		if err := s.checkEnvelope(userID, e); err != nil {
			return err
		}
	}
	return s.goalRepo.Transfer(from, to, amount)
}

func (s *goalService) checkEnvelope(userID int, e domain.Envelope) error {
	if e.Kind == domain.EnvelopeBudget {
		b, err := s.budgetRepo.GetBudgetByID(e.ID)
		if err != nil || b.UserID != userID {
			return domain.ErrBudgetNotFound
		}
		return nil
	}
	_, err := s.findOwned(userID, e.ID)
	return err
}

// prepare normalizes and validates the goal and checks that its tags are the
// user's.
func (s *goalService) prepare(userID int, g *domain.Goal) error {
	g.Normalize()
	if err := g.Validate(); err != nil {
		return err
	}
	for _, id := range g.TagIDs {
		tag, err := s.tagRepo.GetTagByID(id)
		if err != nil || tag.UserID != userID {
			return domain.ErrTagNotFound
		}
	}
	return nil
}

func (s *goalService) withCanDelete(g domain.Goal) (domain.Goal, error) {
	if g.BalanceCents != 0 {
		g.CanDelete = false
		return g, nil
	}
	n, err := s.incomeRepo.CountIncomesByGoalID(g.ID)
	if err != nil {
		return domain.Goal{}, err
	}
	g.CanDelete = n == 0
	return g, nil
}

func (s *goalService) findOwned(userID int, id int) (domain.Goal, error) {
	g, err := s.goalRepo.GetGoalByID(id)
	if err != nil {
		return domain.Goal{}, err
	}
	if g.UserID != userID {
		return domain.Goal{}, domain.ErrGoalNotFound
	}
	return g, nil
}
