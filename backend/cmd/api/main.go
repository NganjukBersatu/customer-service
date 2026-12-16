package main

import (
	"context"
	"errors"
	"fmt"
  "log/slog"
	"net/http"
	"os"
  "os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/NganjukBersatu/customer-service/backend/internal/platform"
	"github.com/NganjukBersatu/customer-service/backend/internal/product"
  
  "github.com/NganjukBersatu/customer-service/backend/internal/config"
	"github.com/NganjukBersatu/customer-service/backend/internal/database"
	"github.com/NganjukBersatu/customer-service/backend/internal/httpapi"
	"github.com/NganjukBersatu/customer-service/backend/internal/ticket"
)

const shutdownTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		return errors.New("APP_ADDR is required")
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	pool, err := platform.NewPool(context.Background(), dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	mux := http.NewServeMux()
	api := httpapi.New(mux)
	httpapi.RegisterPing(api)
	ticket.Register(api, ticket.NewService(pool), logger)

		product.Register(api, product.NewStore(pool))

	srv := &http.Server{
		Addr:              cfg.AppAddr,
		Handler:           httpapi.RequestID(http.NewCrossOriginProtection().Handler(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("api started", "addr", cfg.AppAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Info("api stopped")
	return nil
}
