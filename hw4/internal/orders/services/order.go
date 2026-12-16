package services

import (
	"errors"
	"time"
)

type OrderStatus string

const (
	OrderNew       OrderStatus = "NEW"
	OrderFinished  OrderStatus = "FINISHED"
	OrderCancelled OrderStatus = "CANCELLED"
)

var ErrOrderNotFound = errors.New("заказ не найден")

type Order struct {
	ID          string
	UserID      string
	AmountMinor int64
	Description string
	Status      OrderStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
