package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"user-management/internal/db"
	"user-management/internal/handler"

	"github.com/jackc/pgx/v5"
	"github.com/nats-io/nats.go"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	connString := "postgres://postgres:postgres123@localhost:5435/user_management?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		slog.Error("Unable to connect to database", "Error", err)
		os.Exit(1)
	}

	defer conn.Close(context.Background())

	slog.Info("Connected to postgres successfully")

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		slog.Error("Failed to connect to nats", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	slog.Info("Connected to nats successfully")

	queries := db.New(conn)
	h := handler.New(queries, nc)

	if err := h.Register(nc); err != nil {
		slog.Error("Failed to register NATS handlers", "error", err)
		os.Exit(1)
	}

	slog.Info("User service is running & listening for nats messages...")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	slog.Info("Shutting down user service...")
}
