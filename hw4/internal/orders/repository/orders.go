package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/internal/dto"
	"vyshmarket/internal/orders/services"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const orderColumns = "id, user_id, amount_minor, description, status, created_at, updated_at"

func (r *Repository) CreateOrder(ctx context.Context, userID string, amountMinor int64, description string) (services.Order, error) {
	var order services.Order
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		order, err = scanOrder(tx.QueryRow(ctx, `
			INSERT INTO orders (user_id, amount_minor, description)
			VALUES ($1, $2, $3)
			RETURNING `+orderColumns, userID, amountMinor, description))
		if err != nil {
			return fmt.Errorf("insert order: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO outbox (order_id, topic, payload)
			VALUES ($1, $2, jsonb_build_object('user_id', $3::text, 'amount_minor', $4::bigint))
		`, order.ID, dto.PaymentRequestedTopic, order.UserID, order.AmountMinor)
		if err != nil {
			return fmt.Errorf("queue payment request for order %s: %w", order.ID, err)
		}
		return nil
	})
	if err != nil {
		return services.Order{}, fmt.Errorf("create order: %w", err)
	}
	return order, nil
}

func (r *Repository) GetOrder(ctx context.Context, userID, orderID string) (services.Order, error) {
	order, err := scanOrder(r.pool.QueryRow(ctx, `
		SELECT `+orderColumns+`
		FROM orders
		WHERE user_id = $1 AND id = $2
	`, userID, orderID))
	if errors.Is(err, pgx.ErrNoRows) {
		return services.Order{}, fmt.Errorf("get order: %w: %w", services.ErrOrderNotFound, err)
	}
	if err != nil {
		return services.Order{}, fmt.Errorf("get order: %w", err)
	}
	return order, nil
}

func (r *Repository) ListOrders(ctx context.Context, userID string) ([]services.Order, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+orderColumns+`
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	orders, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (services.Order, error) {
		return scanOrder(row)
	})
	if err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, nil
}

// ApplyPaymentResult возвращает false без ошибки, если заказ уже в конечном статусе.
func (r *Repository) ApplyPaymentResult(ctx context.Context, orderID string, status services.OrderStatus) (bool, error) {
	if status != services.OrderFinished && status != services.OrderCancelled {
		return false, fmt.Errorf("apply payment result: invalid final status %q", status)
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE orders
		SET status = $2, updated_at = now()
		WHERE id = $1 AND status = 'NEW'
	`, orderID, status)
	if err != nil {
		return false, fmt.Errorf("apply payment result: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return true, nil
	}

	var exists bool
	err = r.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM orders WHERE id = $1)", orderID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check order after applying payment result: %w", err)
	}
	if !exists {
		return false, fmt.Errorf("apply payment result: %w: %w", services.ErrOrderNotFound, pgx.ErrNoRows)
	}
	return false, nil
}

func scanOrder(row pgx.Row) (services.Order, error) {
	var order services.Order
	err := row.Scan(&order.ID, &order.UserID, &order.AmountMinor, &order.Description,
		&order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return services.Order{}, err
	}
	return order, nil
}
