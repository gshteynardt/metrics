package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// StorageConfig holds the settings for persisting metrics to a file.
type StorageConfig struct {
	Interval time.Duration
	Path     string
	Restore  bool
}

// Server holds the server configuration.
type Server struct {
	Addr    string
	Storage StorageConfig
}

// serverRaw holds server parameters as read from flags and environment.
type serverRaw struct {
	Addr            string `env:"ADDRESS"`
	StoreInterval   int    `env:"STORE_INTERVAL"`
	FileStoragePath string `env:"FILE_STORAGE_PATH"`
	Restore         bool   `env:"RESTORE"`
}

// ParseServer builds the server configuration from command-line args
// (without the program name) and environ. Environment variables take
// precedence over flags.
func ParseServer(args []string, environ map[string]string) (Server, error) {
	var raw serverRaw

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&raw.Addr, "a", "localhost:8080", "`address` to listen on (host:port)")
	fs.IntVar(&raw.StoreInterval, "i", 300, "interval between saves to disk, in `seconds` (0 = save on every update)")
	fs.StringVar(&raw.FileStoragePath, "f", "metrics.json", "`path` to the metrics file (empty disables saving)")
	fs.BoolVar(&raw.Restore, "r", false, "restore metrics from the file on startup")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: server [flags]\n\n")
		fmt.Fprintf(fs.Output(), "Accepts metrics over HTTP and stores them in memory,\noptionally persisting them to a file.\n\nFlags:\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Server{}, err
	}

	if fs.NArg() > 0 {
		return Server{}, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}

	if err := env.ParseWithOptions(&raw, env.Options{
		Environment: environ,
	}); err != nil {
		return Server{}, err
	}

	if err := validateListenAddr(raw.Addr); err != nil {
		return Server{}, err
	}

	if raw.StoreInterval < 0 {
		return Server{}, fmt.Errorf("store interval must not be negative, got %d", raw.StoreInterval)
	}

	if raw.FileStoragePath == "" {
		raw.Restore = false
	}

	return Server{
		Addr: raw.Addr,
		Storage: StorageConfig{
			Interval: time.Duration(raw.StoreInterval) * time.Second,
			Path:     raw.FileStoragePath,
			Restore:  raw.Restore,
		},
	}, nil
}
