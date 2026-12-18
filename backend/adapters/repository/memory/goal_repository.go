package memory

import (
	"sort"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type GoalRepository struct {
	repo *inMemoryRepositories
}

// withOwnTags copies the tag list so a caller changing its goal can not
// change the stored one, as with a real database.
func withOwnTags(g domain.Goal) domain.Goal {
	g.TagIDs = tagIDsOrEmpty(g.TagIDs)
	if g.TargetDate != nil {
		d := *g.TargetDate
		g.TargetDate = &d
	}
	return g
}

func (r *GoalRepository) SaveGoal(g domain.Goal) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	g.ID = r.repo.nextID()
	g.BalanceCents = 0
	g.CanDelete = false
	r.repo.goals[g.ID] = withOwnTags(g)
	return g.ID, nil
}

func (r *GoalRepository) GetGoalByID(id int) (domain.Goal, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	g, ok := r.repo.goals[id]
	if !ok {
		return domain.Goal{}, domain.ErrGoalNotFound
	}
	return withOwnTags(g), nil
}

func (r *GoalRepository) FindGoalsByUser(userID int) ([]domain.Goal, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Goal
	for _, g := range r.repo.goals {
		if g.UserID == userID {
			res = append(res, withOwnTags(g))
		}
	}
	sort.Slice(res, func(i, j int) bool { return res[i].ID < res[j].ID })
	return res, nil
}

// UpdateGoal changes everything but the balance.
func (r *GoalRepository) UpdateGoal(g domain.Goal) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	existing, ok := r.repo.goals[g.ID]
	if !ok || existing.UserID != g.UserID {
		return domain.ErrGoalNotFound
	}
	g.BalanceCents = existing.BalanceCents
	g.CanDelete = false
	r.repo.goals[g.ID] = withOwnTags(g)
	return nil
}

// DeleteGoal deletes the goal and takes it off its transactions, like ON
// DELETE SET NULL in Postgres.
func (r *GoalRepository) DeleteGoal(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.goals[id]; !ok {
		return domain.ErrGoalNotFound
	}
	for txID, t := range r.repo.transactions {
		if t.GoalID != nil && *t.GoalID == id {
			t.GoalID = nil
			r.repo.transactions[txID] = t
		}
	}
	delete(r.repo.goals, id)
	return nil
}

func (r *GoalRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, g := range r.repo.goals {
		if g.UserID == userID {
			delete(r.repo.goals, id)
		}
	}
	return nil
}

func (r *GoalRepository) Transfer(from, to domain.Envelope, amount int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	// Check both sides first, so nothing is changed when one is missing.
	for _, e := range []domain.Envelope{from, to} {
		if !r.envelopeExistsLocked(e) {
			if e.Kind == domain.EnvelopeBudget {
				return domain.ErrBudgetNotFound
			}
			return domain.ErrGoalNotFound
		}
	}
	r.adjustEnvelopeLocked(from, -amount)
	r.adjustEnvelopeLocked(to, amount)
	return nil
}

func (r *GoalRepository) envelopeExistsLocked(e domain.Envelope) bool {
	switch e.Kind {
	case domain.EnvelopeBudget:
		_, ok := r.repo.budgets[e.ID]
		return ok
	case domain.EnvelopeGoal:
		_, ok := r.repo.goals[e.ID]
		return ok
	}
	return false
}

func (r *GoalRepository) adjustEnvelopeLocked(e domain.Envelope, amount int) {
	switch e.Kind {
	case domain.EnvelopeBudget:
		b := r.repo.budgets[e.ID]
		b.BalanceCents += amount
		r.repo.budgets[e.ID] = b
	case domain.EnvelopeGoal:
		g := r.repo.goals[e.ID]
		g.BalanceCents += amount
		r.repo.goals[e.ID] = g
	}
}
