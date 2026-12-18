package memory

import (
	"slices"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
)

type TagRepository struct {
	repo *inMemoryRepositories
}

func (r *TagRepository) SaveTag(t domain.Tag) (int, error) {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	t.ID = r.repo.nextID()
	r.repo.tags[t.ID] = t
	return t.ID, nil
}

func (r *TagRepository) GetTagByID(id int) (domain.Tag, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	t, ok := r.repo.tags[id]
	if !ok {
		return domain.Tag{}, domain.ErrTagNotFound
	}
	return t, nil
}

func (r *TagRepository) FindTagsByUser(userID int) ([]domain.Tag, error) {
	r.repo.mu.RLock()
	defer r.repo.mu.RUnlock()
	var res []domain.Tag
	for _, t := range r.repo.tags {
		if t.UserID == userID {
			res = append(res, t)
		}
	}
	return res, nil
}

func (r *TagRepository) UpdateTag(t domain.Tag) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.tags[t.ID]; !ok {
		return domain.ErrTagNotFound
	}
	r.repo.tags[t.ID] = t
	return nil
}

// DeleteTag deletes the tag and removes it from every transaction, as the
// Postgres version does in one SQL transaction.
func (r *TagRepository) DeleteTag(id int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	if _, ok := r.repo.tags[id]; !ok {
		return domain.ErrTagNotFound
	}
	for txID, t := range r.repo.transactions {
		if slices.Contains(t.TagIDs, id) {
			t.TagIDs = slices.DeleteFunc(slices.Clone(t.TagIDs), func(tagID int) bool { return tagID == id })
			r.repo.transactions[txID] = t
		}
	}
	for goalID, g := range r.repo.goals {
		if slices.Contains(g.TagIDs, id) {
			g.TagIDs = slices.DeleteFunc(slices.Clone(g.TagIDs), func(tagID int) bool { return tagID == id })
			r.repo.goals[goalID] = g
		}
	}
	delete(r.repo.tags, id)
	return nil
}

func (r *TagRepository) DeleteAllByUser(userID int) error {
	r.repo.mu.Lock()
	defer r.repo.mu.Unlock()
	for id, t := range r.repo.tags {
		if t.UserID == userID {
			delete(r.repo.tags, id)
		}
	}
	return nil
}
