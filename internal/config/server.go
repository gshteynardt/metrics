package config

import (
	"flag"
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Server holds the server configuration.
type Server struct {
	Addr string
}

// serverRaw holds server parameters as read from flags and environment.
type serverRaw struct {
	Addr string `env:"ADDRESS"`
}

// ParseServer builds the server configuration from command-line args
// (without the program name) and environ. Environment variables take
// precedence over flags.
func ParseServer(args []string, environ map[string]string) (Server, error) {
	var raw serverRaw

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&raw.Addr, "a", "localhost:8080", "`address` to listen on (host:port)")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: server [flags]\n\n")
		fmt.Fprintf(fs.Output(), "Accepts metrics over HTTP and stores them in memory.\n\nFlags:\n")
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

	return Server{Addr: raw.Addr}, nil
}
