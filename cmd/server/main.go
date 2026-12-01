package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/gshteynardt/metrics/internal/config"
	"github.com/gshteynardt/metrics/internal/handler"
	"github.com/gshteynardt/metrics/internal/repository"
)

func main() {
	run()
}

func run() {
	cfg, err := config.ParseServer(os.Args[1:], env.ToMap(os.Environ()))
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}

		log.Fatal(err)
	}

	storage := repository.NewMemStorage()
	if err := http.ListenAndServe(cfg.Addr, handler.Routes(storage)); err != nil {
		log.Fatal(err)
	}
}
