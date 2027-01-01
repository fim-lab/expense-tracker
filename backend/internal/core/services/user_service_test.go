package services

import (
	"testing"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	_ "github.com/fim-lab/expense-tracker/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthentication(t *testing.T) {
	repos := memory.NewSeededRepositories()
	svc := NewUserService(repos.UserRepository())

	pass := "secret"
	hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	testUser := domain.User{
		ID:           2,
		Username:     "alice",
		PasswordHash: string(hash),
	}
	repos.UserRepository().SaveUser(testUser)

	t.Run("User gets authenticated if right credentials are provided", func(t *testing.T) {
		authed, err := svc.Authenticate("alice", "secret")
		if err != nil {
			t.Fatalf("auth failed: %v", err)
		}
		if authed.ID != 2 {
			t.Errorf("expected ID u1, got %v", authed.ID)
		}
	})

	t.Run("User gets Unauthorized status if password is wrong", func(t *testing.T) {
		_, err := svc.Authenticate("alice", "secret1")
		if err != domain.ErrUnauthorized {
			t.Errorf("expected ErrUnauthorized, got %v", err)
		}
	})

	t.Run("User gets Unauthorized status if username is unknown", func(t *testing.T) {
		_, err := svc.Authenticate("bob", "secret")
		if err != domain.ErrUserNotFound {
			t.Errorf("expected ErrUserNotFound, got %v", err)
		}
	})
}

func TestSetRetirementPlan(t *testing.T) {
	repos := memory.NewCleanRepositories()
	svc := NewUserService(repos.UserRepository())
	repos.UserRepository().SaveUser(domain.User{ID: 7, Username: "bob", PasswordHash: "x"})

	t.Run("Stores and clears the year", func(t *testing.T) {
		year := 2055
		if err := svc.SetRetirementPlan(7, &year, nil, nil); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		year = 1 // the stored value must not follow the caller's variable
		u, _ := svc.GetUserByID(7)
		if u.RetirementYear == nil || *u.RetirementYear != 2055 {
			t.Errorf("expected 2055, got %v", u.RetirementYear)
		}
		if err := svc.SetRetirementPlan(7, nil, nil, nil); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		u, _ = svc.GetUserByID(7)
		if u.RetirementYear != nil {
			t.Errorf("expected the year cleared, got %d", *u.RetirementYear)
		}
	})

	t.Run("Rejects implausible years", func(t *testing.T) {
		for _, y := range []int{1949, 2151} {
			if err := svc.SetRetirementPlan(7, &y, nil, nil); err != domain.ErrInvalidRetirementYear {
				t.Errorf("%d: expected ErrInvalidRetirementYear, got %v", y, err)
			}
		}
	})

	t.Run("Unknown user", func(t *testing.T) {
		year := 2060
		if err := svc.SetRetirementPlan(99, &year, nil, nil); err != domain.ErrUserNotFound {
			t.Errorf("expected ErrUserNotFound, got %v", err)
		}
	})
}
