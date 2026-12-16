package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"vyshmarket/internal/dto"
)

// EnqueuePayment возвращает false без ошибки, если событие или заказ уже есть в Inbox.
// При результате без ошибки консьюмер может зафиксировать offset в Kafka.
func (r *Repository) EnqueuePayment(ctx context.Context, request dto.PaymentRequested) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO inbox (event_id, order_id, user_id, amount_minor)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING
	`, request.EventID, request.OrderID, request.UserID, request.AmountMinor)
	if err != nil {
		return false, fmt.Errorf("enqueue payment: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// ProcessNextPayment обрабатывает один запрос на оплату и записывает результат в Outbox.
// Метод возвращает false без ошибки, если все необработанные запросы заняты или очередь пуста.
func (r *Repository) ProcessNextPayment(ctx context.Context) (bool, error) {
	var processed bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var request dto.PaymentRequested
		err := tx.QueryRow(ctx, `
			SELECT event_id, order_id, user_id, amount_minor
			FROM inbox
			WHERE processed_at IS NULL
			ORDER BY received_at, event_id
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		`).Scan(&request.EventID, &request.OrderID, &request.UserID, &request.AmountMinor)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock pending payment: %w", err)
		}

		tag, err := tx.Exec(ctx, `
			UPDATE accounts
			SET balance_minor = balance_minor - $2, updated_at = now()
			WHERE user_id = $1 AND balance_minor >= $2
		`, request.UserID, request.AmountMinor)
		if err != nil {
			return fmt.Errorf("debit account for order %s: %w", request.OrderID, err)
		}

		result := dto.PaymentDeclined
		if tag.RowsAffected() == 1 {
			result = dto.PaymentSucceeded
		}

		_, err = tx.Exec(ctx, `
			UPDATE inbox
			SET result = $2, processed_at = now()
			WHERE event_id = $1
		`, request.EventID, result)
		if err != nil {
			return fmt.Errorf("record payment result: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO outbox (order_id, topic, payload)
			VALUES ($1, $2, jsonb_build_object('result', $3::text))
		`, request.OrderID, dto.PaymentCompletedTopic, result)
		if err != nil {
			return fmt.Errorf("queue payment result: %w", err)
		}
		processed = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("process next payment: %w", err)
	}
	return processed, nil
}
