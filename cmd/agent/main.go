package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/gshteynardt/metrics/internal/agent"
	"github.com/gshteynardt/metrics/internal/config"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("agent failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.ParseAgent(os.Args[1:], env.ToMap(os.Environ()))
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return fmt.Errorf("parse config: %w", err)
	}

	storage := agent.NewStorage()
	collector := agent.NewCollector(storage)
	sender := agent.NewSender(storage, agent.SenderConfig{ServerURL: cfg.Sender.ServerURL})

	logger.Info("starting agent",
		slog.String("server", cfg.Sender.ServerURL),
		slog.Duration("poll", cfg.Intervals.Poll),
		slog.Duration("report", cfg.Intervals.Report),
	)

	go func() {
		for {
			time.Sleep(cfg.Intervals.Report)
			if err := sender.Send(); err != nil {
				logger.Error("report failed", slog.Any("error", err))
			} else {
				logger.Info("metrics sent")
			}
		}
	}()

	for {
		collector.Collect()
		logger.Info("metrics collected")

		time.Sleep(cfg.Intervals.Poll)
	}
}
