package userclient

import (
	"context"
	"fmt"
	"testing"
	"time"

	"user-management/internal/db"
	"user-management/internal/handler"
	"user-management/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/nats-io/nats.go"
)

func setupClient(t *testing.T) *Client {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, "postgres://postgres:postgres123@localhost:5435/user_management?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Fatalf("failed to connect to NATS: %v", err)
	}
	t.Cleanup(func() { nc.Close() })

	queries := db.New(conn)
	h := handler.New(queries, nc)
	if err := h.Register(nc); err != nil {
		t.Fatalf("failed to register handlers: %v", err)
	}

	client, err := New(nc, ClientOptions{CacheEnabled: true})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	t.Cleanup(func() { client.Close() })

	return client
}

func TestCacheGetAfterCreate(t *testing.T) {
	client := setupClient(t)

	user, err := client.CreateUser(models.CreateUserRequest{
		FirstName: "Cache",
		LastName:  "Test",
		Email:     fmt.Sprintf("cache_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	got, err := client.GetUser(user.UserID)
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}
	if got.Email != user.Email {
		t.Errorf("expected email %s, got %s", user.Email, got.Email)
	}
}

func TestCacheEvictedAfterDelete(t *testing.T) {
	client := setupClient(t)

	user, err := client.CreateUser(models.CreateUserRequest{
		FirstName: "Delete",
		LastName:  "Cache",
		Email:     fmt.Sprintf("delcache_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if err := client.DeleteUser(user.UserID); err != nil {
		t.Fatalf("failed to delete user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	_, err = client.GetUser(user.UserID)
	if err == nil {
		t.Error("expected error for deleted user, got nil")
	}
}

func TestCacheUpdatedAfterUpdate(t *testing.T) {
	client := setupClient(t)

	email := fmt.Sprintf("update_%d@test.com", time.Now().UnixNano())
	user, err := client.CreateUser(models.CreateUserRequest{
		FirstName: "Before",
		LastName:  "Update",
		Email:     email,
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	_, err = client.UpdateUser(models.UpdateUserRequest{
		UserID:    user.UserID,
		FirstName: "After",
		LastName:  "Update",
		Email:     email,
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to update user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	got, err := client.GetUser(user.UserID)
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}
	if got.FirstName != "After" {
		t.Errorf("expected FirstName 'After', got '%s'", got.FirstName)
	}
}

func TestCacheListAfterCreate(t *testing.T) {
	client := setupClient(t)

	email := fmt.Sprintf("list_%d@test.com", time.Now().UnixNano())
	created, err := client.CreateUser(models.CreateUserRequest{
		FirstName: "List",
		LastName:  "Cache",
		Email:     email,
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	users, err := client.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers failed: %v", err)
	}

	found := false
	for _, u := range users {
		if u.UserID == created.UserID {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected created user to appear in cached list")
	}
}

func TestCacheDisabled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, "postgres://postgres:postgres123@localhost:5435/user_management?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	defer conn.Close(context.Background())

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Fatalf("failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	queries := db.New(conn)
	h := handler.New(queries, nc)
	if err := h.Register(nc); err != nil {
		t.Fatalf("failed to register handlers: %v", err)
	}

	client, err := New(nc, ClientOptions{CacheEnabled: false})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	user, err := client.CreateUser(models.CreateUserRequest{
		FirstName: "NoCacheUser",
		LastName:  "Test",
		Email:     fmt.Sprintf("nocache_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	got, err := client.GetUser(user.UserID)
	if err != nil {
		t.Fatalf("GetUser (no cache) failed: %v", err)
	}
	if got.UserID != user.UserID {
		t.Errorf("expected user ID %s, got %s", user.UserID, got.UserID)
	}
}

func TestCacheConcurrentAccess(t *testing.T) {
	client := setupClient(t)

	user, err := client.CreateUser(models.CreateUserRequest{
		FirstName: "Concurrent",
		LastName:  "Test",
		Email:     fmt.Sprintf("concurrent_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	})
	if err != nil {
		t.Fatalf("failed to create seed user: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	done := make(chan struct{})

	for range 5 {
		go func() {
			for range 20 {
				client.GetUser(user.UserID) //nolint:errcheck
				client.ListUsers()          //nolint:errcheck
			}
			done <- struct{}{}
		}()
	}

	go func() {
		for range 5 {
			client.UpdateUser(models.UpdateUserRequest{ //nolint:errcheck
				UserID:    user.UserID,
				FirstName: "Updated",
				LastName:  "Concurrent",
				Email:     user.Email,
				Status:    "Active",
			})
			time.Sleep(20 * time.Millisecond)
		}
		done <- struct{}{}
	}()

	for range 6 {
		<-done
	}
}
