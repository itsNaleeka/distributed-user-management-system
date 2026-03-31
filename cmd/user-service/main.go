package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"user-management/internal/db"

	"github.com/jackc/pgx/v5"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	connString := "postgres://postgres:postgres123@127.0.0.1:5435/user_management?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		slog.Error("Unable to connect to database", "error", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	slog.Info("Connected to postgres successfully!")

	queries := db.New(conn)

	testEmail := fmt.Sprintf("dev-%d@example.com", time.Now().Unix())

	params := db.CreateUserParams{
		FirstName: "Test",
		LastName:  "User",
		Email:     testEmail,
		Status:    db.UserStatusActive,
	}

	newUser, err := queries.CreateUser(ctx, params)
	if err != nil {
		slog.Error("Failed to insert User", "Error:", err)
		return
	}

	slog.Info("User created successfully",
		slog.String("id", newUser.UserID.String()),
		slog.String("Email", newUser.Email))

	fmt.Println(queries)
	slog.Info("User Service is starting up", slog.String("service", "user-service"))
}
