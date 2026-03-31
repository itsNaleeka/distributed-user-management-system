package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestCreateUser(t *testing.T) {
	ctx := context.Background()
	connString := "postgres://postgres:postgres123@localhost:5435/user_management?sslmode=disable"
	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	defer conn.Close(ctx)

	queries := New(conn)

	arg := CreateUserParams{
		FirstName: "Test",
		LastName:  "Integration",
		Email:     "test@integration.com",
		Status:    UserStatusActive,
	}

	user, err := queries.CreateUser(ctx, arg)
	if err != nil {
		t.Fatalf("failed to create user : %v", err)
	}

	if user.FirstName != arg.FirstName {
		t.Errorf("Expected %v, got %v", arg.FirstName, user.FirstName)
	}

	if user.UserID.String() == "" {
		t.Errorf("Expected a generated uuid, got empty")
	}
}
