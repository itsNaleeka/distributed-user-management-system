package db

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func getTestConn(t *testing.T) *pgx.Conn {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:postgres123@localhost:5435/user_management?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	return conn
}

func TestCreateUser(t *testing.T) {
	ctx := context.Background()
	conn := getTestConn(t)
	defer conn.Close(ctx)

	queries := New(conn)

	email := fmt.Sprintf("test_%d@integration.com", time.Now().UnixNano())

	arg := CreateUserParams{
		FirstName: "Test",
		LastName:  "Integration",
		Email:     email,
		Status:    UserStatusActive,
	}

	user, err := queries.CreateUser(ctx, arg)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	if user.FirstName != arg.FirstName {
		t.Errorf("expected %v, got %v", arg.FirstName, user.FirstName)
	}
	if !user.UserID.Valid {
		t.Error("expected a generated UUID, got empty")
	}
}

func TestGetUser(t *testing.T) {
	ctx := context.Background()
	conn := getTestConn(t)
	defer conn.Close(ctx)

	queries := New(conn)

	email := fmt.Sprintf("get_%d@integration.com", time.Now().UnixNano())
	created, err := queries.CreateUser(ctx, CreateUserParams{
		FirstName: "Get",
		LastName:  "Test",
		Email:     email,
		Status:    UserStatusActive,
	})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	found, err := queries.GetUser(ctx, created.UserID)
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}
	if found.Email != email {
		t.Errorf("expected %v, got %v", email, found.Email)
	}
}

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()
	conn := getTestConn(t)
	defer conn.Close(ctx)

	queries := New(conn)

	email := fmt.Sprintf("delete_%d@integration.com", time.Now().UnixNano())
	created, err := queries.CreateUser(ctx, CreateUserParams{
		FirstName: "Delete",
		LastName:  "Test",
		Email:     email,
		Status:    UserStatusActive,
	})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	err = queries.DeleteUser(ctx, created.UserID)
	if err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}

	_, err = queries.GetUser(ctx, created.UserID)
	if err == nil {
		t.Error("expected error after delete, got nil")
	}
}
