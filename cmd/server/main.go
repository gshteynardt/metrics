package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/go-chi/chi/v5"
	"github.com/gshteynardt/metrics/internal/config"
	"github.com/gshteynardt/metrics/internal/handler"
	"github.com/gshteynardt/metrics/internal/middleware"
	"github.com/gshteynardt/metrics/internal/repository"
)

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

	storage := repository.NewMemStorage()

	r := chi.NewRouter()
	r.Use(
		middleware.Logger(logger),
		middleware.Decompress,
		middleware.Compress,
	)
	r.Mount("/", handler.Routes(storage))
	logger.Info("starting server", slog.String("addr", cfg.Addr))

	return http.ListenAndServe(cfg.Addr, r)
}
