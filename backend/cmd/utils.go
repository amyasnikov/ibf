package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/viper"
)

func requireDBURL() (string, error) {
	dbURL := strings.TrimSpace(viper.GetString("dburl"))
	if dbURL == "" {
		return "", errors.New("DB URL is required via --dburl or IBF_DBURL env variable")
	}
	return dbURL, nil
}

// requirePublicURL validates the optional IBF_PUBLIC_URL; nil means the web server derives it from each request.
func requirePublicURL() (*url.URL, error) {
	raw := strings.TrimRight(strings.TrimSpace(viper.GetString("public_url")), "/")
	if raw == "" {
		return nil, nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid IBF_PUBLIC_URL %q: %w", raw, err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("invalid IBF_PUBLIC_URL %q: expected http(s)://host[:port][/path]", raw)
	}
	return parsed, nil
}

func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func parseBind(bind string) (string, int, error) {
	host, portStr, err := net.SplitHostPort(bind)
	if err != nil {
		return "", 0, fmt.Errorf("invalid bind address %q: %w", bind, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, fmt.Errorf("invalid bind port %q: %w", portStr, err)
	}
	return host, port, nil
}
