package services

import (
	"errors"
	"time"
)

var (
	ErrAccountNotFound      = errors.New("счёт не найден")
	ErrAccountAlreadyExists = errors.New("счёт уже существует")
)

type Account struct {
	UserID       string
	BalanceMinor int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
