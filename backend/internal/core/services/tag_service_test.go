package services

import (
	"errors"
	"testing"
	"time"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/ports"
)

type tagFixture struct {
	repos    ports.Repositories
	tagSvc   ports.TagService
	txSvc    ports.TransactionService
	userID   int
	walletID int
}

func newTagFixture(t *testing.T) tagFixture {
	t.Helper()
	repos := memory.NewCleanRepositories()
	f := tagFixture{
		repos:    repos,
		tagSvc:   NewTagService(repos.TagRepository(), repos.TransactionRepository()),
		txSvc:    NewTransactionService(repos.TransactionRepository(), repos.BudgetRepository(), repos.WalletRepository(), repos.TagRepository(), repos.GoalRepository(), repos.DebtRepository()),
		userID:   1,
		walletID: 100,
	}
	if err := repos.WalletRepository().SaveWallet(domain.Wallet{ID: f.walletID, UserID: f.userID, Name: "Main"}); err != nil {
		t.Fatalf("could not seed the wallet: %v", err)
	}
	return f
}

func (f tagFixture) mustTag(t *testing.T, userID int, name string) domain.Tag {
	t.Helper()
	tag, err := f.tagSvc.CreateTag(userID, domain.Tag{Name: name, Color: "#22C55E"})
	if err != nil {
		t.Fatalf("could not create tag %q: %v", name, err)
	}
	return tag
}

func (f tagFixture) mustTransaction(t *testing.T, tagIDs []int) int {
	t.Helper()
	id, err := f.txSvc.CreateTransaction(f.userID, domain.Transaction{
		Date: time.Now(), WalletID: f.walletID, Description: "Coffee", AmountInCents: 300, Type: domain.Expense, TagIDs: tagIDs,
	})
	if err != nil {
		t.Fatalf("could not create the transaction: %v", err)
	}
	return id
}

func (f tagFixture) tagIDsOf(t *testing.T, id int) []int {
	t.Helper()
	tx, err := f.txSvc.GetTransactionByID(f.userID, id)
	if err != nil {
		t.Fatalf("could not load transaction %d: %v", id, err)
	}
	return tx.TagIDs
}

