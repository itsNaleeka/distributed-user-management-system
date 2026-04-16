package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"user-management/cmd/gateway/internal/server"
	userclient "user-management/pkg/userclient"

	"github.com/nats-io/nats.go"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	slog.Info("Gateway service is starting up", "service", "gateway")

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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := server.NewRouter(client)

	httpServer := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// graceful shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		slog.Info("Shutting down gateway...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			slog.Error("Shutdown error", "error", err)
		}
	}()

	slog.Info("Gateway listening", "port", port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("Server error", "error", err)
		os.Exit(1)
	}

	slog.Info("Gateway stopped")
}
