package config

import (
	"fmt"
	"net"
	"strconv"
)

// validateServerAddr checks that addr is host:port without a scheme,
// with a non-empty host and a numeric port.
func validateServerAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)

	if err != nil {
		return fmt.Errorf("invalid server address %q: expected host:port: %w", addr, err)
	}

	if host == "" {
		return fmt.Errorf("invalid server address %q: host is empty", addr)
	}

	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("invalid server address %q: bad port %q", addr, port)
	}

	return nil
}
