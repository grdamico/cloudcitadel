package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grdamico/cloudcitadel/app/internal/config"
	"github.com/grdamico/cloudcitadel/app/internal/handler"
	"github.com/grdamico/cloudcitadel/app/internal/repository"
	"github.com/grdamico/cloudcitadel/app/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

const shutdownTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(logger); err != nil {
		logger.Error("application failed", "error", err)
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

	pool, err := pgxpool.NewWithConfig(ctx, cfg.Database)
	if err != nil {
		return errors.New("initialize PostgreSQL connection pool")
	}
	defer func() {
		pool.Close()
		logger.Info("PostgreSQL connection pool closed")
	}()

	listener, err := net.Listen("tcp4", cfg.ListenAddress)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	routes := handler.New(pool.Ping)
	handler.RegisterServices(routes, service.New(repository.New(pool)))
	return serve(ctx, listener, routes, logger)
}

func serve(ctx context.Context, listener net.Listener, routes http.Handler, logger *slog.Logger) error {
	server := &http.Server{
		Handler:           routes,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	served := make(chan error, 1)
	logger.Info("HTTP server listening", "address", listener.Addr().String())
	go func() {
		served <- server.Serve(listener)
	}()

	select {
	case err := <-served:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		logger.Info("HTTP server shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			<-served
			return fmt.Errorf("shut down HTTP: %w", err)
		}
		if err := <-served; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		logger.Info("HTTP server stopped")
		return nil
	}
}
