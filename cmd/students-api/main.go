package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/26081yogesh/student-api/internal/config"
)

func main() {
	// Load Config
	cfg := config.MustLoad()

	// DB Setup

	// Router Setup
	router := http.NewServeMux()

	router.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to students api"))
	})

	// Server Setup
	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Signal Handling
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(done)

	// Server Error Channel
	serverErrors := make(chan error, 1)

	// Start Server
	go func() {
		slog.Info("Starting HTTP server", slog.String("address", cfg.Address))

		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for Shutdown Signal or Server Error
	select {
	case sig := <-done:
		slog.Info("Shutdown signal received",
			slog.String("signal", sig.String()))

	case err := <-serverErrors:
		slog.Error("HTTP server failed",
			slog.String("error", err.Error()))
		return
	}

	// Graceful Shutdown
	slog.Info("Shutting down HTTP server")

	// Allow up to 5 seconds for graceful shutdown. If it takes longer, the context times out.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// "Try to shut down the HTTP server gracefully. If graceful shutdown fails, forcefully close the server."
	// Try graceful shutdown.
	err := server.Shutdown(ctx)

	if err != nil {
		slog.Error("Failed to shutdown server", slog.String("error", err.Error()))

		// If graceful shutdown fails, forcefully close the server.
		closeErr := server.Close()

		if closeErr != nil {
			slog.Error("Failed to force close server", slog.String("error", closeErr.Error()))
		}

		return
	}

	slog.Info("HTTP server shutdown successfully")
}
