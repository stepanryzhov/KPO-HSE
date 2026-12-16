package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"vyshmarket/internal/dto"
)

const outboxBatchSize = 32

type Outbox interface {
	ListPendingOutbox(context.Context, int) ([]dto.OutboxMessage, error)
	MarkOutboxPublished(context.Context, string) error
}

func NewProducer(brokers []string) (*kgo.Client, error) {
	return kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.AllowAutoTopicCreation(),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(operationTimeout),
	)
}

// PublishOutbox отмечает запись отправленной после подтверждения Kafka.
func PublishOutbox(ctx context.Context, producer *kgo.Client, store Outbox, encode func(dto.OutboxMessage) ([]byte, error), logger *slog.Logger) error {
	for ctx.Err() == nil {
		listCtx, cancel := context.WithTimeout(ctx, operationTimeout)
		messages, err := store.ListPendingOutbox(listCtx, outboxBatchSize)
		cancel()
		if err != nil {
			logger.WarnContext(ctx, "ошибка чтения Outbox", "error", err)
			wait(ctx, time.Second)
			continue
		}
		if len(messages) == 0 {
			wait(ctx, 250*time.Millisecond)
			continue
		}

		for _, message := range messages {
			if ctx.Err() != nil {
				return nil
			}
			value, err := encode(message)
			if err != nil {
				return fmt.Errorf("сформировать сообщение Outbox %s: %w", message.EventID, err)
			}
			record := &kgo.Record{Topic: message.Topic, Key: []byte(message.OrderID), Value: value}
			err = producer.ProduceSync(ctx, record).FirstErr()
			if err == nil {
				markCtx, cancel := context.WithTimeout(ctx, operationTimeout)
				err = store.MarkOutboxPublished(markCtx, message.EventID)
				cancel()
			}
			if err != nil {
				logger.WarnContext(ctx, "ошибка отправки Outbox", "event_id", message.EventID, "error", err)
				wait(ctx, time.Second)
				break
			}
		}
	}
	return nil
}
