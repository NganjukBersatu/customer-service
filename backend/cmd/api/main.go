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

	"github.com/NganjukBersatu/customer-service/backend/internal/announcement"
	"github.com/NganjukBersatu/customer-service/backend/internal/auth"
	"github.com/NganjukBersatu/customer-service/backend/internal/config"
	"github.com/NganjukBersatu/customer-service/backend/internal/database"
	"github.com/NganjukBersatu/customer-service/backend/internal/help"
	"github.com/NganjukBersatu/customer-service/backend/internal/httpapi"
	"github.com/NganjukBersatu/customer-service/backend/internal/notification"
	"github.com/NganjukBersatu/customer-service/backend/internal/product"
	"github.com/NganjukBersatu/customer-service/backend/internal/ticket"
)

const shutdownTimeout = 10 * time.Second

// publicRoutes adalah rute yang boleh dibuka tanpa login (halaman Bantuan klien dan cek hidup).
// Entri berakhiran "/" cocok sebagai awalan. Semua rute lain wajib login.
var publicRoutes = []string{
	"/v1/ping",
	"/v1/help/",
	"/v1/push/key",
	"/v1/public/",
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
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

	mux := http.NewServeMux()
	api := httpapi.New(mux)

	authService, err := auth.NewService(pool, cfg.SessionIdle, cfg.SessionMax)
	if err != nil {
		return err
	}
	// Harus paling awal: middleware login hanya berlaku untuk rute yang didaftarkan sesudahnya.
	auth.Register(api, authService, auth.Options{
		CookieSecure:   cfg.CookieSecure,
		PublicPrefixes: publicRoutes,
		TrustedProxies: cfg.TrustedProxies,
	}, logger)

	announcement.Register(api, announcement.NewStore(pool), logger)

	httpapi.RegisterPing(api)
	tickets := ticket.NewService(pool)
	go tickets.RunAutoClose(ctx, logger)
	ticket.Register(api, tickets, logger)
	ticket.RegisterSummary(api, pool, logger)
	notifications := notification.NewService(pool)
	keys := notification.PushKeys{
		Public:  cfg.VAPIDPublicKey,
		Private: cfg.VAPIDPrivateKey,
		Subject: cfg.VAPIDSubject,
	}
	notification.Register(api, notifications, logger)
	notification.RegisterPush(api, notifications, keys, logger)
	go notifications.RunPush(ctx, keys, logger)
	product.Register(api, product.NewStore(pool))
	helpStore := help.NewStore(pool)
	help.Register(api, helpStore, logger)
	go helpStore.RunClientPush(ctx, help.PushKeys{
		Public:  keys.Public,
		Private: keys.Private,
		Subject: keys.Subject,
	}, logger)

	srv := &http.Server{
		Addr: cfg.AppAddr,
		Handler: httpapi.RequestID(secureHeaders(cfg.DocsEnabled,
			http.NewCrossOriginProtection().Handler(help.RateLimit(mux, cfg.TrustedProxies)))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       120 * time.Second,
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
