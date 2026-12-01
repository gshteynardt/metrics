package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/gshteynardt/metrics/internal/agent"
	"github.com/gshteynardt/metrics/internal/config"
)

func main() {
	run()
}

func run() {
	cfg, err := config.ParseAgent(os.Args[1:], env.ToMap(os.Environ()))
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}

		log.Fatal(err)
	}

	storage := agent.NewStorage()
	collector := agent.NewCollector(storage)
	sender := agent.NewSender(storage, agent.SenderConfig{ServerURL: cfg.Sender.ServerURL})

	go func() {
		for {
			time.Sleep(cfg.Intervals.Report)
			if err := sender.Send(); err != nil {
				log.Printf("report failed: %v", err)
			} else {
				log.Println("metrics sent")
			}
		}
	}()

	for {
		collector.Collect()
		log.Println("metrics collected")

		time.Sleep(cfg.Intervals.Poll)
	}
}
