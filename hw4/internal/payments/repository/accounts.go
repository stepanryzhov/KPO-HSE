package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/internal/payments/services"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const accountColumns = "user_id, balance_minor, created_at, updated_at"

func (r *Repository) CreateAccount(ctx context.Context, userID string) (services.Account, error) {
	account, err := scanAccount(r.pool.QueryRow(ctx, `
		INSERT INTO accounts (user_id)
		VALUES ($1)
		RETURNING `+accountColumns, userID))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return services.Account{}, fmt.Errorf("create account: %w: %w", services.ErrAccountAlreadyExists, err)
		}
		return services.Account{}, fmt.Errorf("create account: %w", err)
	}
	return account, nil
}

func (r *Repository) GetAccount(ctx context.Context, userID string) (services.Account, error) {
	account, err := scanAccount(r.pool.QueryRow(ctx, `
		SELECT `+accountColumns+`
		FROM accounts
		WHERE user_id = $1
	`, userID))
	if err != nil {
		return services.Account{}, fmt.Errorf("get account: %w", err)
	}
	return account, nil
}

func (r *Repository) TopUpAccount(ctx context.Context, userID string, amountMinor int64) (services.Account, error) {
	if amountMinor <= 0 {
		return services.Account{}, fmt.Errorf("top up account: amount must be positive")
	}

	account, err := scanAccount(r.pool.QueryRow(ctx, `
		UPDATE accounts
		SET balance_minor = balance_minor + $2, updated_at = now()
		WHERE user_id = $1
		RETURNING `+accountColumns, userID, amountMinor))
	if err != nil {
		return services.Account{}, fmt.Errorf("top up account: %w", err)
	}
	return account, nil
}

func scanAccount(row pgx.Row) (services.Account, error) {
	var account services.Account
	err := row.Scan(&account.UserID, &account.BalanceMinor, &account.CreatedAt, &account.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return services.Account{}, fmt.Errorf("%w: %w", services.ErrAccountNotFound, err)
	}
	if err != nil {
		return services.Account{}, err
	}
	return account, nil
}
