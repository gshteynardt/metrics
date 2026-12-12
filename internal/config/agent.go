package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// AgentSender holds the agent parameters for sending metrics.
type AgentSender struct {
	ServerURL string
}

// AgentIntervals holds the agent poll and report intervals.
type AgentIntervals struct {
	Report time.Duration
	Poll   time.Duration
}

// Agent holds the agent configuration.
type Agent struct {
	Sender    AgentSender
	Intervals AgentIntervals
}

// agentRaw holds agent parameters as read from flags and environment.
type agentRaw struct {
	Addr           string `env:"ADDRESS"`
	ReportInterval int    `env:"REPORT_INTERVAL"`
	PollInterval   int    `env:"POLL_INTERVAL"`
}

// ParseAgent builds the agent configuration from command-line args
// (without the program name) and environ. Environment variables take
// precedence over flags.
func ParseAgent(args []string, environ map[string]string) (Agent, error) {
	var raw agentRaw

	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	fs.StringVar(&raw.Addr, "a", "localhost:8080", "HTTP server address (host:port)")
	fs.IntVar(&raw.ReportInterval, "r", 10, "interval between sending metrics to the server, in `seconds`")
	fs.IntVar(&raw.PollInterval, "p", 2, "interval between collecting runtime metrics, in `seconds`")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: agent [flags]\n\n")
		fmt.Fprintf(fs.Output(), "Collects runtime metrics and sends them to the metrics server.\n\nFlags:\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Agent{}, err
	}

	if fs.NArg() > 0 {
		return Agent{}, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}

	if err := env.ParseWithOptions(&raw, env.Options{
		Environment: environ,
	}); err != nil {
		return Agent{}, err
	}

	if err := validateTargetAddr(raw.Addr); err != nil {
		return Agent{}, err
	}

	if raw.ReportInterval <= 0 {
		return Agent{}, fmt.Errorf("report interval must be greater than 0, got %d", raw.ReportInterval)
	}

	if raw.PollInterval <= 0 {
		return Agent{}, fmt.Errorf("poll interval must be greater than 0, got %d", raw.PollInterval)
	}

	return Agent{
		Sender: AgentSender{
			ServerURL: "http://" + raw.Addr,
		},
		Intervals: AgentIntervals{
			Report: time.Duration(raw.ReportInterval) * time.Second,
			Poll:   time.Duration(raw.PollInterval) * time.Second,
		},
	}, nil
}
