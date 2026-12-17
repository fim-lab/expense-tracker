package services

import (
	"sort"
	"strings"

	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type tagService struct {
	tagRepo         ports.TagRepository
	transactionRepo ports.TransactionRepository
}

func NewTagService(tagRepo ports.TagRepository, transactionRepo ports.TransactionRepository) ports.TagService {
	return &tagService{tagRepo: tagRepo, transactionRepo: transactionRepo}
}

func (s *tagService) CreateTag(userID int, t domain.Tag) (domain.Tag, error) {
	t.ID = 0
	t.UserID = userID
	if err := s.prepare(&t); err != nil {
		return domain.Tag{}, err
	}
	id, err := s.tagRepo.SaveTag(t)
	if err != nil {
		return domain.Tag{}, err
	}
	t.ID = id
	return t, nil
}

func (s *tagService) GetTags(userID int) ([]domain.TagDTO, error) {
	tags, err := s.tagRepo.FindTagsByUser(userID)
	if err != nil {
		return nil, err
	}
	counts, err := s.transactionRepo.CountTransactionsPerTag(userID)
	if err != nil {
		return nil, err
	}
	sortTagsByName(tags)
	res := make([]domain.TagDTO, 0, len(tags))
	for _, t := range tags {
		res = append(res, domain.TagDTO{Tag: t, TransactionCount: counts[t.ID]})
	}
	return res, nil
}

func (s *tagService) UpdateTag(userID int, t domain.Tag) (domain.Tag, error) {
	if _, err := s.findOwned(userID, t.ID); err != nil {
		return domain.Tag{}, err
	}
	t.UserID = userID
	if err := s.prepare(&t); err != nil {
		return domain.Tag{}, err
	}
	if err := s.tagRepo.UpdateTag(t); err != nil {
		return domain.Tag{}, err
	}
	return t, nil
}

func (s *tagService) DeleteTag(userID int, id int) error {
	if _, err := s.findOwned(userID, id); err != nil {
		return err
	}
	return s.tagRepo.DeleteTag(id)
}

// prepare trims and validates the tag and refuses a name another of the
// user's tags already has, ignoring case.
func (s *tagService) prepare(t *domain.Tag) error {
	t.Name = strings.TrimSpace(t.Name)
	t.Color = strings.ToLower(strings.TrimSpace(t.Color))
	if t.Color == "" {
		t.Color = domain.DefaultTagColor
	}
	if err := t.Validate(); err != nil {
		return err
	}
	existing, err := s.tagRepo.FindTagsByUser(t.UserID)
	if err != nil {
		return err
	}
	for _, other := range existing {
		if other.ID != t.ID && strings.EqualFold(other.Name, t.Name) {
			return domain.ErrDuplicateTagName
		}
	}
	return nil
}

func (s *tagService) findOwned(userID int, id int) (domain.Tag, error) {
	t, err := s.tagRepo.GetTagByID(id)
	if err != nil {
		return domain.Tag{}, err
	}
	if t.UserID != userID {
		return domain.Tag{}, domain.ErrTagNotFound
	}
	return t, nil
}

func sortTagsByName(tags []domain.Tag) {
	sort.SliceStable(tags, func(i, j int) bool {
		a, b := strings.ToLower(tags[i].Name), strings.ToLower(tags[j].Name)
		if a != b {
			return a < b
		}
		return tags[i].ID < tags[j].ID
	})
}
