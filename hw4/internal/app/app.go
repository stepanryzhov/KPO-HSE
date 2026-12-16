package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string
	Brokers     []string
}

func ReadConfig(defaultAddr string) (Config, error) {
	cfg := Config{HTTPAddr: os.Getenv("HTTP_ADDR"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("задайте DATABASE_URL")
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = defaultAddr
	}
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "localhost:9092"
	}
	for broker := range strings.SplitSeq(brokers, ",") {
		broker = strings.TrimSpace(broker)
		if broker == "" {
			return Config{}, errors.New("KAFKA_BROKERS должен содержать адреса брокеров через запятую")
		}
		cfg.Brokers = append(cfg.Brokers, broker)
	}
	return cfg, nil
}

func OpenDatabase(ctx context.Context, url string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, errors.New("проверьте параметры подключения в DATABASE_URL")
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("подключиться к PostgreSQL: %w", err)
	}
	return pool, nil
}

func Run(ctx context.Context, addr string, handler http.Handler, logger *slog.Logger, workers ...func(context.Context) error) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		logger.Info("HTTP-сервер запущен", "addr", addr)
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})
	group.Go(func() error {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	})
	for _, worker := range workers {
		group.Go(func() error { return worker(ctx) })
	}
	return group.Wait()
}
