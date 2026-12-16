package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"vyshmarket/internal/app"
	"vyshmarket/internal/kafka"
	"vyshmarket/internal/payments/repository"
	"vyshmarket/internal/payments/services"
	"vyshmarket/internal/payments/transport"
)

func main() {
	logger := slog.Default().With("service", "payments")
	if err := run(logger); err != nil {
		logger.Error("Payments завершился с ошибкой", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := app.ReadConfig("127.0.0.1:8082")
	if err != nil {
		return err
	}
	db, err := app.OpenDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	consumer, err := transport.NewConsumer(cfg.Brokers)
	if err != nil {
		return fmt.Errorf("настроить Kafka-консьюмер: %w", err)
	}
	defer consumer.CloseAllowingRebalance()
	producer, err := kafka.NewProducer(cfg.Brokers)
	if err != nil {
		return fmt.Errorf("настроить Kafka-издатель: %w", err)
	}
	defer producer.Close()

	repo := repository.New(db)
	service := services.New(repo)
	return app.Run(ctx, cfg.HTTPAddr, transport.NewHTTP(service, logger), logger,
		func(ctx context.Context) error { return transport.ConsumeKafka(ctx, consumer, service, logger) },
		func(ctx context.Context) error { return transport.PublishOutbox(ctx, producer, repo, logger) },
		func(ctx context.Context) error { return service.RunInbox(ctx, logger) },
	)
}
