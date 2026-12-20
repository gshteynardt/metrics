package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-chi/chi/v5"
	"github.com/gshteynardt/metrics/internal/config"
	"github.com/gshteynardt/metrics/internal/filestore"
	"github.com/gshteynardt/metrics/internal/handler"
	"github.com/gshteynardt/metrics/internal/middleware"
	"github.com/gshteynardt/metrics/internal/repository"
)

// shutdownTimeout bounds how long the server waits for active requests on shutdown.
const shutdownTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("server failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.ParseServer(os.Args[1:], env.ToMap(os.Environ()))
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return fmt.Errorf("parse config: %w", err)
	}

	storage, persistent, err := newStorage(cfg.Storage)
	if err != nil {
		return err
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	var tickCh <-chan time.Time
	if persistent != nil && cfg.Storage.Interval > 0 {
		ticker := time.NewTicker(cfg.Storage.Interval)
		defer ticker.Stop()

		tickCh = ticker.C
	}

	errCh := make(chan error, 1)
	logger.Info("starting server", slog.String("addr", cfg.Addr))

	srv := &http.Server{Addr: cfg.Addr, Handler: newRouter(storage, logger)}

	go func() { errCh <- srv.ListenAndServe() }()

	for {
		select {
		case err := <-errCh:
			return fmt.Errorf("listen: %w", err)

		case <-tickCh:
			if err := persistent.Save(); err != nil {
				logger.Error("save metrics", slog.Any("error", err))
			}

		case <-sigCh:
			logger.Info("shutting down")
			ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
			defer cancel()

			if err := srv.Shutdown(ctx); err != nil {
				logger.Error("shutdown", slog.Any("error", err))
				_ = srv.Close()
			}

			if persistent != nil {
				if err := persistent.Save(); err != nil {
					return fmt.Errorf("save metrics: %w", err)
				}
			}

			return nil
		}
	}
}

// newStorage creates the metric storage.
func newStorage(cfg config.StorageConfig) (handler.MetricStorage, *repository.PersistentStorage, error) {
	mem := repository.NewMemStorage()

	if cfg.Path == "" {
		return mem, nil, nil
	}

	fileStore := filestore.New(cfg.Path)

	if cfg.Restore {
		gauges, counters, err := fileStore.Load()
		if err != nil {
			return nil, nil, fmt.Errorf("restore metrics: %w", err)
		}
		mem.Restore(gauges, counters)
	}

	persistent := repository.NewPersistentStorage(mem, fileStore, cfg.Interval == 0)

	return persistent, persistent, nil
}

// newRouter returns the HTTP handler with middleware and metric routes.
func newRouter(storage handler.MetricStorage, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(
		middleware.Logger(logger),
		middleware.Decompress,
		middleware.Compress,
	)
	r.Mount("/", handler.Routes(storage))

	return r
}
