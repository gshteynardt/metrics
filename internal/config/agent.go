package config

import (
	"flag"
	"fmt"
	"time"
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

// ParseAgent parses agent command-line flags from args (without the program name).
func ParseAgent(args []string) (Agent, error) {
	var (
		addr   string
		report int
		poll   int
	)

	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	fs.StringVar(&addr, "a", "localhost:8080", "HTTP server address (host:port)")
	fs.IntVar(&report, "r", 10, "interval between sending metrics to the server, in `seconds`")
	fs.IntVar(&poll, "p", 2, "interval between collecting runtime metrics, in `seconds`")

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

	if err := validateTargetAddr(addr); err != nil {
		return Agent{}, err
	}

	if report <= 0 {
		return Agent{}, fmt.Errorf("report interval must be greater than 0, got %d", report)
	}

	if poll <= 0 {
		return Agent{}, fmt.Errorf("poll interval must be greater than 0, got %d", poll)
	}

	return Agent{
		Sender: AgentSender{
			ServerURL: "http://" + addr,
		},
		Intervals: AgentIntervals{
			Report: time.Duration(report) * time.Second,
			Poll:   time.Duration(poll) * time.Second,
		},
	}, nil
}
