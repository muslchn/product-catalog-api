package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/muslchn/product-catalog-api/internal/config"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		_, _ = os.Stderr.WriteString("failed to load configuration: " + err.Error() + "\n")
		os.Exit(1)
	}

	server, cleanup, err := InitializeServer(ctx, cfg)
	if err != nil {
		_, _ = os.Stderr.WriteString("failed to initialize app dependencies: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer cleanup()

	go func() {
		_, _ = os.Stdout.WriteString("starting http server on port " + cfg.AppPort + "\n")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			_, _ = os.Stderr.WriteString("http server error: " + err.Error() + "\n")
			os.Exit(1)
		}
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignal

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	_, _ = os.Stdout.WriteString("shutting down server\n")
	if err := server.Shutdown(shutdownCtx); err != nil {
		_, _ = os.Stderr.WriteString("failed to shutdown server gracefully: " + err.Error() + "\n")
	}
}
