package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"vyshmarket/internal/dto"
)

func (r *Repository) ListPendingOutbox(ctx context.Context, limit int) ([]dto.OutboxMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT event_id, order_id, topic, payload, created_at
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, event_id
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list pending outbox messages: %w", err)
	}

	messages, err := pgx.CollectRows(rows, pgx.RowToStructByName[dto.OutboxMessage])
	if err != nil {
		return nil, fmt.Errorf("read outbox messages: %w", err)
	}
	return messages, nil
}

// MarkOutboxPublished отмечает сообщение отправленным после подтверждения от Kafka.
func (r *Repository) MarkOutboxPublished(ctx context.Context, eventID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE outbox
		SET published_at = now()
		WHERE event_id = $1 AND published_at IS NULL
	`, eventID)
	if err != nil {
		return fmt.Errorf("mark outbox message published: %w", err)
	}
	return nil
}
