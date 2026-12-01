package config

import (
	"flag"
	"fmt"
)

// Server holds the server configuration.
type Server struct {
	Addr string
}

// ParseServer parses server command-line flags from args (without the program name).
func ParseServer(args []string) (Server, error) {
	var addr string

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&addr, "a", "localhost:8080", "`address` to listen on (host:port)")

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

	if err := validateListenAddr(addr); err != nil {
		return Server{}, err
	}

	return Server{Addr: addr}, nil
}
