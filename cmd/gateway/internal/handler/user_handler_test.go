package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"user-management/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type mockClient struct {
	createFn func(req models.CreateUserRequest) (*models.UserData, error)
	getFn    func(id string) (*models.UserData, error)
	listFn   func() ([]models.UserData, error)
	updateFn func(req models.UpdateUserRequest) (*models.UserData, error)
	deleteFn func(id string) error
}

func (m *mockClient) CreateUser(req models.CreateUserRequest) (*models.UserData, error) {
	return m.createFn(req)
}
func (m *mockClient) GetUser(id string) (*models.UserData, error) { return m.getFn(id) }
func (m *mockClient) ListUsers() ([]models.UserData, error)       { return m.listFn() }
func (m *mockClient) UpdateUser(req models.UpdateUserRequest) (*models.UserData, error) {
	return m.updateFn(req)
}
func (m *mockClient) DeleteUser(id string) error { return m.deleteFn(id) }

// helper to build a UserHandler with a mock
func newTestHandler(mock *mockClient) *UserHandler {
	return &UserHandler{
		client:   mock,
		validate: validator.New(),
	}
}

func TestCreateHandler_Success(t *testing.T) {
	mock := &mockClient{
		createFn: func(req models.CreateUserRequest) (*models.UserData, error) {
			return &models.UserData{
				UserID:    "abc-123",
				FirstName: req.FirstName,
				LastName:  req.LastName,
				Email:     req.Email,
				Status:    "Active",
			}, nil
		},
	}

	h := newTestHandler(mock)
	body, _ := json.Marshal(map[string]any{
		"first_name": "John",
		"last_name":  "Doe",
		"email":      "john@example.com",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}
}

func TestCreateHandler_ValidationFail(t *testing.T) {
	h := newTestHandler(&mockClient{})
	body, _ := json.Marshal(map[string]any{
		"first_name": "John",
		// missing last_name and email
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Create(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", w.Code)
	}
}

func TestGetHandler_Success(t *testing.T) {
	mock := &mockClient{
		getFn: func(id string) (*models.UserData, error) {
			return &models.UserData{UserID: id, FirstName: "Jane"}, nil
		},
	}

	h := newTestHandler(mock)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/abc-123", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	h.Get(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestListHandler_Success(t *testing.T) {
	mock := &mockClient{
		listFn: func() ([]models.UserData, error) {
			return []models.UserData{
				{UserID: "abc-123", FirstName: "John"},
			}, nil
		},
	}

	h := newTestHandler(mock)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	w := httptest.NewRecorder()

	h.List(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestUpdateHandler_Success(t *testing.T) {
	mock := &mockClient{
		updateFn: func(req models.UpdateUserRequest) (*models.UserData, error) {
			return &models.UserData{
				UserID:    req.UserID,
				FirstName: req.FirstName,
				LastName:  req.LastName,
				Email:     req.Email,
				Status:    "Active",
			}, nil
		},
	}

	h := newTestHandler(mock)
	body, _ := json.Marshal(map[string]any{
		"first_name": "Updated",
		"last_name":  "Name",
		"email":      "updated@example.com",
	})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/abc-123", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	h.Update(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestDeleteHandler_Success(t *testing.T) {
	mock := &mockClient{
		deleteFn: func(id string) error { return nil },
	}

	h := newTestHandler(mock)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/abc-123", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()
	h.Delete(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}
