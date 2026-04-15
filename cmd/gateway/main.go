package main

import (
	"log/slog"
	"os"

	"user-management/pkg/userclient"

	"github.com/nats-io/nats.go"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	slog.Info("Gateway service is starting up", slog.String("service", "gateway"))

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		slog.Error("Failed to connect to NATS", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	slog.Info("Connected to NATS successfully")

	cacheEnabled := os.Getenv("CACHE_ENABLED") != "false"

	client, err := userclient.New(nc, userclient.ClientOptions{CacheEnabled: cacheEnabled})
	if err != nil {
		slog.Error("Failed to create user client", "error", err)
		os.Exit(1)
	}
	defer client.Close()

	slog.Info("User client ready", "cache_enabled", cacheEnabled)
}
