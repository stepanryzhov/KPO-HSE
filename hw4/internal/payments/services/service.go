package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"vyshmarket/internal/dto"
)

var ErrInvalidInput = errors.New("некорректные данные платежа")

type Repository interface {
	CreateAccount(ctx context.Context, userID string) (Account, error)
	GetAccount(ctx context.Context, userID string) (Account, error)
	TopUpAccount(ctx context.Context, userID string, amountMinor int64) (Account, error)
	EnqueuePayment(ctx context.Context, request dto.PaymentRequested) (bool, error)
	ProcessNextPayment(ctx context.Context) (bool, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateAccount(ctx context.Context, userID string) (Account, error) {
	if strings.TrimSpace(userID) == "" {
		return Account{}, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}

	return s.repo.CreateAccount(ctx, userID)
}

func (s *Service) GetAccount(ctx context.Context, userID string) (Account, error) {
	if strings.TrimSpace(userID) == "" {
		return Account{}, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}

	return s.repo.GetAccount(ctx, userID)
}

func (s *Service) TopUpAccount(ctx context.Context, userID string, amountMinor int64) (Account, error) {
	if strings.TrimSpace(userID) == "" {
		return Account{}, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}
	if amountMinor <= 0 {
		return Account{}, fmt.Errorf("%w: сумма пополнения должна быть положительной", ErrInvalidInput)
	}

	return s.repo.TopUpAccount(ctx, userID, amountMinor)
}

// AcceptPaymentRequest сохраняет запрос в Inbox. Повтор даёт false без ошибки.
func (s *Service) AcceptPaymentRequest(ctx context.Context, request dto.PaymentRequested) (bool, error) {
	if !dto.ValidUUID(request.EventID) {
		return false, fmt.Errorf("%w: event_id должен быть UUID", ErrInvalidInput)
	}
	if !dto.ValidUUID(request.OrderID) {
		return false, fmt.Errorf("%w: order_id должен быть UUID", ErrInvalidInput)
	}
	if strings.TrimSpace(request.UserID) == "" {
		return false, fmt.Errorf("%w: user_id обязателен", ErrInvalidInput)
	}
	if request.AmountMinor <= 0 {
		return false, fmt.Errorf("%w: сумма оплаты должна быть положительной", ErrInvalidInput)
	}

	return s.repo.EnqueuePayment(ctx, request)
}
