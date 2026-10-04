package main

import (
	"context"
	"errors"
	"fmt"
	"net"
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
