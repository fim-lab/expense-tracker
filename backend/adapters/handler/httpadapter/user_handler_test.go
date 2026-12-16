package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fim-lab/expense-tracker/adapters/repository/memory"
	"github.com/fim-lab/expense-tracker/internal/core/domain"
	"github.com/fim-lab/expense-tracker/internal/core/services"
)

func TestUserHandler_GetUser(t *testing.T) {
	repos := memory.NewCleanRepositories()
	testUser := domain.User{
		ID:           1,
		Username:     "testuser",
		PasswordHash: "hash",
	}
	repos.UserRepository().SaveUser(testUser)

	userService := services.NewUserService(repos.UserRepository())
	handler := NewUserHandler(&userService)

	req := httptest.NewRequest("GET", "/api/users/me", nil)
	ctx := context.WithValue(req.Context(), "userID", 1)
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()

	handler.GetUser(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status OK; got %d", rr.Code)
	}
}

func TestUserHandler_UpdateUser(t *testing.T) {
	repos := memory.NewCleanRepositories()
	repos.UserRepository().SaveUser(domain.User{ID: 1, Username: "testuser", PasswordHash: "hash"})
	userService := services.NewUserService(repos.UserRepository())
	handler := NewUserHandler(&userService)

	patch := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("PATCH", "/api/users/me", strings.NewReader(body))
		req = req.WithContext(context.WithValue(req.Context(), "userID", 1))
		rr := httptest.NewRecorder()
		handler.UpdateUser(rr, req)
		return rr
	}

	if rr := patch(`{"retirementYear": 2058}`); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"retirementYear":2058`) {
		t.Errorf("expected 200 with the year, got %d %s", rr.Code, rr.Body.String())
	}
	if rr := patch(`{"retirementYear": 3000}`); rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for an implausible year, got %d", rr.Code)
	}
	if rr := patch(`{"retirementYear": null}`); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"retirementYear":null`) {
		t.Errorf("expected 200 with the year cleared, got %d %s", rr.Code, rr.Body.String())
	}
}
