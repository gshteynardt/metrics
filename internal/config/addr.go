package config

import (
	"fmt"
	"net"
	"strconv"
)

// splitAddr checks that addr is host:port with a numeric port and returns the host.
func splitAddr(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)

	if err != nil {
		return "", fmt.Errorf("invalid address %q: %w", addr, err)
	}

	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", fmt.Errorf("invalid address %q: bad port %q", addr, port)
	}

	return host, nil
}

// validateListenAddr checks an address to listen on; an empty host (":8080") means all interfaces.
func validateListenAddr(addr string) error {
	_, err := splitAddr(addr)
	return err
}

// validateTargetAddr checks an address to connect to; the host must be non-empty.
func validateTargetAddr(addr string) error {
	host, err := splitAddr(addr)

	if err != nil {
		return err
	}

	if host == "" {
		return fmt.Errorf("invalid address %q: host is empty", addr)
	}

	return nil
}