func TestTagService_CreateValidatesAndNormalizes(t *testing.T) {
	f := newTagFixture(t)

	t.Run("trims the name and lowercases the color", func(t *testing.T) {
		tag, err := f.tagSvc.CreateTag(f.userID, domain.Tag{Name: "  Holiday ", Color: "#AABBCC"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tag.Name != "Holiday" || tag.Color != "#aabbcc" || tag.ID == 0 {
			t.Errorf("unexpected tag %+v", tag)
		}
	})

	t.Run("an empty color gets the default", func(t *testing.T) {
		tag, err := f.tagSvc.CreateTag(f.userID, domain.Tag{Name: "Work"})
		if err != nil || tag.Color != domain.DefaultTagColor {
			t.Errorf("expected the default color, got %+v, %v", tag, err)
		}
	})

	t.Run("rejects a missing name, a bad color and a duplicate name", func(t *testing.T) {
		if _, err := f.tagSvc.CreateTag(f.userID, domain.Tag{Name: " "}); !errors.Is(err, domain.ErrMissingTagName) {
			t.Errorf("expected ErrMissingTagName, got %v", err)
		}
		if _, err := f.tagSvc.CreateTag(f.userID, domain.Tag{Name: "x", Color: "red"}); !errors.Is(err, domain.ErrInvalidTagColor) {
			t.Errorf("expected ErrInvalidTagColor, got %v", err)
		}
		if _, err := f.tagSvc.CreateTag(f.userID, domain.Tag{Name: "holiday"}); !errors.Is(err, domain.ErrDuplicateTagName) {
			t.Errorf("expected ErrDuplicateTagName, got %v", err)
		}
	})

	t.Run("another user may use the same name", func(t *testing.T) {
		if _, err := f.tagSvc.CreateTag(2, domain.Tag{Name: "Holiday"}); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestTagService_UpdateAndOwnership(t *testing.T) {
	f := newTagFixture(t)
	tag := f.mustTag(t, f.userID, "Food")
	other := f.mustTag(t, f.userID, "Fun")

	t.Run("renaming to its own name in another case is allowed", func(t *testing.T) {
		updated, err := f.tagSvc.UpdateTag(f.userID, domain.Tag{ID: tag.ID, Name: "FOOD", Color: "#ef4444"})
		if err != nil || updated.Name != "FOOD" || updated.Color != "#ef4444" {
			t.Errorf("unexpected result %+v, %v", updated, err)
		}
	})

	t.Run("renaming to another tag's name is refused", func(t *testing.T) {
		if _, err := f.tagSvc.UpdateTag(f.userID, domain.Tag{ID: other.ID, Name: "food", Color: "#ef4444"}); !errors.Is(err, domain.ErrDuplicateTagName) {
			t.Errorf("expected ErrDuplicateTagName, got %v", err)
		}
	})

	t.Run("another user cannot update or delete the tag", func(t *testing.T) {
		if _, err := f.tagSvc.UpdateTag(2, domain.Tag{ID: tag.ID, Name: "Mine", Color: "#ef4444"}); !errors.Is(err, domain.ErrTagNotFound) {
			t.Errorf("expected ErrTagNotFound, got %v", err)
		}
		if err := f.tagSvc.DeleteTag(2, tag.ID); !errors.Is(err, domain.ErrTagNotFound) {
			t.Errorf("expected ErrTagNotFound, got %v", err)
		}
	})

	t.Run("GetTags lists only the user's tags, by name", func(t *testing.T) {
		f.mustTag(t, 2, "Alien")
		tags, err := f.tagSvc.GetTags(f.userID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(tags) != 2 || tags[0].Name != "FOOD" || tags[1].Name != "Fun" {
			t.Errorf("unexpected tags %+v", tags)
		}
	})
}

func TestTransactionTags(t *testing.T) {
	f := newTagFixture(t)
	food := f.mustTag(t, f.userID, "Food")
	fun := f.mustTag(t, f.userID, "Fun")
	foreign := f.mustTag(t, 2, "Foreign")

	t.Run("a new transaction keeps its tags without duplicates", func(t *testing.T) {
		id := f.mustTransaction(t, []int{food.ID, fun.ID, food.ID})
		if got := f.tagIDsOf(t, id); len(got) != 2 || got[0] != food.ID || got[1] != fun.ID {
			t.Errorf("unexpected tags %v", got)
		}
	})

	t.Run("another user's tag is refused", func(t *testing.T) {
		_, err := f.txSvc.CreateTransaction(f.userID, domain.Transaction{
			Date: time.Now(), WalletID: f.walletID, Description: "x", AmountInCents: 1, Type: domain.Expense, TagIDs: []int{foreign.ID},
		})
		if !errors.Is(err, domain.ErrTagNotFound) {
			t.Errorf("expected ErrTagNotFound, got %v", err)
		}
	})

	t.Run("an update without tags keeps them, an empty list clears them", func(t *testing.T) {
		id := f.mustTransaction(t, []int{food.ID})
		tx, _ := f.txSvc.GetTransactionByID(f.userID, id)
		tx.TagIDs = nil
		tx.Description = "Lunch"
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got := f.tagIDsOf(t, id); len(got) != 1 || got[0] != food.ID {
			t.Errorf("expected the tag to be kept, got %v", got)
		}
		tx.TagIDs = []int{}
		if err := f.txSvc.UpdateTransaction(f.userID, tx); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if got := f.tagIDsOf(t, id); len(got) != 0 {
			t.Errorf("expected no tags, got %v", got)
		}
	})

	t.Run("bulk assign and remove", func(t *testing.T) {
		a := f.mustTransaction(t, nil)
		b := f.mustTransaction(t, []int{fun.ID})
		if err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a, b}, AddTagIDs: []int{fun.ID}}); err != nil {
			t.Fatalf("assign failed: %v", err)
		}
		if got := f.tagIDsOf(t, a); len(got) != 1 || got[0] != fun.ID {
			t.Errorf("expected a to carry the tag, got %v", got)
		}
		if got := f.tagIDsOf(t, b); len(got) != 1 {
			t.Errorf("expected b to carry the tag once, got %v", got)
		}
		if err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a, b}, RemoveTagIDs: []int{fun.ID}}); err != nil {
			t.Fatalf("remove failed: %v", err)
		}
		if len(f.tagIDsOf(t, a)) != 0 || len(f.tagIDsOf(t, b)) != 0 {
			t.Error("expected the tag to be removed from both")
		}
	})

	t.Run("bulk assign refuses another user's tag or transaction and changes nothing", func(t *testing.T) {
		a := f.mustTransaction(t, nil)
		if err := f.txSvc.BulkUpdateTransactions(f.userID, domain.TransactionBulkChange{TransactionIDs: []int{a}, AddTagIDs: []int{foreign.ID}}); !errors.Is(err, domain.ErrTagNotFound) {
			t.Errorf("expected ErrTagNotFound, got %v", err)
		}
		if err := f.txSvc.BulkUpdateTransactions(2, domain.TransactionBulkChange{TransactionIDs: []int{a}, AddTagIDs: []int{foreign.ID}}); !errors.Is(err, domain.ErrTransactionNotFound) {
			t.Errorf("expected ErrTransactionNotFound, got %v", err)
		}
		if len(f.tagIDsOf(t, a)) != 0 {
			t.Error("expected the transaction to stay untagged")
		}
	})

}

func TestTagCountsSearchAndDelete(t *testing.T) {
	f := newTagFixture(t)
	food := f.mustTag(t, f.userID, "Food")
	fun := f.mustTag(t, f.userID, "Fun")
	f.mustTransaction(t, []int{food.ID})
	f.mustTransaction(t, nil)
	tagged := f.mustTransaction(t, []int{food.ID, fun.ID})

	t.Run("counts, search filter and deleting a tag", func(t *testing.T) {
		tags, _ := f.tagSvc.GetTags(f.userID)
		counts := map[int]int{}
		for _, tag := range tags {
			counts[tag.ID] = tag.TransactionCount
		}
		if counts[food.ID] != 2 || counts[fun.ID] != 1 {
			t.Errorf("unexpected counts %v", counts)
		}

		res, err := f.txSvc.Search(f.userID, domain.TransactionSearchCriteria{TagID: &fun.ID, PageSize: 100})
		if err != nil {
			t.Fatalf("search failed: %v", err)
		}
		if res.Total != 1 || res.Transactions[0].ID != tagged || len(res.Transactions[0].TagIDs) != 2 {
			t.Errorf("unexpected search result %+v", res)
		}

		if err := f.tagSvc.DeleteTag(f.userID, food.ID); err != nil {
			t.Fatalf("delete failed: %v", err)
		}
		if got := f.tagIDsOf(t, tagged); len(got) != 1 || got[0] != fun.ID {
			t.Errorf("expected only the remaining tag, got %v", got)
		}
	})
}
