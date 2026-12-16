package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const operationTimeout = 10 * time.Second

func NewConsumer(brokers []string, group, topic string) (*kgo.Client, error) {
	return kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(group),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
}

// Consume подтверждает offset после сохранения результата обработчиком.
func Consume[T any](ctx context.Context, client *kgo.Client, apply func(context.Context, T) (bool, error), invalidInput error, logger *slog.Logger) error {
	for ctx.Err() == nil {
		fetches := client.PollRecords(ctx, 1)
		if ctx.Err() != nil {
			client.AllowRebalance()
			return nil
		}
		if fetches.IsClientClosed() {
			client.AllowRebalance()
			return kgo.ErrClientClosed
		}

		for _, fetchErr := range fetches.Errors() {
			logger.WarnContext(ctx, "ошибка чтения Kafka", "topic", fetchErr.Topic, "partition", fetchErr.Partition, "error", fetchErr.Err)
		}
		iter := fetches.RecordIter()
		if iter.Done() {
			client.AllowRebalance()
			if err := fetches.Err(); err != nil {
				wait(ctx, time.Second)
			}
			continue
		}

		record := iter.Next()
		err := applyRecord(ctx, client, record, apply, invalidInput, logger)
		client.AllowRebalance()
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("Kafka %s[%d] offset %d: %w", record.Topic, record.Partition, record.Offset, err)
		}
	}
	return nil
}

func applyRecord[T any](ctx context.Context, client *kgo.Client, record *kgo.Record, apply func(context.Context, T) (bool, error), invalidInput error, logger *slog.Logger) error {
	var event T
	err := json.Unmarshal(record.Value, &event)
	if err == nil {
		applyCtx, cancel := context.WithTimeout(ctx, operationTimeout)
		_, err = apply(applyCtx, event)
		cancel()
		if err != nil && !errors.Is(err, invalidInput) {
			return fmt.Errorf("обработать событие: %w", err)
		}
	}
	if err != nil {
		logger.WarnContext(ctx, "некорректное событие Kafka пропущено",
			"topic", record.Topic, "partition", record.Partition, "offset", record.Offset, "error", err)
	}

	commitCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	if err := client.CommitRecords(commitCtx, record); err != nil {
		return fmt.Errorf("подтвердить offset: %w", err)
	}
	return nil
}

func wait(ctx context.Context, delay time.Duration) {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
