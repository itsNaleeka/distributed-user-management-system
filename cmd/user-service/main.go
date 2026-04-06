package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	_, err = nc.Subscribe("user.v1.ping", func(m *nats.Msg) {
		slog.Info("NATS request received", "data", string(m.Data))
		if err := m.Respond([]byte("pong")); err != nil {
			slog.Error("Failed to respond to NATS request", "error", err)
		}
	})
	if err != nil {
		slog.Error("Failed to subscribe to NATS", "error", err)
		os.Exit(1)
	}

	slog.Info("User service is running & listening for nats messages...")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	slog.Info("Shutting down user service...")
}
