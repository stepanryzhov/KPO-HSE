package transport

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"vyshmarket/internal/dto"
	"vyshmarket/internal/kafka"
	"vyshmarket/internal/payments/services"
)

type KafkaService interface {
	AcceptPaymentRequest(context.Context, dto.PaymentRequested) (bool, error)
}

func NewConsumer(brokers []string) (*kgo.Client, error) {
	return kafka.NewConsumer(brokers, "payments", dto.PaymentRequestedTopic)
}

func ConsumeKafka(ctx context.Context, client *kgo.Client, service KafkaService, logger *slog.Logger) error {
	return kafka.Consume(ctx, client, service.AcceptPaymentRequest, services.ErrInvalidInput, logger)
}

func PublishOutbox(ctx context.Context, producer *kgo.Client, store kafka.Outbox, logger *slog.Logger) error {
	return kafka.PublishOutbox(ctx, producer, store, encodeResult, logger)
}

func encodeResult(message dto.OutboxMessage) ([]byte, error) {
	var event dto.PaymentCompleted
	if err := json.Unmarshal(message.Payload, &event); err != nil {
		return nil, err
	}
	event.EventID = message.EventID
	event.OrderID = message.OrderID
	return json.Marshal(event)
}
