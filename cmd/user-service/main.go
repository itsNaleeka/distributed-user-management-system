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

	connString := "postgres://postgres:postgres123@localhost:5432/user_management"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		slog.Error("Unable to connect to database", "error", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	queries := db.New(conn)
	fmt.Println(queries)
	slog.Info("User Service is starting up", slog.String("service", "user-service"))
}
