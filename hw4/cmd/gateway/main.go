package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"vyshmarket/internal/app"
	"vyshmarket/internal/gateway"
)

func main() {
	logger := slog.Default().With("service", "gateway")
	if err := run(logger); err != nil {
		logger.Error("Gateway завершился с ошибкой", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ordersURL, err := upstreamURL("ORDERS_URL", "http://127.0.0.1:8081")
	if err != nil {
		return err
	}
	paymentsURL, err := upstreamURL("PAYMENTS_URL", "http://127.0.0.1:8082")
	if err != nil {
		return err
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	return app.Run(ctx, addr, gateway.New(ordersURL, paymentsURL, logger), logger)
}

func upstreamURL(name, fallback string) (*url.URL, error) {
	value := os.Getenv(name)
	if value == "" {
		value = fallback
	}

	target, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("%s должен содержать HTTP-адрес сервиса", name)
	}
	if (target.Scheme != "http" && target.Scheme != "https") || target.Hostname() == "" ||
		target.User != nil || (target.Path != "" && target.Path != "/") ||
		target.RawQuery != "" || target.ForceQuery || target.Fragment != "" {
		return nil, fmt.Errorf("%s должен содержать схему и адрес сервиса, например http://orders:8081", name)
	}
	return target, nil
}
