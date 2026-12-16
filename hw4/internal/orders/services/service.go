package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"vyshmarket/internal/dto"
)

var ErrInvalidInput = errors.New("некорректные данные заказа")

type Repository interface {
	CreateOrder(ctx context.Context, userID string, amountMinor int64, description string) (Order, error)
	GetOrder(ctx context.Context, userID, orderID string) (Order, error)
	ListOrders(ctx context.Context, userID string) ([]Order, error)
	ApplyPaymentResult(ctx context.Context, orderID string, status OrderStatus) (bool, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

// CreateOrder создаёт заказ и ставит запрос на оплату в Outbox одной операцией.
func (s *Service) CreateOrder(ctx context.Context, userID string, amountMinor int64, description string) (Order, error) {
	if strings.TrimSpace(userID) == "" {
		return Order{}, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}
	if amountMinor <= 0 {
		return Order{}, fmt.Errorf("%w: сумма заказа должна быть положительной", ErrInvalidInput)
	}

	return s.repo.CreateOrder(ctx, userID, amountMinor, description)
}

func (s *Service) GetOrder(ctx context.Context, userID, orderID string) (Order, error) {
	if strings.TrimSpace(userID) == "" {
		return Order{}, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}
	if !dto.ValidUUID(orderID) {
		return Order{}, fmt.Errorf("%w: order_id должен быть UUID", ErrInvalidInput)
	}

	return s.repo.GetOrder(ctx, userID, orderID)
}

func (s *Service) ListOrders(ctx context.Context, userID string) ([]Order, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}

	return s.repo.ListOrders(ctx, userID)
}

// ApplyPaymentResult переводит результат оплаты в статус заказа.
// Повтор уже применённого результата даёт false без ошибки.
func (s *Service) ApplyPaymentResult(ctx context.Context, event dto.PaymentCompleted) (bool, error) {
	if !dto.ValidUUID(event.EventID) {
		return false, fmt.Errorf("%w: event_id должен быть UUID", ErrInvalidInput)
	}
	if !dto.ValidUUID(event.OrderID) {
		return false, fmt.Errorf("%w: order_id должен быть UUID", ErrInvalidInput)
	}

	var status OrderStatus
	switch event.Result {
	case dto.PaymentSucceeded:
		status = OrderFinished
	case dto.PaymentDeclined:
		status = OrderCancelled
	default:
		return false, fmt.Errorf("%w: неизвестный результат оплаты %q", ErrInvalidInput, event.Result)
	}

	return s.repo.ApplyPaymentResult(ctx, event.OrderID, status)
}
